package http

import (
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/modules/accounts"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/auth"
	"finans-app-backend/internal/modules/calendar"
	"finans-app-backend/internal/modules/categories"
	"finans-app-backend/internal/modules/creditcards"
	"finans-app-backend/internal/modules/dashboard"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/investments"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/recurringrules"
	"finans-app-backend/internal/modules/transactions"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	httpSwagger "github.com/swaggo/http-swagger"
)

// APIV1BasePath, tüm v1 API endpoint'lerinin ortak kök yoludur (SPEC §3.6).
// Yeni bir API versiyonu gerektiğinde APIV2BasePath = "/api/v2" eklenip
// ayrı bir r.Route bloğunda kayıt edilir; v1 değişmeden kalır.
const APIV1BasePath = "/api/v1"

// NewRouter configures and returns the main HTTP router with all routes attached.
func NewRouter(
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
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8000"}, // Frontend app URL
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
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/logout", authHandler.Logout)

			// Protected auth endpoints
			r.Group(func(r chi.Router) {
				r.Use(middleware.Auth)
				r.Get("/me", authHandler.Me)
			})
		})

		r.Route("/categories", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", categoriesHandler.List)
			r.Post("/", categoriesHandler.Create)
			r.Get("/{id}", categoriesHandler.Get)
			r.Put("/{id}", categoriesHandler.Update)
			r.Delete("/{id}", categoriesHandler.Delete)
		})

		r.Route("/accounts", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", accountsHandler.List)
			r.Post("/", accountsHandler.Create)
			r.Get("/{id}", accountsHandler.Get)
			r.Put("/{id}", accountsHandler.Update)
			r.Delete("/{id}", accountsHandler.Delete)
			r.Get("/{id}/balances", accountsHandler.ListBalances)
			r.Post("/{id}/balances", accountsHandler.CreateBalance)
		})

		r.Route("/transactions", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", transactionsHandler.List)
			r.Post("/", transactionsHandler.Create)
			r.Get("/{id}", transactionsHandler.Get)
			r.Put("/{id}", transactionsHandler.Update)
			r.Delete("/{id}", transactionsHandler.Delete)
			r.Patch("/{id}/status", transactionsHandler.UpdateStatus)
		})

		r.Route("/recurring-rules", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", recurringRulesHandler.List)
			r.Post("/", recurringRulesHandler.Create)
			r.Get("/{id}", recurringRulesHandler.Get)
			r.Put("/{id}", recurringRulesHandler.Update)
			r.Delete("/{id}", recurringRulesHandler.Delete)
		})

		r.Route("/credit-cards", func(r chi.Router) {
			r.Use(middleware.Auth)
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
			r.Use(middleware.Auth)
			r.Get("/", investmentsHandler.ListTypes)
			r.Post("/", investmentsHandler.CreateType)
			r.Put("/{id}", investmentsHandler.UpdateType)
		})

		r.Route("/investments", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", investmentsHandler.List)
			r.Post("/", investmentsHandler.Create)
			r.Get("/{id}", investmentsHandler.Get)
			r.Put("/{id}", investmentsHandler.Update)
			r.Delete("/{id}", investmentsHandler.Delete)
			r.Get("/{id}/values", investmentsHandler.ListValues)
			r.Post("/{id}/values", investmentsHandler.CreateValue)
			r.Put("/{id}/values/{valueId}", investmentsHandler.UpdateValue)
			r.Delete("/{id}/values/{valueId}", investmentsHandler.DeleteValue)
		})

		r.Route("/exchange-rates", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", exchangeRatesHandler.List)
			r.Get("/latest", exchangeRatesHandler.Latest)
			r.Post("/", exchangeRatesHandler.Create)
		})

		r.Route("/net-worth-snapshots", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", netWorthHandler.List)
			r.Get("/latest", netWorthHandler.Latest)
			r.Post("/", netWorthHandler.Create)
		})

		r.Route("/dashboard", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/summary", dashboardHandler.Summary)
		})

		r.Route("/calendar", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/", calendarHandler.Get)
		})

		r.Route("/analytics", func(r chi.Router) {
			r.Use(middleware.Auth)
			r.Get("/expenses-by-category", analyticsHandler.ExpensesByCategory)
			r.Get("/monthly-overview", analyticsHandler.MonthlyOverview)
			r.Get("/income-sources", analyticsHandler.IncomeSources)
			r.Get("/net-worth-history", analyticsHandler.NetWorthHistory)
		})
	})

	return r
}
