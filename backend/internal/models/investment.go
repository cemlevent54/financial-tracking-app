package models

import (
	"time"

	"github.com/google/uuid"
)

type InvestmentType struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	ColorHex  string    `json:"color_hex"`
	CreatedAt time.Time `json:"created_at"`
}

type Investment struct {
	ID               uuid.UUID `json:"id"`
	UserID           uuid.UUID `json:"user_id"`
	InvestmentTypeID uuid.UUID `json:"investment_type_id"`
	Name             string    `json:"name"`
	CustodyName      *string   `json:"custody_name"`
	Currency         string    `json:"currency"`
	IsActive         bool      `json:"is_active"`
	Note             *string   `json:"note"`
	CreatedAt        time.Time `json:"created_at"`
}

type InvestmentValue struct {
	ID           uuid.UUID `json:"id"`
	InvestmentID uuid.UUID `json:"investment_id"`
	Value        float64   `json:"value"`
	ValueDate    time.Time `json:"value_date"`
	EnteredAt    time.Time `json:"entered_at"`
	Note         *string   `json:"note"`
}
