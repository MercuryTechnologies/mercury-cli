package cmd

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/MercuryTechnologies/mercury-cli/internal/auth"
	"github.com/MercuryTechnologies/mercury-cli/internal/requestflag"
	mercury "github.com/MercuryTechnologies/mercury-go"
	"github.com/MercuryTechnologies/mercury-go/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
	"github.com/zalando/go-keyring"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()
	t.Setenv(key, "")
	require.NoError(t, os.Unsetenv(key))
}

func setupTestCredentials(t *testing.T, useFallbackFile bool, environment, accessToken string) {
	t.Helper()
	tempDir := t.TempDir()
	t.Setenv("HOME", tempDir)
	t.Setenv("XDG_CONFIG_HOME", tempDir)
	t.Setenv("AppData", tempDir)
	unsetEnv(t, "MERCURY_BASE_URL")
	unsetEnv(t, "MERCURY_API_KEY")

	if useFallbackFile {
		keyring.MockInitWithError(errors.New("keyring unavailable"))
	} else {
		keyring.MockInit()
	}

	if accessToken != "" {
		insecure, err := auth.SaveToken(environment, &auth.TokenSet{
			AccessToken: accessToken,
			TokenType:   "Bearer",
			Expiry:      time.Now().Add(time.Hour),
		})
		require.NoError(t, err)
		require.Equal(t, useFallbackFile, insecure)
	}
}

func newTestRootCommand(sub *cli.Command, includeAPIKeyEnvSource bool) *cli.Command {
	apiKeyFlag := &requestflag.Flag[string]{Name: "api-key"}
	if includeAPIKeyEnvSource {
		apiKeyFlag.Sources = cli.EnvVars("MERCURY_API_KEY")
	}
	return &cli.Command{
		Name: "mercury",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "base-url"},
			apiKeyFlag,
			&cli.StringFlag{Name: "environment"},
		},
		Commands: []*cli.Command{sub},
	}
}

func captureStderr(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	defer r.Close()

	orig := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = orig }()

	runErr := fn()
	require.NoError(t, w.Close())

	var buf bytes.Buffer
	_, copyErr := io.Copy(&buf, r)
	require.NoError(t, copyErr)
	return buf.String(), runErr
}

func TestGetDefaultRequestOptionsAuth(t *testing.T) {
	runProbe := func(t *testing.T, args []string, includeAPIKeyEnvSource bool) *http.Request {
		t.Helper()
		var captured *http.Request
		probe := &cli.Command{
			Name: "probe",
			Action: func(ctx context.Context, cmd *cli.Command) error {
				opts := append(getDefaultRequestOptions(cmd), option.WithHTTPClient(&http.Client{
					Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
						captured = req.Clone(ctx)
						return &http.Response{
							StatusCode: http.StatusOK,
							Header:     make(http.Header),
							Body:       io.NopCloser(strings.NewReader("{}")),
						}, nil
					}),
				}))
				client := mercury.NewClient(opts...)
				return client.Get(ctx, "/test", nil, nil)
			},
		}
		root := newTestRootCommand(probe, includeAPIKeyEnvSource)
		require.NoError(t, root.Run(context.Background(), append([]string{"mercury"}, args...)))
		require.NotNil(t, captured)
		return captured
	}

	t.Run("uses saved OAuth token for default host", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")

		req := runProbe(t, []string{"probe"}, true)
		assert.Equal(t, "Bearer saved-prod-oauth", req.Header.Get("Authorization"))
		assert.Equal(t, "api.mercury.com", req.URL.Host)
	})

	t.Run("skips saved OAuth token when --base-url is set", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")

		req := runProbe(t, []string{"--base-url", "https://custom.example.com", "probe"}, true)
		assert.Empty(t, req.Header.Get("Authorization"))
		assert.Equal(t, "custom.example.com", req.URL.Host)
	})

	t.Run("skips saved OAuth token when MERCURY_BASE_URL is set", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_BASE_URL", "https://custom.example.com")

		req := runProbe(t, []string{"probe"}, true)
		assert.Empty(t, req.Header.Get("Authorization"))
		assert.Equal(t, "custom.example.com", req.URL.Host)
	})

	t.Run("skips plaintext fallback OAuth token when --base-url is set", func(t *testing.T) {
		setupTestCredentials(t, true, "production", "saved-file-oauth")

		req := runProbe(t, []string{"--base-url", "https://custom.example.com", "probe"}, true)
		assert.Empty(t, req.Header.Get("Authorization"))
		assert.Equal(t, "custom.example.com", req.URL.Host)

		defaultReq := runProbe(t, []string{"probe"}, true)
		assert.Equal(t, "Bearer saved-file-oauth", defaultReq.Header.Get("Authorization"))
	})

	t.Run("sends --api-key to --base-url instead of saved OAuth token", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")

		req := runProbe(t, []string{"--base-url", "https://custom.example.com", "--api-key", "flag-api-key", "probe"}, true)
		assert.Equal(t, "Bearer flag-api-key", req.Header.Get("Authorization"))
		assert.Equal(t, "custom.example.com", req.URL.Host)
	})

	t.Run("sends MERCURY_API_KEY to MERCURY_BASE_URL instead of saved OAuth token", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_BASE_URL", "https://custom.example.com")
		t.Setenv("MERCURY_API_KEY", "env-api-key")

		req := runProbe(t, []string{"probe"}, true)
		assert.Equal(t, "Bearer env-api-key", req.Header.Get("Authorization"))
		assert.Equal(t, "custom.example.com", req.URL.Host)
	})

	t.Run("does not overwrite MERCURY_API_KEY with saved OAuth token even without flag env source", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_API_KEY", "env-api-key")

		req := runProbe(t, []string{"probe"}, false)
		assert.Equal(t, "Bearer env-api-key", req.Header.Get("Authorization"))
	})
}

