package analytics

import (
	"github.com/google/uuid"
)

type CategoryAmount struct {
	CategoryID uuid.UUID `json:"category_id"`
	Name       string    `json:"name"`
	ColorHex   string    `json:"color_hex"`
	AmountTRY  float64   `json:"amount_try"`
}

type ExpenseBucket struct {
	Period     string           `json:"period"`
	Categories []CategoryAmount `json:"categories"`
	TotalTRY   float64          `json:"total_try"`
}

type ExpensesByCategoryResult struct {
	GroupBy string          `json:"group_by"`
	Buckets []ExpenseBucket `json:"buckets"`
}

type DailyFlow struct {
	Date       string  `json:"date"`
	IncomeTRY  float64 `json:"income_try"`
	ExpenseTRY float64 `json:"expense_try"`
}

type MonthlyOverview struct {
	Year            int         `json:"year"`
	Month           int         `json:"month"`
	TotalIncomeTRY  float64     `json:"total_income_try"`
	TotalExpenseTRY float64     `json:"total_expense_try"`
	NetTRY          float64     `json:"net_try"`
	Daily           []DailyFlow `json:"daily"`
}

type IncomeSourcesResult struct {
	Sources  []CategoryAmount `json:"sources"`
	TotalTRY float64          `json:"total_try"`
}

type NetWorthPoint struct {
	SnapshotDate string   `json:"snapshot_date"`
	NetWorthTRY  float64  `json:"net_worth_try"`
	ChangePct    *float64 `json:"change_pct"`
	// ExchangeRateUsed is the USDTRY rate the snapshot was computed with, so
	// clients can show historical points in USD at their own-day rate.
	ExchangeRateUsed float64 `json:"exchange_rate_used"`
}

type NetWorthHistoryResult struct {
	Points []NetWorthPoint `json:"points"`
}

type expenseBucketRow struct {
	Period     string
	CategoryID uuid.UUID
	Name       string
	ColorHex   string
	AmountTRY  float64
}

// InvestmentSeriesPoint is one investment's TRY value on a given day of a
// PortfolioHistoryPoint. Pointer fields are nil when the investment didn't
// exist yet on that day (no investment_values row <= that date) or when its
// TRY conversion couldn't be computed (manual USD investment, no USDTRY rate
// available yet as of that date) — the frontend renders these as a gap in
// the line rather than a false dip to zero.
type InvestmentSeriesPoint struct {
	InvestmentID *uuid.UUID `json:"investment_id"`
	Name         *string    `json:"name"`
	ColorHex     *string    `json:"color_hex"`
	ValueTRY     *float64   `json:"value_try"`
}

type PortfolioHistoryPoint struct {
	Date              string                  `json:"date"`
	Investments       []InvestmentSeriesPoint `json:"investments"`
	TotalPortfolioTRY float64                 `json:"total_portfolio_try"`
	CashTRY           float64                 `json:"cash_try"`
	DebtTRY           float64                 `json:"debt_try"`
	NetWorthTRY       float64                 `json:"net_worth_try"`
	MissingUsdRate    bool                    `json:"missing_usd_rate"`
}

type PortfolioHistoryResult struct {
	Points []PortfolioHistoryPoint `json:"points"`
}

// portfolioHistoryRow is one flat (day, investment) row as scanned straight
// off the PortfolioHistory SQL query — grouped into PortfolioHistoryPoint
// per day by the service layer.
type portfolioHistoryRow struct {
	Day            string
	InvestmentID   *uuid.UUID
	Name           *string
	ColorHex       *string
	ValueTRY       *float64
	CashTRY        float64
	DebtTRY        float64
	MissingUsdRate bool
}
