package dashboard

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	SumIncomeExpenseTRY(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) (paidIncome, paidExpense, pendingIncome, pendingExpense float64, err error)
	UpcomingCreditCardPayments(ctx context.Context, userID uuid.UUID, limit int) ([]UpcomingPayment, error)
	ExpenseByCategoryTRY(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) ([]CategoryBreakdown, error)
}

type dashboardRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &dashboardRepository{db: db}
}

func (r *dashboardRepository) SumIncomeExpenseTRY(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) (float64, float64, float64, float64, error) {
	q := `
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income' AND status = 'paid' THEN (CASE WHEN currency = 'TRY' THEN amount ELSE amount * $4 END) ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' AND status = 'paid' THEN (CASE WHEN currency = 'TRY' THEN amount ELSE amount * $4 END) ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'income' AND status = 'pending' THEN (CASE WHEN currency = 'TRY' THEN amount ELSE amount * $4 END) ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN type = 'expense' AND status = 'pending' THEN (CASE WHEN currency = 'TRY' THEN amount ELSE amount * $4 END) ELSE 0 END), 0)
		FROM transactions
		WHERE user_id = $1 AND transaction_date >= $2 AND transaction_date < $3
	`
	var paidIncome, paidExpense, pendingIncome, pendingExpense float64
	err := r.db.QueryRow(ctx, q, userID, monthStart, monthEnd, usdRate).Scan(&paidIncome, &paidExpense, &pendingIncome, &pendingExpense)
	return paidIncome, paidExpense, pendingIncome, pendingExpense, err
}

func (r *dashboardRepository) UpcomingCreditCardPayments(ctx context.Context, userID uuid.UUID, limit int) ([]UpcomingPayment, error) {
	q := `
		SELECT lb.id, l.name, lb.balance, lb.currency, lb.due_date
		FROM liability_balances lb
		JOIN liabilities l ON l.id = lb.liability_id AND l.kind = 'card'
		WHERE l.user_id = $1 AND l.is_active = TRUE AND lb.status = 'pending'
		  AND lb.due_date IS NOT NULL AND lb.due_date >= CURRENT_DATE
		ORDER BY lb.due_date ASC
		LIMIT $2
	`
	rows, err := r.db.Query(ctx, q, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []UpcomingPayment{}
	for rows.Next() {
		var p UpcomingPayment
		if err := rows.Scan(&p.CreditCardBalanceID, &p.CreditCardName, &p.Balance, &p.Currency, &p.DueDate); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, rows.Err()
}

func (r *dashboardRepository) ExpenseByCategoryTRY(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) ([]CategoryBreakdown, error) {
	q := `
		SELECT c.id, c.name, c.color_hex,
			SUM(CASE WHEN t.currency = 'TRY' THEN t.amount ELSE t.amount * $4 END) AS amount_try
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1 AND t.type = 'expense'
		  AND t.transaction_date >= $2 AND t.transaction_date < $3
		GROUP BY c.id, c.name, c.color_hex
		ORDER BY amount_try DESC
	`
	rows, err := r.db.Query(ctx, q, userID, monthStart, monthEnd, usdRate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []CategoryBreakdown{}
	for rows.Next() {
		var c CategoryBreakdown
		if err := rows.Scan(&c.CategoryID, &c.Name, &c.ColorHex, &c.AmountTRY); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
