package models

import (
	"time"

	"github.com/google/uuid"
)

// Dividend is a received dividend payment for an investment.
type Dividend struct {
	ID           uuid.UUID  `json:"id"`
	InvestmentID uuid.UUID  `json:"investment_id"`
	Amount       float64    `json:"amount"`
	PerShare     *float64   `json:"per_share"`
	Currency     string     `json:"currency"`
	PaymentDate  time.Time  `json:"payment_date"`
	ExDate       *time.Time `json:"ex_date"`
	Source       string     `json:"source"`
	Note         *string    `json:"note"`
	// TransactionID links the income transaction created when the payment
	// was recorded into a cash account ("kasaya yansıt"); nil otherwise.
	TransactionID *uuid.UUID `json:"transaction_id"`
	CreatedAt     time.Time  `json:"created_at"`

	// Joined for list views.
	InvestmentName string  `json:"investment_name"`
	SymbolCode     *string `json:"symbol_code"`
}
