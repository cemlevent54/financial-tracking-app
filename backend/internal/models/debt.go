package models

import (
	"time"

	"github.com/google/uuid"
)

// Debt is a non-credit-card liability (bank loan, personal debt). Balance is
// the current outstanding amount and is subtracted from net worth.
type Debt struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	Name      string     `json:"name"`
	DebtType  string     `json:"debt_type"` // 'loan' (Kredi) | 'personal' (Kişisel Borç)
	Balance   float64    `json:"balance"`
	Currency  string     `json:"currency"`
	Lender    *string    `json:"lender"`
	DueDate   *time.Time `json:"due_date"`
	Note      *string    `json:"note"`
	IsActive  bool       `json:"is_active"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}
