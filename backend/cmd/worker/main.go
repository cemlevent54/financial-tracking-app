package main

import (
	"context"
	"finans-app-backend/infrastructure/config"
	"finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/jobs"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// Cron / arka plan görevleri giriş noktası (SPEC §3.4).
// generate_recurring, snapshot_net_worth, fetch_exchange_rate, check_due_dates.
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

	log.Println("worker: cron started")
	c.Run()
}
