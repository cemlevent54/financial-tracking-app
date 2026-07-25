package jobs

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FetchUSStockPrices pulls all US stock prices from Finnhub one by one
// (with a small delay to respect rate limits), matches them against active investments
// whose investment_type name contains "hisse" or "fon" with a symbol_code + instrument_market='US',
// and upserts instrument_prices for the ones that match (Currency='USD', Source='finnhub').
func FetchUSStockPrices(ctx context.Context, db *pgxpool.Pool) error {
	rows, err := db.Query(ctx, `
		SELECT DISTINCT i.symbol_code, 
		       CASE WHEN LOWER(it.name) LIKE '%fon%' THEN 'fon' ELSE 'hisse' END as instr_type
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'US'
		  AND (LOWER(it.name) LIKE '%hisse%' OR LOWER(it.name) LIKE '%fon%')
	`)
	if err != nil {
		return err
	}
	
	type symbolTarget struct {
		Code  string
		IType string
	}
	
	var targets []symbolTarget
	for rows.Next() {
		var st symbolTarget
		if err := rows.Scan(&st.Code, &st.IType); err != nil {
			rows.Close()
			return err
		}
		targets = append(targets, st)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	if len(targets) == 0 {
		log.Println("fetch_us_stock_prices: symbol_code'lu aktif US Hisse/Fon yatırımı yok, atlanıyor")
		return nil
	}

	today := time.Now()
	upserted := 0
	
	for _, target := range targets {
		quote, err := externalapi.FetchUSStockPrice(ctx, target.Code)
		if err != nil {
			log.Printf("fetch_us_stock_prices: %s için Finnhub'dan çekilemedi: %v", target.Code, err)
			continue
		}

		_, err = db.Exec(ctx, `
			INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
			VALUES ($1,$2,$3,'US',$4,'USD',$5,'finnhub')
			ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
				price = EXCLUDED.price,
				fetched_at = now()
		`, uuid.New(), target.Code, target.IType, quote.C, today)
		
		if err != nil {
			log.Printf("fetch_us_stock_prices: %s db kaydı başarısız: %v", target.Code, err)
			continue
		}
		upserted++

		// Finnhub limit: 60/min. Wait 1.1 second to be extremely safe.
		time.Sleep(1100 * time.Millisecond)
	}

	log.Printf("fetch_us_stock_prices: %d US hisse/fon fiyatı güncellendi", upserted)
	return nil
}
