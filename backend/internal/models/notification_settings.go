package models

import (
	"time"

	"github.com/google/uuid"
)

// NotificationSettings combines users.notify_days_before_due with the user's
// telegram row in user_integrations; ID and UpdatedAt come from that row.
type NotificationSettings struct {
	ID                  uuid.UUID `json:"id"`
	UserID              uuid.UUID `json:"user_id"`
	NotifyDaysBeforeDue int       `json:"notify_days_before_due"`
	TelegramEnabled     bool      `json:"telegram_enabled"`
	TelegramChatID      *string   `json:"telegram_chat_id"`
	// TelegramBotTokenEncrypted is the AES-GCM ciphertext (internal/secrets)
	// of the bot token; never serialized. Clients only see TelegramBotTokenSet.
	TelegramBotTokenEncrypted *string   `json:"-"`
	TelegramBotTokenSet       bool      `json:"telegram_bot_token_set"`
	UpdatedAt                 time.Time `json:"updated_at"`
}
