package http

import (
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"finans-app-backend/internal/modules/accounts"
	"finans-app-backend/internal/modules/aiinsights"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/modules/auditlogs"
	"finans-app-backend/internal/modules/auth"
	"finans-app-backend/internal/modules/calendar"
	"finans-app-backend/internal/modules/categories"
	"finans-app-backend/internal/modules/creditcards"
	"finans-app-backend/internal/modules/dashboard"
	"finans-app-backend/internal/modules/debts"
	"finans-app-backend/internal/modules/dividends"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/goals"
	"finans-app-backend/internal/modules/instrumentprices"
	"finans-app-backend/internal/modules/investments"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/notifications"
	"finans-app-backend/internal/modules/pricealerts"
	"finans-app-backend/internal/modules/quickadd"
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

// APIV1BasePath, tüm v1 API endpoint'lerinin ortak kök yoludur (SPEC §4.1).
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
	// Cümleyle ekleme her istekte kullanıcının LLM kotasını harcar; IP değil kullanıcı başına.
	parseRateLimit  = 20
	parseRateWindow = time.Minute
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

// rateLimitOptions keys by client IP and answers with the standard JSON error
// body (common.rate_limited) instead of httprate's plain-text default.
func rateLimitOptions() []httprate.Option {
	return []httprate.Option{
		httprate.WithKeyFuncs(rateLimitKey()),
		httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
			response.Error(w, http.StatusTooManyRequests, apperr.RateLimited)
		}),
	}
}

// userRateLimit limits per authenticated user; mount it after the auth middleware.
func userRateLimit(limit int, window time.Duration) func(http.Handler) http.Handler {
	return httprate.Limit(limit, window, append(rateLimitOptions(),
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			if id, ok := r.Context().Value(middleware.UserIDKey).(string); ok && id != "" {
				return "user:" + id, nil
			}
			return rateLimitKey()(r)
		}))...)
}

// Handlers groups every module handler the router mounts.
type Handlers struct {
	Auth             *auth.Handler
	Categories       *categories.Handler
	Accounts         *accounts.Handler
	Transactions     *transactions.Handler
	RecurringRules   *recurringrules.Handler
	CreditCards      *creditcards.Handler
	Investments      *investments.Handler
	ExchangeRates    *exchangerates.Handler
	NetWorth         *networth.Handler
	Dashboard        *dashboard.Handler
	Calendar         *calendar.Handler
	Analytics        *analytics.Handler
	ApiKeys          *apikeys.Handler
	AuditLogs        *auditlogs.Handler
	Notifications    *notifications.Handler
	InstrumentPrices *instrumentprices.Handler
	Debts            *debts.Handler
	Goals            *goals.Handler
	PriceAlerts      *pricealerts.Handler
	Dividends        *dividends.Handler
	LLMKeys          *apikeys.LLMHandler
	AIInsights       *aiinsights.Handler
	QuickAdd         *quickadd.Handler
}

