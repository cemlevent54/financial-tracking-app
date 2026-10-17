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

type creditCardRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &creditCardRepository{db: db}
}

func (r *creditCardRepository) Create(ctx context.Context, c *models.CreditCard) error {
	q := `INSERT INTO credit_cards (id, user_id, name, bank_name, statement_day, due_day, is_active)
	      VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING created_at`
	return r.db.QueryRow(ctx, q, c.ID, c.UserID, c.Name, c.BankName, c.StatementDay, c.DueDay, c.IsActive).
		Scan(&c.CreatedAt)
}

func (r *creditCardRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.CreditCard, error) {
	q := `SELECT id, user_id, name, bank_name, statement_day, due_day, is_active, created_at
	      FROM credit_cards WHERE user_id = $1 AND is_active = TRUE ORDER BY name ASC`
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
	q := `SELECT id, user_id, name, bank_name, statement_day, due_day, is_active, created_at
	      FROM credit_cards WHERE id = $1 AND user_id = $2`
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
	q := `UPDATE credit_cards SET name=$1, bank_name=$2, statement_day=$3, due_day=$4
	      WHERE id=$5 AND user_id=$6`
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
	q := `UPDATE credit_cards SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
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
	q := `INSERT INTO credit_card_balances (id, credit_card_id, balance, currency, snapshot_date, due_date, status, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, b.ID, b.CreditCardID, b.Balance, b.Currency, b.SnapshotDate, b.DueDate, b.Status, b.Note).
		Scan(&b.EnteredAt)
}

func (r *creditCardRepository) ListBalances(ctx context.Context, creditCardID uuid.UUID) ([]models.CreditCardBalance, error) {
	q := `SELECT id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at
	      FROM credit_card_balances WHERE credit_card_id = $1 ORDER BY snapshot_date DESC, entered_at DESC`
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
	q := `UPDATE credit_card_balances SET status = $1 WHERE id = $2 AND credit_card_id = $3
	      RETURNING id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at`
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
