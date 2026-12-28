package aiinsights

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Insert(ctx context.Context, in *models.AIInsight) error
	ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]models.AIInsight, error)
	LatestCreatedAt(ctx context.Context, userID uuid.UUID) (*time.Time, error)
	// Allocation returns active investments' latest values in TRY grouped by
	// investment type (same conversion rules as networth.SumInvestmentTRY).
	Allocation(ctx context.Context, userID uuid.UUID, usdRate float64) ([]TypeSlice, error)
	// UsersWithLLMKey lists users who configured at least one LLM key.
	UsersWithLLMKey(ctx context.Context) ([]uuid.UUID, error)
	// Notify writes an in-app notification that a new insight is ready.
	Notify(ctx context.Context, userID, insightID uuid.UUID, title, message string) error
}

type insightRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &insightRepository{db: db}
}

func (r *insightRepository) Insert(ctx context.Context, in *models.AIInsight) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO ai_insights (id, user_id, provider, model, period_start, period_end, content)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING created_at
	`, in.ID, in.UserID, in.Provider, in.Model, in.PeriodStart, in.PeriodEnd, in.Content).Scan(&in.CreatedAt)
}

func (r *insightRepository) ListByUser(ctx context.Context, userID uuid.UUID, limit int) ([]models.AIInsight, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, provider, model, period_start, period_end, content, created_at
		FROM ai_insights WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.AIInsight{}
	for rows.Next() {
		var in models.AIInsight
		if err := rows.Scan(&in.ID, &in.UserID, &in.Provider, &in.Model, &in.PeriodStart, &in.PeriodEnd,
			&in.Content, &in.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, in)
	}
	return list, rows.Err()
}

func (r *insightRepository) LatestCreatedAt(ctx context.Context, userID uuid.UUID) (*time.Time, error) {
	var t time.Time
	err := r.db.QueryRow(ctx, `SELECT created_at FROM ai_insights WHERE user_id = $1 ORDER BY created_at DESC LIMIT 1`, userID).Scan(&t)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *insightRepository) Allocation(ctx context.Context, userID uuid.UUID, usdRate float64) ([]TypeSlice, error) {
	rows, err := r.db.Query(ctx, `
		SELECT latest.type_name, COALESCE(SUM(
			CASE
				WHEN latest.symbol_code IS NOT NULL THEN latest.value
				WHEN latest.currency = 'TRY' THEN latest.value
				ELSE latest.value * $2
			END
		), 0)
		FROM (
			SELECT DISTINCT ON (iv.investment_id) iv.value, i.currency, i.symbol_code, it.name AS type_name
			FROM investment_values iv
			JOIN investments i ON i.id = iv.investment_id
			JOIN investment_types it ON it.id = i.investment_type_id
			WHERE i.user_id = $1 AND i.is_active = TRUE
			ORDER BY iv.investment_id, iv.entered_at DESC
		) latest
		GROUP BY latest.type_name
	`, userID, usdRate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []TypeSlice
	for rows.Next() {
		var s TypeSlice
		if err := rows.Scan(&s.Name, &s.ValueTRY); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *insightRepository) UsersWithLLMKey(ctx context.Context) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT k.user_id FROM user_integrations k
		JOIN users u ON u.id = k.user_id AND u.is_active = TRUE
		WHERE k.provider IN ('claude','gemini')
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func (r *insightRepository) Notify(ctx context.Context, userID, insightID uuid.UUID, title, message string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO notifications (id, user_id, type, title, message, related_entity_type, related_entity_id, channel)
		VALUES ($1,$2,'custom',$3,$4,'ai_insight',$5,'in_app')
	`, uuid.New(), userID, title, message, insightID)
	return err
}
