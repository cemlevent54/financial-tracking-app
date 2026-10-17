package recurringrules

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

var ErrRecurringRuleNotFound = apperr.Define("recurringrules.not_found", http.StatusNotFound, "recurring rule not found", "Tekrarlayan kural bulunamadı.")

type Repository interface {
	Create(ctx context.Context, rr *models.RecurringRule) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.RecurringRule, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.RecurringRule, error)
	Update(ctx context.Context, rr *models.RecurringRule) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

type recurringRuleRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &recurringRuleRepository{db: db}
}

const selectColumns = `id, user_id, type, category_id, account_id, amount, currency, frequency,
	day_of_month, start_date, end_date, is_active, note, created_at`

func (r *recurringRuleRepository) Create(ctx context.Context, rr *models.RecurringRule) error {
	q := `INSERT INTO recurring_rules (id, user_id, type, category_id, account_id, amount, currency,
		frequency, day_of_month, start_date, end_date, is_active, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
	      RETURNING created_at`
	return r.db.QueryRow(ctx, q,
		rr.ID, rr.UserID, rr.Type, rr.CategoryID, rr.AccountID, rr.Amount, rr.Currency,
		rr.Frequency, rr.DayOfMonth, rr.StartDate, rr.EndDate, rr.IsActive, rr.Note,
	).Scan(&rr.CreatedAt)
}

func (r *recurringRuleRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.RecurringRule, error) {
	q := `SELECT ` + selectColumns + ` FROM recurring_rules WHERE user_id = $1 AND is_active = TRUE ORDER BY start_date DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.RecurringRule{}
	for rows.Next() {
		var rr models.RecurringRule
		if err := rows.Scan(&rr.ID, &rr.UserID, &rr.Type, &rr.CategoryID, &rr.AccountID, &rr.Amount, &rr.Currency,
			&rr.Frequency, &rr.DayOfMonth, &rr.StartDate, &rr.EndDate, &rr.IsActive, &rr.Note, &rr.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, rr)
	}
	return list, rows.Err()
}

func (r *recurringRuleRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.RecurringRule, error) {
	q := `SELECT ` + selectColumns + ` FROM recurring_rules WHERE id = $1 AND user_id = $2`
	var rr models.RecurringRule
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&rr.ID, &rr.UserID, &rr.Type, &rr.CategoryID, &rr.AccountID, &rr.Amount, &rr.Currency,
		&rr.Frequency, &rr.DayOfMonth, &rr.StartDate, &rr.EndDate, &rr.IsActive, &rr.Note, &rr.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRecurringRuleNotFound
		}
		return nil, err
	}
	return &rr, nil
}

func (r *recurringRuleRepository) Update(ctx context.Context, rr *models.RecurringRule) error {
	q := `UPDATE recurring_rules SET type=$1, category_id=$2, account_id=$3, amount=$4, currency=$5,
	      frequency=$6, day_of_month=$7, start_date=$8, end_date=$9, note=$10
	      WHERE id=$11 AND user_id=$12`
	cmd, err := r.db.Exec(ctx, q, rr.Type, rr.CategoryID, rr.AccountID, rr.Amount, rr.Currency,
		rr.Frequency, rr.DayOfMonth, rr.StartDate, rr.EndDate, rr.Note, rr.ID, rr.UserID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrRecurringRuleNotFound
	}
	return nil
}

func (r *recurringRuleRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE recurring_rules SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrRecurringRuleNotFound
	}
	return nil
}
