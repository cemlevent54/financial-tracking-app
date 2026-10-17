package accounts

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired       = apperr.Required.Field("name")
	ErrInvalidCurrency    = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidAccountType = apperr.InvalidEnum.Field("account_type").With("allowed", "cash, other")
)

const (
	defaultAccountType = "cash"
	defaultCurrency    = "TRY"
)

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, name, accountType, currency string) (*models.Account, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.Account, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Account, error)
	Update(ctx context.Context, id, userID uuid.UUID, name, accountType, currency string) (*models.Account, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error

	AddBalance(ctx context.Context, accountID, userID uuid.UUID, balance float64, currency string, balanceDate time.Time, note *string) (*models.CashBalance, error)
	ListBalances(ctx context.Context, accountID, userID uuid.UUID) ([]models.CashBalance, error)
}

type accountService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &accountService{repo: repo}
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

func validateAccountType(t string) error {
	if t != "cash" && t != "other" {
		return ErrInvalidAccountType
	}
	return nil
}

func (s *accountService) Create(ctx context.Context, userID uuid.UUID, name, accountType, currency string) (*models.Account, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if accountType == "" {
		accountType = defaultAccountType
	}
	if err := validateAccountType(accountType); err != nil {
		return nil, err
	}
	if currency == "" {
		currency = defaultCurrency
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}

	a := &models.Account{
		ID:          uuid.New(),
		UserID:      userID,
		Name:        name,
		AccountType: accountType,
		Currency:    currency,
		IsActive:    true,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *accountService) List(ctx context.Context, userID uuid.UUID) ([]models.Account, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *accountService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Account, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *accountService) Update(ctx context.Context, id, userID uuid.UUID, name, accountType, currency string) (*models.Account, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if err := validateAccountType(accountType); err != nil {
		return nil, err
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}

	a := &models.Account{
		ID:          id,
		UserID:      userID,
		Name:        name,
		AccountType: accountType,
		Currency:    currency,
	}
	if err := s.repo.Update(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *accountService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}

func (s *accountService) AddBalance(ctx context.Context, accountID, userID uuid.UUID, balance float64, currency string, balanceDate time.Time, note *string) (*models.CashBalance, error) {
	if _, err := s.repo.GetByID(ctx, accountID, userID); err != nil {
		return nil, err
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}
	if balanceDate.IsZero() {
		balanceDate = time.Now()
	}

	b := &models.CashBalance{
		ID:          uuid.New(),
		AccountID:   accountID,
		Balance:     balance,
		Currency:    currency,
		BalanceDate: balanceDate,
		Note:        note,
	}
	if err := s.repo.CreateBalance(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *accountService) ListBalances(ctx context.Context, accountID, userID uuid.UUID) ([]models.CashBalance, error) {
	if _, err := s.repo.GetByID(ctx, accountID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListBalances(ctx, accountID)
}
