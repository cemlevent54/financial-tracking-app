package recurringrules

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidType       = apperr.InvalidEnum.Field("type").With("allowed", "income, expense, transfer")
	ErrInvalidCurrency   = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidFrequency  = apperr.InvalidEnum.Field("frequency").With("allowed", "monthly, yearly")
	ErrInvalidDayOfMonth = apperr.OutOfRange.Field("day_of_month").With("min", 1).With("max", 31)
	ErrInvalidAmount     = apperr.MustBePositive.Field("amount")
	ErrCategoryRequired  = apperr.Required.Field("category_id")
	ErrStartDateRequired = apperr.Required.Field("start_date")
)

const (
	defaultCurrency  = "TRY"
	defaultFrequency = "monthly"
)

type CreateInput struct {
	Type       string
	CategoryID uuid.UUID
	AccountID  *uuid.UUID
	Amount     float64
	Currency   string
	Frequency  string
	DayOfMonth int16
	StartDate  time.Time
	EndDate    *time.Time
	Note       *string
}

type UpdateInput struct {
	Type       string
	CategoryID uuid.UUID
	AccountID  *uuid.UUID
	Amount     float64
	Currency   string
	Frequency  string
	DayOfMonth int16
	StartDate  time.Time
	EndDate    *time.Time
	Note       *string
}

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, in CreateInput) (*models.RecurringRule, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.RecurringRule, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.RecurringRule, error)
	Update(ctx context.Context, id, userID uuid.UUID, in UpdateInput) (*models.RecurringRule, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type recurringRuleService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &recurringRuleService{repo: repo}
}

func validateType(t string) error {
	if t != "income" && t != "expense" && t != "transfer" {
		return ErrInvalidType
	}
	return nil
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

func validateFrequency(f string) error {
	if f != "monthly" && f != "yearly" {
		return ErrInvalidFrequency
	}
	return nil
}

func validateDayOfMonth(d int16) error {
	if d < 1 || d > 31 {
		return ErrInvalidDayOfMonth
	}
	return nil
}

func (s *recurringRuleService) Create(ctx context.Context, userID uuid.UUID, in CreateInput) (*models.RecurringRule, error) {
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
	if in.Frequency == "" {
		in.Frequency = defaultFrequency
	}
	if err := validateFrequency(in.Frequency); err != nil {
		return nil, err
	}
	if err := validateDayOfMonth(in.DayOfMonth); err != nil {
		return nil, err
	}
	if in.StartDate.IsZero() {
		return nil, ErrStartDateRequired
	}

	rr := &models.RecurringRule{
		ID:         uuid.New(),
		UserID:     userID,
		Type:       in.Type,
		CategoryID: in.CategoryID,
		AccountID:  in.AccountID,
		Amount:     in.Amount,
		Currency:   in.Currency,
		Frequency:  in.Frequency,
		DayOfMonth: in.DayOfMonth,
		StartDate:  in.StartDate,
		EndDate:    in.EndDate,
		IsActive:   true,
		Note:       in.Note,
	}
	if err := s.repo.Create(ctx, rr); err != nil {
		return nil, err
	}
	return rr, nil
}

func (s *recurringRuleService) List(ctx context.Context, userID uuid.UUID) ([]models.RecurringRule, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *recurringRuleService) Get(ctx context.Context, id, userID uuid.UUID) (*models.RecurringRule, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *recurringRuleService) Update(ctx context.Context, id, userID uuid.UUID, in UpdateInput) (*models.RecurringRule, error) {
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
	if err := validateFrequency(in.Frequency); err != nil {
		return nil, err
	}
	if err := validateDayOfMonth(in.DayOfMonth); err != nil {
		return nil, err
	}
	if in.StartDate.IsZero() {
		return nil, ErrStartDateRequired
	}

	rr := &models.RecurringRule{
		ID:         id,
		UserID:     userID,
		Type:       in.Type,
		CategoryID: in.CategoryID,
		AccountID:  in.AccountID,
		Amount:     in.Amount,
		Currency:   in.Currency,
		Frequency:  in.Frequency,
		DayOfMonth: in.DayOfMonth,
		StartDate:  in.StartDate,
		EndDate:    in.EndDate,
		Note:       in.Note,
	}
	if err := s.repo.Update(ctx, rr); err != nil {
		return nil, err
	}
	return rr, nil
}

func (s *recurringRuleService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}
