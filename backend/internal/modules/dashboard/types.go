package dashboard

import (
	"time"

	"github.com/google/uuid"
)

type UpcomingPayment struct {
	CreditCardBalanceID uuid.UUID `json:"credit_card_balance_id"`
	CreditCardName      string    `json:"credit_card_name"`
	Balance             float64   `json:"balance"`
	Currency            string    `json:"currency"`
	DueDate             time.Time `json:"due_date"`
}

type CategoryBreakdown struct {
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
	ColorHex   string    `json:"color_hex"`
	AmountTRY  float64   `json:"amount_try"`
}

type Summary struct {
	From                string              `json:"from"`
	To                  string              `json:"to"`
	TotalIncomeTRY      float64             `json:"total_income_try"`
	TotalExpenseTRY     float64             `json:"total_expense_try"`
	PendingIncomeTRY    float64             `json:"pending_income_try"`
	PendingExpenseTRY   float64             `json:"pending_expense_try"`
	NetCashFlowTRY      float64             `json:"net_cash_flow_try"`
	CurrentNetWorthTRY  float64             `json:"current_net_worth_try"`
	UpcomingPayments    []UpcomingPayment   `json:"upcoming_payments"`
	ExpenseByCategory   []CategoryBreakdown `json:"expense_by_category"`
}