// NewRouter configures and returns the main HTTP router with all routes attached.
func NewRouter(pool *pgxpool.Pool, h Handlers) http.Handler {
	authMW := middleware.NewAuth(pool)
	auditMW := middleware.NewAudit(pool)

	r := chi.NewRouter()

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   ParseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS")), // Frontend app URL(leri)
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", response.HeaderRequestID},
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
		r.Use(middleware.NewRequestMeta(APIV1BasePath))
		r.Use(httprate.Limit(generalRateLimit, generalRateWindow, rateLimitOptions()...))

		r.Route("/auth", func(r chi.Router) {
			authLimiter := httprate.Limit(authRateLimit, authRateWindow, rateLimitOptions()...)
			r.With(authLimiter).Post("/register", h.Auth.Register)
			r.With(authLimiter).Post("/login", h.Auth.Login)
			r.Post("/refresh", h.Auth.Refresh)
			r.Post("/logout", h.Auth.Logout)

			// Protected auth endpoints
			r.Group(func(r chi.Router) {
				r.Use(authMW)
				r.Get("/me", h.Auth.Me)
			})
		})

		r.Route("/categories", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Categories.List)
			r.Post("/", h.Categories.Create)
			r.Get("/{id}", h.Categories.Get)
			r.Put("/{id}", h.Categories.Update)
			r.Delete("/{id}", h.Categories.Delete)
		})

		r.Route("/accounts", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Accounts.List)
			r.Post("/", h.Accounts.Create)
			r.Get("/{id}", h.Accounts.Get)
			r.Put("/{id}", h.Accounts.Update)
			r.Delete("/{id}", h.Accounts.Delete)
			r.Get("/{id}/balances", h.Accounts.ListBalances)
			r.Post("/{id}/balances", h.Accounts.CreateBalance)
		})

		r.Route("/transactions", func(r chi.Router) {
			r.Use(authMW)
			// Taslak hiçbir şey kaydetmez; denetim kaydına "create" olarak yazılmasın.
			r.With(userRateLimit(parseRateLimit, parseRateWindow)).Post("/parse", h.QuickAdd.Parse)
			r.Group(func(r chi.Router) {
				r.Use(auditMW)
				r.Get("/", h.Transactions.List)
				r.Post("/", h.Transactions.Create)
				r.Get("/{id}", h.Transactions.Get)
				r.Put("/{id}", h.Transactions.Update)
				r.Delete("/{id}", h.Transactions.Delete)
				r.Patch("/{id}/status", h.Transactions.UpdateStatus)
			})
		})

		r.Route("/recurring-rules", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.RecurringRules.List)
			r.Post("/", h.RecurringRules.Create)
			r.Get("/{id}", h.RecurringRules.Get)
			r.Put("/{id}", h.RecurringRules.Update)
			r.Delete("/{id}", h.RecurringRules.Delete)
		})

		r.Route("/credit-cards", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.CreditCards.List)
			r.Post("/", h.CreditCards.Create)
			r.Get("/{id}", h.CreditCards.Get)
			r.Put("/{id}", h.CreditCards.Update)
			r.Delete("/{id}", h.CreditCards.Delete)
			r.Get("/{id}/balances", h.CreditCards.ListBalances)
			r.Post("/{id}/balances", h.CreditCards.CreateBalance)
			r.Patch("/{id}/balances/{balanceId}/status", h.CreditCards.UpdateBalanceStatus)
		})

		r.Route("/debts", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Debts.List)
			r.Post("/", h.Debts.Create)
			r.Get("/{id}", h.Debts.Get)
			r.Put("/{id}", h.Debts.Update)
			r.Delete("/{id}", h.Debts.Delete)
		})

		r.Route("/financial-goals", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Goals.List)
			r.Post("/", h.Goals.Create)
			r.Get("/{id}", h.Goals.Get)
			r.Put("/{id}", h.Goals.Update)
			r.Delete("/{id}", h.Goals.Delete)
		})

		r.Route("/investment-types", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Investments.ListTypes)
			r.Post("/", h.Investments.CreateType)
			r.Put("/{id}", h.Investments.UpdateType)
		})

		r.Route("/investments", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Investments.List)
			r.Post("/", h.Investments.Create)
			r.Get("/{id}", h.Investments.Get)
			r.Put("/{id}", h.Investments.Update)
			r.Delete("/{id}", h.Investments.Delete)
			r.Get("/{id}/values", h.Investments.ListValues)
			r.Post("/{id}/values", h.Investments.CreateValue)
			r.Put("/{id}/values/{valueId}", h.Investments.UpdateValue)
			r.Delete("/{id}/values/{valueId}", h.Investments.DeleteValue)
			r.Get("/{id}/unit-transactions", h.Investments.ListUnitTransactions)
			r.Post("/{id}/unit-transactions", h.Investments.CreateUnitTransaction)
			r.Post("/{id}/compute-value", h.Investments.ComputeValue)
			r.Post("/compute-all", h.Investments.ComputeAllAsync)
			r.Get("/compute-all/{taskID}", h.Investments.GetComputeAllStatus)
		})

		r.Route("/instrument-prices", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/{instrument_type}/{code}", h.InstrumentPrices.Get)
		})

		r.Route("/dividends", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Dividends.List)
			r.Post("/", h.Dividends.Create)
			r.Post("/sync", h.Dividends.SyncUS)
			r.Post("/{id}/record-cash", h.Dividends.RecordCash)
			r.Delete("/{id}", h.Dividends.Delete)
		})

		r.Route("/price-alerts", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.PriceAlerts.List)
			r.Post("/", h.PriceAlerts.Create)
			r.Delete("/{id}", h.PriceAlerts.Delete)
		})

		r.Route("/exchange-rates", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.ExchangeRates.List)
			r.Get("/latest", h.ExchangeRates.Latest)
			r.Post("/", h.ExchangeRates.Create)
		})

		r.Route("/net-worth-snapshots", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.NetWorth.List)
			r.Get("/latest", h.NetWorth.Latest)
			r.Post("/", h.NetWorth.Create)
		})

		r.Route("/dashboard", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/summary", h.Dashboard.Summary)
		})

		r.Route("/calendar", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/", h.Calendar.Get)
		})

		r.Route("/analytics", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/expenses-by-category", h.Analytics.ExpensesByCategory)
			r.Get("/monthly-overview", h.Analytics.MonthlyOverview)
			r.Get("/income-sources", h.Analytics.IncomeSources)
			r.Get("/net-worth-history", h.Analytics.NetWorthHistory)
			r.Get("/portfolio-history", h.Analytics.PortfolioHistory)
		})

		r.Route("/api-keys", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.ApiKeys.List)
			r.Get("/llm", h.LLMKeys.List)
			r.Put("/llm/{provider}", h.LLMKeys.Set)
			r.Delete("/llm/{provider}", h.LLMKeys.Delete)
			r.Post("/", h.ApiKeys.Create)
			r.Put("/{id}", h.ApiKeys.Update)
			r.Post("/{id}/regenerate", h.ApiKeys.Regenerate)
			r.Delete("/{id}", h.ApiKeys.Delete)
		})

		r.Route("/ai-insights", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.AIInsights.List)
			r.Post("/generate", h.AIInsights.Generate)
		})

		r.Route("/audit-logs", func(r chi.Router) {
			r.Use(authMW)
			r.Get("/", h.AuditLogs.List)
		})

		r.Route("/notifications", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Notifications.List)
			r.Patch("/{id}/read", h.Notifications.MarkRead)
		})

		r.Route("/settings/notifications", func(r chi.Router) {
			r.Use(authMW)
			r.Use(auditMW)
			r.Get("/", h.Notifications.GetSettings)
			r.Put("/", h.Notifications.UpdateSettings)
			r.Post("/telegram/test", h.Notifications.TestTelegram)
		})
	})

	return r
}
