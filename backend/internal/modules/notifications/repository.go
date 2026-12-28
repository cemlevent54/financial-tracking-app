package notifications

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"
	"time"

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

// querier is satisfied by both the pool and a transaction.
type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func selectSettings(ctx context.Context, q querier, userID uuid.UUID) (*models.NotificationSettings, error) {
	var id *uuid.UUID
	var updatedAt *time.Time
	s := models.NotificationSettings{UserID: userID}
	err := q.QueryRow(ctx, `
		SELECT u.notify_days_before_due, ui.id, COALESCE(ui.is_enabled, FALSE), ui.encrypted_secret,
		       ui.config->>'chat_id', ui.updated_at
		FROM users u
		LEFT JOIN user_integrations ui ON ui.user_id = u.id AND ui.provider = 'telegram'
		WHERE u.id = $1
	`, userID).Scan(&s.NotifyDaysBeforeDue, &id, &s.TelegramEnabled, &s.TelegramBotTokenEncrypted, &s.TelegramChatID, &updatedAt)
	if err != nil {
		return nil, err
	}
	if id != nil {
		s.ID, s.UpdatedAt = *id, *updatedAt
	}
	s.TelegramBotTokenSet = s.TelegramBotTokenEncrypted != nil && *s.TelegramBotTokenEncrypted != ""
	return &s, nil
}

// GetSettings returns the user's reminder days plus Telegram settings. Telegram
// is off (zero ID/UpdatedAt) when the user hasn't saved settings yet — no row
// is written until UpsertSettings is called.
func (r *notificationRepository) GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error) {
	return selectSettings(ctx, r.db, userID)
}

// UpsertSettings writes the reminder days (users) and the telegram row
// (user_integrations) together.
func (r *notificationRepository) UpsertSettings(ctx context.Context, in *models.NotificationSettings) (*models.NotificationSettings, error) {
	var out *models.NotificationSettings
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET notify_days_before_due = $1
			WHERE id = $2 AND notify_days_before_due <> $1`, in.NotifyDaysBeforeDue, in.UserID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_integrations (id, user_id, provider, encrypted_secret, config, is_enabled)
			VALUES ($1,$2,'telegram',$3, jsonb_strip_nulls(jsonb_build_object('chat_id', $4::text)), $5)
			ON CONFLICT (user_id, provider) DO UPDATE SET
			    encrypted_secret = EXCLUDED.encrypted_secret,
			    config = EXCLUDED.config,
			    is_enabled = EXCLUDED.is_enabled
		`, uuid.New(), in.UserID, in.TelegramBotTokenEncrypted, in.TelegramChatID, in.TelegramEnabled); err != nil {
			return err
		}
		var err error
		out, err = selectSettings(ctx, tx, in.UserID)
		return err
	})
	return out, err
}
