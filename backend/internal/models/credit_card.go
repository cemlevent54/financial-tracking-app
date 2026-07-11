package models

import (
	"time"

	"github.com/google/uuid"
)

type CreditCard struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	Name         string    `json:"name"`
	BankName     *string   `json:"bank_name"`
	StatementDay *int16    `json:"statement_day"`
	DueDay       *int16    `json:"due_day"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreditCardBalance struct {
	ID           uuid.UUID  `json:"id"`
	CreditCardID uuid.UUID  `json:"credit_card_id"`
	Balance      float64    `json:"balance"`
	Currency     string     `json:"currency"`
	SnapshotDate time.Time  `json:"snapshot_date"`
	DueDate      *time.Time `json:"due_date"`
	Status       string     `json:"status"`
	Note         *string    `json:"note"`
	EnteredAt    time.Time  `json:"entered_at"`
}
