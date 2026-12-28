package jobs

import (
	"context"
	"errors"
	"finans-app-backend/internal/asof"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ComputeInstrumentInvestmentValues computes today's value (quantity ×
// latest price) for every symbol_code-backed investment (TR and US markets)
// and appends an investment_values row with source='auto' (SPEC §5, Faz
// 2.5). US prices are quoted in USD and converted to TRY with the latest
// USDTRY row from exchange_rates (TCMB) — the same source Net Varlık uses.
// Skips an investment if it has no unit transactions yet, no price is
// available, or (for US) no USDTRY rate exists — no guess is written.
func ComputeInstrumentInvestmentValues(ctx context.Context, db *pgxpool.Pool, asOf time.Time) error {
	created, err := computeInvestmentValues(ctx, db, nil, asOf)
	if err != nil {
		return err
	}
	log.Printf("compute_instrument_investment_values: %d yatırım için değer hesaplandı (%s)", created, asOf.Truncate(24*time.Hour).Format("2006-01-02"))
	return nil
}

// ComputeUserInvestmentValuesOn does the same for one user on a past day,
// using only prices and rates known by then (demo seed).
func ComputeUserInvestmentValuesOn(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, day time.Time) error {
	_, err := computeInvestmentValues(asof.With(ctx, day), db, &userID, day)
	return err
}

func computeInvestmentValues(ctx context.Context, db *pgxpool.Pool, userID *uuid.UUID, asOf time.Time) (int, error) {
	rows, err := db.Query(ctx, `
		SELECT i.id, i.symbol_code, i.instrument_market, it.pricing_class
		FROM investments i
		JOIN investment_types it ON it.id = i.investment_type_id
		WHERE i.is_active = TRUE
		  AND i.symbol_code IS NOT NULL
		  AND i.instrument_market IN ('TR', 'US')
		  AND it.pricing_class IS NOT NULL
		  AND ($1::uuid IS NULL OR i.user_id = $1::uuid)
	`, userID)
	if err != nil {
		return 0, err
	}

	type target struct {
		investmentID   uuid.UUID
		symbolCode     string
		market         string
		instrumentType string
	}
	var targets []target
	for rows.Next() {
		var t target
		if err := rows.Scan(&t.investmentID, &t.symbolCode, &t.market, &t.instrumentType); err != nil {
			rows.Close()
			return 0, err
		}
		targets = append(targets, t)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return 0, rowsErr
	}

	today := asOf.Truncate(24 * time.Hour)
	created := 0

	// USDTRY yalnızca US yatırımı varsa gerekir; yoksa US satırları atlanır.
	var usdTry float64
	if err := db.QueryRow(ctx, `
		SELECT rate FROM exchange_rates
		WHERE currency_pair = 'USDTRY' AND ($1::date IS NULL OR effective_date <= $1::date)
		ORDER BY effective_date DESC, entered_at DESC LIMIT 1
	`, asof.Date(ctx)).Scan(&usdTry); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	for _, t := range targets {
		var quantity float64
		if err := db.QueryRow(ctx, `
			SELECT COALESCE(SUM(quantity_delta), 0) FROM investment_unit_transactions WHERE investment_id = $1
		`, t.investmentID).Scan(&quantity); err != nil {
			return 0, err
		}
		if quantity == 0 {
			continue
		}

		var price float64
		err := db.QueryRow(ctx, `
			SELECT price FROM instrument_prices
			WHERE instrument_code = $1 AND instrument_type = $2 AND market = $3
			  AND ($4::date IS NULL OR price_date <= $4::date)
			ORDER BY price_date DESC, fetched_at DESC LIMIT 1
		`, t.symbolCode, t.instrumentType, t.market, asof.Date(ctx)).Scan(&price)
		if err != nil {
			log.Printf("compute_instrument_investment_values: %s (%s) için fiyat yok, atlanıyor: %v", t.symbolCode, t.instrumentType, err)
			continue
		}

		value := quantity * price
		if t.market == "US" {
			if usdTry <= 0 {
				log.Printf("compute_instrument_investment_values: %s (US) için USDTRY kuru yok, atlanıyor", t.symbolCode)
				continue
			}
			value *= usdTry
		}

		// Upsert instead of plain insert: if this job (or a manual "Şimdi
		// Hesapla" click) already wrote an auto value for today, update it in
		// place rather than piling up duplicate rows for the same day.
		cmd, err := db.Exec(ctx, `
			UPDATE investment_values SET value = $1, entered_at = now()
			WHERE investment_id = $2 AND value_date = $3 AND source = 'auto'
		`, value, t.investmentID, today)
		if err != nil {
			return 0, err
		}
		if cmd.RowsAffected() == 0 {
			_, err = db.Exec(ctx, `
				INSERT INTO investment_values (id, investment_id, value, value_date, source)
				VALUES ($1,$2,$3,$4,'auto')
			`, uuid.New(), t.investmentID, value, today)
			if err != nil {
				return 0, err
			}
		}
		created++
	}

	return created, nil
}
