package networth

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var ErrExchangeRateRequired = apperr.Define("networth.usd_rate_required", http.StatusBadRequest, "no exchange rate available; add a USDTRY rate first", "USD/TRY kuru bulunamadı; önce bir kur ekle.")

const usdtryPair = "USDTRY"

type Service interface {
	Compute(ctx context.Context, userID uuid.UUID, snapshotDate time.Time, source string, note *string) (*models.NetWorthSnapshot, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.NetWorthSnapshot, error)
	Latest(ctx context.Context, userID uuid.UUID) (*models.NetWorthSnapshot, error)
}

type netWorthService struct {
	repo    Repository
	rateSvc exchangerates.Service
}

func NewService(repo Repository, rateSvc exchangerates.Service) Service {
	return &netWorthService{repo: repo, rateSvc: rateSvc}
}

func (s *netWorthService) Compute(ctx context.Context, userID uuid.UUID, snapshotDate time.Time, source string, note *string) (*models.NetWorthSnapshot, error) {
	rate, err := s.rateSvc.Latest(ctx, usdtryPair)
	if err != nil {
		if errors.Is(err, exchangerates.ErrExchangeRateNotFound) {
			return nil, ErrExchangeRateRequired
		}
		return nil, err
	}

	cash, err := s.repo.SumCashTRY(ctx, userID, rate.Rate)
	if err != nil {
		return nil, err
	}
	investment, err := s.repo.SumInvestmentTRY(ctx, userID, rate.Rate)
	if err != nil {
		return nil, err
	}
	debt, err := s.repo.SumDebtTRY(ctx, userID, rate.Rate)
	if err != nil {
		return nil, err
	}

	if snapshotDate.IsZero() {
		snapshotDate = time.Now()
	}

	snap := &models.NetWorthSnapshot{
		ID:                 uuid.New(),
		UserID:             userID,
		SnapshotDate:       snapshotDate,
		TotalCashTRY:       cash,
		TotalInvestmentTRY: investment,
		TotalDebtTRY:       debt,
		NetWorthTRY:        cash + investment - debt,
		ExchangeRateUsed:   rate.Rate,
		Source:             source,
		Note:               note,
	}
	if err := s.repo.UpsertSnapshot(ctx, snap); err != nil {
		return nil, err
	}
	return snap, nil
}

func (s *netWorthService) List(ctx context.Context, userID uuid.UUID) ([]models.NetWorthSnapshot, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *netWorthService) Latest(ctx context.Context, userID uuid.UUID) (*models.NetWorthSnapshot, error) {
	return s.repo.LatestByUser(ctx, userID)
}
