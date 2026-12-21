package auth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"
	"pgregory.net/rapid"
)

type modeledToken struct {
	token TokenSet
	seq   int
}

func TestCredentialsStoreStateMachineProp(t *testing.T) {
	envs := []string{"production", "sandbox"}
	errKeyringDown := errors.New("keyring unavailable")
	baseExpiry := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

	rapid.Check(t, func(t *rapid.T) {
		dir, err := os.MkdirTemp("", "cred-prop-*")
		if err != nil {
			t.Fatalf("os.MkdirTemp: %v", err)
		}
		prevPath := credentialsPathFunc
		credentialsPathFunc = func() (string, error) {
			return filepath.Join(dir, "credentials.json"), nil
		}
		defer func() {
			credentialsPathFunc = prevPath
			keyring.MockInit()
			_ = os.RemoveAll(dir)
		}()

		keyring.MockInit()
		keyringUp := true
		snapshot := make(map[string]string)
		modelKR := make(map[string]*modeledToken)
		modelFile := make(map[string]*modeledToken)
		seq := 0

		verifyAll := func(t *rapid.T) {
			for _, env := range envs {
				var want *modeledToken
				if !keyringUp {
					want = modelFile[env]
				} else {
					kr := modelKR[env]
					fb := modelFile[env]
					switch {
					case kr != nil && fb != nil:
						if fb.seq > kr.seq {
							want = fb
						} else {
							want = kr
						}
					case kr != nil:
						want = kr
					default:
						want = fb
					}
				}

				got, err := LoadToken(env)
				if err != nil {
					t.Fatalf("LoadToken(%q) (keyringUp=%v): %v", env, keyringUp, err)
				}
				if want == nil {
					if got != nil {
						t.Fatalf("LoadToken(%q) = %+v, want nil (keyringUp=%v)", env, got, keyringUp)
					}
					continue
				}
				if got == nil {
					t.Fatalf("LoadToken(%q) = nil, want %q (keyringUp=%v)", env, want.token.AccessToken, keyringUp)
				}
				if got.AccessToken != want.token.AccessToken || got.RefreshToken != want.token.RefreshToken {
					t.Fatalf("LoadToken(%q) = %q, want %q (keyringUp=%v)", env, got.AccessToken, want.token.AccessToken, keyringUp)
				}
			}
		}

		t.Repeat(map[string]func(*rapid.T){
			"save": func(t *rapid.T) {
				env := rapid.SampledFrom(envs).Draw(t, "env")
				seq++
				tok := TokenSet{
					AccessToken:  fmt.Sprintf("access-%d", seq),
					RefreshToken: fmt.Sprintf("refresh-%d", seq),
					TokenType:    "Bearer",
					Expiry:       baseExpiry.Add(time.Duration(seq) * time.Minute),
				}
				tokCopy := tok
				insecure, err := SaveToken(env, &tokCopy)
				if err != nil {
					t.Fatalf("SaveToken(%q) failed: %v", env, err)
				}
				if insecure != !keyringUp {
					t.Fatalf("SaveToken(%q) insecure=%v, want %v", env, insecure, !keyringUp)
				}
				if !tokCopy.SavedAt.IsZero() {
					t.Fatalf("SaveToken mutated caller's TokenSet.SavedAt to %v", tokCopy.SavedAt)
				}
				mt := &modeledToken{token: tok, seq: seq}
				if keyringUp {
					modelKR[env] = mt
					delete(modelFile, env)
				} else {
					modelFile[env] = mt
				}
				verifyAll(t)
			},
			"clear": func(t *rapid.T) {
				env := rapid.SampledFrom(envs).Draw(t, "env")
				err := ClearToken(env)
				if keyringUp {
					if err != nil {
						t.Fatalf("ClearToken(%q) with keyringUp=true failed: %v", env, err)
					}
					delete(modelKR, env)
					delete(modelFile, env)
				} else {
					if err == nil {
						t.Fatalf("ClearToken(%q) with keyringUp=false succeeded, want error", env)
					}
					delete(modelFile, env)
				}
				verifyAll(t)
			},
			"toggle_keyring": func(t *rapid.T) {
				if keyringUp {
					clear(snapshot)
					for _, env := range envs {
						if val, err := keyring.Get(keyringService, env); err == nil {
							snapshot[env] = val
						}
					}
					keyring.MockInitWithError(errKeyringDown)
					keyringUp = false
				} else {
					keyring.MockInit()
					for env, val := range snapshot {
						if err := keyring.Set(keyringService, env, val); err != nil {
							t.Fatalf("restoring keyring snapshot for %q: %v", env, err)
						}
					}
					keyringUp = true
				}
				verifyAll(t)
			},
		})
	})
}

