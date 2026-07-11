package jobs

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type recurringRuleRow struct {
	id         uuid.UUID
	userID     uuid.UUID
	ruleType   string
	categoryID uuid.UUID
	accountID  *uuid.UUID
	amount     float64
	currency   string
	dayOfMonth int
	note       *string
}

// GenerateRecurring, forMonth ayı için aktif recurring_rules kayıtlarından transactions satırları üretir (SPEC §3.4).
// Aynı kural için aynı ay tekrar çalıştırıldığında var olan kaydı bulup atlar (idempotent).
func GenerateRecurring(ctx context.Context, db *pgxpool.Pool, forMonth time.Time) error {
	monthStart := time.Date(forMonth.Year(), forMonth.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)

	rows, err := db.Query(ctx, `
		SELECT id, user_id, type, category_id, account_id, amount, currency, day_of_month, note
		FROM recurring_rules
		WHERE is_active = TRUE
		  AND start_date < $1
		  AND (end_date IS NULL OR end_date >= $2)
	`, monthEnd, monthStart)
	if err != nil {
		return err
	}

	var rules []recurringRuleRow
	for rows.Next() {
		var rr recurringRuleRow
		if err := rows.Scan(&rr.id, &rr.userID, &rr.ruleType, &rr.categoryID, &rr.accountID,
			&rr.amount, &rr.currency, &rr.dayOfMonth, &rr.note); err != nil {
			rows.Close()
			return err
		}
		rules = append(rules, rr)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	lastDay := monthEnd.AddDate(0, 0, -1).Day()
	generated := 0

	for _, rr := range rules {
		day := rr.dayOfMonth
		if day > lastDay {
			day = lastDay
		}
		txDate := time.Date(monthStart.Year(), monthStart.Month(), day, 0, 0, 0, 0, time.UTC)

		var exists bool
		err := db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM transactions
				WHERE recurring_rule_id = $1 AND transaction_date >= $2 AND transaction_date < $3
			)
		`, rr.id, monthStart, monthEnd).Scan(&exists)
		if err != nil {
			return err
		}
		if exists {
			continue
		}

		_, err = db.Exec(ctx, `
			INSERT INTO transactions (id, user_id, type, category_id, account_id, amount, currency,
				transaction_date, status, is_recurring, recurring_rule_id, note)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'pending',TRUE,$9,$10)
		`, uuid.New(), rr.userID, rr.ruleType, rr.categoryID, rr.accountID, rr.amount, rr.currency,
			txDate, rr.id, rr.note)
		if err != nil {
			return err
		}
		generated++
	}

	log.Printf("generate_recurring: %d transaction(s) created for %s", generated, monthStart.Format("2006-01"))
	return nil
}
