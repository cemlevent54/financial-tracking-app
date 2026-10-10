package networth

import (
	"context"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeRepo struct {
	cash, inv, debt float64
	gotRate         float64
	saved           *models.NetWorthSnapshot
}

func (f *fakeRepo) SumCashTRY(_ context.Context, _ uuid.UUID, r float64) (float64, error) {
	f.gotRate = r
	return f.cash, nil
}
func (f *fakeRepo) SumInvestmentTRY(context.Context, uuid.UUID, float64) (float64, error) {
	return f.inv, nil
}
func (f *fakeRepo) SumDebtTRY(context.Context, uuid.UUID, float64) (float64, error) {
	return f.debt, nil
}
func (f *fakeRepo) UpsertSnapshot(_ context.Context, s *models.NetWorthSnapshot) error {
	f.saved = s
	return nil
}
func (f *fakeRepo) ListByUser(context.Context, uuid.UUID) ([]models.NetWorthSnapshot, error) {
	return nil, nil
}
func (f *fakeRepo) LatestByUser(context.Context, uuid.UUID) (*models.NetWorthSnapshot, error) {
	return nil, nil
}

type fakeRates struct{ rate float64 }

func (f fakeRates) Create(context.Context, string, float64, time.Time) (*models.ExchangeRate, error) {
	return nil, nil
}
func (f fakeRates) List(context.Context, string) ([]models.ExchangeRate, error) { return nil, nil }
func (f fakeRates) Latest(context.Context, string) (*models.ExchangeRate, error) {
	if f.rate <= 0 {
		return nil, exchangerates.ErrExchangeRateNotFound
	}
	return &models.ExchangeRate{Rate: f.rate}, nil
}

func TestCompute_NetWorthFormula(t *testing.T) {
	repo := &fakeRepo{cash: 750, inv: 8000, debt: 1400}
	snap, err := NewService(repo, fakeRates{rate: 40}).Compute(context.Background(), uuid.New(), time.Time{}, "manual", nil)
	if err != nil {
		t.Fatal(err)
	}
	if snap.NetWorthTRY != 7350 || snap.ExchangeRateUsed != 40 || repo.gotRate != 40 {
		t.Fatalf("snapshot = %+v (rate passed %v)", snap, repo.gotRate)
	}
	if snap.SnapshotDate.IsZero() || repo.saved != snap {
		t.Fatal("snapshot should default to now and be persisted")
	}
}

func TestCompute_RequiresExchangeRate(t *testing.T) {
	_, err := NewService(&fakeRepo{}, fakeRates{}).Compute(context.Background(), uuid.New(), time.Now(), "manual", nil)
	if err != ErrExchangeRateRequired {
		t.Fatalf("expected ErrExchangeRateRequired, got %v", err)
	}
}