func TestLoadToken_LegacyZeroSavedAtKeepsKeyringPrecedence(t *testing.T) {
	tempDir := setupIsolatedStorage(t)

	krRaw := `{"access_token":"legacy-kr","token_type":"Bearer","expiry":"2030-01-01T00:00:00Z"}`
	require.NoError(t, keyring.Set(keyringService, "production", krRaw))

	legacyFB := sampleTokens()
	legacyFB.AccessToken = "legacy-file"
	seedFallbackFile(t, tempDir, credentialsFile{"production": legacyFB})

	loaded, err := LoadToken("production")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	require.Equal(t, "legacy-kr", loaded.AccessToken)
}

func TestLoadToken_IgnoresCorruptFallbackWhenKeyringHealthy(t *testing.T) {
	tempDir := setupIsolatedStorage(t)

	_, err := SaveToken("production", sampleTokens())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "credentials.json"), []byte("{not-json"), 0600))

	loaded, err := LoadToken("production")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	require.Equal(t, "access-abc", loaded.AccessToken)
}

func TestLoadToken_TimestampedFallbackSupersedesLegacyKeyring(t *testing.T) {
	tempDir := setupIsolatedStorage(t)

	krRaw := `{"access_token":"legacy-kr","token_type":"Bearer","expiry":"2030-01-01T00:00:00Z"}`
	require.NoError(t, keyring.Set(keyringService, "production", krRaw))

	fb := sampleTokens()
	fb.AccessToken = "newer-fallback"
	fb.SavedAt = time.Now().UTC()
	seedFallbackFile(t, tempDir, credentialsFile{"production": fb})

	loaded, err := LoadToken("production")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	require.Equal(t, "newer-fallback", loaded.AccessToken)

	// LoadToken stays read-only: neither keyring nor fallback file is mutated on read.
	gotKR, err := keyring.Get(keyringService, "production")
	require.NoError(t, err)
	require.Equal(t, krRaw, gotKR)
	file, err := loadCredentialsFile()
	require.NoError(t, err)
	require.NotNil(t, file["production"])
}

func TestLoadToken_IgnoresIncompleteFallbackWhenKeyringHealthy(t *testing.T) {
	tempDir := setupIsolatedStorage(t)

	_, err := SaveToken("production", sampleTokens())
	require.NoError(t, err)

	seedFallbackFile(t, tempDir, credentialsFile{
		"production": {SavedAt: time.Now().UTC().Add(time.Hour)},
	})

	loaded, err := LoadToken("production")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	require.Equal(t, "access-abc", loaded.AccessToken)
}

func TestLoadToken_IgnoresGroupWritableFallbackWhenKeyringHealthy(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX group/world write permission bits do not apply on Windows")
	}
	tempDir := setupIsolatedStorage(t)

	_, err := SaveToken("production", sampleTokens())
	require.NoError(t, err)

	fb := sampleTokens()
	fb.AccessToken = "injected-fallback"
	fb.SavedAt = time.Now().UTC().Add(time.Hour)
	seedFallbackFile(t, tempDir, credentialsFile{"production": fb})
	require.NoError(t, os.Chmod(filepath.Join(tempDir, "credentials.json"), 0660))

	loaded, err := LoadToken("production")
	require.NoError(t, err)
	require.NotNil(t, loaded)
	require.Equal(t, "access-abc", loaded.AccessToken)
}
