package debugmiddleware

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

func TestDebugMiddlewareRedactionProp(t *testing.T) {
	t.Parallel()

	sensitiveKeyVariants := []string{
		"Authorization", "authorization", "AUTHORIZATION", "AuThOrIzAtIoN",
		"Api-Key", "api-key", "API-KEY",
		"X-Api-Key", "x-api-key", "X-API-KEY",
		"Cookie", "cookie", "COOKIE",
		"Set-Cookie", "set-cookie", "sEt-CoOkIe",
	}

	rapid.Check(t, func(t *rapid.T) {
		var logBuf bytes.Buffer
		m := NewRequestLogger()
		m.logger = log.New(&logBuf, "", 0)

		reqBody := rapid.StringMatching(`[a-z0-9 ,._-]{0,64}`).Draw(t, "reqBody")
		respBody := rapid.StringMatching(`[a-z0-9 ,._-]{0,64}`).Draw(t, "respBody")

		req := httptest.NewRequest(http.MethodPost, "https://example.com/items", strings.NewReader(reqBody))
		safeReqVal := "safe-req-" + rapid.StringMatching(`[a-z0-9]{4,12}`).Draw(t, "safeReqVal")
		req.Header.Set("X-Trace-Id", safeReqVal)

		var secrets []string
		numReqSensitive := rapid.IntRange(0, 4).Draw(t, "numReqSensitive")
		for range numReqSensitive {
			key := rapid.SampledFrom(sensitiveKeyVariants).Draw(t, "reqKey")
			secret := "SECRET_" + rapid.StringMatching(`[A-Za-z0-9]{12,24}`).Draw(t, "reqSecret")
			secrets = append(secrets, secret)

			val := secret
			if strings.EqualFold(key, "authorization") && rapid.Bool().Draw(t, "withAuthPrefix") {
				scheme := rapid.SampledFrom([]string{"Bearer", "Basic"}).Draw(t, "authScheme")
				val = scheme + " " + secret
			}
			if rapid.Bool().Draw(t, "reqRawMapKey") {
				req.Header[key] = append(req.Header[key], val)
			} else {
				req.Header.Add(key, val)
			}
		}
		origReqHeaders := req.Header.Clone()

		respHeaders := http.Header{}
		safeRespVal := "safe-resp-" + rapid.StringMatching(`[a-z0-9]{4,12}`).Draw(t, "safeRespVal")
		respHeaders.Set("X-Mercury-Request-Id", safeRespVal)

		numRespSensitive := rapid.IntRange(0, 4).Draw(t, "numRespSensitive")
		for range numRespSensitive {
			key := rapid.SampledFrom(sensitiveKeyVariants).Draw(t, "respKey")
			secret := "SECRET_" + rapid.StringMatching(`[A-Za-z0-9]{12,24}`).Draw(t, "respSecret")
			secrets = append(secrets, secret)

			val := secret
			if strings.EqualFold(key, "authorization") && rapid.Bool().Draw(t, "respWithAuthPrefix") {
				val = "Bearer " + secret
			}
			if rapid.Bool().Draw(t, "respRawMapKey") {
				respHeaders[key] = append(respHeaders[key], val)
			} else {
				respHeaders.Add(key, val)
			}
		}
		origRespHeaders := respHeaders.Clone()

		resp, err := m.Middleware()(req, func(downstream *http.Request) (*http.Response, error) {
			if !reflect.DeepEqual(origReqHeaders, downstream.Header) {
				t.Fatalf("request headers mutated: got %v, want %v", downstream.Header, origReqHeaders)
			}
			gotReqBody, readErr := io.ReadAll(downstream.Body)
			if readErr != nil {
				t.Fatalf("reading downstream request body: %v", readErr)
			}
			if string(gotReqBody) != reqBody {
				t.Fatalf("request body corrupted: got %q, want %q", string(gotReqBody), reqBody)
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				ProtoMajor: 1,
				ProtoMinor: 1,
				Header:     respHeaders,
				Body:       io.NopCloser(strings.NewReader(respBody)),
			}, nil
		})
		if err != nil {
			t.Fatalf("middleware returned error: %v", err)
		}

		if !reflect.DeepEqual(origRespHeaders, resp.Header) {
			t.Fatalf("response headers mutated: got %v, want %v", resp.Header, origRespHeaders)
		}
		gotRespBody, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("reading returned response body: %v", err)
		}
		if string(gotRespBody) != respBody {
			t.Fatalf("response body corrupted: got %q, want %q", string(gotRespBody), respBody)
		}

		logged := logBuf.String()
		for _, secret := range secrets {
			if strings.Contains(logged, secret) {
				t.Fatalf("secret %q leaked into debug log:\n%s", secret, logged)
			}
		}
		if !strings.Contains(logged, safeReqVal) {
			t.Fatalf("non-sensitive request header %q missing from log", safeReqVal)
		}
		if !strings.Contains(logged, safeRespVal) {
			t.Fatalf("non-sensitive response header %q missing from log", safeRespVal)
		}
		if len(secrets) > 0 && !strings.Contains(logged, redactedPlaceholder) {
			t.Fatalf("expected %q in log when sensitive headers were present", redactedPlaceholder)
		}
	})
}
