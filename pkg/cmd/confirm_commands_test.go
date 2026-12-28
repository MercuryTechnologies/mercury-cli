package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	mercury "github.com/MercuryTechnologies/mercury-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func cloneFlag(f cli.Flag) cli.Flag {
	v := reflect.ValueOf(f)
	if v.Kind() != reflect.Ptr || v.IsNil() {
		return f
	}
	elem := v.Elem()
	cp := reflect.New(elem.Type())
	dst := cp.Elem()
	for i := range elem.NumField() {
		if dst.Field(i).CanSet() {
			dst.Field(i).Set(elem.Field(i))
		}
	}
	return cp.Interface().(cli.Flag)
}

func cloneCommand(src *cli.Command) *cli.Command {
	cp := &cli.Command{}
	srcVal := reflect.ValueOf(src).Elem()
	dstVal := reflect.ValueOf(cp).Elem()
	for i := range srcVal.NumField() {
		if dstVal.Field(i).CanSet() {
			dstVal.Field(i).Set(srcVal.Field(i))
		}
	}
	if len(src.Flags) > 0 {
		cp.Flags = make([]cli.Flag, len(src.Flags))
		for i, f := range src.Flags {
			cp.Flags[i] = cloneFlag(f)
		}
	}
	if len(src.Commands) > 0 {
		cp.Commands = make([]*cli.Command, len(src.Commands))
		for i, sub := range src.Commands {
			cp.Commands[i] = cloneCommand(sub)
		}
	}
	cp.ErrWriter = io.Discard
	return cp
}

func withConfirmHooks(t *testing.T, isTTY bool, input string) *bytes.Buffer {
	t.Helper()
	origTTY, origIn, origOut := confirmIsTTY, confirmIn, confirmOut
	var buf bytes.Buffer
	confirmIsTTY = func() bool { return isTTY }
	confirmIn = strings.NewReader(input)
	confirmOut = &buf
	t.Cleanup(func() {
		confirmIsTTY, confirmIn, confirmOut = origTTY, origIn, origOut
	})
	return &buf
}

func withPipedStdin(t *testing.T, data string) {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	_, err = w.WriteString(data)
	require.NoError(t, err)
	require.NoError(t, w.Close())

	orig := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = orig
		_ = r.Close()
	})
}

type capturedRequest struct {
	Method      string
	Path        string
	Query       string
	AuthHeader  string
	IdempHeader string
	ContentType string
	Body        []byte
}

type requestRecorder struct {
	mu   sync.Mutex
	reqs []capturedRequest
}

func (rec *requestRecorder) record(r *http.Request) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	rec.mu.Lock()
	rec.reqs = append(rec.reqs, capturedRequest{
		Method:      r.Method,
		Path:        r.URL.Path,
		Query:       r.URL.RawQuery,
		AuthHeader:  r.Header.Get("Authorization"),
		IdempHeader: r.Header.Get("Idempotency-Key"),
		ContentType: r.Header.Get("Content-Type"),
		Body:        body,
	})
	rec.mu.Unlock()
	return nil
}

func (rec *requestRecorder) snapshot() []capturedRequest {
	rec.mu.Lock()
	defer rec.mu.Unlock()
	out := make([]capturedRequest, len(rec.reqs))
	copy(out, rec.reqs)
	return out
}

func runCLIWithServer(t *testing.T, handler http.HandlerFunc, args ...string) error {
	t.Helper()
	unsetEnv(t, "MERCURY_BASE_URL")
	unsetEnv(t, "MERCURY_API_KEY")

	srv := httptest.NewServer(handler)
	defer srv.Close()

	root := cloneCommand(Command)
	fullArgs := append([]string{"mercury", "--base-url", srv.URL + "/api/v1/", "--api-key", "test-token"}, args...)
	return root.Run(context.Background(), fullArgs)
}

