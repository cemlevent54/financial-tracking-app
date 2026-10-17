package notifications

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

var ErrNotificationNotFound = apperr.Define("notifications.not_found", http.StatusNotFound, "notification not found", "Bildirim bulunamadı.")

type Repository interface {
	ListByUser(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error)
	UpsertSettings(ctx context.Context, s *models.NotificationSettings) (*models.NotificationSettings, error)
}

type notificationRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) ListByUser(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error) {
	q := `SELECT id, user_id, type, title, message, related_entity_type, related_entity_id,
	             channel, is_read, scheduled_for, sent_at, created_at
	      FROM notifications WHERE user_id = $1`
	if onlyUnread {
		q += ` AND is_read = FALSE`
	}
	q += ` ORDER BY created_at DESC LIMIT 200`

	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Notification{}
	for rows.Next() {
		var n models.Notification
		if err := rows.Scan(
			&n.ID, &n.UserID, &n.Type, &n.Title, &n.Message, &n.RelatedEntityType, &n.RelatedEntityID,
			&n.Channel, &n.IsRead, &n.ScheduledFor, &n.SentAt, &n.CreatedAt,
		); err != nil {
			return nil, err
		}
		list = append(list, n)
	}
	return list, rows.Err()
}

func (r *notificationRepository) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `UPDATE notifications SET is_read = TRUE WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrNotificationNotFound
	}
	return nil
}

const settingsColumns = `id, user_id, notify_days_before_due, email_enabled, push_enabled,
	telegram_enabled, telegram_bot_token_encrypted, telegram_chat_id, updated_at`

func scanSettings(row pgx.Row) (*models.NotificationSettings, error) {
	var s models.NotificationSettings
	if err := row.Scan(&s.ID, &s.UserID, &s.NotifyDaysBeforeDue, &s.EmailEnabled, &s.PushEnabled,
		&s.TelegramEnabled, &s.TelegramBotTokenEncrypted, &s.TelegramChatID, &s.UpdatedAt); err != nil {
		return nil, err
	}
	s.TelegramBotTokenSet = s.TelegramBotTokenEncrypted != nil && *s.TelegramBotTokenEncrypted != ""
	return &s, nil
}

// GetSettings returns the stored row, or an in-memory default (notify 3 days
// before, email/push/telegram off) when the user hasn't saved settings yet —
// no row is written until UpsertSettings is called.
func (r *notificationRepository) GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error) {
	s, err := scanSettings(r.db.QueryRow(ctx, `SELECT `+settingsColumns+` FROM notification_settings WHERE user_id = $1`, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.NotificationSettings{
				UserID:              userID,
				NotifyDaysBeforeDue: 3,
			}, nil
		}
		return nil, err
	}
	return s, nil
}

func (r *notificationRepository) UpsertSettings(ctx context.Context, in *models.NotificationSettings) (*models.NotificationSettings, error) {
	q := `INSERT INTO notification_settings (id, user_id, notify_days_before_due, email_enabled, push_enabled,
	          telegram_enabled, telegram_bot_token_encrypted, telegram_chat_id)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	      ON CONFLICT (user_id) DO UPDATE SET
	          notify_days_before_due = EXCLUDED.notify_days_before_due,
	          email_enabled = EXCLUDED.email_enabled,
	          push_enabled = EXCLUDED.push_enabled,
	          telegram_enabled = EXCLUDED.telegram_enabled,
	          telegram_bot_token_encrypted = EXCLUDED.telegram_bot_token_encrypted,
	          telegram_chat_id = EXCLUDED.telegram_chat_id,
	          updated_at = now()
	      RETURNING ` + settingsColumns
	return scanSettings(r.db.QueryRow(ctx, q, uuid.New(), in.UserID, in.NotifyDaysBeforeDue, in.EmailEnabled,
		in.PushEnabled, in.TelegramEnabled, in.TelegramBotTokenEncrypted, in.TelegramChatID))
}
