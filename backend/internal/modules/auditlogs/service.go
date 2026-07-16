package auditlogs

import (
	"context"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
)

type Service interface {
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.AuditLog, error)
}

type auditLogService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &auditLogService{repo: repo}
}

func (s *auditLogService) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.AuditLog, error) {
	return s.repo.List(ctx, userID, filter)
}
