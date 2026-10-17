package accounts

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

var ErrAccountNotFound = apperr.Define("accounts.not_found", http.StatusNotFound, "account not found", "Hesap bulunamadı.")

type Repository interface {
	Create(ctx context.Context, a *models.Account) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Account, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Account, error)
	Update(ctx context.Context, a *models.Account) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error

	CreateBalance(ctx context.Context, b *models.CashBalance) error
	ListBalances(ctx context.Context, accountID uuid.UUID) ([]models.CashBalance, error)
}

type accountRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, a *models.Account) error {
	q := `INSERT INTO accounts (id, user_id, name, account_type, currency, is_active)
	      VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`
	return r.db.QueryRow(ctx, q, a.ID, a.UserID, a.Name, a.AccountType, a.Currency, a.IsActive).
		Scan(&a.CreatedAt)
}

func (r *accountRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Account, error) {
	q := `SELECT id, user_id, name, account_type, currency, is_active, created_at
	      FROM accounts WHERE user_id = $1 AND is_active = TRUE ORDER BY name ASC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Account{}
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Name, &a.AccountType, &a.Currency, &a.IsActive, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *accountRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Account, error) {
	q := `SELECT id, user_id, name, account_type, currency, is_active, created_at
	      FROM accounts WHERE id = $1 AND user_id = $2`
	var a models.Account
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&a.ID, &a.UserID, &a.Name, &a.AccountType, &a.Currency, &a.IsActive, &a.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return &a, nil
}

func (r *accountRepository) Update(ctx context.Context, a *models.Account) error {
	q := `UPDATE accounts SET name = $1, account_type = $2, currency = $3
	      WHERE id = $4 AND user_id = $5`
	cmd, err := r.db.Exec(ctx, q, a.Name, a.AccountType, a.Currency, a.ID, a.UserID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}

func (r *accountRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE accounts SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}

func (r *accountRepository) CreateBalance(ctx context.Context, b *models.CashBalance) error {
	q := `INSERT INTO cash_balances (id, account_id, balance, currency, balance_date, note)
	      VALUES ($1, $2, $3, $4, $5, $6) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, b.ID, b.AccountID, b.Balance, b.Currency, b.BalanceDate, b.Note).
		Scan(&b.EnteredAt)
}

func (r *accountRepository) ListBalances(ctx context.Context, accountID uuid.UUID) ([]models.CashBalance, error) {
	q := `SELECT id, account_id, balance, currency, balance_date, entered_at, note
	      FROM cash_balances WHERE account_id = $1 ORDER BY balance_date DESC, entered_at DESC`
	rows, err := r.db.Query(ctx, q, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.CashBalance{}
	for rows.Next() {
		var b models.CashBalance
		if err := rows.Scan(&b.ID, &b.AccountID, &b.Balance, &b.Currency, &b.BalanceDate, &b.EnteredAt, &b.Note); err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}
