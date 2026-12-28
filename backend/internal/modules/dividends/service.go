package dividends

import (
	"context"
	"errors"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/transactions"
	"log"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidAmount       = apperr.MustBePositive.Field("amount")
	ErrInvalidPerShare     = apperr.MustBePositive.Field("per_share")
	ErrInvalidCurrency     = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrPaymentDateRequired = apperr.Required.Field("payment_date")
	ErrAlreadyRecorded     = apperr.Define("dividends.already_recorded", http.StatusConflict, "this dividend is already recorded in a cash account", "Bu temettü zaten bir nakit hesaba yansıtılmış.")
	ErrSyncDisabled        = apperr.Define("dividends.sync_disabled", http.StatusBadRequest, "dividend sync is disabled in demo mode", "Demo modunda temettüler ABD'den çekilmez; temettüyü elle ekleyebilirsin.")
)

const dateLayout = "2006-01-02"

// Sync window: past year of ex-dates plus already-announced upcoming ones.
const (
	syncLookback  = 365 * 24 * time.Hour
	syncLookahead = 90 * 24 * time.Hour
)

type ManualInput struct {
	InvestmentID uuid.UUID
	Amount       float64
	PerShare     *float64
	Currency     string
	PaymentDate  time.Time
	ExDate       *time.Time
	Note         *string
	// AccountID, if set, also records the payment as income in that cash account.
	AccountID *uuid.UUID
}

