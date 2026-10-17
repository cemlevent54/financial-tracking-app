package goals

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired          = apperr.Required.Field("name")
	ErrInvalidTarget         = apperr.MustBePositive.Field("target_amount")
	ErrInvalidCurrent        = apperr.MustBeNonNeg.Field("current_amount")
	ErrInvalidCurrency       = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidTrackingMode   = apperr.InvalidEnum.Field("tracking_mode").With("allowed", "manual, net_worth, portfolio, cash")
	ErrCurrentAmountRequired = apperr.Define("goals.current_amount_required", http.StatusBadRequest, "current_amount is required for manual goals", "Manuel hedeflerde mevcut tutar zorunlu.")
)

const (
	ModeManual    = "manual"
	ModeNetWorth  = "net_worth"
	ModePortfolio = "portfolio"
	ModeCash      = "cash"
)

// BalanceSource supplies the user's live totals in TRY (implemented by
// networth.Repository — same formulas as the Net Varlık page).
type BalanceSource interface {
	SumCashTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)
	SumInvestmentTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)
	SumDebtTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)
}

type Input struct {
	Name          string
	TargetAmount  float64
	CurrentAmount *float64
	TrackingMode  string
	Currency      string
	TargetDate    *time.Time
	Note          *string
}

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, in Input) (*models.FinancialGoal, error)
	// List returns active goals with progress computed live.
	List(ctx context.Context, userID uuid.UUID) ([]models.FinancialGoal, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.FinancialGoal, error)
	Update(ctx context.Context, id, userID uuid.UUID, in Input) (*models.FinancialGoal, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type goalService struct {
	repo     Repository
	balances BalanceSource
	rateSvc  exchangerates.Service
}

func NewService(repo Repository, balances BalanceSource, rateSvc exchangerates.Service) Service {
	return &goalService{repo: repo, balances: balances, rateSvc: rateSvc}
}

func normalize(in Input) (Input, error) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		return in, ErrNameRequired
	}
	if in.TargetAmount <= 0 {
		return in, ErrInvalidTarget
	}
	if in.Currency == "" {
		in.Currency = "TRY"
	}
	if in.Currency != "TRY" && in.Currency != "USD" {
		return in, ErrInvalidCurrency
	}
	if in.TrackingMode == "" {
		in.TrackingMode = ModeManual
	}
	switch in.TrackingMode {
	case ModeManual:
		if in.CurrentAmount == nil {
			return in, ErrCurrentAmountRequired
		}
		if *in.CurrentAmount < 0 {
			return in, ErrInvalidCurrent
		}
	case ModeNetWorth, ModePortfolio, ModeCash:
		// Otomatik modlarda ilerleme canlı hesaplanır; elle girilen değer saklanmaz.
		in.CurrentAmount = nil
	default:
		return in, ErrInvalidTrackingMode
	}
	return in, nil
}

// ProgressPct returns current/target as a percentage clamped to [0, 100],
// rounded to one decimal.
func ProgressPct(current, target float64) float64 {
	if target <= 0 {
		return 0
	}
	pct := current / target * 100
	pct = math.Max(0, math.Min(100, pct))
	return math.Round(pct*10) / 10
}

// TRYToGoalCurrency converts a TRY total into the goal's currency.
func TRYToGoalCurrency(tryValue float64, currency string, usdRate float64) (float64, bool) {
	if currency == "TRY" {
		return tryValue, true
	}
	if usdRate <= 0 {
		return 0, false
	}
	return tryValue / usdRate, true
}

// totals lazily loads the TRY totals needed by auto goals (once per call).
type totals struct {
	loaded             bool
	ok                 bool
	rate               float64
	cash, invest, debt float64
}

func (s *goalService) loadTotals(ctx context.Context, userID uuid.UUID, t *totals) {
	if t.loaded {
		return
	}
	t.loaded = true
	rate, err := s.rateSvc.Latest(ctx, "USDTRY")
	if err != nil || rate == nil || rate.Rate <= 0 {
		return
	}
	t.rate = rate.Rate
	if t.cash, err = s.balances.SumCashTRY(ctx, userID, t.rate); err != nil {
		return
	}
	if t.invest, err = s.balances.SumInvestmentTRY(ctx, userID, t.rate); err != nil {
		return
	}
	if t.debt, err = s.balances.SumDebtTRY(ctx, userID, t.rate); err != nil {
		return
	}
	t.ok = true
}

func (s *goalService) fillProgress(ctx context.Context, g *models.FinancialGoal, t *totals) {
	var current float64
	if g.TrackingMode == ModeManual {
		if g.CurrentAmount == nil {
			return
		}
		current = *g.CurrentAmount
	} else {
		s.loadTotals(ctx, g.UserID, t)
		if !t.ok {
			return // kur/bakiye yoksa ilerleme bilinmiyor — tahmin yazma
		}
		var tryValue float64
		switch g.TrackingMode {
		case ModeNetWorth:
			tryValue = t.cash + t.invest - t.debt
		case ModePortfolio:
			tryValue = t.invest
		case ModeCash:
			tryValue = t.cash
		}
		v, ok := TRYToGoalCurrency(tryValue, g.Currency, t.rate)
		if !ok {
			return
		}
		current = math.Round(v*100) / 100
	}
	pct := ProgressPct(current, g.TargetAmount)
	g.ProgressAmount = &current
	g.ProgressPct = &pct
}

func (s *goalService) Create(ctx context.Context, userID uuid.UUID, in Input) (*models.FinancialGoal, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	g := &models.FinancialGoal{
		ID:            uuid.New(),
		UserID:        userID,
		Name:          in.Name,
		TargetAmount:  in.TargetAmount,
		CurrentAmount: in.CurrentAmount,
		TrackingMode:  in.TrackingMode,
		Currency:      in.Currency,
		TargetDate:    in.TargetDate,
		Note:          in.Note,
		IsActive:      true,
	}
	if err := s.repo.Create(ctx, g); err != nil {
		return nil, err
	}
	s.fillProgress(ctx, g, &totals{})
	return g, nil
}

func (s *goalService) List(ctx context.Context, userID uuid.UUID) ([]models.FinancialGoal, error) {
	list, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	t := &totals{}
	for i := range list {
		s.fillProgress(ctx, &list[i], t)
	}
	return list, nil
}

func (s *goalService) Get(ctx context.Context, id, userID uuid.UUID) (*models.FinancialGoal, error) {
	g, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	s.fillProgress(ctx, g, &totals{})
	return g, nil
}

func (s *goalService) Update(ctx context.Context, id, userID uuid.UUID, in Input) (*models.FinancialGoal, error) {
	in, err := normalize(in)
	if err != nil {
		return nil, err
	}
	g := &models.FinancialGoal{
		ID:            id,
		UserID:        userID,
		Name:          in.Name,
		TargetAmount:  in.TargetAmount,
		CurrentAmount: in.CurrentAmount,
		TrackingMode:  in.TrackingMode,
		Currency:      in.Currency,
		TargetDate:    in.TargetDate,
		Note:          in.Note,
	}
	if err := s.repo.Update(ctx, g); err != nil {
		return nil, err
	}
	s.fillProgress(ctx, g, &totals{})
	return g, nil
}

func (s *goalService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}
