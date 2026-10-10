package dividends

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDividendNotFound   = errors.New("dividend not found")
	ErrInvestmentNotFound = errors.New("investment not found")
)

// USHolding is a US-listed stock investment eligible for automatic dividend sync.
type USHolding struct {
	InvestmentID uuid.UUID
	UserID       uuid.UUID
	Symbol       string
}

type Repository interface {
	Create(ctx context.Context, d *models.Dividend) error
	// UpsertAuto inserts a finnhub dividend unless one already exists for the
	// same investment + ex-date. Returns true if a row was inserted.
	UpsertAuto(ctx context.Context, d *models.Dividend) (bool, error)
	ListByUser(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	// InvestmentOwned verifies investmentID belongs to userID and returns its currency.
	InvestmentOwned(ctx context.Context, investmentID, userID uuid.UUID) (string, error)
	// ListUSHoldings returns active US 'hisse' investments (optionally for one user).
	ListUSHoldings(ctx context.Context, userID *uuid.UUID) ([]USHolding, error)
	// QuantityAt returns the held quantity on the given date (sum of unit transactions up to it).
	QuantityAt(ctx context.Context, investmentID uuid.UUID, at time.Time) (float64, error)
}

type dividendRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &dividendRepository{db: db}
}

func (r *dividendRepository) Create(ctx context.Context, d *models.Dividend) error {
	q := `INSERT INTO dividends (id, investment_id, amount, per_share, currency, payment_date, ex_date, source, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING created_at`
	return r.db.QueryRow(ctx, q, d.ID, d.InvestmentID, d.Amount, d.PerShare, d.Currency, d.PaymentDate,
		d.ExDate, d.Source, d.Note).Scan(&d.CreatedAt)
}

func (r *dividendRepository) UpsertAuto(ctx context.Context, d *models.Dividend) (bool, error) {
	q := `INSERT INTO dividends (id, investment_id, amount, per_share, currency, payment_date, ex_date, source, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,'finnhub',$8)
	      ON CONFLICT (investment_id, ex_date) WHERE source = 'finnhub' DO NOTHING`
	cmd, err := r.db.Exec(ctx, q, d.ID, d.InvestmentID, d.Amount, d.PerShare, d.Currency, d.PaymentDate, d.ExDate, d.Note)
	if err != nil {
		return false, err
	}
	return cmd.RowsAffected() > 0, nil
}

func (r *dividendRepository) ListByUser(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error) {
	q := `SELECT d.id, d.investment_id, d.amount, d.per_share, d.currency, d.payment_date, d.ex_date,
	             d.source, d.note, d.created_at, i.name, i.symbol_code
	      FROM dividends d
	      JOIN investments i ON i.id = d.investment_id
	      WHERE i.user_id = $1`
	args := []any{userID}
	if from != nil {
		args = append(args, *from)
		q += fmt.Sprintf(" AND d.payment_date >= $%d", len(args))
	}
	if to != nil {
		args = append(args, *to)
		q += fmt.Sprintf(" AND d.payment_date < $%d", len(args))
	}
	q += ` ORDER BY d.payment_date DESC, d.created_at DESC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Dividend{}
	for rows.Next() {
		var d models.Dividend
		if err := rows.Scan(&d.ID, &d.InvestmentID, &d.Amount, &d.PerShare, &d.Currency, &d.PaymentDate, &d.ExDate,
			&d.Source, &d.Note, &d.CreatedAt, &d.InvestmentName, &d.SymbolCode); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

func (r *dividendRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `
		DELETE FROM dividends d USING investments i
		WHERE d.id = $1 AND i.id = d.investment_id AND i.user_id = $2
	`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrDividendNotFound
	}
	return nil
}

func (r *dividendRepository) InvestmentOwned(ctx context.Context, investmentID, userID uuid.UUID) (string, error) {
	var currency string
	err := r.db.QueryRow(ctx, `SELECT currency FROM investments WHERE id = $1 AND user_id = $2 AND is_active = TRUE`,
		investmentID, userID).Scan(&currency)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrInvestmentNotFound
	}
	return currency, err
}

func (r *dividendRepository) ListUSHoldings(ctx context.Context, userID *uuid.UUID) ([]USHolding, error) {
	q := `SELECT i.id, i.user_id, i.symbol_code
	      FROM investments i
	      JOIN investment_types it ON it.id = i.investment_type_id
	      WHERE i.is_active = TRUE AND i.symbol_code IS NOT NULL AND i.instrument_market = 'US'
	        AND LOWER(it.name) LIKE '%hisse%'`
	args := []any{}
	if userID != nil {
		args = append(args, *userID)
		q += ` AND i.user_id = $1`
	}
	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []USHolding
	for rows.Next() {
		var h USHolding
		if err := rows.Scan(&h.InvestmentID, &h.UserID, &h.Symbol); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

func (r *dividendRepository) QuantityAt(ctx context.Context, investmentID uuid.UUID, at time.Time) (float64, error) {
	var q float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(quantity_delta), 0) FROM investment_unit_transactions
		WHERE investment_id = $1 AND transaction_date <= $2
	`, investmentID, at).Scan(&q)
	return q, err
}
