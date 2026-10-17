package exchangerates

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidRate           = apperr.MustBePositive.Field("rate")
	ErrEffectiveDateRequired = apperr.Required.Field("effective_date")
)

const (
	defaultCurrencyPair = "USDTRY"
	manualSource        = "manual"
)

type Service interface {
	Create(ctx context.Context, currencyPair string, rate float64, effectiveDate time.Time) (*models.ExchangeRate, error)
	List(ctx context.Context, currencyPair string) ([]models.ExchangeRate, error)
	Latest(ctx context.Context, currencyPair string) (*models.ExchangeRate, error)
}

type exchangeRateService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &exchangeRateService{repo: repo}
}

func (s *exchangeRateService) Create(ctx context.Context, currencyPair string, rate float64, effectiveDate time.Time) (*models.ExchangeRate, error) {
	if currencyPair == "" {
		currencyPair = defaultCurrencyPair
	}
	if rate <= 0 {
		return nil, ErrInvalidRate
	}
	if effectiveDate.IsZero() {
		return nil, ErrEffectiveDateRequired
	}

	e := &models.ExchangeRate{
		ID:            uuid.New(),
		CurrencyPair:  currencyPair,
		Rate:          rate,
		EffectiveDate: effectiveDate,
		Source:        manualSource,
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *exchangeRateService) List(ctx context.Context, currencyPair string) ([]models.ExchangeRate, error) {
	return s.repo.List(ctx, currencyPair)
}

func (s *exchangeRateService) Latest(ctx context.Context, currencyPair string) (*models.ExchangeRate, error) {
	if currencyPair == "" {
		currencyPair = defaultCurrencyPair
	}
	return s.repo.Latest(ctx, currencyPair)
}
