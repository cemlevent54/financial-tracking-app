package models

import (
	"time"

	"github.com/google/uuid"
)

type RecurringRule struct {
	ID         uuid.UUID  `json:"id"`
	UserID     uuid.UUID  `json:"user_id"`
	Type       string     `json:"type"`
	CategoryID uuid.UUID  `json:"category_id"`
	AccountID  *uuid.UUID `json:"account_id"`
	Amount     float64    `json:"amount"`
	Currency   string     `json:"currency"`
	Frequency  string     `json:"frequency"`
	DayOfMonth int16      `json:"day_of_month"`
	StartDate  time.Time  `json:"start_date"`
	EndDate    *time.Time `json:"end_date"`
	IsActive   bool       `json:"is_active"`
	Note       *string    `json:"note"`
	CreatedAt  time.Time  `json:"created_at"`
}
