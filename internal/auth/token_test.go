package auth

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestGetToken_SaveFailureWarnsOnStderr(t *testing.T) {
	tempDir := setupIsolatedStorage(t)
	tokens := sampleTokens()
	tokens.Expiry = time.Now().Add(-time.Minute)
	seedFallbackFile(t, tempDir, credentialsFile{"production": tokens})
	keyring.MockInitWithError(errors.New("keyring unavailable"))

	failPath := false
	path := filepath.Join(tempDir, "credentials.json")
	previousPathFunc := credentialsPathFunc
	credentialsPathFunc = func() (string, error) {
		if failPath {
			return "", errors.New("credentials path unavailable")
		}
		return path, nil
	}
	t.Cleanup(func() { credentialsPathFunc = previousPathFunc })

	previousTransport := http.DefaultClient.Transport
	http.DefaultClient.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		failPath = true
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{
				"access_token": "new-access-token",
				"refresh_token": "new-refresh-token",
				"token_type": "Bearer",
				"expires_in": 3600
			}`)),
		}, nil
	})
	t.Cleanup(func() { http.DefaultClient.Transport = previousTransport })

	var stderrOutput bytes.Buffer
	previousStderr := stderr
	stderr = &stderrOutput
	t.Cleanup(func() { stderr = previousStderr })

	stdout := captureStdout(t, func() {
		accessToken, err := GetToken("production")
		require.NoError(t, err)
		require.Equal(t, "new-access-token", accessToken)
	})

	require.Empty(t, stdout)
	require.Contains(t, stderrOutput.String(), "Warning: could not save refreshed credentials: reading fallback credentials: credentials path unavailable")
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	require.NoError(t, err)

	previous := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = previous }()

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
