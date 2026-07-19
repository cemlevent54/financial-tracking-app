package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FetchStockPrices pulls all BIST stock prices from CollectAPI in a single
// call, matches them against active investments whose investment_type name
// contains "hisse" (case-insensitive — matches "Hisse", "Hisse Senedi",
// "BIST Hisse" etc.) with a symbol_code + instrument_market='TR', and
// upserts instrument_prices for the ones that match (SPEC §3.4, Faz 2.5).
func FetchStockPrices(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `
		SELECT DISTINCT i.symbol_code
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'TR'
		  AND LOWER(it.name) LIKE '%hisse%'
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
		log.Println("fetch_stock_prices: symbol_code'lu aktif Hisse yatırımı yok, atlanıyor")
		return nil
	}

	stocks, err := externalapi.FetchBISTStocks(ctx)
	if err != nil {
		log.Printf("fetch_stock_prices: CollectAPI'den çekilemedi: %v", err)
		return nil
	}

	today := time.Now()
	upserted := 0
	for _, s := range stocks {
		if !wanted[s.Code] {
			continue
		}
		_, err := db.Exec(ctx, `
			INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
			VALUES ($1,$2,'hisse','TR',$3,'TRY',$4,'collectapi')
			ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
				price = EXCLUDED.price,
				fetched_at = now()
		`, uuid.New(), s.Code, s.LastPrice, today)
		if err != nil {
			return err
		}
		upserted++
	}

	log.Printf("fetch_stock_prices: %d hisse fiyatı güncellendi", upserted)
	return nil
}
