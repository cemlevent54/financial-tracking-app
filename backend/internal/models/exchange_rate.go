package models

import (
	"time"

	"github.com/google/uuid"
)

type ExchangeRate struct {
	ID            uuid.UUID `json:"id"`
	CurrencyPair  string    `json:"currency_pair"`
	Rate          float64   `json:"rate"`
	EffectiveDate time.Time `json:"effective_date"`
	Source        string    `json:"source"`
	EnteredAt     time.Time `json:"entered_at"`
}
