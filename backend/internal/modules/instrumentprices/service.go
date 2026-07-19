package instrumentprices

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"
)

var ErrInvalidInstrumentType = errors.New("instrument_type must be 'hisse' or 'fon'")

type Service interface {
	Get(ctx context.Context, instrumentType, code string, date *time.Time) (*models.InstrumentPrice, error)
	Upsert(ctx context.Context, p *models.InstrumentPrice) error
}

type instrumentPriceService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &instrumentPriceService{repo: repo}
}

func (s *instrumentPriceService) Get(ctx context.Context, instrumentType, code string, date *time.Time) (*models.InstrumentPrice, error) {
	if instrumentType != "hisse" && instrumentType != "fon" {
		return nil, ErrInvalidInstrumentType
	}
	if date != nil {
		return s.repo.ByDate(ctx, instrumentType, code, *date)
	}
	return s.repo.Latest(ctx, instrumentType, code)
}

func (s *instrumentPriceService) Upsert(ctx context.Context, p *models.InstrumentPrice) error {
	return s.repo.Upsert(ctx, p)
}