func TestTransactionsAttachmentsDetachConfirm(t *testing.T) {
	const (
		txID  = "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"
		attID = "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"
	)

	t.Run("non-interactive without --yes refuses with zero requests", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		rec := &requestRecorder{}
		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusNoContent)
		}, "transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "non-interactive mode")
		assert.Contains(t, err.Error(), "--yes")
		assert.Empty(t, rec.snapshot())
	})

	t.Run("interactive cancel returns ErrCancelled with exact IDs and warning and zero requests", func(t *testing.T) {
		for _, reply := range []string{"n\n", "no\n", ""} {
			promptOut := withConfirmHooks(t, true, reply)
			rec := &requestRecorder{}
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.WriteHeader(http.StatusNoContent)
			}, "transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID)

			require.ErrorIs(t, err, ErrCancelled)
			assert.Empty(t, rec.snapshot())
			rendered := promptOut.String()
			assert.Contains(t, rendered, "Remove Transaction Receipt")
			assert.Contains(t, rendered, txID)
			assert.Contains(t, rendered, attID)
			assert.Contains(t, rendered, "reopen a receipt requirement task")
		}
	})

	t.Run("interactive confirm sends one bodyless DELETE request", func(t *testing.T) {
		promptOut := withConfirmHooks(t, true, "y\n")
		rec := &requestRecorder{}

		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusNoContent)
		}, "transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID)

		require.NoError(t, err)
		assert.Contains(t, promptOut.String(), txID)
		assert.Contains(t, promptOut.String(), attID)
		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		assert.Equal(t, http.MethodDelete, reqs[0].Method)
		assert.Equal(t, "/api/v1/transaction/"+txID+"/attachments/"+attID, reqs[0].Path)
		assert.Empty(t, reqs[0].Query)
		assert.Empty(t, reqs[0].Body)
		assert.Equal(t, "Bearer test-token", reqs[0].AuthHeader)
	})

	t.Run("non-interactive with --yes or -y sends one DELETE request", func(t *testing.T) {
		for _, yesFlag := range []string{"--yes", "-y"} {
			withConfirmHooks(t, false, "")
			rec := &requestRecorder{}

			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.WriteHeader(http.StatusNoContent)
			}, yesFlag, "transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID)

			require.NoError(t, err)
			reqs := rec.snapshot()
			require.Len(t, reqs, 1)
			assert.Equal(t, http.MethodDelete, reqs[0].Method)
			assert.Equal(t, "/api/v1/transaction/"+txID+"/attachments/"+attID, reqs[0].Path)
		}
	})

	t.Run("positional attachment-id shows exact IDs in prompt and sends exact path", func(t *testing.T) {
		promptOut := withConfirmHooks(t, true, "y\n")
		rec := &requestRecorder{}

		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusNoContent)
		}, "transactions", "attachments", "detach", "--transaction-id", txID, attID)

		require.NoError(t, err)
		assert.Contains(t, promptOut.String(), txID)
		assert.Contains(t, promptOut.String(), attID)
		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		assert.Equal(t, "/api/v1/transaction/"+txID+"/attachments/"+attID, reqs[0].Path)
	})

	t.Run("missing or blank IDs fail before prompting with zero requests", func(t *testing.T) {
		cases := []struct {
			name    string
			args    []string
			wantErr string
		}{
			{
				name:    "missing attachment-id",
				args:    []string{"transactions", "attachments", "detach", "--transaction-id", txID},
				wantErr: "attachment-id",
			},
			{
				name:    "missing transaction-id",
				args:    []string{"transactions", "attachments", "detach", "--attachment-id", attID},
				wantErr: "transaction-id",
			},
			{
				name:    "missing both IDs",
				args:    []string{"transactions", "attachments", "detach"},
				wantErr: "transaction-id",
			},
			{
				name:    "blank transaction-id",
				args:    []string{"transactions", "attachments", "detach", "--transaction-id", "  ", "--attachment-id", attID},
				wantErr: "transaction-id",
			},
			{
				name:    "blank attachment-id",
				args:    []string{"transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", ""},
				wantErr: "attachment-id",
			},
			{
				name:    "extra positional argument",
				args:    []string{"transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID, "extra"},
				wantErr: "Unexpected extra arguments",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				promptOut := withConfirmHooks(t, true, "y\n")
				rec := &requestRecorder{}
				err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
					assert.NoError(t, rec.record(r))
					w.WriteHeader(http.StatusNoContent)
				}, tc.args...)

				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				assert.Empty(t, promptOut.String(), "should not prompt when required IDs are invalid")
				assert.Empty(t, rec.snapshot())
			})
		}
	})

	t.Run("API error responses propagate status code", func(t *testing.T) {
		for _, code := range []int{http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity} {
			withConfirmHooks(t, false, "")
			rec := &requestRecorder{}
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(code)
				_, _ = w.Write([]byte(`{"errors":{"message":"request failed"}}`))
			}, "--yes", "transactions", "attachments", "detach", "--transaction-id", txID, "--attachment-id", attID)

			require.Error(t, err)
			var apiErr *mercury.Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, code, apiErr.StatusCode)
			assert.Len(t, rec.snapshot(), 1)
		}
	})
}

