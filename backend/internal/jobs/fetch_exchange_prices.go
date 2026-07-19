package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FetchExchangePrices calls CollectAPI once per distinct currency code held
// by active investments whose investment_type name contains "döviz"/"doviz"
// (case-insensitive) with a symbol_code + instrument_market='TR', upserting
// instrument_prices for each (Faz 2.5).
func FetchExchangePrices(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `
		SELECT DISTINCT i.symbol_code
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'TR'
		  AND (LOWER(it.name) LIKE '%döviz%' OR LOWER(it.name) LIKE '%doviz%')
	`)
	if err != nil {
		return err
	}
	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			rows.Close()
			return err
		}
		codes = append(codes, code)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	if len(codes) == 0 {
		log.Println("fetch_exchange_prices: symbol_code'lu aktif Döviz yatırımı yok, atlanıyor")
		return nil
	}

	today := time.Now().Truncate(24 * time.Hour)
	updated := 0
	for _, code := range codes {
		rate, err := externalapi.FetchExchangeRate(ctx, code)
		if err != nil {
			log.Printf("fetch_exchange_prices: %s için CollectAPI'den çekilemedi: %v", code, err)
			continue
		}

		_, err = db.Exec(ctx, `
			INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
			VALUES ($1,$2,'doviz','TR',$3,'TRY',$4,'collectapi')
			ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
				price = EXCLUDED.price,
				fetched_at = now()
		`, uuid.New(), code, rate.Price, today)
		if err != nil {
			return err
		}
		updated++
	}

	log.Printf("fetch_exchange_prices: %d döviz fiyatı güncellendi", updated)
	return nil
}
