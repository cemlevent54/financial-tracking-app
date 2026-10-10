package dividends

import (
	"context"
	"errors"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/models"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidAmount       = errors.New("amount must be greater than zero")
	ErrInvalidPerShare     = errors.New("per_share must be greater than zero")
	ErrInvalidCurrency     = errors.New("currency must be 'TRY' or 'USD'")
	ErrPaymentDateRequired = errors.New("payment_date is required")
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
}

type Service interface {
	CreateManual(ctx context.Context, userID uuid.UUID, in ManualInput) (*models.Dividend, error)
	List(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
	// SyncUS pulls dividends from Finnhub for US stock investments (of one
	// user, or everyone when userID is nil) and stores new ones. Returns the
	// number of inserted rows.
	SyncUS(ctx context.Context, userID *uuid.UUID) (int, error)
}

// FetchFunc fetches dividends for a symbol (externalapi.FetchUSDividends in production).
type FetchFunc func(ctx context.Context, symbol string, from, to time.Time) ([]externalapi.FinnhubDividend, error)

type dividendService struct {
	repo  Repository
	fetch FetchFunc
	now   func() time.Time
	// delay between Finnhub calls (60 req/min free tier).
	delay time.Duration
}

func NewService(repo Repository) Service {
	return &dividendService{repo: repo, fetch: externalapi.FetchUSDividends, now: time.Now, delay: 1100 * time.Millisecond}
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
	return d, nil
}

func (s *dividendService) List(ctx context.Context, userID uuid.UUID, from, to *time.Time) ([]models.Dividend, error) {
	return s.repo.ListByUser(ctx, userID, from, to)
}

func (s *dividendService) Delete(ctx context.Context, id, userID uuid.UUID) error {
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
