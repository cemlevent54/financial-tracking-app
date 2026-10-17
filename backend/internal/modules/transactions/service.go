package transactions

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidType              = apperr.InvalidEnum.Field("type").With("allowed", "income, expense, transfer")
	ErrInvalidTransferDirection = apperr.InvalidEnum.Field("transfer_direction").With("allowed", "in, out")
	ErrInvalidStatus            = apperr.InvalidEnum.Field("status").With("allowed", "pending, paid")
	ErrInvalidCurrency          = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidAmount            = apperr.MustBePositive.Field("amount")
	ErrCategoryRequired         = apperr.Required.Field("category_id")
)

const (
	defaultCurrency = "TRY"
	defaultStatus   = "pending"

	autoBalanceNote = "Otomatik güncelleme (ödenen işlem)"
)

// signedAmount returns the amount's effect on a cash balance: positive for
// income, negative for expense. A transfer moves money between cash and
// another bucket (e.g. an investment): direction 'out' leaves cash (same sign
// as an expense), 'in' comes back into cash (same sign as income). It stays a
// distinct type so income/expense reports don't count it as real cash flow.
func signedAmount(txType, transferDirection string, amount float64) float64 {
	switch txType {
	case "income":
		return amount
	case "transfer":
		if transferDirection == TransferIn {
			return amount
		}
		return -amount
	default:
		return -amount
	}
}

const (
	TransferIn  = "in"
	TransferOut = "out"
)

// normalizeTransferDirection defaults the direction to 'out' and forces it to
// 'out' for non-transfer types so the column never carries a stray value.
func normalizeTransferDirection(txType, dir string) (string, error) {
	if txType != "transfer" {
		return TransferOut, nil
	}
	switch dir {
	case "":
		return TransferOut, nil
	case TransferIn, TransferOut:
		return dir, nil
	default:
		return "", ErrInvalidTransferDirection
	}
}

type CreateInput struct {
	Type              string
	TransferDirection string
	CategoryID        uuid.UUID
	AccountID         *uuid.UUID
	Amount            float64
	Currency          string
	TransactionDate   time.Time
	Status            string
	Note              *string
}

type UpdateInput struct {
	Type              string
	TransferDirection string
	CategoryID        uuid.UUID
	AccountID         *uuid.UUID
	Amount            float64
	Currency          string
	TransactionDate   time.Time
	Status            string
	Note              *string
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
	direction, err := normalizeTransferDirection(in.Type, in.TransferDirection)
	if err != nil {
		return nil, err
	}

	t := &models.Transaction{
		ID:                uuid.New(),
		UserID:            userID,
		Type:              in.Type,
		TransferDirection: direction,
		CategoryID:        in.CategoryID,
		AccountID:         in.AccountID,
		Amount:            in.Amount,
		Currency:          in.Currency,
		TransactionDate:   in.TransactionDate,
		Status:            in.Status,
		IsRecurring:       false,
		Note:              in.Note,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}

	if t.Status == "paid" && t.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *t.AccountID, signedAmount(t.Type, t.TransferDirection, t.Amount), t.Currency); err != nil {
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

	direction, err := normalizeTransferDirection(in.Type, in.TransferDirection)
	if err != nil {
		return nil, err
	}

	old, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	t := &models.Transaction{
		ID:                id,
		UserID:            userID,
		Type:              in.Type,
		TransferDirection: direction,
		CategoryID:        in.CategoryID,
		AccountID:         in.AccountID,
		Amount:            in.Amount,
		Currency:          in.Currency,
		TransactionDate:   in.TransactionDate,
		Status:            in.Status,
		Note:              in.Note,
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}

	// Undo whatever the old paid state contributed, then (re)apply the new
	// one — correct even if the account, amount, type or status changed.
	if old.Status == "paid" && old.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.TransferDirection, old.Amount), old.Currency); err != nil {
			return nil, err
		}
	}
	if t.Status == "paid" && t.AccountID != nil {
		if err := s.adjustBalanceWithCrossCurrency(ctx, *t.AccountID, signedAmount(t.Type, t.TransferDirection, t.Amount), t.Currency); err != nil {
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
			if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, signedAmount(old.Type, old.TransferDirection, old.Amount), old.Currency); err != nil {
				return nil, err
			}
		case old.Status == "paid" && status != "paid":
			if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.TransferDirection, old.Amount), old.Currency); err != nil {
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
		if err := s.adjustBalanceWithCrossCurrency(ctx, *old.AccountID, -signedAmount(old.Type, old.TransferDirection, old.Amount), old.Currency); err != nil {
			return err
		}
	}

	return nil
}
