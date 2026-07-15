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
