package middleware

import (
	"finans-app-backend/internal/http/response"
	"net/http"
	"strings"

	"github.com/google/uuid"
)

// routeModules maps the first path segment under the API base to the module
// (package) that serves it, so error responses and logs name the module.
var routeModules = map[string]string{
	"auth":                "auth",
	"categories":          "categories",
	"accounts":            "accounts",
	"transactions":        "transactions",
	"recurring-rules":     "recurringrules",
	"credit-cards":        "creditcards",
	"debts":               "debts",
	"financial-goals":     "goals",
	"investment-types":    "investments",
	"investments":         "investments",
	"instrument-prices":   "instrumentprices",
	"dividends":           "dividends",
	"price-alerts":        "pricealerts",
	"exchange-rates":      "exchangerates",
	"net-worth-snapshots": "networth",
	"dashboard":           "dashboard",
	"calendar":            "calendar",
	"analytics":           "analytics",
	"api-keys":            "apikeys",
	"ai-insights":         "aiinsights",
	"audit-logs":          "auditlogs",
	"notifications":       "notifications",
	"settings":            "notifications",
}

// ModuleForPath returns the module serving path (e.g. "/api/v1/credit-cards/x" → "creditcards").
func ModuleForPath(basePath, path string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(path, basePath), "/")
	seg, _, _ := strings.Cut(rest, "/")
	if m, ok := routeModules[seg]; ok {
		return m
	}
	return seg
}

// NewRequestMeta tags every request with an id (echoed in X-Request-ID, or
// reused from the incoming header) and its module, which error responses
// and internal-error logs include.
func NewRequestMeta(basePath string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(response.HeaderRequestID)
			if id == "" || len(id) > 64 {
				id = strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
			}
			w.Header().Set(response.HeaderRequestID, id)
			w.Header().Set(response.HeaderModule, ModuleForPath(basePath, r.URL.Path))
			next.ServeHTTP(w, r)
		})
	}
}
