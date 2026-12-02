package proxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleUsage(t *testing.T) {
	var gotAuth, gotPath, gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"credits":{"monthlyCredits":8.5},"newUpstreamField":true}`))
	}))
	defer srv.Close()

	p := NewProxy("server-key", 0)
	p.BaseURL = srv.URL

	t.Run("passes upstream body through unchanged", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/usage?orgId=abc", nil)
		rec := httptest.NewRecorder()
		p.HandleUsage("/alpha/billing/credits")(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "newUpstreamField") {
			t.Errorf("field upstream baru hilang: %s", rec.Body.String())
		}
		if gotPath != "/alpha/billing/credits" {
			t.Errorf("path = %q", gotPath)
		}
		if gotQuery != "orgId=abc" {
			t.Errorf("query diteruskan = %q", gotQuery)
		}
		if gotAuth != "Bearer server-key" {
			t.Errorf("auth = %q, want server key", gotAuth)
		}
	})

	t.Run("client key wins over server key", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/v1/usage", nil)
		req.Header.Set("Authorization", "Bearer client-key")
		rec := httptest.NewRecorder()
		p.HandleUsage("/alpha/billing/credits")(rec, req)

		if gotAuth != "Bearer client-key" {
			t.Errorf("auth = %q, want client key", gotAuth)
		}
	})

	t.Run("missing key", func(t *testing.T) {
		nop := NewProxy("", 0)
		nop.BaseURL = srv.URL
		req := httptest.NewRequest(http.MethodGet, "/v1/usage", nil)
		rec := httptest.NewRecorder()
		nop.HandleUsage("/alpha/billing/credits")(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("rejects non-GET", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/v1/usage", nil)
		rec := httptest.NewRecorder()
		p.HandleUsage("/alpha/billing/credits")(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("status = %d, want 405", rec.Code)
		}
	})
}
