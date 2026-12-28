package jobs

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type dueBalance struct {
	id       uuid.UUID
	userID   uuid.UUID
	cardName string
	dueDate  time.Time
	balance  float64
	currency string
}

// CheckDueDates scans pending card statements (liability_balances) whose due_date falls
// within each user's notify_days_before_due window (notification_settings,
// default 3 days) and creates an in-app 'credit_card_due' notification for
// each one — at most once per balance per day (SPEC §5).
func CheckDueDates(ctx context.Context, db *pgxpool.Pool, asOf time.Time) error {
	today := asOf.Truncate(24 * time.Hour)

	rows, err := db.Query(ctx, `
		SELECT lb.id, l.user_id, l.name, lb.due_date, lb.balance, lb.currency
		FROM liability_balances lb
		JOIN liabilities l ON l.id = lb.liability_id AND l.kind = 'card' AND l.is_active = TRUE
		LEFT JOIN notification_settings ns ON ns.user_id = l.user_id
		WHERE lb.status = 'pending'
		  AND lb.due_date IS NOT NULL
		  AND lb.due_date >= $1::date
		  AND lb.due_date <= $1::date + (COALESCE(ns.notify_days_before_due, 3) * INTERVAL '1 day')
		  AND NOT EXISTS (
		      SELECT 1 FROM notifications n
		      WHERE n.related_entity_type = 'credit_card_balance'
		        AND n.related_entity_id = lb.id
		        AND n.type = 'credit_card_due'
		        AND n.created_at::date = $1::date
		  )
	`, today)
	if err != nil {
		return err
	}

	var due []dueBalance
	for rows.Next() {
		var b dueBalance
		if err := rows.Scan(&b.id, &b.userID, &b.cardName, &b.dueDate, &b.balance, &b.currency); err != nil {
			rows.Close()
			return err
		}
		due = append(due, b)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	created := 0
	for _, b := range due {
		title := "Kredi kartı ödemesi yaklaşıyor"
		message := fmt.Sprintf("%s kartının %.2f %s tutarındaki ödemesi %s tarihinde.",
			b.cardName, b.balance, b.currency, b.dueDate.Format("2006-01-02"))

		_, err := db.Exec(ctx, `
			INSERT INTO notifications
				(id, user_id, type, title, message, related_entity_type, related_entity_id, channel)
			VALUES ($1,$2,'credit_card_due',$3,$4,'credit_card_balance',$5,'in_app')
		`, uuid.New(), b.userID, title, message, b.id)
		if err != nil {
			return err
		}
		created++
	}

	log.Printf("check_due_dates: %d notification(s) created for %s", created, today.Format("2006-01-02"))
	return nil
}
