package proxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const geoErrorStream = `{"type":"start"}
{"type":"error","error":{"type":"server_error","message":"meta/muse-spark-1.3-contributor is not available in your region per Meta's Geographic Use Policy.","statusCode":403,"isRetryable":false}}
`

// Error upstream harus diteruskan ke klien, bukan menghasilkan balasan kosong.
func TestUpstreamErrorSurfacesToClient(t *testing.T) {
	t.Run("non-stream", func(t *testing.T) {
		srv := fixMock(t, geoErrorStream)
		defer srv.Close()

		p := NewProxy("k", 0)
		p.BaseURL = srv.URL

		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
			strings.NewReader(`{"model":"muse-spark-1.3","stream":false,"messages":[{"role":"user","content":"hi"}]}`))
		rec := httptest.NewRecorder()
		p.HandleChatCompletions(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403; body=%s", rec.Code, rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "not available in your region") {
			t.Errorf("body tidak memuat pesan upstream: %s", rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "permission_error") {
			t.Errorf("error type salah: %s", rec.Body.String())
		}
	})

	t.Run("stream", func(t *testing.T) {
		srv := fixMock(t, geoErrorStream)
		defer srv.Close()

		p := NewProxy("k", 0)
		p.BaseURL = srv.URL

		req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions",
			strings.NewReader(`{"model":"muse-spark-1.3","stream":true,"messages":[{"role":"user","content":"hi"}]}`))
		rec := httptest.NewRecorder()
		p.HandleChatCompletions(rec, req)

		body := rec.Body.String()
		if !strings.Contains(body, "not available in your region") {
			t.Errorf("stream tidak memuat pesan error: %q", body)
		}
		if !strings.Contains(body, "data: [DONE]") {
			t.Errorf("stream tidak ditutup dengan [DONE]: %q", body)
		}
	})
}

func TestUpstreamStatusMapping(t *testing.T) {
	cases := map[string]int{
		"model is not available in your region":   http.StatusForbidden,
		"Invalid 'Authorization' header or token": http.StatusUnauthorized,
		"Rate limit exceeded":                     http.StatusTooManyRequests,
		"Validation error: invalid input":         http.StatusBadRequest,
		"something else broke":                    http.StatusBadGateway,
	}
	for msg, want := range cases {
		if got := upstreamStatus(msg); got != want {
			t.Errorf("upstreamStatus(%q) = %d, want %d", msg, got, want)
		}
	}
}