// CashRecorder writes/removes the income transaction for a dividend
// (transactions.Service — which also adjusts the cash balance, with
// cross-currency conversion when the account's currency differs).
type CashRecorder interface {
	Create(ctx context.Context, userID uuid.UUID, in transactions.CreateInput) (*models.Transaction, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type Service interface {
	CreateManual(ctx context.Context, userID uuid.UUID, in ManualInput) (*models.Dividend, error)
	List(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error)
	// Delete removes the dividend and, if it was recorded in cash, its income
	// transaction too (reverting the balance).
	Delete(ctx context.Context, id, userID uuid.UUID) error
	// RecordCash writes the dividend as income into the given cash account
	// ("Temettü" category; pending if the payment date is in the future).
	RecordCash(ctx context.Context, id, userID, accountID uuid.UUID) (*models.Dividend, error)
	// SyncUS pulls dividends from Finnhub for US stock investments (of one
	// user, or everyone when userID is nil) and stores new ones. Returns the
	// number of inserted rows.
	SyncUS(ctx context.Context, userID *uuid.UUID) (int, error)
}

// FetchFunc fetches dividends for a symbol (externalapi.FetchUSDividends in production).
type FetchFunc func(ctx context.Context, symbol string, from, to time.Time) ([]externalapi.FinnhubDividend, error)

type dividendService struct {
	repo  Repository
	cash  CashRecorder
	fetch FetchFunc
	now   func() time.Time
	// delay between Finnhub calls (60 req/min free tier).
	delay time.Duration
	// syncDisabled: never call Finnhub (DEMO_MODE).
	syncDisabled bool
}

type Option func(*dividendService)

// WithSyncDisabled makes SyncUS fail with ErrSyncDisabled when disabled is true (DEMO_MODE).
func WithSyncDisabled(disabled bool) Option {
	return func(s *dividendService) { s.syncDisabled = disabled }
}

func NewService(repo Repository, cash CashRecorder, opts ...Option) Service {
	s := &dividendService{repo: repo, cash: cash, fetch: externalapi.FetchUSDividends, now: time.Now, delay: 1100 * time.Millisecond}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *dividendService) CreateManual(ctx context.Context, userID uuid.UUID, in ManualInput) (*models.Dividend, error) {
	if in.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if in.PerShare != nil && *in.PerShare <= 0 {
		return nil, ErrInvalidPerShare
	}
	if in.PaymentDate.IsZero() {
		return nil, ErrPaymentDateRequired
	}
	invCurrency, err := s.repo.InvestmentOwned(ctx, in.InvestmentID, userID)
	if err != nil {
		return nil, err
	}
	if in.Currency == "" {
		in.Currency = invCurrency
	}
	if in.Currency != "TRY" && in.Currency != "USD" {
		return nil, ErrInvalidCurrency
	}
	if in.AccountID != nil {
		// Temettü kaydı oluşmadan önce hesabı doğrula (yarım kayıt kalmasın).
		if err := s.repo.AccountOwned(ctx, *in.AccountID, userID); err != nil {
			return nil, err
		}
	}
	d := &models.Dividend{
		ID:           uuid.New(),
		InvestmentID: in.InvestmentID,
		Amount:       in.Amount,
		PerShare:     in.PerShare,
		Currency:     in.Currency,
		PaymentDate:  in.PaymentDate,
		ExDate:       in.ExDate,
		Source:       "manual",
		Note:         in.Note,
	}
	if err := s.repo.Create(ctx, d); err != nil {
		return nil, err
	}
	if in.AccountID != nil {
		return s.RecordCash(ctx, d.ID, userID, *in.AccountID)
	}
	return d, nil
}

func (s *dividendService) RecordCash(ctx context.Context, id, userID, accountID uuid.UUID) (*models.Dividend, error) {
	d, err := s.repo.GetOwned(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if d.TransactionID != nil {
		return nil, ErrAlreadyRecorded
	}
	if err := s.repo.AccountOwned(ctx, accountID, userID); err != nil {
		return nil, err
	}
	categoryID, err := s.repo.DividendCategory(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Ödeme günü gelmemiş temettü "bekliyor" olarak yazılır; ödendi
	// işaretlenince bakiyeye yansır (İşlemler'deki normal akış).
	status := "paid"
	if d.PaymentDate.After(s.now()) {
		status = "pending"
	}
	note := "Temettü: " + d.InvestmentName
	tx, err := s.cash.Create(ctx, userID, transactions.CreateInput{
		Type:            "income",
		CategoryID:      categoryID,
		AccountID:       &accountID,
		Amount:          d.Amount,
		Currency:        d.Currency,
		TransactionDate: d.PaymentDate,
		Status:          status,
		Note:            &note,
	})
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetTransaction(ctx, d.ID, &tx.ID); err != nil {
		// Bağlanamayan işlemi geri al (bakiye de geri döner).
		if delErr := s.cash.Delete(ctx, tx.ID, userID); delErr != nil {
			log.Printf("dividends: bağlanamayan işlem %s geri alınamadı: %v", tx.ID, delErr)
		}
		return nil, err
	}
	d.TransactionID = &tx.ID
	return d, nil
}

func (s *dividendService) List(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error) {
	return s.repo.ListByUser(ctx, userID, from, to)
}

func (s *dividendService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	d, err := s.repo.GetOwned(ctx, id, userID)
	if err != nil {
		return err
	}
	if d.TransactionID != nil {
		if err := s.cash.Delete(ctx, *d.TransactionID, userID); err != nil && !errors.Is(err, transactions.ErrTransactionNotFound) {
			return err
		}
	}
	return s.repo.Delete(ctx, id, userID)
}

// BuildAutoDividend turns a Finnhub row into a dividend for a holding of
// `quantity` shares (held the day before the ex-date). ok=false when the row
// is unusable or the user held no shares.
func BuildAutoDividend(investmentID uuid.UUID, row externalapi.FinnhubDividend, quantity float64) (*models.Dividend, bool) {
	if quantity <= 0 || row.Amount <= 0 {
		return nil, false
	}
	exDate, err := time.Parse(dateLayout, row.Date)
	if err != nil {
		return nil, false
	}
	payDate := exDate
	if row.PayDate != "" {
		if p, err := time.Parse(dateLayout, row.PayDate); err == nil {
			payDate = p
		}
	}
	currency := strings.ToUpper(row.Currency)
	if currency == "" {
		currency = "USD"
	}
	if currency != "USD" && currency != "TRY" {
		return nil, false
	}
	perShare := row.Amount
	total := math.Round(perShare*quantity*10000) / 10000
	return &models.Dividend{
		ID:           uuid.New(),
		InvestmentID: investmentID,
		Amount:       total,
		PerShare:     &perShare,
		Currency:     currency,
		PaymentDate:  payDate,
		ExDate:       &exDate,
		Source:       "finnhub",
	}, true
}

func (s *dividendService) SyncUS(ctx context.Context, userID *uuid.UUID) (int, error) {
	if s.syncDisabled {
		return 0, ErrSyncDisabled
	}
	holdings, err := s.repo.ListUSHoldings(ctx, userID)
	if err != nil {
		return 0, err
	}
	now := s.now()
	from, to := now.Add(-syncLookback), now.Add(syncLookahead)

	// Aynı sembol birden çok yatırımda olabilir — Finnhub'a sembol başına bir kez git.
	cache := map[string][]externalapi.FinnhubDividend{}
	inserted := 0
	calls := 0
	for _, h := range holdings {
		rows, ok := cache[h.Symbol]
		if !ok {
			if calls > 0 && s.delay > 0 {
				time.Sleep(s.delay)
			}
			calls++
			rows, err = s.fetch(ctx, h.Symbol, from, to)
			if err != nil {
				log.Printf("dividends: %s için Finnhub temettüsü çekilemedi: %v", h.Symbol, err)
				cache[h.Symbol] = nil
				continue
			}
			cache[h.Symbol] = rows
		}
		for _, row := range rows {
			exDate, err := time.Parse(dateLayout, row.Date)
			if err != nil {
				continue
			}
			// Temettü hakkı ex-date'ten önceki gün elde tutulan adede göre doğar.
			qty, err := s.repo.QuantityAt(ctx, h.InvestmentID, exDate.AddDate(0, 0, -1))
			if err != nil {
				return inserted, err
			}
			d, ok := BuildAutoDividend(h.InvestmentID, row, qty)
			if !ok {
				continue
			}
			added, err := s.repo.UpsertAuto(ctx, d)
			if err != nil {
				return inserted, err
			}
			if added {
				inserted++
			}
		}
	}
	return inserted, nil
}
