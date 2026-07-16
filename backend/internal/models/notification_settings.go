package models

import (
	"time"

	"github.com/google/uuid"
)

type NotificationSettings struct {
	ID                  uuid.UUID `json:"id"`
	UserID              uuid.UUID `json:"user_id"`
	NotifyDaysBeforeDue int       `json:"notify_days_before_due"`
	EmailEnabled        bool      `json:"email_enabled"`
	PushEnabled         bool      `json:"push_enabled"`
	UpdatedAt           time.Time `json:"updated_at"`
}
