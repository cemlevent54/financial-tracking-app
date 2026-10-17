package debts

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

var ErrDebtNotFound = apperr.Define("debts.not_found", http.StatusNotFound, "debt not found", "Borç bulunamadı.")

type Repository interface {
	Create(ctx context.Context, d *models.Debt) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Debt, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error)
	Update(ctx context.Context, d *models.Debt) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

type debtRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &debtRepository{db: db}
}

const selectColumns = `id, user_id, name, debt_type, balance, currency, lender, due_date, note, is_active, created_at, updated_at`

func scanDebt(row pgx.Row) (*models.Debt, error) {
	var d models.Debt
	if err := row.Scan(&d.ID, &d.UserID, &d.Name, &d.DebtType, &d.Balance, &d.Currency, &d.Lender,
		&d.DueDate, &d.Note, &d.IsActive, &d.CreatedAt, &d.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDebtNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *debtRepository) Create(ctx context.Context, d *models.Debt) error {
	q := `INSERT INTO debts (id, user_id, name, debt_type, balance, currency, lender, due_date, note, is_active)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	      RETURNING created_at, updated_at`
	return r.db.QueryRow(ctx, q, d.ID, d.UserID, d.Name, d.DebtType, d.Balance, d.Currency, d.Lender,
		d.DueDate, d.Note, d.IsActive).Scan(&d.CreatedAt, &d.UpdatedAt)
}

func (r *debtRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Debt, error) {
	q := `SELECT ` + selectColumns + ` FROM debts WHERE user_id = $1 AND is_active = TRUE ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Debt{}
	for rows.Next() {
		d, err := scanDebt(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *d)
	}
	return list, rows.Err()
}

func (r *debtRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error) {
	q := `SELECT ` + selectColumns + ` FROM debts WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	return scanDebt(r.db.QueryRow(ctx, q, id, userID))
}

func (r *debtRepository) Update(ctx context.Context, d *models.Debt) error {
	q := `UPDATE debts SET name=$1, debt_type=$2, balance=$3, currency=$4, lender=$5, due_date=$6, note=$7
	      WHERE id=$8 AND user_id=$9 AND is_active = TRUE
	      RETURNING is_active, created_at, updated_at`
	err := r.db.QueryRow(ctx, q, d.Name, d.DebtType, d.Balance, d.Currency, d.Lender, d.DueDate, d.Note,
		d.ID, d.UserID).Scan(&d.IsActive, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrDebtNotFound
	}
	return err
}

func (r *debtRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `UPDATE debts SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrDebtNotFound
	}
	return nil
}
