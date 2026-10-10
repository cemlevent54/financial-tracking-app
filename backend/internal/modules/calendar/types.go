package calendar

import (
	"time"

	"github.com/google/uuid"
)

type txnRow struct {
	ID                uuid.UUID
	Type              string
	TransferDirection string
	CategoryName      string
	Amount            float64
	Currency          string
	IsRecurring       bool
	Date              time.Time
	RecurringRuleID   *uuid.UUID
}

type dueRow struct {
	ID       uuid.UUID
	CardName string
	Balance  float64
	Currency string
	DueDate  time.Time
}

type ruleRow struct {
	ID           uuid.UUID
	Type         string
	CategoryName string
	Amount       float64
	Currency     string
	Frequency    string
	DayOfMonth   int
	StartDate    time.Time
	EndDate      *time.Time
}

type dividendRow struct {
	ID             uuid.UUID
	InvestmentName string
	Amount         float64
	Currency       string
	PaymentDate    time.Time
}

type Entry struct {
	Type        string  `json:"type"`
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	IsRecurring bool    `json:"is_recurring"`
	Projected   bool    `json:"projected"`
	// TransferDirection is set only for transfer entries ('in' / 'out').
	TransferDirection string `json:"transfer_direction,omitempty"`
}