func TestHandleLoginRejectsCustomBaseURL(t *testing.T) {
	t.Run("rejects --base-url flag", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "")

		loginCmd := authLogin
		root := newTestRootCommand(&loginCmd, true)
		err := root.Run(context.Background(), []string{"mercury", "--base-url", "https://custom.example.com", "login"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "https://custom.example.com")
		assert.Contains(t, err.Error(), "production")
		assert.Contains(t, err.Error(), "sandbox")
		assert.Contains(t, err.Error(), "--api-key")
		assert.Contains(t, err.Error(), "MERCURY_API_KEY")
	})

	t.Run("rejects MERCURY_BASE_URL env var", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "")
		t.Setenv("MERCURY_BASE_URL", "https://staging.example.com")

		loginCmd := authLogin
		root := newTestRootCommand(&loginCmd, true)
		err := root.Run(context.Background(), []string{"mercury", "login"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "https://staging.example.com")
		assert.Contains(t, err.Error(), "--api-key")
		assert.Contains(t, err.Error(), "MERCURY_API_KEY")
	})

	t.Run("redacts userinfo, path, and query in login error", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "")
		t.Setenv("MERCURY_BASE_URL", "https://user:secret@gateway.example.com:8443/private?token=tok123#frag")

		loginCmd := authLogin
		root := newTestRootCommand(&loginCmd, true)
		err := root.Run(context.Background(), []string{"mercury", "login"})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "https://gateway.example.com:8443")
		assert.NotContains(t, err.Error(), "secret")
		assert.NotContains(t, err.Error(), "tok123")
		assert.NotContains(t, err.Error(), "private")
		assert.NotContains(t, err.Error(), "frag")
	})

	t.Run("does not echo unparseable custom base URL in login error", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "")
		t.Setenv("MERCURY_BASE_URL", "://secret-token")

		loginCmd := authLogin
		root := newTestRootCommand(&loginCmd, true)
		err := root.Run(context.Background(), []string{"mercury", "login"})
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "secret-token")
		assert.Contains(t, err.Error(), "--api-key")
	})
}

func TestHandleStatusBaseURLOverride(t *testing.T) {
	t.Run("displays --base-url override", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")

		statusCmd := authStatus
		root := newTestRootCommand(&statusCmd, true)
		out, err := captureStderr(t, func() error {
			return root.Run(context.Background(), []string{"mercury", "--base-url", "https://custom.example.com", "status"})
		})
		require.NoError(t, err)
		assert.Contains(t, out, "Base URL")
		assert.Contains(t, out, "https://custom.example.com")
		assert.Contains(t, out, "saved OAuth sessions disabled")
	})

	t.Run("displays MERCURY_BASE_URL override", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_BASE_URL", "https://staging.example.com")

		statusCmd := authStatus
		root := newTestRootCommand(&statusCmd, true)
		out, err := captureStderr(t, func() error {
			return root.Run(context.Background(), []string{"mercury", "status"})
		})
		require.NoError(t, err)
		assert.Contains(t, out, "Base URL")
		assert.Contains(t, out, "https://staging.example.com")
		assert.Contains(t, out, "saved OAuth sessions disabled")
	})

	t.Run("redacts userinfo, path, and query in status output", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_BASE_URL", "https://user:secret@gateway.example.com:8443/private?token=tok123#frag")

		statusCmd := authStatus
		root := newTestRootCommand(&statusCmd, true)
		out, err := captureStderr(t, func() error {
			return root.Run(context.Background(), []string{"mercury", "status"})
		})
		require.NoError(t, err)
		assert.Contains(t, out, "Base URL")
		assert.Contains(t, out, "https://gateway.example.com:8443")
		assert.NotContains(t, out, "secret")
		assert.NotContains(t, out, "tok123")
		assert.NotContains(t, out, "private")
		assert.NotContains(t, out, "frag")
	})

	t.Run("does not echo unparseable custom base URL in status output", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")
		t.Setenv("MERCURY_BASE_URL", "://secret-token")

		statusCmd := authStatus
		root := newTestRootCommand(&statusCmd, true)
		out, err := captureStderr(t, func() error {
			return root.Run(context.Background(), []string{"mercury", "status"})
		})
		require.NoError(t, err)
		assert.Contains(t, out, "Base URL")
		assert.Contains(t, out, "set")
		assert.NotContains(t, out, "secret-token")
	})

	t.Run("omits Base URL line when not overridden", func(t *testing.T) {
		setupTestCredentials(t, false, "production", "saved-prod-oauth")

		statusCmd := authStatus
		root := newTestRootCommand(&statusCmd, true)
		out, err := captureStderr(t, func() error {
			return root.Run(context.Background(), []string{"mercury", "status"})
		})
		require.NoError(t, err)
		assert.NotContains(t, out, "Base URL")
		assert.Contains(t, out, "Production")
		assert.Contains(t, out, "logged in")
	})
}
