package debts

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired    = apperr.Required.Field("name")
	ErrInvalidType     = apperr.InvalidEnum.Field("debt_type").With("allowed", "loan, personal")
	ErrInvalidCurrency = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidBalance  = apperr.MustBeNonNeg.Field("balance")
)

const defaultCurrency = "TRY"

// Input is the writable part of a debt (create and update share it).
type Input struct {
	Name     string
	DebtType string
	Balance  float64
	Currency string
	Lender   *string
	DueDate  *time.Time
	Note     *string
}

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, in Input) (*models.Debt, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.Debt, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error)
	Update(ctx context.Context, id, userID uuid.UUID, in Input) (*models.Debt, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type debtService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &debtService{repo: repo}
}

// normalize validates in and fills defaults.
func normalize(in Input) (Input, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, ErrNameRequired
	}
	if in.DebtType != "loan" && in.DebtType != "personal" {
		return in, ErrInvalidType
	}
	if in.Currency == "" {
		in.Currency = defaultCurrency
	}
	if in.Currency != "TRY" && in.Currency != "USD" {
		return in, ErrInvalidCurrency
	}
	if in.Balance < 0 {
		return in, ErrInvalidBalance
	}
	return in, nil
}

func (s *debtService) Create(ctx context.Context, userID uuid.UUID, in Input) (*models.Debt, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	d := &models.Debt{
		ID:       uuid.New(),
		UserID:   userID,
		Name:     in.Name,
		DebtType: in.DebtType,
		Balance:  in.Balance,
		Currency: in.Currency,
		Lender:   in.Lender,
		DueDate:  in.DueDate,
		Note:     in.Note,
		IsActive: true,
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *debtService) List(ctx context.Context, userID uuid.UUID) ([]models.Debt, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *debtService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *debtService) Update(ctx context.Context, id, userID uuid.UUID, in Input) (*models.Debt, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	d := &models.Debt{
		ID:       id,
		UserID:   userID,
		Name:     in.Name,
		DebtType: in.DebtType,
		Balance:  in.Balance,
		Currency: in.Currency,
		Lender:   in.Lender,
		DueDate:  in.DueDate,
		Note:     in.Note,
	}
	if err := s.repo.Update(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *debtService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}
