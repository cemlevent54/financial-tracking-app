package notifications

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotificationNotFound = errors.New("notification not found")

type Repository interface {
	ListByUser(ctx context.Context, userID uuid.UUID, onlyUnread bool) ([]models.Notification, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error)
	UpsertSettings(ctx context.Context, userID uuid.UUID, notifyDaysBeforeDue int, emailEnabled, pushEnabled bool) (*models.NotificationSettings, error)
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

// GetSettings returns the stored row, or an in-memory default (notify 3 days
// before, email/push off) when the user hasn't saved settings yet — no row
// is written until UpsertSettings is called.
func (r *notificationRepository) GetSettings(ctx context.Context, userID uuid.UUID) (*models.NotificationSettings, error) {
	q := `SELECT id, user_id, notify_days_before_due, email_enabled, push_enabled, updated_at
	      FROM notification_settings WHERE user_id = $1`
	var s models.NotificationSettings
	err := r.db.QueryRow(ctx, q, userID).Scan(
		&s.ID, &s.UserID, &s.NotifyDaysBeforeDue, &s.EmailEnabled, &s.PushEnabled, &s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &models.NotificationSettings{
				UserID:              userID,
				NotifyDaysBeforeDue: 3,
			}, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *notificationRepository) UpsertSettings(ctx context.Context, userID uuid.UUID, notifyDaysBeforeDue int, emailEnabled, pushEnabled bool) (*models.NotificationSettings, error) {
	q := `INSERT INTO notification_settings (id, user_id, notify_days_before_due, email_enabled, push_enabled)
	      VALUES ($1,$2,$3,$4,$5)
	      ON CONFLICT (user_id) DO UPDATE SET
	          notify_days_before_due = EXCLUDED.notify_days_before_due,
	          email_enabled = EXCLUDED.email_enabled,
	          push_enabled = EXCLUDED.push_enabled,
	          updated_at = now()
	      RETURNING id, user_id, notify_days_before_due, email_enabled, push_enabled, updated_at`
	var s models.NotificationSettings
	err := r.db.QueryRow(ctx, q, uuid.New(), userID, notifyDaysBeforeDue, emailEnabled, pushEnabled).Scan(
		&s.ID, &s.UserID, &s.NotifyDaysBeforeDue, &s.EmailEnabled, &s.PushEnabled, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
