package notifications

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/telegram"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrInvalidNotifyDays     = errors.New("notify_days_before_due must be zero or greater")
	ErrTelegramNotConfigured = errors.New("telegram is not configured: set bot token and chat id first")
)

// SettingsUpdate is a full update of the user's notification settings.
// TelegramBotToken: nil keeps the stored token, "" clears it, anything else
// replaces it — so the UI never has to echo the secret back.
type SettingsUpdate struct {
	NotifyDaysBeforeDue int
	EmailEnabled        bool
	PushEnabled         bool
	TelegramEnabled     bool
	TelegramBotToken    *string
	TelegramChatID      *string
}

type Service interface {
	List(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error)
	UpdateSettings(ctx context.Context, userID uuid.UUID, in SettingsUpdate) (*models.NotificationSettings, error)
	// SendTelegramTest sends a test message with the user's stored Telegram settings.
	SendTelegramTest(ctx context.Context, userID uuid.UUID) error
}

type notificationService struct {
	repo     Repository
	telegram telegram.Sender
}

func NewService(repo Repository, tg telegram.Sender) Service {
	return &notificationService{repo: repo, telegram: tg}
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

func trimmedOrNil(v *string) *string {
	if v == nil {
		return nil
	}
	t := strings.TrimSpace(*v)
	if t == "" {
		return nil
	}
	return &t
}

func (s *notificationService) UpdateSettings(ctx context.Context, userID uuid.UUID, in SettingsUpdate) (*models.NotificationSettings, error) {
	if in.NotifyDaysBeforeDue < 0 {
		return nil, ErrInvalidNotifyDays
	}
	current, err := s.repo.GetSettings(ctx, userID)
	if err != nil {
		return nil, err
	}

	next := &models.NotificationSettings{
		UserID:              userID,
		NotifyDaysBeforeDue: in.NotifyDaysBeforeDue,
		EmailEnabled:        in.EmailEnabled,
		PushEnabled:         in.PushEnabled,
		TelegramEnabled:     in.TelegramEnabled,
		TelegramChatID:      trimmedOrNil(in.TelegramChatID),
		TelegramBotToken:    current.TelegramBotToken,
	}
	if in.TelegramBotToken != nil {
		next.TelegramBotToken = trimmedOrNil(in.TelegramBotToken)
	}
	return s.repo.UpsertSettings(ctx, next)
}

func (s *notificationService) SendTelegramTest(ctx context.Context, userID uuid.UUID) error {
	settings, err := s.repo.GetSettings(ctx, userID)
	if err != nil {
		return err
	}
	if settings.TelegramBotToken == nil || settings.TelegramChatID == nil {
		return ErrTelegramNotConfigured
	}
	return s.telegram.SendMessage(ctx, *settings.TelegramBotToken, *settings.TelegramChatID,
		"✅ Finans: Telegram bildirimleri bağlandı. Günlük özetler bu sohbete gelecek.")
}
