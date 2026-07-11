package models

import (
	"time"

	"github.com/google/uuid"
)

type NetWorthSnapshot struct {
	ID                 uuid.UUID `json:"id"`
	UserID             uuid.UUID `json:"user_id"`
	SnapshotDate       time.Time `json:"snapshot_date"`
	TotalCashTRY       float64   `json:"total_cash_try"`
	TotalInvestmentTRY float64   `json:"total_investment_try"`
	TotalDebtTRY       float64   `json:"total_debt_try"`
	NetWorthTRY        float64   `json:"net_worth_try"`
	ExchangeRateUsed   float64   `json:"exchange_rate_used"`
	Source             string    `json:"source"`
	Note               *string   `json:"note"`
	CreatedAt          time.Time `json:"created_at"`
}
