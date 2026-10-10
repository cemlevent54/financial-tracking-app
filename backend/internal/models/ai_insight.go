package models

import (
	"time"

	"github.com/google/uuid"
)

// AIInsight is an LLM-generated portfolio commentary for a period.
type AIInsight struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Provider    string    `json:"provider"`
	Model       string    `json:"model"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	Content     string    `json:"content"`
	CreatedAt   time.Time `json:"created_at"`
}
