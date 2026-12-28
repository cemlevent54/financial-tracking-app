package http

import (
	"context"
	"finans-app-backend/internal/http/middleware"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseAllowedOrigins(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", []string{defaultAllowedOrigin}},
		{" , ", []string{defaultAllowedOrigin}},
		{"https://a.com", []string{"https://a.com"}},
		{" https://a.com/ , https://b.com ,", []string{"https://a.com", "https://b.com"}},
	}
	for _, c := range cases {
		if got := ParseAllowedOrigins(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ParseAllowedOrigins(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestUserRateLimitIsPerUser(t *testing.T) {
	h := userRateLimit(2, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	call := func(user string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req = req.WithContext(context.WithValue(req.Context(), middleware.UserIDKey, user))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	call("a")
	call("a")
	rec := call("a")
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), `"code":"common.rate_limited"`) {
		t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
	}
	if rec := call("b"); rec.Code != http.StatusOK {
		t.Fatalf("aynı IP'deki ikinci kullanıcı engellendi: %d", rec.Code)
	}
}
