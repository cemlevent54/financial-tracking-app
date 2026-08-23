package transactions

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidType      = errors.New("type must be 'income', 'expense' or 'transfer'")
	ErrInvalidStatus    = errors.New("status must be 'pending' or 'paid'")
	ErrInvalidCurrency  = errors.New("currency must be 'TRY' or 'USD'")
	ErrInvalidAmount    = errors.New("amount must be greater than zero")
	ErrCategoryRequired = errors.New("category_id is required")
)

const (
	defaultCurrency = "TRY"
	defaultStatus   = "pending"

	autoBalanceNote = "Otomatik güncelleme (ödenen işlem)"
)

// signedAmount returns the amount's effect on a cash balance: positive for
// income, negative for expense and transfer (a transfer moves money out of
// cash into another bucket, e.g. an investment — same sign as an expense,
// but kept as a distinct type so income/expense reports don't count it as
// real spending).
func signedAmount(txType string, amount float64) float64 {
	if txType == "income" {
		return amount
	}
	return -amount
}

type CreateInput struct {
	Type            string
	CategoryID      uuid.UUID
	AccountID       *uuid.UUID
	Amount          float64
	Currency        string
	TransactionDate time.Time
	Status          string
	Note            *string
}

type UpdateInput struct {
	Type            string
	CategoryID      uuid.UUID
	AccountID       *uuid.UUID
	Amount          float64
	Currency        string
	TransactionDate time.Time
	Status          string
	Note            *string
}

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, in CreateInput) (*models.Transaction, error)
	List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.Transaction, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Transaction, error)
	Update(ctx context.Context, id, userID uuid.UUID, in UpdateInput) (*models.Transaction, error)
	UpdateStatus(ctx context.Context, id, userID uuid.UUID, status string) (*models.Transaction, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type transactionService struct {
	repo    Repository
	rateSvc exchangerates.Service
}

func NewService(repo Repository, rateSvc exchangerates.Service) Service {
	return &transactionService{repo: repo, rateSvc: rateSvc}
}

func (s *transactionService) adjustBalanceWithCrossCurrency(ctx context.Context, accountID uuid.UUID, deltaSigned float64, txCurrency string) error {
	accCurrency, err := s.repo.GetAccountCurrency(ctx, accountID)
	if err != nil {
		return err
	}

	netDelta := deltaSigned
	if accCurrency != txCurrency {
		rate, err := s.rateSvc.Latest(ctx, "USDTRY")
		if err != nil {
			return err
		}
		
		if txCurrency == "USD" && accCurrency == "TRY" {
			netDelta = deltaSigned * rate.Rate
		} else if txCurrency == "TRY" && accCurrency == "USD" {
			netDelta = deltaSigned / rate.Rate
		}
	}

	return s.repo.AdjustAccountBalance(ctx, accountID, netDelta, accCurrency, autoBalanceNote)
}

func validateType(t string) error {
	if t != "income" && t != "expense" && t != "transfer" {
		return ErrInvalidType
	}
	return nil
}

func validateStatus(s string) error {
	if s != "pending" && s != "paid" {
		return ErrInvalidStatus
	}
	return nil
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

func (s *transactionService) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (*models.Transaction, error) {
	if in.CategoryID == uuid.Nil {
		return nil, ErrCategoryRequired
	}
	if err := validateType(in.Type); err != nil {
		return nil, err
	}
	if in.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if in.Currency == "" {
		in.Currency = defaultCurrency
	}
	if err := validateCurrency(in.Currency); err != nil {
		return nil, err
	}
	if in.Status == "" {
		in.Status = defaultStatus
	}
	if err := validateStatus(in.Status); err != nil {
		return nil, err
	}
	if in.TransactionDate.IsZero() {
		in.TransactionDate = time.Now()
	}

	t := &models.Transaction{
		ID:              uuid.New(),
		UserID:          userID,
		Type:            in.Type,
		CategoryID:      in.CategoryID,
		AccountID:       in.AccountID,
		Amount:          in.Amount,
		Currency:        in.Currency,
		TransactionDate: in.TransactionDate,
		Status:          in.Status,
		IsRecurring:     false,
		Note:            in.Note,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}

	if t.Status == "paid" && t.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *t.AccountID, signedAmount(t.Type, t.Amount), t.Currency); err != nil {
			return nil, err
		}
	}

	return t, nil
}

func (s *transactionService) List(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]models.Transaction, error) {
	if filter.Type != "" {
		if err := validateType(filter.Type); err != nil {
			return nil, err
		}
	}
	if filter.Status != "" {
		if err := validateStatus(filter.Status); err != nil {
			return nil, err
		}
	}
	return s.repo.List(ctx, userID, filter)
}

func (s *transactionService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Transaction, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *transactionService) Update(ctx context.Context, id, userID uuid.UUID, in UpdateInput) (*models.Transaction, error) {
	if in.CategoryID == uuid.Nil {
		return nil, ErrCategoryRequired
	}
	if err := validateType(in.Type); err != nil {
		return nil, err
	}
	if in.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if err := validateCurrency(in.Currency); err != nil {
		return nil, err
	}
	if err := validateStatus(in.Status); err != nil {
		return nil, err
	}

	old, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	t := &models.Transaction{
		ID:              id,
		UserID:          userID,
		Type:            in.Type,
		CategoryID:      in.CategoryID,
		AccountID:       in.AccountID,
		Amount:          in.Amount,
		Currency:        in.Currency,
		TransactionDate: in.TransactionDate,
		Status:          in.Status,
		Note:            in.Note,
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}

	// Undo whatever the old paid state contributed, then (re)apply the new
	// one — correct even if the account, amount, type or status changed.
	if old.Status == "paid" && old.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.Amount), old.Currency); err != nil {
			return nil, err
		}
	}
	if t.Status == "paid" && t.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *t.AccountID, signedAmount(t.Type, t.Amount), t.Currency); err != nil {
			return nil, err
		}
	}

	return t, nil
}

func (s *transactionService) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status string) (*models.Transaction, error) {
	if err := validateStatus(status); err != nil {
		return nil, err
	}

	old, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	t, err := s.repo.UpdateStatus(ctx, id, userID, status)
	if err != nil {
		return nil, err
	}

	if old.Status != status && old.AccountID != nil {
		switch {
		case old.Status != "paid" && status == "paid":
			if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, signedAmount(old.Type, old.Amount), old.Currency); err != nil {
				return nil, err
			}
		case old.Status == "paid" && status != "paid":
			if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.Amount), old.Currency); err != nil {
				return nil, err
			}
		}
	}

	return t, nil
}

func (s *transactionService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	old, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id, userID); err != nil {
		return err
	}

	if old.Status == "paid" && old.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.Amount), old.Currency); err != nil {
			return err
		}
	}

	return nil
}
