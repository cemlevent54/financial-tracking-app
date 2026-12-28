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
	ListActiveRecurringRules(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]ruleRow, error)
	ListDividends(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]dividendRow, error)
}

type calendarRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &calendarRepository{db: db}
}

func (r *calendarRepository) ListTransactions(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]txnRow, error) {
	q := `
		SELECT t.id, t.type, t.transfer_direction, c.name, t.amount, t.currency, t.is_recurring, t.transaction_date, t.recurring_rule_id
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
		if err := rows.Scan(&t.ID, &t.Type, &t.TransferDirection, &t.CategoryName, &t.Amount, &t.Currency, &t.IsRecurring, &t.Date, &t.RecurringRuleID); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *calendarRepository) ListActiveRecurringRules(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]ruleRow, error) {
	q := `
		SELECT rr.id, rr.type, c.name, rr.amount, rr.currency, rr.frequency, rr.day_of_month, rr.start_date, rr.end_date
		FROM recurring_rules rr
		JOIN categories c ON c.id = rr.category_id
		WHERE rr.user_id = $1 AND rr.is_active = TRUE
		  AND rr.start_date < $2
		  AND (rr.end_date IS NULL OR rr.end_date >= $3)
		ORDER BY rr.day_of_month ASC
	`
	rows, err := r.db.Query(ctx, q, userID, monthEnd, monthStart)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []ruleRow{}
	for rows.Next() {
		var rr ruleRow
		if err := rows.Scan(&rr.ID, &rr.Type, &rr.CategoryName, &rr.Amount, &rr.Currency,
			&rr.Frequency, &rr.DayOfMonth, &rr.StartDate, &rr.EndDate); err != nil {
			return nil, err
		}
		list = append(list, rr)
	}
	return list, rows.Err()
}

func (r *calendarRepository) ListCreditCardDues(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]dueRow, error) {
	q := `
		SELECT lb.id, l.name, lb.balance, lb.currency, lb.due_date
		FROM liability_balances lb
		JOIN liabilities l ON l.id = lb.liability_id AND l.kind = 'card'
		WHERE l.user_id = $1 AND lb.due_date IS NOT NULL
		  AND lb.due_date >= $2 AND lb.due_date < $3
		ORDER BY lb.due_date ASC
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

func (r *calendarRepository) ListDividends(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time) ([]dividendRow, error) {
	q := `
		SELECT d.id, i.name, d.amount, d.currency, d.payment_date
		FROM dividends d
		JOIN investments i ON i.id = d.investment_id
		WHERE i.user_id = $1 AND d.payment_date >= $2 AND d.payment_date < $3
		ORDER BY d.payment_date ASC
	`
	rows, err := r.db.Query(ctx, q, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []dividendRow{}
	for rows.Next() {
		var d dividendRow
		if err := rows.Scan(&d.ID, &d.InvestmentName, &d.Amount, &d.Currency, &d.PaymentDate); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}
