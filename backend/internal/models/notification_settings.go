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
	TelegramEnabled     bool      `json:"telegram_enabled"`
	TelegramChatID      *string   `json:"telegram_chat_id"`
	// TelegramBotToken is a secret: never serialized. Clients only see
	// TelegramBotTokenSet.
	TelegramBotToken    *string   `json:"-"`
	TelegramBotTokenSet bool      `json:"telegram_bot_token_set"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// TelegramReady reports whether Telegram messages can be sent for these settings.
func (s *NotificationSettings) TelegramReady() bool {
	return s.TelegramEnabled && s.TelegramBotToken != nil && *s.TelegramBotToken != "" &&
		s.TelegramChatID != nil && *s.TelegramChatID != ""
}
