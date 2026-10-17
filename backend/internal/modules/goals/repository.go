package goals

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

var ErrGoalNotFound = apperr.Define("goals.not_found", http.StatusNotFound, "financial goal not found", "Finansal hedef bulunamadı.")

type Repository interface {
	Create(ctx context.Context, g *models.FinancialGoal) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.FinancialGoal, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.FinancialGoal, error)
	Update(ctx context.Context, g *models.FinancialGoal) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

type goalRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &goalRepository{db: db}
}

const selectColumns = `id, user_id, name, target_amount, current_amount, tracking_mode, currency,
	target_date, note, is_active, created_at, updated_at`

func scanGoal(row pgx.Row) (*models.FinancialGoal, error) {
	var g models.FinancialGoal
	if err := row.Scan(&g.ID, &g.UserID, &g.Name, &g.TargetAmount, &g.CurrentAmount, &g.TrackingMode,
		&g.Currency, &g.TargetDate, &g.Note, &g.IsActive, &g.CreatedAt, &g.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGoalNotFound
		}
		return nil, err
	}
	return &g, nil
}

func (r *goalRepository) Create(ctx context.Context, g *models.FinancialGoal) error {
	q := `INSERT INTO financial_goals (id, user_id, name, target_amount, current_amount, tracking_mode, currency, target_date, note, is_active)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	      RETURNING created_at, updated_at`
	return r.db.QueryRow(ctx, q, g.ID, g.UserID, g.Name, g.TargetAmount, g.CurrentAmount, g.TrackingMode,
		g.Currency, g.TargetDate, g.Note, g.IsActive).Scan(&g.CreatedAt, &g.UpdatedAt)
}

func (r *goalRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.FinancialGoal, error) {
	q := `SELECT ` + selectColumns + ` FROM financial_goals
	      WHERE user_id = $1 AND is_active = TRUE
	      ORDER BY target_date NULLS LAST, created_at`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.FinancialGoal{}
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *g)
	}
	return list, rows.Err()
}

func (r *goalRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.FinancialGoal, error) {
	q := `SELECT ` + selectColumns + ` FROM financial_goals WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	return scanGoal(r.db.QueryRow(ctx, q, id, userID))
}

func (r *goalRepository) Update(ctx context.Context, g *models.FinancialGoal) error {
	q := `UPDATE financial_goals
	      SET name=$1, target_amount=$2, current_amount=$3, tracking_mode=$4, currency=$5, target_date=$6, note=$7
	      WHERE id=$8 AND user_id=$9 AND is_active = TRUE
	      RETURNING is_active, created_at, updated_at`
	err := r.db.QueryRow(ctx, q, g.Name, g.TargetAmount, g.CurrentAmount, g.TrackingMode, g.Currency,
		g.TargetDate, g.Note, g.ID, g.UserID).Scan(&g.IsActive, &g.CreatedAt, &g.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrGoalNotFound
	}
	return err
}

func (r *goalRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `UPDATE financial_goals SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrGoalNotFound
	}
	return nil
}
