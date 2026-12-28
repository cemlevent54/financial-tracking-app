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
	frequency  string
	dayOfMonth int
	startDate  time.Time
	note       *string
}

// GenerateRecurring, asOf tarihine göre günü gelmiş (transaction_date <= asOf) tekrarlayan kuralları
// transactions'a işler (SPEC §5). Uygulamanın kapalı kaldığı ay geçişlerini de yakalamak için
// asOf'un bulunduğu ay ve bir önceki ay taranır. Aynı kural+ay için tekrar çalıştırıldığında
// var olan kaydı bulup atlar (idempotent).
func GenerateRecurring(ctx context.Context, db *pgxpool.Pool, asOf time.Time) error {
	total, err := generateRecurring(ctx, db, nil, asOf)
	if err != nil {
		return err
	}
	log.Printf("generate_recurring: %d transaction(s) created (as of %s)", total, asOf.Format("2006-01-02"))
	return nil
}

// GenerateUserRecurring aynı üretimi tek kullanıcı için yapar (demo seed).
func GenerateUserRecurring(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID, asOf time.Time) error {
	_, err := generateRecurring(ctx, db, &userID, asOf)
	return err
}

func generateRecurring(ctx context.Context, db *pgxpool.Pool, userID *uuid.UUID, asOf time.Time) (int, error) {
	asOf = time.Date(asOf.Year(), asOf.Month(), asOf.Day(), 0, 0, 0, 0, time.UTC)
	currentMonthStart := time.Date(asOf.Year(), asOf.Month(), 1, 0, 0, 0, 0, time.UTC)
	previousMonthStart := currentMonthStart.AddDate(0, -1, 0)

	total := 0
	for _, monthStart := range []time.Time{previousMonthStart, currentMonthStart} {
		n, err := generateForMonth(ctx, db, userID, monthStart, asOf)
		if err != nil {
			return total, err
		}
		total += n
	}

	return total, nil
}

func generateForMonth(ctx context.Context, db *pgxpool.Pool, userID *uuid.UUID, monthStart, asOf time.Time) (int, error) {
	monthEnd := monthStart.AddDate(0, 1, 0)

	rows, err := db.Query(ctx, `
		SELECT id, user_id, type, category_id, account_id, amount, currency, frequency, day_of_month, start_date, note
		FROM recurring_rules
		WHERE is_active = TRUE
		  AND start_date < $1
		  AND (end_date IS NULL OR end_date >= $2)
		  AND ($3::uuid IS NULL OR user_id = $3::uuid)
	`, monthEnd, monthStart, userID)
	if err != nil {
		return 0, err
	}

	var rules []recurringRuleRow
	for rows.Next() {
		var rr recurringRuleRow
		if err := rows.Scan(&rr.id, &rr.userID, &rr.ruleType, &rr.categoryID, &rr.accountID,
			&rr.amount, &rr.currency, &rr.frequency, &rr.dayOfMonth, &rr.startDate, &rr.note); err != nil {
			rows.Close()
			return 0, err
		}
		rules = append(rules, rr)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return 0, rowsErr
	}

	lastDay := monthEnd.AddDate(0, 0, -1).Day()
	generated := 0

	for _, rr := range rules {
		// yearly kurallar sadece start_date'in ayında üretilir.
		if rr.frequency == "yearly" && rr.startDate.Month() != monthStart.Month() {
			continue
		}

		day := min(rr.dayOfMonth, lastDay)
		txDate := time.Date(monthStart.Year(), monthStart.Month(), day, 0, 0, 0, 0, time.UTC)
		if txDate.After(asOf) {
			continue // günü henüz gelmedi
		}

		var exists bool
		err := db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM transactions
				WHERE recurring_rule_id = $1 AND transaction_date >= $2 AND transaction_date < $3
			)
		`, rr.id, monthStart, monthEnd).Scan(&exists)
		if err != nil {
			return generated, err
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
			return generated, err
		}
		generated++
	}

	return generated, nil
}
