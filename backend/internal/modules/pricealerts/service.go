package pricealerts

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"strings"

	"github.com/google/uuid"
)

var (
	ErrCodeRequired     = apperr.Required.Field("instrument_code")
	ErrInvalidType      = apperr.InvalidEnum.Field("instrument_type").With("allowed", "hisse, fon, doviz, altin")
	ErrInvalidDirection = apperr.InvalidEnum.Field("direction").With("allowed", "above, below")
	ErrInvalidThreshold = apperr.MustBePositive.Field("threshold")
)

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, code, instrumentType, direction string, threshold float64) (*models.PriceAlert, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.PriceAlert, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type alertService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &alertService{repo: repo}
}

// Crossed reports whether price satisfies the alert condition.
func Crossed(direction string, price, threshold float64) bool {
	switch direction {
	case "above":
		return price >= threshold
	case "below":
		return price <= threshold
	default:
		return false
	}
}

func (s *alertService) Create(ctx context.Context, userID uuid.UUID, code, instrumentType, direction string, threshold float64) (*models.PriceAlert, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return nil, ErrCodeRequired
	}
	switch instrumentType {
	case "hisse", "fon", "doviz", "altin":
	default:
		return nil, ErrInvalidType
	}
	if direction != "above" && direction != "below" {
		return nil, ErrInvalidDirection
	}
	if threshold <= 0 {
		return nil, ErrInvalidThreshold
	}
	a := &models.PriceAlert{
		ID:             uuid.New(),
		UserID:         userID,
		InstrumentCode: code,
		InstrumentType: instrumentType,
		Direction:      direction,
		Threshold:      threshold,
		IsActive:       true,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *alertService) List(ctx context.Context, userID uuid.UUID) ([]models.PriceAlert, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *alertService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.Delete(ctx, id, userID)
}
