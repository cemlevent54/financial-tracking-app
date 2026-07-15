package analytics

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	ExpensesByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, groupBy string, usdRate float64) ([]expenseBucketRow, error)
	DailyIncomeExpense(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) ([]DailyFlow, error)
	IncomeByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, usdRate float64) ([]CategoryAmount, error)
}

type analyticsRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &analyticsRepository{db: db}
}

func (r *analyticsRepository) ExpensesByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, groupBy string, usdRate float64) ([]expenseBucketRow, error) {
	q := `
		SELECT to_char(date_trunc($4, t.transaction_date), 'YYYY-MM-DD') AS period,
			c.id, c.name, c.color_hex,
			SUM(CASE WHEN t.currency = 'TRY' THEN t.amount ELSE t.amount * $5 END) AS amount_try
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1 AND t.type = 'expense'
		  AND t.transaction_date >= $2 AND t.transaction_date < $3
		GROUP BY period, c.id, c.name, c.color_hex
		ORDER BY period ASC, amount_try DESC
	`
	rows, err := r.db.Query(ctx, q, userID, from, to, groupBy, usdRate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []expenseBucketRow{}
	for rows.Next() {
		var row expenseBucketRow
		if err := rows.Scan(&row.Period, &row.CategoryID, &row.Name, &row.ColorHex, &row.AmountTRY); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

func (r *analyticsRepository) DailyIncomeExpense(ctx context.Context, userID uuid.UUID, monthStart, monthEnd time.Time, usdRate float64) ([]DailyFlow, error) {
	q := `
		SELECT to_char(t.transaction_date, 'YYYY-MM-DD') AS d,
			COALESCE(SUM(CASE WHEN t.type = 'income' THEN (CASE WHEN t.currency = 'TRY' THEN t.amount ELSE t.amount * $4 END) ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN t.type = 'expense' THEN (CASE WHEN t.currency = 'TRY' THEN t.amount ELSE t.amount * $4 END) ELSE 0 END), 0)
		FROM transactions t
		WHERE t.user_id = $1 AND t.transaction_date >= $2 AND t.transaction_date < $3
		GROUP BY d
		ORDER BY d ASC
	`
	rows, err := r.db.Query(ctx, q, userID, monthStart, monthEnd, usdRate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []DailyFlow{}
	for rows.Next() {
		var d DailyFlow
		if err := rows.Scan(&d.Date, &d.IncomeTRY, &d.ExpenseTRY); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *analyticsRepository) IncomeByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, usdRate float64) ([]CategoryAmount, error) {
	q := `
		SELECT c.id, c.name, c.color_hex,
			SUM(CASE WHEN t.currency = 'TRY' THEN t.amount ELSE t.amount * $4 END) AS amount_try
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1 AND t.type = 'income'
		  AND t.transaction_date >= $2 AND t.transaction_date < $3
		GROUP BY c.id, c.name, c.color_hex
		ORDER BY amount_try DESC
	`
	rows, err := r.db.Query(ctx, q, userID, from, to, usdRate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []CategoryAmount{}
	for rows.Next() {
		var c CategoryAmount
		if err := rows.Scan(&c.CategoryID, &c.Name, &c.ColorHex, &c.AmountTRY); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}
