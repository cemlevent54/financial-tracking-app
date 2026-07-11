package models

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID          uuid.UUID `json:"id"`
	UserID      uuid.UUID `json:"user_id"`
	Name        string    `json:"name"`
	AccountType string    `json:"account_type"`
	Currency    string    `json:"currency"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

type CashBalance struct {
	ID          uuid.UUID `json:"id"`
	AccountID   uuid.UUID `json:"account_id"`
	Balance     float64   `json:"balance"`
	Currency    string    `json:"currency"`
	BalanceDate time.Time `json:"balance_date"`
	EnteredAt   time.Time `json:"entered_at"`
	Note        *string   `json:"note"`
}
