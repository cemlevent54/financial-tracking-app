package notifications

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
)

var ErrInvalidNotifyDays = errors.New("notify_days_before_due must be zero or greater")

type Service interface {
	List(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error)
	UpdateSettings(ctx context.Context, userID uuid.UUID, notifyDaysBeforeDue int, emailEnabled, pushEnabled bool) (*models.NotificationSettings, error)
}

type notificationService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &notificationService{repo: repo}
}

func (s *notificationService) List(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error) {
	return s.repo.ListByUser(ctx, userID, onlyUnread)
}

func (s *notificationService) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.MarkRead(ctx, id, userID)
}

func (s *notificationService) GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error) {
	return s.repo.GetSettings(ctx, userID)
}

func (s *notificationService) UpdateSettings(ctx context.Context, userID uuid.UUID, notifyDaysBeforeDue int, emailEnabled, pushEnabled bool) (*models.NotificationSettings, error) {
	if notifyDaysBeforeDue < 0 {
		return nil, ErrInvalidNotifyDays
	}
	return s.repo.UpsertSettings(ctx, userID, notifyDaysBeforeDue, emailEnabled, pushEnabled)
}
