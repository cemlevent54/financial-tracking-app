package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FetchFundPrices calls Fonoloji once per active investment whose
// investment_type name contains "fon" (case-insensitive — matches "Fon",
// "Yatırım Fonu" etc.) with a symbol_code + instrument_market='TR',
// upserting instrument_prices for each (SPEC §3.4, Faz 2.5).
func FetchFundPrices(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `
		SELECT DISTINCT i.symbol_code
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'TR'
		  AND LOWER(it.name) LIKE '%fon%'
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
		log.Println("fetch_fund_prices: symbol_code'lu aktif Fon yatırımı yok, atlanıyor")
		return nil
	}

	updated := 0
	for _, code := range codes {
		price, err := externalapi.FetchFundPrice(ctx, code)
		if err != nil {
			log.Printf("fetch_fund_prices: %s için Fonoloji'den çekilemedi: %v", code, err)
			continue
		}

		priceDate := time.Now()
		if price.CurrentDate != "" {
			if parsed, err := time.Parse("2006-01-02", price.CurrentDate); err == nil {
				priceDate = parsed
			}
		}

		_, err = db.Exec(ctx, `
			INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
			VALUES ($1,$2,'fon','TR',$3,'TRY',$4,'fonoloji')
			ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
				price = EXCLUDED.price,
				fetched_at = now()
		`, uuid.New(), code, price.CurrentPrice, priceDate)
		if err != nil {
			return err
		}
		updated++
	}

	log.Printf("fetch_fund_prices: %d fon fiyatı güncellendi", updated)
	return nil
}
