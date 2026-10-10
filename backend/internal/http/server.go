package http

import (
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/modules/accounts"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/modules/auditlogs"
	"finans-app-backend/internal/modules/auth"
	"finans-app-backend/internal/modules/calendar"
	"finans-app-backend/internal/modules/categories"
	"finans-app-backend/internal/modules/creditcards"
	"finans-app-backend/internal/modules/dashboard"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/instrumentprices"
	"finans-app-backend/internal/modules/investments"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/notifications"
	"finans-app-backend/internal/modules/recurringrules"
	"finans-app-backend/internal/modules/transactions"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger"
)

// APIV1BasePath, tüm v1 API endpoint'lerinin ortak kök yoludur (SPEC §3.6).
// Yeni bir API versiyonu gerektiğinde APIV2BasePath = "/api/v2" eklenip
// ayrı bir r.Route bloğunda kayıt edilir; v1 değişmeden kalır.
const APIV1BasePath = "/api/v1"

// defaultAllowedOrigin is used when ALLOWED_ORIGINS is not set (local dev).
const defaultAllowedOrigin = "http://localhost:8000"

// Rate limit ayarları: genel limit tüm API için IP başına, auth limiti
// brute-force'a karşı /auth/login ve /auth/register için çok daha sıkı.
const (
	generalRateLimit  = 300
	generalRateWindow = time.Minute
	authRateLimit     = 10
	authRateWindow    = time.Minute
)

// ParseAllowedOrigins splits a comma-separated ALLOWED_ORIGINS value into a
// clean list (trimmed, empty entries and trailing slashes dropped). An empty
// input yields the local dev default.
func ParseAllowedOrigins(raw string) []string {
	var origins []string
	for _, o := range strings.Split(raw, ",") {
		o = strings.TrimRight(strings.TrimSpace(o), "/")
		if o != "" {
			origins = append(origins, o)
		}
	}
	if len(origins) == 0 {
		return []string{defaultAllowedOrigin}
	}
	return origins
}

// rateLimitKey picks the client key for rate limiting. Behind a trusted
// reverse proxy (TRUST_PROXY_HEADERS=true) the real client IP comes from
// X-Forwarded-For / X-Real-IP; otherwise those headers are spoofable, so the
// TCP peer address is used.
func rateLimitKey() httprate.KeyFunc {
	if os.Getenv("TRUST_PROXY_HEADERS") == "true" {
		return httprate.KeyByRealIP
	}
	return httprate.KeyByIP
}

