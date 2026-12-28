package main

import (
	"context"
	_ "finans-app-backend/docs"
	"finans-app-backend/infrastructure/config"
	"finans-app-backend/infrastructure/db"
	internalhttp "finans-app-backend/internal/http"
	"finans-app-backend/internal/jobs"
	"finans-app-backend/internal/llm"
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
	"finans-app-backend/internal/modules/telegram"
	"finans-app-backend/internal/modules/transactions"
	"finans-app-backend/internal/secrets"
	"log"
	"net/http"
	"os"
	"time"
)

// @title Finans Takip API
// @version 1.0
// @description Kişisel finans takip uygulaması REST API (SPEC.md).
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description JWT access token veya API key. Format: "Bearer <token>".
func main() {
	config.LoadDotEnv(".env")

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET ortam değişkeni ayarlanmalı (fallback secret kaldırıldı)")
	}

	// Prod (https) ortamında refresh token cookie'si Secure olmak zorunda;
	// yanlış yapılandırmayla açılmak yerine hemen dur.
	if os.Getenv("APP_ENV") == "production" {
		if os.Getenv("COOKIE_SECURE") != "true" {
			log.Fatal("APP_ENV=production iken COOKIE_SECURE=true olmalı")
		}
		if os.Getenv("ALLOWED_ORIGINS") == "" {
			log.Fatal("APP_ENV=production iken ALLOWED_ORIGINS ayarlanmalı")
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("Veritabanı bağlantı hatası: %v", err)
	}
	defer pool.Close()

	// Kullanıcı sırlarını (LLM anahtarları, Telegram bot token) şifreleyen anahtar.
	secretBox, err := secrets.FromEnv()
	if err != nil {
		log.Fatalf("secrets: %v", err)
	}

	// Init modules
	authRepo := auth.NewRepository(pool)
	authSvc := auth.NewService(authRepo)
	authHandler := auth.NewHandler(authSvc)

	categoriesRepo := categories.NewRepository(pool)
	categoriesSvc := categories.NewService(categoriesRepo)
	categoriesHandler := categories.NewHandler(categoriesSvc)

	accountsRepo := accounts.NewRepository(pool)
	accountsSvc := accounts.NewService(accountsRepo)
	accountsHandler := accounts.NewHandler(accountsSvc)

	transactionsRepo := transactions.NewRepository(pool)

	recurringRulesRepo := recurringrules.NewRepository(pool)
	recurringRulesSvc := recurringrules.NewService(recurringRulesRepo)
	recurringRulesHandler := recurringrules.NewHandler(recurringRulesSvc)

	creditCardsRepo := creditcards.NewRepository(pool)
	creditCardsSvc := creditcards.NewService(creditCardsRepo)
	creditCardsHandler := creditcards.NewHandler(creditCardsSvc)

	instrumentPricesRepo := instrumentprices.NewRepository(pool)
	instrumentPricesSvc := instrumentprices.NewService(instrumentPricesRepo)
	instrumentPricesHandler := instrumentprices.NewHandler(instrumentPricesSvc)

	exchangeRatesRepo := exchangerates.NewRepository(pool)
	exchangeRatesSvc := exchangerates.NewService(exchangeRatesRepo)
	exchangeRatesHandler := exchangerates.NewHandler(exchangeRatesSvc)

	investmentsRepo := investments.NewRepository(pool)
	investmentsSvc := investments.NewService(investmentsRepo, instrumentPricesSvc, exchangeRatesSvc, investments.NewMemoryTaskStore(investments.DefaultTaskTTL), investments.WithStoredPrices(config.DemoMode()))
	investmentsHandler := investments.NewHandler(investmentsSvc)

	transactionsSvc := transactions.NewService(transactionsRepo, exchangeRatesSvc)
	transactionsHandler := transactions.NewHandler(transactionsSvc)

	debtsRepo := debts.NewRepository(pool)
	debtsSvc := debts.NewService(debtsRepo)
	debtsHandler := debts.NewHandler(debtsSvc)

	netWorthRepo := networth.NewRepository(pool)
	netWorthSvc := networth.NewService(netWorthRepo, exchangeRatesSvc)
	netWorthHandler := networth.NewHandler(netWorthSvc)

	goalsRepo := goals.NewRepository(pool)
	goalsSvc := goals.NewService(goalsRepo, netWorthRepo, exchangeRatesSvc)
	goalsHandler := goals.NewHandler(goalsSvc)

	dashboardRepo := dashboard.NewRepository(pool)
	dashboardSvc := dashboard.NewService(dashboardRepo, exchangeRatesSvc, netWorthSvc)
	dashboardHandler := dashboard.NewHandler(dashboardSvc)

	calendarRepo := calendar.NewRepository(pool)
	calendarSvc := calendar.NewService(calendarRepo)
	calendarHandler := calendar.NewHandler(calendarSvc)

	analyticsRepo := analytics.NewRepository(pool)
	analyticsSvc := analytics.NewService(analyticsRepo, exchangeRatesSvc, netWorthSvc)
	analyticsHandler := analytics.NewHandler(analyticsSvc)

	apiKeysRepo := apikeys.NewRepository(pool)
	apiKeysSvc := apikeys.NewService(apiKeysRepo)
	apiKeysHandler := apikeys.NewHandler(apiKeysSvc)

	llmKeysSvc := apikeys.NewLLMKeyService(apikeys.NewLLMKeyRepository(pool), secretBox)
	llmKeysHandler := apikeys.NewLLMHandler(llmKeysSvc)
	llmGenerators := llm.DefaultGenerators()
	aiInsightsSvc := aiinsights.NewService(aiinsights.NewRepository(pool), llmKeysSvc, analyticsSvc, exchangeRatesSvc, llmGenerators)
	aiInsightsHandler := aiinsights.NewHandler(aiInsightsSvc)
	quickAddHandler := quickadd.NewHandler(quickadd.NewService(llmKeysSvc, categoriesRepo, accountsRepo, llmGenerators))

	auditLogsRepo := auditlogs.NewRepository(pool)
	auditLogsSvc := auditlogs.NewService(auditLogsRepo)
	auditLogsHandler := auditlogs.NewHandler(auditLogsSvc)

	dividendsHandler := dividends.NewHandler(dividends.NewService(dividends.NewRepository(pool), transactionsSvc, dividends.WithSyncDisabled(config.DemoMode())))
	priceAlertsHandler := pricealerts.NewHandler(pricealerts.NewService(pricealerts.NewRepository(pool)))

	notificationsRepo := notifications.NewRepository(pool)
	notificationsSvc := notifications.NewService(notificationsRepo, telegram.NewClient(), secretBox)
	notificationsHandler := notifications.NewHandler(notificationsSvc)

	r := internalhttp.NewRouter(pool, internalhttp.Handlers{
		Auth:             authHandler,
		Categories:       categoriesHandler,
		Accounts:         accountsHandler,
		Transactions:     transactionsHandler,
		RecurringRules:   recurringRulesHandler,
		CreditCards:      creditCardsHandler,
		Investments:      investmentsHandler,
		ExchangeRates:    exchangeRatesHandler,
		NetWorth:         netWorthHandler,
		Dashboard:        dashboardHandler,
		Calendar:         calendarHandler,
		Analytics:        analyticsHandler,
		ApiKeys:          apiKeysHandler,
		AuditLogs:        auditLogsHandler,
		Notifications:    notificationsHandler,
		InstrumentPrices: instrumentPricesHandler,
		Debts:            debtsHandler,
		Goals:            goalsHandler,
		PriceAlerts:      priceAlertsHandler,
		Dividends:        dividendsHandler,
		LLMKeys:          llmKeysHandler,
		AIInsights:       aiInsightsHandler,
		QuickAdd:         quickAddHandler,
	})

	// Açılışta bir kez, kapalı kalınan süre içinde günü gelmiş tekrarlayan kuralları yakalar.
	go func() {
		bootCtx, bootCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer bootCancel()
		if err := jobs.GenerateRecurring(bootCtx, pool, time.Now()); err != nil {
			log.Printf("boot generate_recurring failed: %v", err)
		}
	}()

	// Açılışta bir kez USDTRY kurunu tazeler (son auto kayıt 10 dk'dan taze ise no-op).
	if config.DemoMode() {
		log.Println("DEMO_MODE: dış fiyat/kur/temettü istekleri kapalı, kayıtlı örnek fiyatlar kullanılıyor")
	} else {
		go func() {
			bootCtx, bootCancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer bootCancel()
			if err := jobs.FetchExchangeRate(bootCtx, pool); err != nil {
				log.Printf("boot fetch_exchange_rate failed: %v", err)
			}
		}()
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
