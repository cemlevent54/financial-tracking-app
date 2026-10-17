package categories

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
)

var (
	ErrInvalidType  = apperr.InvalidEnum.Field("type").With("allowed", "income, expense, transfer")
	ErrNameRequired = apperr.Required.Field("name")
)

const defaultColorHex = "#94A3B8"

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, name, categoryType, colorHex string, icon *string) (*models.Category, error)
	List(ctx context.Context, userID uuid.UUID, categoryType string) ([]models.Category, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Category, error)
	Update(ctx context.Context, id, userID uuid.UUID, name, categoryType, colorHex string, icon *string) (*models.Category, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type categoryService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &categoryService{repo: repo}
}

func validateType(t string) error {
	if t != "income" && t != "expense" && t != "transfer" {
		return ErrInvalidType
	}
	return nil
}

func (s *categoryService) Create(ctx context.Context, userID uuid.UUID, name, categoryType, colorHex string, icon *string) (*models.Category, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if err := validateType(categoryType); err != nil {
		return nil, err
	}
	if colorHex == "" {
		colorHex = defaultColorHex
	}

	c := &models.Category{
		ID:       uuid.New(),
		UserID:   userID,
		Name:     name,
		Type:     categoryType,
		ColorHex: colorHex,
		Icon:     icon,
		IsActive: true,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *categoryService) List(ctx context.Context, userID uuid.UUID, categoryType string) ([]models.Category, error) {
	if categoryType != "" {
		if err := validateType(categoryType); err != nil {
			return nil, err
		}
	}
	return s.repo.ListByUser(ctx, userID, categoryType)
}

func (s *categoryService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Category, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *categoryService) Update(ctx context.Context, id, userID uuid.UUID, name, categoryType, colorHex string, icon *string) (*models.Category, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if err := validateType(categoryType); err != nil {
		return nil, err
	}
	if colorHex == "" {
		colorHex = defaultColorHex
	}

	c := &models.Category{
		ID:       id,
		UserID:   userID,
		Name:     name,
		Type:     categoryType,
		ColorHex: colorHex,
		Icon:     icon,
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *categoryService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}
