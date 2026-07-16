package auditlogs

import (
	"context"
	"finans-app-backend/internal/models"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ListFilter holds the optional query filters supported by GET /audit-logs
// (SPEC §3.7): actor_type, api_key_id, from/to date range, endpoint substring.
type ListFilter struct {
	ActorType string
	APIKeyID  *uuid.UUID
	From      *time.Time
	To        *time.Time
	Endpoint  string
}

type Repository interface {
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.AuditLog, error)
}

type auditLogRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &auditLogRepository{db: db}
}

// List always scopes to the requesting user's own audit trail — audit_logs
// rows for other users are never returned, even for admins (no admin role
// exists in this system yet).
func (r *auditLogRepository) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.AuditLog, error) {
	q := `SELECT id, user_id, api_key_id, actor_type, http_method, endpoint, status_code,
	             ip_address, entity_type, entity_id, action, created_at
	      FROM audit_logs WHERE user_id = $1`
	args := []any{userID}

	if filter.ActorType != "" {
		args = append(args, filter.ActorType)
		q += fmt.Sprintf(" AND actor_type = $%d", len(args))
	}
	if filter.APIKeyID != nil {
		args = append(args, *filter.APIKeyID)
		q += fmt.Sprintf(" AND api_key_id = $%d", len(args))
	}
	if filter.From != nil {
		args = append(args, *filter.From)
		q += fmt.Sprintf(" AND created_at >= $%d", len(args))
	}
	if filter.To != nil {
		args = append(args, *filter.To)
		q += fmt.Sprintf(" AND created_at <= $%d", len(args))
	}
	if filter.Endpoint != "" {
		args = append(args, "%"+filter.Endpoint+"%")
		q += fmt.Sprintf(" AND endpoint ILIKE $%d", len(args))
	}

	q += " ORDER BY created_at DESC LIMIT 200"

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.AuditLog{}
	for rows.Next() {
		var a models.AuditLog
		if err := rows.Scan(
			&a.ID, &a.UserID, &a.APIKeyID, &a.ActorType, &a.HTTPMethod, &a.Endpoint, &a.StatusCode,
			&a.IPAddress, &a.EntityType, &a.EntityID, &a.Action, &a.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}
