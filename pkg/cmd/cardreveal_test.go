package cmd

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"

	mercury "github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCardsRevealUsesRevealURL(t *testing.T) {
	t.Parallel()
	assert.Equal(t,
		reflect.ValueOf(handleCardsRevealViaURL).Pointer(),
		reflect.ValueOf(cardsReveal.Action).Pointer(),
		"cards reveal should use the reveal-URL override")
}

// revealServer serves both Mercury's reveal-url endpoint and the signed Lithic
// URL it returns, recording the request each one received.
type revealServer struct {
	*httptest.Server

	mu         sync.Mutex
	mercuryReq *http.Request
	lithicReq  *http.Request
}

func newRevealServer(t *testing.T, lithicStatus int, lithicBody string) *revealServer {
	t.Helper()
	s := &revealServer{}
	mux := http.NewServeMux()
	s.Server = httptest.NewServer(mux)
	t.Cleanup(s.Close)
	mux.HandleFunc("/api/v1/cards/card-123/reveal-url", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.mercuryReq = r.Clone(context.Background())
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"revealUrl": s.URL + "/v1/embed/card?embed_request=abc&hmac=def",
			"expiresAt": "2026-12-18T00:01:00Z",
		})
	})
	mux.HandleFunc("/v1/embed/card", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.lithicReq = r.Clone(context.Background())
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(lithicStatus)
		_, _ = w.Write([]byte(lithicBody))
	})
	return s
}

func (s *revealServer) requests() (mercuryReq, lithicReq *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.mercuryReq, s.lithicReq
}

func (s *revealServer) mercuryClient() *mercury.Client {
	client := mercury.NewClient(
		option.WithBaseURL(s.URL+"/api/v1/"),
		option.WithAPIKey("secret-token"),
		option.WithMaxRetries(0),
	)
	return &client
}

func TestRevealCardMatchesPreviousOutput(t *testing.T) {
	t.Parallel()
	srv := newRevealServer(t, http.StatusOK,
		`{"pan":"4111111111111111","exp_year":"2029","exp_month":"04","cvv":"123"}`)

	card, err := revealCard(context.Background(), srv.mercuryClient(), srv.Client(), "card-123")
	require.NoError(t, err)

	out, err := json.Marshal(card)
	require.NoError(t, err)
	assert.Equal(t, `{"cardNumber":"4111111111111111","expiration":{"month":4,"year":2029},"cvc":"123"}`, string(out),
		"output, including field order, should match the previous reveal endpoint")

	mercuryReq, lithicReq := srv.requests()
	require.NotNil(t, mercuryReq)
	assert.Equal(t, http.MethodPost, mercuryReq.Method)
	assert.NotEmpty(t, mercuryReq.Header.Get("Authorization"))

	require.NotNil(t, lithicReq)
	assert.Equal(t, http.MethodGet, lithicReq.Method)
	assert.Equal(t, "application/json", lithicReq.Header.Get("Accept"))
	assert.Empty(t, lithicReq.Header.Get("Authorization"), "Mercury credentials must not be sent to Lithic")
	assert.Equal(t, "embed_request=abc&hmac=def", lithicReq.URL.RawQuery)
}

func TestRevealCardLithicErrors(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		status int
		body   string
		errMsg string
	}{
		{"expired URL", http.StatusBadRequest, `{}`, "unexpected status 400"},
		{"rate limited", http.StatusTooManyRequests, `{}`, "unexpected status 429"},
		{"missing fields", http.StatusOK, `{"exp_year":"2029","exp_month":"04"}`, "missing the card number or CVC"},
		{"bad month", http.StatusOK, `{"pan":"4111111111111111","exp_year":"2029","exp_month":"xx","cvv":"123"}`, "invalid expiration month"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := newRevealServer(t, tt.status, tt.body)
			_, err := revealCard(context.Background(), srv.mercuryClient(), srv.Client(), "card-123")
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errMsg)
			assert.NotContains(t, err.Error(), "hmac=", "errors must not leak the signed URL")
		})
	}
}

func TestRevealCardRequiresCardID(t *testing.T) {
	t.Parallel()
	client := mercury.NewClient(option.WithAPIKey("k"))
	_, err := revealCard(context.Background(), &client, http.DefaultClient, "")
	require.Error(t, err)
}
