package jobs

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ComputeInstrumentInvestmentValues computes today's value (quantity ×
// latest price) for every symbol_code-backed investment (Hisse or Fon,
// instrument_market='TR') and appends an investment_values row with
// source='auto' (SPEC §3.4, Faz 2.5). Skips an investment if it has no unit
// transactions yet or no price is available — no guess is written.
func ComputeInstrumentInvestmentValues(ctx context.Context, db *pgxpool.Pool, asOf time.Time) error {
	rows, err := db.Query(ctx, `
		SELECT i.id, i.symbol_code, LOWER(it.name)
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market = 'TR'
		  AND LOWER(it.name) IN ('hisse','fon')
	`)
	if err != nil {
		return err
	}

	type target struct {
		investmentID   uuid.UUID
		symbolCode     string
		instrumentType string
	}
	var targets []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.investmentID, &t.symbolCode, &t.instrumentType); err != nil {
			rows.Close()
			return err
		}
		targets = append(targets, t)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	today := asOf.Truncate(24 * time.Hour)
	created := 0

	for _, t := range targets {
		var quantity float64
		if err := db.QueryRow(ctx, `
			SELECT COALESCE(SUM(quantity_delta), 0) FROM investment_unit_transactions WHERE investment_id = $1
		`, t.investmentID).Scan(&quantity); err != nil {
			return err
		}
		if quantity == 0 {
			continue
		}

		var price float64
		err := db.QueryRow(ctx, `
			SELECT price FROM instrument_prices
			WHERE instrument_code = $1 AND instrument_type = $2
			ORDER BY price_date DESC, fetched_at DESC LIMIT 1
		`, t.symbolCode, t.instrumentType).Scan(&price)
		if err != nil {
			log.Printf("compute_instrument_investment_values: %s (%s) için fiyat yok, atlanıyor: %v", t.symbolCode, t.instrumentType, err)
			continue
		}

		value := quantity * price

		_, err = db.Exec(ctx, `
			INSERT INTO investment_values (id, investment_id, value, value_date, source)
			VALUES ($1,$2,$3,$4,'auto')
		`, uuid.New(), t.investmentID, value, today)
		if err != nil {
			return err
		}
		created++
	}

	log.Printf("compute_instrument_investment_values: %d yatırım için değer hesaplandı (%s)", created, today.Format("2006-01-02"))
	return nil
}
