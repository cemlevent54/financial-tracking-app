package creditcards

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrCreditCardNotFound        = apperr.Define("creditcards.not_found", http.StatusNotFound, "credit card not found", "Kredi kartı bulunamadı.")
	ErrCreditCardBalanceNotFound = apperr.Define("creditcards.balance_not_found", http.StatusNotFound, "credit card balance not found", "Kart ekstresi bulunamadı.")
)

type Repository interface {
	Create(ctx context.Context, c *models.CreditCard) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.CreditCard, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.CreditCard, error)
	Update(ctx context.Context, c *models.CreditCard) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error

	CreateBalance(ctx context.Context, b *models.CreditCardBalance) error
	ListBalances(ctx context.Context, creditCardID uuid.UUID) ([]models.CreditCardBalance, error)
	UpdateBalanceStatus(ctx context.Context, balanceID, creditCardID uuid.UUID, status string) (*models.CreditCardBalance, error)
}

// Kartlar liabilities tablosunda kind='card' satırlarıdır; buradaki her sorgu
// kind ile sınırlıdır, böylece bir borç ID'sine /credit-cards'tan erişilemez.
type creditCardRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &creditCardRepository{db: db}
}

func (r *creditCardRepository) Create(ctx context.Context, c *models.CreditCard) error {
	q := `INSERT INTO liabilities (id, user_id, kind, name, lender, statement_day, due_day, is_active)
	      VALUES ($1,$2,'card',$3,$4,$5,$6,$7) RETURNING created_at`
	return r.db.QueryRow(ctx, q, c.ID, c.UserID, c.Name, c.BankName, c.StatementDay, c.DueDay, c.IsActive).
		Scan(&c.CreatedAt)
}

func (r *creditCardRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.CreditCard, error) {
	q := `SELECT id, user_id, name, lender, statement_day, due_day, is_active, created_at
	      FROM liabilities WHERE kind = 'card' AND user_id = $1 AND is_active = TRUE ORDER BY name ASC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.CreditCard{}
	for rows.Next() {
		var c models.CreditCard
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.BankName, &c.StatementDay, &c.DueDay, &c.IsActive, &c.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

func (r *creditCardRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.CreditCard, error) {
	q := `SELECT id, user_id, name, lender, statement_day, due_day, is_active, created_at
	      FROM liabilities WHERE kind = 'card' AND id = $1 AND user_id = $2`
	var c models.CreditCard
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&c.ID, &c.UserID, &c.Name, &c.BankName, &c.StatementDay, &c.DueDay, &c.IsActive, &c.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCreditCardNotFound
		}
		return nil, err
	}
	return &c, nil
}

func (r *creditCardRepository) Update(ctx context.Context, c *models.CreditCard) error {
	q := `UPDATE liabilities SET name=$1, lender=$2, statement_day=$3, due_day=$4
	      WHERE kind = 'card' AND id=$5 AND user_id=$6`
	cmd, err := r.db.Exec(ctx, q, c.Name, c.BankName, c.StatementDay, c.DueDay, c.ID, c.UserID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrCreditCardNotFound
	}
	return nil
}

func (r *creditCardRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE liabilities SET is_active = FALSE WHERE kind = 'card' AND id = $1 AND user_id = $2 AND is_active = TRUE`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrCreditCardNotFound
	}
	return nil
}

func (r *creditCardRepository) CreateBalance(ctx context.Context, b *models.CreditCardBalance) error {
	q := `INSERT INTO liability_balances (id, liability_id, balance, currency, snapshot_date, due_date, status, note)
	      VALUES ($1,(SELECT id FROM liabilities WHERE id = $2 AND kind = 'card'),$3,$4,$5,$6,$7,$8) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, b.ID, b.CreditCardID, b.Balance, b.Currency, b.SnapshotDate, b.DueDate, b.Status, b.Note).
		Scan(&b.EnteredAt)
}

func (r *creditCardRepository) ListBalances(ctx context.Context, creditCardID uuid.UUID) ([]models.CreditCardBalance, error) {
	q := `SELECT id, liability_id, balance, currency, snapshot_date, due_date, status, note, entered_at
	      FROM liability_balances
	      WHERE liability_id = (SELECT id FROM liabilities WHERE id = $1 AND kind = 'card')
	      ORDER BY snapshot_date DESC, entered_at DESC`
	rows, err := r.db.Query(ctx, q, creditCardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.CreditCardBalance{}
	for rows.Next() {
		var b models.CreditCardBalance
		if err := rows.Scan(&b.ID, &b.CreditCardID, &b.Balance, &b.Currency, &b.SnapshotDate, &b.DueDate, &b.Status, &b.Note, &b.EnteredAt); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

func (r *creditCardRepository) UpdateBalanceStatus(ctx context.Context, balanceID, creditCardID uuid.UUID, status string) (*models.CreditCardBalance, error) {
	q := `UPDATE liability_balances SET status = $1
	      WHERE id = $2 AND liability_id = (SELECT id FROM liabilities WHERE id = $3 AND kind = 'card')
	      RETURNING id, liability_id, balance, currency, snapshot_date, due_date, status, note, entered_at`
	var b models.CreditCardBalance
	err := r.db.QueryRow(ctx, q, status, balanceID, creditCardID).Scan(
		&b.ID, &b.CreditCardID, &b.Balance, &b.Currency, &b.SnapshotDate, &b.DueDate, &b.Status, &b.Note, &b.EnteredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCreditCardBalanceNotFound
		}
		return nil, err
	}
	return &b, nil
}
