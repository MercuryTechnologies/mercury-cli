package cmd

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/MercuryTechnologies/mercury-cli/internal/auth"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"github.com/zalando/go-keyring"
)

type revokeRoundTripFunc func(*http.Request) (*http.Response, error)

func (f revokeRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestHandleLogout_ReportsRevocationFailureAndClearsCredentials(t *testing.T) {
	setupLogoutTest(t, http.StatusServiceUnavailable, "unavailable")

	stderr := captureStderr(t, func() {
		require.NoError(t, handleLogout(context.Background(), &cli.Command{}))
	})

	require.Contains(t, stderr, "Warning: could not revoke the session on Mercury (revoke returned 503: unavailable). The server session may still be usable until the refresh token expires.\n")
	loaded, err := auth.LoadToken("production")
	require.NoError(t, err)
	require.Nil(t, loaded)
}

func TestHandleLogout_ReportsSuccessfulRevocation(t *testing.T) {
	setupLogoutTest(t, http.StatusOK, "")

	stderr := captureStderr(t, func() {
		require.NoError(t, handleLogout(context.Background(), &cli.Command{}))
	})

	require.Contains(t, stderr, "Revocation requested.\n")
	require.NotContains(t, strings.ToLower(stderr), "revoked")
}

func setupLogoutTest(t *testing.T, status int, body string) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	keyring.MockInit()

	_, err := auth.SaveToken("production", &auth.TokenSet{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		TokenType:    "Bearer",
	})
	require.NoError(t, err)

	previousTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = revokeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		require.Equal(t, auth.ProductionRevokeURL, req.URL.String())
		return &http.Response{
			StatusCode: status,
			Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
			Header:     make(http.Header),
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    req,
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = previousTransport })
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)

	previous := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = previous }()

	done := make(chan string, 1)
	go func() {
		var output bytes.Buffer
		_, _ = io.Copy(&output, r)
		done <- output.String()
	}()

	fn()
	require.NoError(t, w.Close())
	return <-done
}