func TestSpendRequestsSettingsUpdateConfirm(t *testing.T) {
	t.Run("disabling in non-interactive mode without --yes refuses with zero requests", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		rec := &requestRecorder{}
		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update", "--enabled=false", "--confirmation-version", "ver-7")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "non-interactive mode")
		assert.Empty(t, rec.snapshot())
	})

	t.Run("disabling and cancelling returns ErrCancelled with version and warning and zero requests", func(t *testing.T) {
		promptOut := withConfirmHooks(t, true, "n\n")
		rec := &requestRecorder{}
		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update", "--enabled=false", "--confirmation-version", "ver-7")

		require.ErrorIs(t, err, ErrCancelled)
		assert.Empty(t, rec.snapshot())
		rendered := promptOut.String()
		assert.Contains(t, rendered, "Turn Off Spend Requests")
		assert.Contains(t, rendered, "Spend Requests -> OFF")
		assert.Contains(t, rendered, "ver-7")
		assert.NotContains(t, rendered, "0x")
		assert.Contains(t, rendered, "emails every active admin")
	})

	t.Run("disabling with null confirmation-version does not print pointer or panic", func(t *testing.T) {
		promptOut := withConfirmHooks(t, true, "n\n")
		rec := &requestRecorder{}
		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update", "--enabled=false", "--confirmation-version", "null")

		require.ErrorIs(t, err, ErrCancelled)
		assert.Empty(t, rec.snapshot())
		assert.NotContains(t, promptOut.String(), "<nil>")
		assert.NotContains(t, promptOut.String(), "Confirmation Version")
	})

	t.Run("disabling with --yes sends one POST with expected JSON body and header", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		rec := &requestRecorder{}

		out := captureStdout(t, func() {
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"enabled":false,"cancelledCount":2}`))
			}, "--yes", "spend", "requests", "settings", "update", "--enabled=false", "--confirmation-version", "ver-7", "--idempotency-key", "idem-1")
			require.NoError(t, err)
		})

		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		assert.Equal(t, http.MethodPost, reqs[0].Method)
		assert.Equal(t, "/api/v1/spend/spend-requests/settings", reqs[0].Path)
		assert.Equal(t, "idem-1", reqs[0].IdempHeader)

		var payload map[string]any
		require.NoError(t, json.Unmarshal(reqs[0].Body, &payload))
		assert.Equal(t, false, payload["enabled"])
		assert.Equal(t, "ver-7", payload["confirmationVersion"])
		assert.Contains(t, out, `"cancelledCount": 2`)
	})

	t.Run("enabling does not prompt in non-interactive mode", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		rec := &requestRecorder{}

		captureStdout(t, func() {
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"enabled":true,"cancelledCount":0}`))
			}, "spend", "requests", "settings", "update", "--enabled=true")
			require.NoError(t, err)
		})

		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(reqs[0].Body, &payload))
		assert.Equal(t, true, payload["enabled"])
	})

	t.Run("piped enabled true does not prompt in non-interactive mode", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		withPipedStdin(t, `{"enabled":true}`)
		rec := &requestRecorder{}

		captureStdout(t, func() {
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"enabled":true,"cancelledCount":0}`))
			}, "spend", "requests", "settings", "update")
			require.NoError(t, err)
		})

		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(reqs[0].Body, &payload))
		assert.Equal(t, true, payload["enabled"])
	})

	t.Run("piped enabled false without --yes refuses with zero requests", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		withPipedStdin(t, `{"enabled":false,"confirmationVersion":"ver-9"}`)
		rec := &requestRecorder{}

		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "non-interactive mode")
		assert.Empty(t, rec.snapshot())
	})

	t.Run("explicit --enabled=false overrides piped enabled true", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		withPipedStdin(t, `{"enabled":true,"confirmationVersion":"ver-9"}`)
		rec := &requestRecorder{}

		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update", "--enabled=false")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "non-interactive mode")
		assert.Empty(t, rec.snapshot())
	})

	t.Run("explicit --enabled=true overrides piped enabled false", func(t *testing.T) {
		withConfirmHooks(t, false, "")
		withPipedStdin(t, `{"enabled":false,"confirmationVersion":"ver-9"}`)
		rec := &requestRecorder{}

		captureStdout(t, func() {
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"enabled":true,"cancelledCount":0}`))
			}, "spend", "requests", "settings", "update", "--enabled=true")
			require.NoError(t, err)
		})

		reqs := rec.snapshot()
		require.Len(t, reqs, 1)
		var payload map[string]any
		require.NoError(t, json.Unmarshal(reqs[0].Body, &payload))
		assert.Equal(t, true, payload["enabled"])
	})

	t.Run("missing --enabled fails before prompting with zero requests", func(t *testing.T) {
		promptOut := withConfirmHooks(t, true, "y\n")
		rec := &requestRecorder{}
		err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.NoError(t, rec.record(r))
			w.WriteHeader(http.StatusOK)
		}, "spend", "requests", "settings", "update")

		require.Error(t, err)
		assert.Contains(t, err.Error(), "enabled")
		assert.Empty(t, promptOut.String())
		assert.Empty(t, rec.snapshot())
	})

	t.Run("API error responses propagate status code", func(t *testing.T) {
		for _, code := range []int{http.StatusBadRequest, http.StatusForbidden, http.StatusConflict} {
			withConfirmHooks(t, false, "")
			rec := &requestRecorder{}
			err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.NoError(t, rec.record(r))
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("x-should-retry", "false")
				w.WriteHeader(code)
				_, _ = w.Write([]byte(`{"errors":{"message":"conflict"}}`))
			}, "--yes", "spend", "requests", "settings", "update", "--enabled=false", "--confirmation-version", "stale")

			require.Error(t, err)
			var apiErr *mercury.Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, code, apiErr.StatusCode)
			assert.Len(t, rec.snapshot(), 1)
		}
	})
}

func TestTransactionsAttachmentsAttachPreserved(t *testing.T) {
	const txID = "182bd5e5-6e1a-4fe4-a799-aa6d9a6ab26e"
	receiptPath := filepath.Join(t.TempDir(), "receipt.txt")
	require.NoError(t, os.WriteFile(receiptPath, []byte("receipt-bytes"), 0o600))

	rec := &requestRecorder{}
	err := runCLIWithServer(t, func(w http.ResponseWriter, r *http.Request) {
		assert.NoError(t, rec.record(r))
		w.WriteHeader(http.StatusOK)
	}, "transactions", "attachments", "attach", "--transaction-id", txID, "--file", receiptPath, "--attachment-type", "receipt")

	require.NoError(t, err)
	reqs := rec.snapshot()
	require.Len(t, reqs, 1)
	assert.Equal(t, http.MethodPost, reqs[0].Method)
	assert.Equal(t, "/api/v1/transaction/"+txID+"/attachments", reqs[0].Path)
	assert.Contains(t, reqs[0].ContentType, "multipart/form-data")
	assert.Contains(t, string(reqs[0].Body), "receipt-bytes")
	assert.Contains(t, string(reqs[0].Body), "receipt")
}
