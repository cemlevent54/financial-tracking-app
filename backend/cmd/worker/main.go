package main

import (
	"context"
	"finans-app-backend/infrastructure/config"
	"finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/jobs"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/modules/aiinsights"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/modules/dividends"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/telegram"
	"finans-app-backend/internal/secrets"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// Cron / arka plan görevleri giriş noktası (SPEC §5).
// generate_recurring, snapshot_net_worth, fetch_exchange_rate, check_due_dates,
// fiyat çekme/hesaplama job'ları, telegram_daily_summary, check_price_alerts.
func main() {
	config.LoadDotEnv(".env")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := db.NewPostgresPool(ctx)
	if err != nil {
		log.Fatalf("Veritabanı bağlantı hatası: %v", err)
	}
	defer pool.Close()

	c := cron.New()

	// DEMO_MODE: dış servislerden (TCMB, CollectAPI, Fonoloji, Finnhub) veri
	// çeken görevler hiç kaydedilmez; hesaplama görevleri çalışmaya devam eder.
	addFetchJob := func(name, schedule string, job func()) {
		if config.DemoMode() {
			return
		}
		if _, err := c.AddFunc(schedule, job); err != nil {
			log.Fatalf("cron: %s kaydı başarısız: %v", name, err)
		}
	}
	if config.DemoMode() {
		log.Println("worker: DEMO_MODE açık, dış fiyat/kur/temettü görevleri kaydedilmedi")
	}

	// Her gün 00:05 — günü gelmiş (bugün veya geçmiş tarihli) aktif kurallardan transactions üretir.
	if _, err := c.AddFunc("5 0 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer jobCancel()
		if err := jobs.GenerateRecurring(jobCtx, pool, time.Now()); err != nil {
			log.Printf("generate_recurring failed: %v", err)
		}
	}); err != nil {
		log.Fatalf("cron: generate_recurring kaydı başarısız: %v", err)
	}

	// Her ayın 1'i 00:15 — her kullanıcı için nakit+yatırım−borç net varlık snapshot'ı ekler.
	if _, err := c.AddFunc("15 0 1 * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer jobCancel()
		if err := jobs.SnapshotNetWorth(jobCtx, pool, time.Now()); err != nil {
			log.Printf("snapshot_net_worth failed: %v", err)
		}
	}); err != nil {
		log.Fatalf("cron: snapshot_net_worth kaydı başarısız: %v", err)
	}

	// Her 10 dakikada bir — global USDTRY kurunu TCMB'den tazeler (son auto kayıt
	// 10 dk'dan taze ise no-op, gerçek istek atılmaz).
	addFetchJob("fetch_exchange_rate", "@every 10m", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer jobCancel()
		if err := jobs.FetchExchangeRate(jobCtx, pool); err != nil {
			log.Printf("fetch_exchange_rate failed: %v", err)
		}
	})

	// Her gün 08:00 — yaklaşan kredi kartı son ödeme günleri için in-app bildirim oluşturur.
	if _, err := c.AddFunc("0 8 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer jobCancel()
		if err := jobs.CheckDueDates(jobCtx, pool, time.Now()); err != nil {
			log.Printf("check_due_dates failed: %v", err)
		}
	}); err != nil {
		log.Fatalf("cron: check_due_dates kaydı başarısız: %v", err)
	}

	// Her gün 18:15 — CollectAPI'den BIST hisse fiyatlarını çeker (Faz 2.5).
	addFetchJob("fetch_stock_prices", "15 18 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer jobCancel()
		if err := jobs.FetchStockPrices(jobCtx, pool); err != nil {
			log.Printf("fetch_stock_prices failed: %v", err)
		}
	})

	// Her gün 23:45 — Finnhub'dan ABD hisse fiyatlarını çeker.
	addFetchJob("fetch_us_stock_prices", "45 23 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer jobCancel()
		if err := jobs.FetchUSStockPrices(jobCtx, pool); err != nil {
			log.Printf("fetch_us_stock_prices failed: %v", err)
		}
	})

	// Her gün 18:16 — CollectAPI'den döviz kurlarını kod başına çeker (Faz 2.5).
	addFetchJob("fetch_exchange_prices", "16 18 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer jobCancel()
		if err := jobs.FetchExchangePrices(jobCtx, pool); err != nil {
			log.Printf("fetch_exchange_prices failed: %v", err)
		}
	})

	// Her gün 18:17 — Fonoloji'den TEFAS fon fiyatlarını kod başına çeker (Faz 2.5).
	addFetchJob("fetch_fund_prices", "17 18 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer jobCancel()
		if err := jobs.FetchFundPrices(jobCtx, pool); err != nil {
			log.Printf("fetch_fund_prices failed: %v", err)
		}
	})

	// Her gün 18:18 — CollectAPI'den altın fiyatlarını tek çağrıda çeker (Faz 2.5).
	addFetchJob("fetch_gold_prices", "18 18 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer jobCancel()
		if err := jobs.FetchGoldPrices(jobCtx, pool); err != nil {
			log.Printf("fetch_gold_prices failed: %v", err)
		}
	})

	// Her gün 18:20 — dört fetch job'ından hemen sonra, adet × güncel fiyat ile
	// investment_values'a source='auto' satır ekler (Faz 2.5).
	if _, err := c.AddFunc("20 18 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer jobCancel()
		if err := jobs.ComputeInstrumentInvestmentValues(jobCtx, pool, time.Now()); err != nil {
			log.Printf("compute_instrument_investment_values failed: %v", err)
		}
	}); err != nil {
		log.Fatalf("cron: compute_instrument_investment_values kaydı başarısız: %v", err)
	}

	// Her gün 23:55 — 23:45'teki Finnhub (US) fiyat çekiminden sonra US
	// yatırımlarının değerini de güncel fiyat + USDTRY ile yeniden hesaplar.
	if _, err := c.AddFunc("55 23 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer jobCancel()
		if err := jobs.ComputeInstrumentInvestmentValues(jobCtx, pool, time.Now()); err != nil {
			log.Printf("compute_instrument_investment_values (US) failed: %v", err)
		}
	}); err != nil {
		log.Fatalf("cron: compute_instrument_investment_values (US) kaydı başarısız: %v", err)
	}

	// Her gün 23:50 — ABD hisseleri için Finnhub /stock/dividend'den yeni
	// temettüleri çeker (ex-date öncesi elde tutulan adet × hisse başı tutar).
	// Senkronizasyon kasaya yazmaz (hangi hesaba gideceği bilinmiyor); bu
	// yüzden kasa kaydedicisi gerekmez.
	dividendSvc := dividends.NewService(dividends.NewRepository(pool), nil)
	addFetchJob("sync_us_dividends", "50 23 * * *", func() {
		jobCtx, jobCancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer jobCancel()
		n, err := dividendSvc.SyncUS(jobCtx, nil)
		if err != nil {
			log.Printf("sync_us_dividends failed: %v", err)
			return
		}
		log.Printf("sync_us_dividends: %d yeni temettü kaydı", n)
	})

	// Kullanıcı sırlarını (LLM anahtarı, Telegram bot token) çözen anahtar.
	// Yoksa bu sırlara bağlı job'lar (AI yorumu, Telegram) devre dışı kalır.
	box, boxErr := secrets.FromEnv()
	if boxErr != nil {
		log.Printf("worker: şifreleme anahtarı yok, AI/Telegram job'ları çalışmayacak: %v", boxErr)
		box = nil
	}

	// Her ayın 1'i 09:10 — LLM anahtarı tanımlı kullanıcılar için geçen ayın
	// AI portföy yorumunu üretir (ai_insights + uygulama içi bildirim).
	if box == nil {
		log.Println("worker: AI yorum job'ı devre dışı (şifreleme anahtarı yok)")
	} else {
		rateSvc := exchangerates.NewService(exchangerates.NewRepository(pool))
		nwSvc := networth.NewService(networth.NewRepository(pool), rateSvc)
		aiSvc := aiinsights.NewService(
			aiinsights.NewRepository(pool),
			apikeys.NewLLMKeyService(apikeys.NewLLMKeyRepository(pool), box),
			analytics.NewService(analytics.NewRepository(pool), rateSvc, nwSvc),
			rateSvc,
			llm.DefaultGenerators(),
		)
		if _, err := c.AddFunc("10 9 1 * *", func() {
			jobCtx, jobCancel := context.WithTimeout(context.Background(), 30*time.Minute)
			defer jobCancel()
			n, err := aiSvc.GenerateMonthly(jobCtx, time.Now())
			if err != nil {
				log.Printf("ai_monthly_insights failed: %v", err)
				return
			}
			log.Printf("ai_monthly_insights: %d kullanıcı için yorum üretildi", n)
		}); err != nil {
			log.Fatalf("cron: ai_monthly_insights kaydı başarısız: %v", err)
		}
	}

	tg := telegram.NewClient()
	if box != nil {
		// Her gün 21:05 — Telegram'ı açık kullanıcılara günlük özet (net varlık +
		// günün değişimi) gönderir.
		if _, err := c.AddFunc("5 21 * * *", func() {
			jobCtx, jobCancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer jobCancel()
			if err := jobs.SendTelegramDailySummaries(jobCtx, pool, box, tg, time.Now()); err != nil {
				log.Printf("telegram_daily_summary failed: %v", err)
			}
		}); err != nil {
			log.Fatalf("cron: telegram_daily_summary kaydı başarısız: %v", err)
		}

		// Her 15 dakikada bir — bekleyen fiyat alarmlarını son fiyatlarla
		// karşılaştırır, eşik geçildiyse Telegram'a bir kez bildirir.
		if _, err := c.AddFunc("@every 15m", func() {
			jobCtx, jobCancel := context.WithTimeout(context.Background(), 2*time.Minute)
			defer jobCancel()
			if err := jobs.CheckPriceAlerts(jobCtx, pool, box, tg); err != nil {
				log.Printf("check_price_alerts failed: %v", err)
			}
		}); err != nil {
			log.Fatalf("cron: check_price_alerts kaydı başarısız: %v", err)
		}
	}

	log.Println("worker: cron started")
	c.Run()
}
