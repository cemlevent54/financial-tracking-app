package transactions

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidType      = errors.New("type must be 'income' or 'expense'")
	ErrInvalidStatus    = errors.New("status must be 'pending' or 'paid'")
	ErrInvalidCurrency  = errors.New("currency must be 'TRY' or 'USD'")
	ErrInvalidAmount    = errors.New("amount must be greater than zero")
	ErrCategoryRequired = errors.New("category_id is required")
)

const (
	defaultCurrency = "TRY"
	defaultStatus   = "pending"
)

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
	repo Repository
}

func NewService(repo Repository) Service {
	return &transactionService{repo: repo}
}

func validateType(t string) error {
	if t != "income" && t != "expense" {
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
	return t, nil
}

func (s *transactionService) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status string) (*models.Transaction, error) {
	if err := validateStatus(status); err != nil {
		return nil, err
	}
	return s.repo.UpdateStatus(ctx, id, userID, status)
}

func (s *transactionService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.Delete(ctx, id, userID)
}
