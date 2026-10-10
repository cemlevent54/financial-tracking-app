package models

import (
	"time"

	"github.com/google/uuid"
)

// FinancialGoal is a savings/wealth target. For tracking_mode 'manual' the
// progress comes from CurrentAmount; otherwise it is computed live from the
// user's balances (net worth, portfolio or cash) at read time.
type FinancialGoal struct {
	ID            uuid.UUID  `json:"id"`
	UserID        uuid.UUID  `json:"user_id"`
	Name          string     `json:"name"`
	TargetAmount  float64    `json:"target_amount"`
	CurrentAmount *float64   `json:"current_amount"` // manual mode only
	TrackingMode  string     `json:"tracking_mode"`
	Currency      string     `json:"currency"`
	TargetDate    *time.Time `json:"target_date"`
	Note          *string    `json:"note"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	// Computed (not stored): the progress value in the goal's currency and
	// its ratio to the target, capped at 100.
	ProgressAmount *float64 `json:"progress_amount"`
	ProgressPct    *float64 `json:"progress_pct"`
}
