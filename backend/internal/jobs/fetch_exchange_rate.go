package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const exchangeRateRefreshInterval = 10 * time.Minute

// FetchExchangeRate keeps the global USDTRY rate in exchange_rates fresh.
// It only calls out to TCMB when the last source='auto' row is older than
// exchangeRateRefreshInterval (or missing); otherwise it's a no-op, since
// every consumer already reads the current rate straight from the DB.
func FetchExchangeRate(ctx context.Context, db *pgxpool.Pool) error {
	var lastFetchedAt time.Time
	err := db.QueryRow(ctx, `
		SELECT entered_at FROM exchange_rates
		WHERE currency_pair = 'USDTRY' AND source = 'auto'
		ORDER BY entered_at DESC LIMIT 1
	`).Scan(&lastFetchedAt)

	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if err == nil && time.Since(lastFetchedAt) < exchangeRateRefreshInterval {
		return nil
	}

	rate, err := externalapi.FetchUSDTRY(ctx)
	if err != nil {
		log.Printf("fetch_exchange_rate: TCMB'den kur çekilemedi, DB'deki son değer korunuyor: %v", err)
		return nil
	}

	_, err = db.Exec(ctx, `
		INSERT INTO exchange_rates (id, currency_pair, rate, effective_date, source)
		VALUES ($1, 'USDTRY', $2, $3, 'auto')
	`, uuid.New(), rate, time.Now())
	if err != nil {
		return err
	}

	log.Printf("fetch_exchange_rate: USDTRY = %.4f olarak güncellendi", rate)
	return nil
}
