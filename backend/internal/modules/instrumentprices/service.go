package instrumentprices

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"time"
)

var ErrInvalidInstrumentType = apperr.InvalidEnum.Field("instrument_type").With("allowed", "hisse, fon")

type Service interface {
	Get(ctx context.Context, instrumentType, code string, date *time.Time) (*models.InstrumentPrice, error)
	// Latest returns the newest stored price, for any instrument type.
	Latest(ctx context.Context, instrumentType, code string) (*models.InstrumentPrice, error)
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

func (s *instrumentPriceService) Latest(ctx context.Context, instrumentType, code string) (*models.InstrumentPrice, error) {
	return s.repo.Latest(ctx, instrumentType, code)
}

func (s *instrumentPriceService) Upsert(ctx context.Context, p *models.InstrumentPrice) error {
	return s.repo.Upsert(ctx, p)
}
