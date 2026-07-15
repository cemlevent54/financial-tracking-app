package investments

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired           = errors.New("name is required")
	ErrColorHexRequired       = errors.New("color_hex is required")
	ErrInvalidCurrency        = errors.New("currency must be 'TRY' or 'USD'")
	ErrInvestmentTypeRequired = errors.New("investment_type_id is required")
	ErrInvalidValue           = errors.New("value must be greater than zero")
)

const defaultCurrency = "TRY"

type Service interface {
	CreateType(ctx context.Context, userID uuid.UUID, name, colorHex string) (*models.InvestmentType, error)
	ListTypes(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error)
	UpdateType(ctx context.Context, id, userID uuid.UUID, name, colorHex string) (*models.InvestmentType, error)

	Create(ctx context.Context, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, note *string) (*models.Investment, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.Investment, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error)
	Update(ctx context.Context, id, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, note *string) (*models.Investment, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error

	AddValue(ctx context.Context, investmentID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error)
	ListValues(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentValue, error)
	UpdateValue(ctx context.Context, investmentID, valueID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error)
	DeleteValue(ctx context.Context, investmentID, valueID, userID uuid.UUID) error
}

type investmentService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &investmentService{repo: repo}
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

func (s *investmentService) CreateType(ctx context.Context, userID uuid.UUID, name, colorHex string) (*models.InvestmentType, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if colorHex == "" {
		return nil, ErrColorHexRequired
	}

	t := &models.InvestmentType{
		ID:       uuid.New(),
		UserID:   userID,
		Name:     name,
		ColorHex: colorHex,
	}
	if err := s.repo.CreateType(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *investmentService) ListTypes(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error) {
	return s.repo.ListTypesByUser(ctx, userID)
}

func (s *investmentService) UpdateType(ctx context.Context, id, userID uuid.UUID, name, colorHex string) (*models.InvestmentType, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if colorHex == "" {
		return nil, ErrColorHexRequired
	}

	t := &models.InvestmentType{
		ID:       id,
		UserID:   userID,
		Name:     name,
		ColorHex: colorHex,
	}
	if err := s.repo.UpdateType(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *investmentService) Create(ctx context.Context, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, note *string) (*models.Investment, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if investmentTypeID == uuid.Nil {
		return nil, ErrInvestmentTypeRequired
	}
	if currency == "" {
		currency = defaultCurrency
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}

	inv := &models.Investment{
		ID:               uuid.New(),
		UserID:           userID,
		InvestmentTypeID: investmentTypeID,
		Name:             name,
		CustodyName:      custodyName,
		Currency:         currency,
		IsActive:         true,
		Note:             note,
	}
	if err := s.repo.Create(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *investmentService) List(ctx context.Context, userID uuid.UUID) ([]models.Investment, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *investmentService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *investmentService) Update(ctx context.Context, id, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, note *string) (*models.Investment, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if investmentTypeID == uuid.Nil {
		return nil, ErrInvestmentTypeRequired
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}

	inv := &models.Investment{
		ID:               id,
		UserID:           userID,
		InvestmentTypeID: investmentTypeID,
		Name:             name,
		CustodyName:      custodyName,
		Currency:         currency,
		Note:             note,
	}
	if err := s.repo.Update(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *investmentService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}

func (s *investmentService) AddValue(ctx context.Context, investmentID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	if value <= 0 {
		return nil, ErrInvalidValue
	}
	if valueDate.IsZero() {
		valueDate = time.Now()
	}

	v := &models.InvestmentValue{
		ID:           uuid.New(),
		InvestmentID: investmentID,
		Value:        value,
		ValueDate:    valueDate,
		Note:         note,
	}
	if err := s.repo.CreateValue(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *investmentService) ListValues(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListValues(ctx, investmentID)
}

func (s *investmentService) UpdateValue(ctx context.Context, investmentID, valueID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	if value <= 0 {
		return nil, ErrInvalidValue
	}
	if valueDate.IsZero() {
		valueDate = time.Now()
	}

	v := &models.InvestmentValue{
		ID:           valueID,
		InvestmentID: investmentID,
		Value:        value,
		ValueDate:    valueDate,
		Note:         note,
	}
	if err := s.repo.UpdateValue(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *investmentService) DeleteValue(ctx context.Context, investmentID, valueID, userID uuid.UUID) error {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return err
	}
	return s.repo.DeleteValue(ctx, valueID, investmentID)
}
