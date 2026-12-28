package transactions

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/asof"
	"finans-app-backend/internal/models"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrTransactionNotFound = apperr.Define("transactions.not_found", http.StatusNotFound, "transaction not found", "İşlem bulunamadı.")

var ErrCurrencyMismatch = apperr.Define("transactions.currency_mismatch", http.StatusBadRequest, "currency mismatch: adjust account balance expects the exact account currency", "Para birimi uyuşmuyor; bakiye düzeltmesi hesabın kendi para biriminde olmalı.")

type ListFilter struct {
	Type       string
	CategoryID *uuid.UUID
	Status     string
	From       *time.Time
	To         *time.Time
}

type Repository interface {
	Create(ctx context.Context, t *models.Transaction) error
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.Transaction, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Transaction, error)
	Update(ctx context.Context, t *models.Transaction) error
	UpdateStatus(ctx context.Context, id, userID uuid.UUID, status string) (*models.Transaction, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error

	// AdjustAccountBalance appends a new cash_balances row for accountID equal
	// to the latest known balance plus deltaSigned (positive for income,
	// negative for expense). No-op if there is no existing balance snapshot
	// for the account yet, or if its currency doesn't match — auto-adjusting
	// without a baseline or across currencies would be a guess, not a fact.
	AdjustAccountBalance(ctx context.Context, accountID uuid.UUID, deltaSigned float64, currency, note string) error

	// GetAccountCurrency returns the currency code of the given account.
	GetAccountCurrency(ctx context.Context, accountID uuid.UUID) (string, error)
}

type transactionRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &transactionRepository{db: db}
}

const selectColumns = `id, user_id, type, transfer_direction, category_id, account_id, amount, currency,
	transaction_date, status, is_recurring, recurring_rule_id, note, entered_at, updated_at`

func scanTransaction(row pgx.Row) (*models.Transaction, error) {
	var t models.Transaction
	err := row.Scan(
		&t.ID, &t.UserID, &t.Type, &t.TransferDirection, &t.CategoryID, &t.AccountID, &t.Amount, &t.Currency,
		&t.TransactionDate, &t.Status, &t.IsRecurring, &t.RecurringRuleID, &t.Note, &t.EnteredAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTransactionNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *transactionRepository) Create(ctx context.Context, t *models.Transaction) error {
	q := `INSERT INTO transactions (id, user_id, type, category_id, account_id, amount, currency,
		transaction_date, status, is_recurring, recurring_rule_id, note, transfer_direction)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	      RETURNING entered_at, updated_at`
	return r.db.QueryRow(ctx, q,
		t.ID, t.UserID, t.Type, t.CategoryID, t.AccountID, t.Amount, t.Currency,
		t.TransactionDate, t.Status, t.IsRecurring, t.RecurringRuleID, t.Note, t.TransferDirection,
	).Scan(&t.EnteredAt, &t.UpdatedAt)
}

func (r *transactionRepository) List(ctx context.Context, userID uuid.UUID, f ListFilter) ([]models.Transaction, error) {
	q := `SELECT ` + selectColumns + ` FROM transactions WHERE user_id = $1`
	args := []any{userID}

	if f.Type != "" {
		args = append(args, f.Type)
		q += fmt.Sprintf(" AND type = $%d", len(args))
	}
	if f.CategoryID != nil {
		args = append(args, *f.CategoryID)
		q += fmt.Sprintf(" AND category_id = $%d", len(args))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		q += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if f.From != nil {
		args = append(args, *f.From)
		q += fmt.Sprintf(" AND transaction_date >= $%d", len(args))
	}
	if f.To != nil {
		args = append(args, *f.To)
		q += fmt.Sprintf(" AND transaction_date <= $%d", len(args))
	}
	q += ` ORDER BY transaction_date DESC, entered_at DESC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Transaction{}
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(
			&t.ID, &t.UserID, &t.Type, &t.TransferDirection, &t.CategoryID, &t.AccountID, &t.Amount, &t.Currency,
			&t.TransactionDate, &t.Status, &t.IsRecurring, &t.RecurringRuleID, &t.Note, &t.EnteredAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *transactionRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Transaction, error) {
	q := `SELECT ` + selectColumns + ` FROM transactions WHERE id = $1 AND user_id = $2`
	return scanTransaction(r.db.QueryRow(ctx, q, id, userID))
}

func (r *transactionRepository) Update(ctx context.Context, t *models.Transaction) error {
	q := `UPDATE transactions SET type=$1, category_id=$2, account_id=$3, amount=$4, currency=$5,
	      transaction_date=$6, status=$7, note=$8, transfer_direction=$11
	      WHERE id=$9 AND user_id=$10 RETURNING updated_at`
	err := r.db.QueryRow(ctx, q, t.Type, t.CategoryID, t.AccountID, t.Amount, t.Currency,
		t.TransactionDate, t.Status, t.Note, t.ID, t.UserID, t.TransferDirection).Scan(&t.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTransactionNotFound
		}
		return err
	}
	return nil
}

func (r *transactionRepository) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status string) (*models.Transaction, error) {
	q := `UPDATE transactions SET status = $1 WHERE id = $2 AND user_id = $3
	      RETURNING ` + selectColumns
	return scanTransaction(r.db.QueryRow(ctx, q, status, id, userID))
}

func (r *transactionRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	q := `DELETE FROM transactions WHERE id = $1 AND user_id = $2`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrTransactionNotFound
	}
	return nil
}

func (r *transactionRepository) AdjustAccountBalance(ctx context.Context, accountID uuid.UUID, deltaSigned float64, currency, note string) error {
	var latestBalance float64
	var latestCurrency string
	err := r.db.QueryRow(ctx, `
		SELECT balance, currency FROM cash_balances
		WHERE account_id = $1
		ORDER BY balance_date DESC, entered_at DESC LIMIT 1
	`, accountID).Scan(&latestBalance, &latestCurrency)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	if latestCurrency != currency {
		return ErrCurrencyMismatch
	}

	_, err = r.db.Exec(ctx, `
		INSERT INTO cash_balances (id, account_id, balance, currency, balance_date, note)
		VALUES ($1, $2, $3, $4, COALESCE($6::date, CURRENT_DATE), $5)
	`, uuid.New(), accountID, latestBalance+deltaSigned, currency, note, asof.Date(ctx))
	return err
}

func (r *transactionRepository) GetAccountCurrency(ctx context.Context, accountID uuid.UUID) (string, error) {
	var currency string
	err := r.db.QueryRow(ctx, "SELECT currency FROM accounts WHERE id = $1", accountID).Scan(&currency)
	if err != nil {
		return "", err
	}
	return currency, nil
}
