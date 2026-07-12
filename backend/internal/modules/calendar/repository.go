package calendar

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ListTransactions(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]txnRow, error)
	ListCreditCardDues(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]dueRow, error)
}

type calendarRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &calendarRepository{db: db}
}

func (r *calendarRepository) ListTransactions(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]txnRow, error) {
	q := `
		SELECT t.id, t.type, c.name, t.amount, t.currency, t.is_recurring, t.transaction_date
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1 AND t.transaction_date >= $2 AND t.transaction_date < $3
		ORDER BY t.transaction_date ASC
	`
	rows, err := r.db.Query(ctx, q, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []txnRow{}
	for rows.Next() {
		var t txnRow
		if err := rows.Scan(&t.ID, &t.Type, &t.CategoryName, &t.Amount, &t.Currency, &t.IsRecurring, &t.Date); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *calendarRepository) ListCreditCardDues(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]dueRow, error) {
	q := `
		SELECT ccb.id, cc.name, ccb.balance, ccb.currency, ccb.due_date
		FROM credit_card_balances ccb
		JOIN credit_cards cc ON cc.id = ccb.credit_card_id
		WHERE cc.user_id = $1 AND ccb.due_date IS NOT NULL
		  AND ccb.due_date >= $2 AND ccb.due_date < $3
		ORDER BY ccb.due_date ASC
	`
	rows, err := r.db.Query(ctx, q, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []dueRow{}
	for rows.Next() {
		var d dueRow
		if err := rows.Scan(&d.ID, &d.CardName, &d.Balance, &d.Currency, &d.DueDate); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}
