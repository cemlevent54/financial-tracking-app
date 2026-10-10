package models

import (
	"time"

	"github.com/google/uuid"
)

// PriceAlert fires once (via Telegram) when the latest instrument price
// crosses Threshold in Direction ('above' / 'below').
type PriceAlert struct {
	ID             uuid.UUID  `json:"id"`
	UserID         uuid.UUID  `json:"user_id"`
	InstrumentCode string     `json:"instrument_code"`
	InstrumentType string     `json:"instrument_type"`
	Direction      string     `json:"direction"`
	Threshold      float64    `json:"threshold"`
	IsActive       bool       `json:"is_active"`
	TriggeredAt    *time.Time `json:"triggered_at"`
	TriggeredPrice *float64   `json:"triggered_price"`
	CreatedAt      time.Time  `json:"created_at"`
}
