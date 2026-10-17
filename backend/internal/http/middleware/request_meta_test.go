package middleware

import (
	"finans-app-backend/internal/http/response"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModuleForPath(t *testing.T) {
	cases := map[string]string{
		"/api/v1/credit-cards/abc/balances":  "creditcards",
		"/api/v1/net-worth-snapshots/latest": "networth",
		"/api/v1/settings/notifications":     "notifications",
		"/api/v1/unknown":                    "unknown",
	}
	for path, want := range cases {
		if got := ModuleForPath("/api/v1", path); got != want {
			t.Errorf("ModuleForPath(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestRequestMetaSetsHeaders(t *testing.T) {
	h := NewRequestMeta("/api/v1")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/dividends", nil))
	if rec.Header().Get(response.HeaderRequestID) == "" || rec.Header().Get(response.HeaderModule) != "dividends" {
		t.Fatalf("headers = %v", rec.Header())
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dividends", nil)
	req.Header.Set(response.HeaderRequestID, "from-proxy")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if got := rec.Header().Get(response.HeaderRequestID); got != "from-proxy" {
		t.Fatalf("incoming request id not reused: %q", got)
	}
}