// NewRouter configures and returns the main HTTP router with all routes attached.
func NewRouter(
	pool *pgxpool.Pool,
	authHandler *auth.Handler,
	categoriesHandler *categories.Handler,
	accountsHandler *accounts.Handler,
	transactionsHandler *transactions.Handler,
	recurringRulesHandler *recurringrules.Handler,
	creditCardsHandler *creditcards.Handler,
	investmentsHandler *investments.Handler,
	exchangeRatesHandler *exchangerates.Handler,
	netWorthHandler *networth.Handler,
	dashboardHandler *dashboard.Handler,
	calendarHandler *calendar.Handler,
	analyticsHandler *analytics.Handler,
	apiKeysHandler *apikeys.Handler,
	auditLogsHandler *auditlogs.Handler,
	notificationsHandler *notifications.Handler,
	instrumentPricesHandler *instrumentprices.Handler,
) http.Handler {
	authMW := middleware.NewAuth(pool)
	auditMW := middleware.NewAudit(pool)

	r := chi.NewRouter()

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   ParseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS")), // Frontend app URL(leri)
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"success":true,"data":{"status":"ok"},"message":"healthy"}`))
	})

	r.Get("/docs", http.RedirectHandler("/docs/index.html", http.StatusMovedPermanently).ServeHTTP)
	r.Get("/docs/*", httpSwagger.WrapHandler)

	r.Route(APIV1BasePath, func(r chi.Router) {
		r.Use(httprate.Limit(generalRateLimit, generalRateWindow, httprate.WithKeyFuncs(rateLimitKey())))

		r.Route("/auth", func(r chi.Router) {
			authLimiter := httprate.Limit(authRateLimit, authRateWindow, httprate.WithKeyFuncs(rateLimitKey()))
			r.With(authLimiter).Post("/register", authHandler.Register)
			r.With(authLimiter).Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/logout", authHandler.Logout)

			// Protected auth endpoints
			r.Group(func(r chi.Router) {
				r.Use(authMW)
				r.Get("/me", authHandler.Me)
			})
		})

		r.Route("/categories", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", categoriesHandler.List)
			r.Post("/", categoriesHandler.Create)
			r.Get("/{id}", categoriesHandler.Get)
			r.Put("/{id}", categoriesHandler.Update)
			r.Delete("/{id}", categoriesHandler.Delete)
		})

		r.Route("/accounts", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", accountsHandler.List)
			r.Post("/", accountsHandler.Create)
			r.Get("/{id}", accountsHandler.Get)
			r.Put("/{id}", accountsHandler.Update)
			r.Delete("/{id}", accountsHandler.Delete)
			r.Get("/{id}/balances", accountsHandler.ListBalances)
			r.Post("/{id}/balances", accountsHandler.CreateBalance)
		})

		r.Route("/transactions", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", transactionsHandler.List)
			r.Post("/", transactionsHandler.Create)
			r.Get("/{id}", transactionsHandler.Get)
			r.Put("/{id}", transactionsHandler.Update)
			r.Delete("/{id}", transactionsHandler.Delete)
			r.Patch("/{id}/status", transactionsHandler.UpdateStatus)
		})

		r.Route("/recurring-rules", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", recurringRulesHandler.List)
			r.Post("/", recurringRulesHandler.Create)
			r.Get("/{id}", recurringRulesHandler.Get)
			r.Put("/{id}", recurringRulesHandler.Update)
			r.Delete("/{id}", recurringRulesHandler.Delete)
		})

		r.Route("/credit-cards", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", creditCardsHandler.List)
			r.Post("/", creditCardsHandler.Create)
			r.Get("/{id}", creditCardsHandler.Get)
			r.Put("/{id}", creditCardsHandler.Update)
			r.Delete("/{id}", creditCardsHandler.Delete)
			r.Get("/{id}/balances", creditCardsHandler.ListBalances)
			r.Post("/{id}/balances", creditCardsHandler.CreateBalance)
			r.Patch("/{id}/balances/{balanceId}/status", creditCardsHandler.UpdateBalanceStatus)
		})

		r.Route("/investment-types", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", investmentsHandler.ListTypes)
			r.Post("/", investmentsHandler.CreateType)
			r.Put("/{id}", investmentsHandler.UpdateType)
		})

		r.Route("/investments", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", investmentsHandler.List)
			r.Post("/", investmentsHandler.Create)
			r.Get("/{id}", investmentsHandler.Get)
			r.Put("/{id}", investmentsHandler.Update)
			r.Delete("/{id}", investmentsHandler.Delete)
			r.Get("/{id}/values", investmentsHandler.ListValues)
			r.Post("/{id}/values", investmentsHandler.CreateValue)
			r.Put("/{id}/values/{valueId}", investmentsHandler.UpdateValue)
			r.Delete("/{id}/values/{valueId}", investmentsHandler.DeleteValue)
			r.Get("/{id}/unit-transactions", investmentsHandler.ListUnitTransactions)
			r.Post("/{id}/unit-transactions", investmentsHandler.CreateUnitTransaction)
			r.Post("/{id}/compute-value", investmentsHandler.ComputeValue)
			r.Post("/compute-all", investmentsHandler.ComputeAllAsync)
			r.Get("/compute-all/{taskID}", investmentsHandler.GetComputeAllStatus)
		})

		r.Route("/instrument-prices", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/{instrument_type}/{code}", instrumentPricesHandler.Get)
		})

		r.Route("/exchange-rates", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", exchangeRatesHandler.List)
			r.Get("/latest", exchangeRatesHandler.Latest)
			r.Post("/", exchangeRatesHandler.Create)
		})

		r.Route("/net-worth-snapshots", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", netWorthHandler.List)
			r.Get("/latest", netWorthHandler.Latest)
			r.Post("/", netWorthHandler.Create)
		})

		r.Route("/dashboard", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/summary", dashboardHandler.Summary)
		})

		r.Route("/calendar", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/", calendarHandler.Get)
		})

		r.Route("/analytics", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/expenses-by-category", analyticsHandler.ExpensesByCategory)
			r.Get("/monthly-overview", analyticsHandler.MonthlyOverview)
			r.Get("/income-sources", analyticsHandler.IncomeSources)
			r.Get("/net-worth-history", analyticsHandler.NetWorthHistory)
			r.Get("/portfolio-history", analyticsHandler.PortfolioHistory)
		})

		r.Route("/api-keys", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", apiKeysHandler.List)
			r.Post("/", apiKeysHandler.Create)
			r.Put("/{id}", apiKeysHandler.Update)
			r.Post("/{id}/regenerate", apiKeysHandler.Regenerate)
			r.Delete("/{id}", apiKeysHandler.Delete)
		})

		r.Route("/audit-logs", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/", auditLogsHandler.List)
		})

		r.Route("/notifications", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", notificationsHandler.List)
			r.Patch("/{id}/read", notificationsHandler.MarkRead)
		})

		r.Route("/settings/notifications", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", notificationsHandler.GetSettings)
			r.Put("/", notificationsHandler.UpdateSettings)
		})
	})

	return r
}
