package models

import (
	"time"

	"github.com/google/uuid"
)

type InvestmentType struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Name     string    `json:"name"`
	ColorHex string    `json:"color_hex"`
	// PricingClass is the automatic pricing source: hisse | fon | doviz | altin,
	// or nil when values are entered by hand.
	PricingClass *string   `json:"pricing_class"`
	CreatedAt    time.Time `json:"created_at"`
}

type Investment struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	InvestmentTypeID uuid.UUID `json:"investment_type_id"`
	Name             string    `json:"name"`
	CustodyName      *string   `json:"custody_name"`
	Currency         string    `json:"currency"`
	SymbolCode       *string   `json:"symbol_code"`
	InstrumentMarket *string   `json:"instrument_market"`
	IsActive         bool      `json:"is_active"`
	Note             *string   `json:"note"`
	CreatedAt        time.Time `json:"created_at"`

	// LatestValue is the most recently entered investment_values.value for
	// this investment (nil if none entered yet). Only populated by
	// ListByUser — a portfolio-total convenience so callers don't have to
	// fetch each investment's value history separately.
	LatestValue *float64 `json:"latest_value"`
}

type InvestmentValue struct {
	ID           uuid.UUID `json:"id"`
	InvestmentID uuid.UUID `json:"investment_id"`
	Value        float64   `json:"value"`
	ValueDate    time.Time `json:"value_date"`
	EnteredAt    time.Time `json:"entered_at"`
	Source       string    `json:"source"`
	Note         *string   `json:"note"`
}

// InvestmentUnitTransaction is an append-only quantity ledger entry for
// symbol_code-backed investments (Hisse/Fon) — SPEC §2.6. Current quantity
// is the sum of QuantityDelta across all rows for an investment.
type InvestmentUnitTransaction struct {
	ID              uuid.UUID `json:"id"`
	InvestmentID    uuid.UUID `json:"investment_id"`
	QuantityDelta   float64   `json:"quantity_delta"`
	TransactionDate time.Time `json:"transaction_date"`
	EnteredAt       time.Time `json:"entered_at"`
	Note            *string   `json:"note"`
}

// InstrumentPrice is a shared, user-independent daily price cache for TR
// stocks (CollectAPI) and funds (Fonoloji) — SPEC §2.6.
type InstrumentPrice struct {
	ID             uuid.UUID `json:"id"`
	InstrumentCode string    `json:"instrument_code"`
	InstrumentType string    `json:"instrument_type"`
	Market         string    `json:"market"`
	Price          float64   `json:"price"`
	Currency       string    `json:"currency"`
	PriceDate      time.Time `json:"price_date"`
	Source         string    `json:"source"`
	FetchedAt      time.Time `json:"fetched_at"`
}
