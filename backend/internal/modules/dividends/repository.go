package dividends

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrDividendNotFound   = apperr.Define("dividends.not_found", http.StatusNotFound, "dividend not found", "Temettü bulunamadı.")
	ErrInvestmentNotFound = apperr.Define("dividends.investment_not_found", http.StatusNotFound, "investment not found", "Yatırım bulunamadı.")
	ErrAccountNotFound    = apperr.Define("dividends.account_not_found", http.StatusNotFound, "account not found", "Nakit hesap bulunamadı.")
)

// dividendCategoryName is the income category auto-created for dividend cash entries.
const dividendCategoryName = "Temettü"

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
	// GetOwned returns the dividend only if its investment belongs to userID.
	GetOwned(ctx context.Context, id, userID uuid.UUID) (*models.Dividend, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	// SetTransaction links (or with nil, unlinks) the cash income transaction.
	SetTransaction(ctx context.Context, id uuid.UUID, transactionID *uuid.UUID) error
	// AccountOwned verifies the cash account belongs to userID and is active.
	AccountOwned(ctx context.Context, accountID, userID uuid.UUID) error
	// DividendCategory returns the user's "Temettü" income category, creating it if missing.
	DividendCategory(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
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
	// transaction_id kasaya yansıtma sırasında SetTransaction ile bağlanır.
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
	q := `SELECT ` + dividendColumns + `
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
		d, err := scanDividend(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *d)
	}
	return list, rows.Err()
}

const dividendColumns = `d.id, d.investment_id, d.amount, d.per_share, d.currency, d.payment_date, d.ex_date,
	d.source, d.note, d.transaction_id, d.created_at, i.name, i.symbol_code`

func scanDividend(row pgx.Row) (*models.Dividend, error) {
	var d models.Dividend
	if err := row.Scan(&d.ID, &d.InvestmentID, &d.Amount, &d.PerShare, &d.Currency, &d.PaymentDate, &d.ExDate,
		&d.Source, &d.Note, &d.TransactionID, &d.CreatedAt, &d.InvestmentName, &d.SymbolCode); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDividendNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *dividendRepository) GetOwned(ctx context.Context, id, userID uuid.UUID) (*models.Dividend, error) {
	return scanDividend(r.db.QueryRow(ctx, `
		SELECT `+dividendColumns+`
		FROM dividends d JOIN investments i ON i.id = d.investment_id
		WHERE d.id = $1 AND i.user_id = $2`, id, userID))
}

func (r *dividendRepository) SetTransaction(ctx context.Context, id uuid.UUID, transactionID *uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE dividends SET transaction_id = $2 WHERE id = $1`, id, transactionID)
	return err
}

func (r *dividendRepository) AccountOwned(ctx context.Context, accountID, userID uuid.UUID) error {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT TRUE FROM accounts WHERE id = $1 AND user_id = $2 AND is_active = TRUE`,
		accountID, userID).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrAccountNotFound
	}
	return err
}

func (r *dividendRepository) DividendCategory(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		SELECT id FROM categories
		WHERE user_id = $1 AND type = 'income' AND is_active = TRUE AND LOWER(name) = LOWER($2)
		ORDER BY created_at LIMIT 1`, userID, dividendCategoryName).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	id = uuid.New()
	_, err = r.db.Exec(ctx, `
		INSERT INTO categories (id, user_id, name, type, color_hex) VALUES ($1, $2, $3, 'income', '#0EA5E9')`,
		id, userID, dividendCategoryName)
	return id, err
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
