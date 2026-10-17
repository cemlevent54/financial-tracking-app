package pricealerts

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAlertNotFound = apperr.Define("pricealerts.not_found", http.StatusNotFound, "price alert not found", "Fiyat alarmı bulunamadı.")

type Repository interface {
	Create(ctx context.Context, a *models.PriceAlert) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.PriceAlert, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type alertRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &alertRepository{db: db}
}

func (r *alertRepository) Create(ctx context.Context, a *models.PriceAlert) error {
	q := `INSERT INTO price_alerts (id, user_id, instrument_code, instrument_type, direction, threshold, is_active)
	      VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING created_at`
	return r.db.QueryRow(ctx, q, a.ID, a.UserID, a.InstrumentCode, a.InstrumentType, a.Direction,
		a.Threshold, a.IsActive).Scan(&a.CreatedAt)
}

func (r *alertRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.PriceAlert, error) {
	q := `SELECT id, user_id, instrument_code, instrument_type, direction, threshold, is_active,
	             triggered_at, triggered_price, created_at
	      FROM price_alerts WHERE user_id = $1 AND is_active = TRUE
	      ORDER BY triggered_at NULLS FIRST, created_at DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.PriceAlert{}
	for rows.Next() {
		var a models.PriceAlert
		if err := rows.Scan(&a.ID, &a.UserID, &a.InstrumentCode, &a.InstrumentType, &a.Direction, &a.Threshold,
			&a.IsActive, &a.TriggeredAt, &a.TriggeredPrice, &a.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

func (r *alertRepository) Delete(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `UPDATE price_alerts SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrAlertNotFound
	}
	return nil
}
