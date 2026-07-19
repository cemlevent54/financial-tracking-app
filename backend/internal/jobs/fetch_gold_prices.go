package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FetchGoldPrices pulls all gold type prices from CollectAPI in a single
// call, matches them against active investments whose investment_type name
// contains "altın"/"altin" (case-insensitive) with a symbol_code +
// instrument_market='TR' (symbol_code holds the gold type name, e.g. "Gram
// Altın"), and upserts instrument_prices for the ones that match (Faz 2.5).
func FetchGoldPrices(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `
		SELECT DISTINCT i.symbol_code
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'TR'
		  AND (LOWER(it.name) LIKE '%altın%' OR LOWER(it.name) LIKE '%altin%')
	`)
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			rows.Close()
			return err
		}
		wanted[code] = true
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	if len(wanted) == 0 {
		log.Println("fetch_gold_prices: symbol_code'lu aktif Altın yatırımı yok, atlanıyor")
		return nil
	}

	prices, err := externalapi.FetchGoldPrices(ctx)
	if err != nil {
		log.Printf("fetch_gold_prices: CollectAPI'den çekilemedi: %v", err)
		return nil
	}

	today := time.Now().Truncate(24 * time.Hour)
	updated := 0
	for name := range wanted {
		buy, ok := externalapi.FindGoldPrice(prices, name)
		if !ok {
			log.Printf("fetch_gold_prices: %q CollectAPI listesinde bulunamadı, atlanıyor", name)
			continue
		}

		_, err := db.Exec(ctx, `
			INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
			VALUES ($1,$2,'altin','TR',$3,'TRY',$4,'collectapi')
			ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
				price = EXCLUDED.price,
				fetched_at = now()
		`, uuid.New(), name, buy, today)
		if err != nil {
			return err
		}
		updated++
	}

	log.Printf("fetch_gold_prices: %d altın fiyatı güncellendi", updated)
	return nil
}
