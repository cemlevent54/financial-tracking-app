package creditcards

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired    = errors.New("name is required")
	ErrInvalidCurrency = errors.New("currency must be 'TRY' or 'USD'")
	ErrInvalidStatus   = errors.New("status must be 'pending' or 'paid'")
	ErrInvalidDay      = errors.New("day must be between 1 and 31")
)

const (
	defaultCurrency       = "TRY"
	defaultBalanceStatus  = "pending"
)

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, name string, bankName *string, statementDay, dueDay *int16) (*models.CreditCard, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.CreditCard, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.CreditCard, error)
	Update(ctx context.Context, id, userID uuid.UUID, name string, bankName *string, statementDay, dueDay *int16) (*models.CreditCard, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error

	AddBalance(ctx context.Context, cardID, userID uuid.UUID, balance float64, currency string, snapshotDate time.Time, dueDate *time.Time, status string, note *string) (*models.CreditCardBalance, error)
	ListBalances(ctx context.Context, cardID, userID uuid.UUID) ([]models.CreditCardBalance, error)
	UpdateBalanceStatus(ctx context.Context, cardID, balanceID, userID uuid.UUID, status string) (*models.CreditCardBalance, error)
}

type creditCardService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &creditCardService{repo: repo}
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

func validateStatus(s string) error {
	if s != "pending" && s != "paid" {
		return ErrInvalidStatus
	}
	return nil
}

func validateDay(d *int16) error {
	if d == nil {
		return nil
	}
	if *d < 1 || *d > 31 {
		return ErrInvalidDay
	}
	return nil
}

func (s *creditCardService) Create(ctx context.Context, userID uuid.UUID, name string, bankName *string, statementDay, dueDay *int16) (*models.CreditCard, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if err := validateDay(statementDay); err != nil {
		return nil, err
	}
	if err := validateDay(dueDay); err != nil {
		return nil, err
	}

	c := &models.CreditCard{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         name,
		BankName:     bankName,
		StatementDay: statementDay,
		DueDay:       dueDay,
		IsActive:     true,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *creditCardService) List(ctx context.Context, userID uuid.UUID) ([]models.CreditCard, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *creditCardService) Get(ctx context.Context, id, userID uuid.UUID) (*models.CreditCard, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *creditCardService) Update(ctx context.Context, id, userID uuid.UUID, name string, bankName *string, statementDay, dueDay *int16) (*models.CreditCard, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if err := validateDay(statementDay); err != nil {
		return nil, err
	}
	if err := validateDay(dueDay); err != nil {
		return nil, err
	}

	c := &models.CreditCard{
		ID:           id,
		UserID:       userID,
		Name:         name,
		BankName:     bankName,
		StatementDay: statementDay,
		DueDay:       dueDay,
	}
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *creditCardService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}

func (s *creditCardService) AddBalance(ctx context.Context, cardID, userID uuid.UUID, balance float64, currency string, snapshotDate time.Time, dueDate *time.Time, status string, note *string) (*models.CreditCardBalance, error) {
	if _, err := s.repo.GetByID(ctx, cardID, userID); err != nil {
		return nil, err
	}
	if currency == "" {
		currency = defaultCurrency
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}
	if status == "" {
		status = defaultBalanceStatus
	}
	if err := validateStatus(status); err != nil {
		return nil, err
	}
	if snapshotDate.IsZero() {
		snapshotDate = time.Now()
	}

	b := &models.CreditCardBalance{
		ID:           uuid.New(),
		CreditCardID: cardID,
		Balance:      balance,
		Currency:     currency,
		SnapshotDate: snapshotDate,
		DueDate:      dueDate,
		Status:       status,
		Note:         note,
	}
	if err := s.repo.CreateBalance(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *creditCardService) ListBalances(ctx context.Context, cardID, userID uuid.UUID) ([]models.CreditCardBalance, error) {
	if _, err := s.repo.GetByID(ctx, cardID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListBalances(ctx, cardID)
}

func (s *creditCardService) UpdateBalanceStatus(ctx context.Context, cardID, balanceID, userID uuid.UUID, status string) (*models.CreditCardBalance, error) {
	if _, err := s.repo.GetByID(ctx, cardID, userID); err != nil {
		return nil, err
	}
	if err := validateStatus(status); err != nil {
		return nil, err
	}
	return s.repo.UpdateBalanceStatus(ctx, balanceID, cardID, status)
}
