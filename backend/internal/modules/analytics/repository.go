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
	PortfolioHistory(ctx context.Context, userID uuid.UUID, from, toInclusive time.Time) ([]portfolioHistoryRow, error)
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

// PortfolioHistory forward-fills, for every day between from and toInclusive,
// each active investment's latest known TRY value plus that day's cash and
// debt totals — computed directly from the append-only ledgers
// (investment_values, cash_balances, credit_card_balances, debts, exchange_rates)
// rather than from net_worth_snapshots (which is only populated monthly/
// on-demand and can't answer arbitrary historical dates). Returns one flat
// row per (day, investment); the service groups these by day.
func (r *analyticsRepository) PortfolioHistory(ctx context.Context, userID uuid.UUID, from, toInclusive time.Time) ([]portfolioHistoryRow, error) {
	q := `
		WITH days AS (
			SELECT generate_series($2::date, $3::date, interval '1 day')::date AS day
		),
		active_investments AS (
			SELECT i.id, i.name, i.currency, i.symbol_code, it.color_hex
			FROM investments i
			JOIN investment_types it ON it.id = i.investment_type_id
			WHERE i.user_id = $1 AND i.is_active = TRUE
		),
		active_accounts AS (
			SELECT a.id FROM accounts a WHERE a.user_id = $1 AND a.is_active = TRUE
		),
		active_cards AS (
			SELECT c.id FROM credit_cards c WHERE c.user_id = $1 AND c.is_active = TRUE
		),
		rate_per_day AS (
			SELECT d.day,
				(SELECT er.rate FROM exchange_rates er
				 WHERE er.currency_pair = 'USDTRY' AND er.effective_date <= d.day
				 ORDER BY er.effective_date DESC, er.entered_at DESC LIMIT 1) AS usd_rate
			FROM days d
		),
		inv_per_day AS (
			SELECT d.day, ai.id AS investment_id, ai.name, ai.color_hex,
				CASE
					WHEN latest.value IS NULL THEN NULL
					WHEN ai.symbol_code IS NOT NULL THEN latest.value
					WHEN ai.currency = 'TRY' THEN latest.value
					WHEN rpd.usd_rate IS NOT NULL THEN latest.value * rpd.usd_rate
					ELSE NULL
				END AS value_try,
				(ai.currency = 'USD' AND ai.symbol_code IS NULL
					AND latest.value IS NOT NULL AND rpd.usd_rate IS NULL) AS rate_missing
			FROM days d
			CROSS JOIN active_investments ai
			JOIN rate_per_day rpd ON rpd.day = d.day
			LEFT JOIN LATERAL (
				SELECT iv.value FROM investment_values iv
				WHERE iv.investment_id = ai.id AND iv.value_date <= d.day
				ORDER BY iv.value_date DESC, iv.entered_at DESC LIMIT 1
			) latest ON true
		),
		cash_per_day AS (
			SELECT d.day,
				COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance
								  WHEN rpd.usd_rate IS NOT NULL THEN latest.balance * rpd.usd_rate
								  ELSE 0 END), 0) AS cash_try,
				bool_or(latest.currency = 'USD' AND latest.balance IS NOT NULL AND rpd.usd_rate IS NULL) AS rate_missing
			FROM days d
			JOIN rate_per_day rpd ON rpd.day = d.day
			CROSS JOIN active_accounts aa
			LEFT JOIN LATERAL (
				SELECT cb.balance, cb.currency FROM cash_balances cb
				WHERE cb.account_id = aa.id AND cb.balance_date <= d.day
				ORDER BY cb.balance_date DESC, cb.entered_at DESC LIMIT 1
			) latest ON true
			GROUP BY d.day
		),
		debt_per_day AS (
			SELECT d.day,
				COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance
								  WHEN rpd.usd_rate IS NOT NULL THEN latest.balance * rpd.usd_rate
								  ELSE 0 END), 0) AS debt_try,
				bool_or(latest.currency = 'USD' AND latest.balance IS NOT NULL AND rpd.usd_rate IS NULL) AS rate_missing
			FROM days d
			JOIN rate_per_day rpd ON rpd.day = d.day
			CROSS JOIN active_cards ac
			LEFT JOIN LATERAL (
				SELECT ccb.balance, ccb.currency FROM credit_card_balances ccb
				WHERE ccb.credit_card_id = ac.id AND ccb.snapshot_date <= d.day
				ORDER BY ccb.snapshot_date DESC, ccb.entered_at DESC LIMIT 1
			) latest ON true
			GROUP BY d.day
		),
		-- Genel borçlar (debts) geçmiş tutmaz: güncel bakiye, oluşturulduğu
		-- günden itibaren her güne yansıtılır.
		general_debt_per_day AS (
			SELECT d.day,
				COALESCE(SUM(CASE WHEN db.currency = 'TRY' THEN db.balance
								  WHEN rpd.usd_rate IS NOT NULL THEN db.balance * rpd.usd_rate
								  ELSE 0 END), 0) AS debt_try,
				bool_or(db.currency = 'USD' AND rpd.usd_rate IS NULL) AS rate_missing
			FROM days d
			JOIN rate_per_day rpd ON rpd.day = d.day
			JOIN debts db ON db.user_id = $1 AND db.is_active = TRUE AND db.created_at::date <= d.day
			GROUP BY d.day
		)
		SELECT
			to_char(d.day, 'YYYY-MM-DD') AS day,
			ipd.investment_id, ipd.name, ipd.color_hex, ipd.value_try,
			COALESCE(cpd.cash_try, 0), COALESCE(dpd.debt_try, 0) + COALESCE(gdpd.debt_try, 0),
			COALESCE(ipd.rate_missing, false) OR COALESCE(cpd.rate_missing, false) OR COALESCE(dpd.rate_missing, false)
				OR COALESCE(gdpd.rate_missing, false)
		FROM days d
		LEFT JOIN inv_per_day ipd ON ipd.day = d.day
		LEFT JOIN cash_per_day cpd ON cpd.day = d.day
		LEFT JOIN debt_per_day dpd ON dpd.day = d.day
		LEFT JOIN general_debt_per_day gdpd ON gdpd.day = d.day
		ORDER BY d.day, ipd.name
	`
	rows, err := r.db.Query(ctx, q, userID, from, toInclusive)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []portfolioHistoryRow{}
	for rows.Next() {
		var row portfolioHistoryRow
		if err := rows.Scan(&row.Day, &row.InvestmentID, &row.Name, &row.ColorHex, &row.ValueTRY,
			&row.CashTRY, &row.DebtTRY, &row.MissingUsdRate); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}
