package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID     uuid.UUID `json:"id"`
	UserID uuid.UUID `json:"user_id"`
	Type   string    `json:"type"`
	// TransferDirection is only meaningful for type='transfer': 'out' moves
	// money out of cash (e.g. investment buy), 'in' moves it back (e.g. sell).
	TransferDirection string     `json:"transfer_direction"`
	CategoryID        uuid.UUID  `json:"category_id"`
	AccountID         *uuid.UUID `json:"account_id"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	TransactionDate   time.Time  `json:"transaction_date"`
	Status            string     `json:"status"`
	IsRecurring       bool       `json:"is_recurring"`
	RecurringRuleID   *uuid.UUID `json:"recurring_rule_id"`
	Note              *string    `json:"note"`
	EnteredAt         time.Time  `json:"entered_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}
