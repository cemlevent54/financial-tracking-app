package dividends

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestBuildAutoDividend(t *testing.T) {
	inv := uuid.New()
	d, ok := BuildAutoDividend(inv, externalapi.FinnhubDividend{Date: "2026-08-11", PayDate: "2026-08-14", Amount: 0.26}, 10)
	if !ok {
		t.Fatal("expected ok")
	}
	if d.Amount != 2.6 || *d.PerShare != 0.26 || d.Currency != "USD" || d.Source != "finnhub" {
		t.Fatalf("unexpected dividend: %+v", d)
	}
	if d.PaymentDate.Format(dateLayout) != "2026-08-14" || d.ExDate.Format(dateLayout) != "2026-08-11" {
		t.Fatalf("dates wrong: pay=%v ex=%v", d.PaymentDate, d.ExDate)
	}

	if _, ok := BuildAutoDividend(inv, externalapi.FinnhubDividend{Date: "2026-08-11", Amount: 0.26}, 0); ok {
		t.Fatal("zero quantity must be skipped")
	}
	if _, ok := BuildAutoDividend(inv, externalapi.FinnhubDividend{Date: "bad", Amount: 0.26}, 5); ok {
		t.Fatal("bad date must be skipped")
	}
	if _, ok := BuildAutoDividend(inv, externalapi.FinnhubDividend{Date: "2026-08-11", Amount: 1, Currency: "EUR"}, 5); ok {
		t.Fatal("unsupported currency must be skipped")
	}
	noPay, _ := BuildAutoDividend(inv, externalapi.FinnhubDividend{Date: "2026-08-11", Amount: 1}, 1)
	if !noPay.PaymentDate.Equal(*noPay.ExDate) {
		t.Fatal("missing payDate should fall back to ex-date")
	}
}

type fakeRepo struct {
	holdings []USHolding
	qty      map[uuid.UUID]float64
	stored   map[string]bool
	inserted []models.Dividend
}

func (f *fakeRepo) Create(context.Context, *models.Dividend) error { return nil }
func (f *fakeRepo) UpsertAuto(_ context.Context, d *models.Dividend) (bool, error) {
	key := d.InvestmentID.String() + d.ExDate.Format(dateLayout)
	if f.stored[key] {
		return false, nil
	}
	f.stored[key] = true
	f.inserted = append(f.inserted, *d)
	return true, nil
}
func (f *fakeRepo) ListByUser(context.Context, uuid.UUID, *time.Time, *time.Time) ([]models.Dividend, error) {
	return nil, nil
}
func (f *fakeRepo) Delete(context.Context, uuid.UUID, uuid.UUID) error { return nil }
func (f *fakeRepo) InvestmentOwned(context.Context, uuid.UUID, uuid.UUID) (string, error) {
	return "USD", nil
}
func (f *fakeRepo) ListUSHoldings(context.Context, *uuid.UUID) ([]USHolding, error) {
	return f.holdings, nil
}
func (f *fakeRepo) QuantityAt(_ context.Context, id uuid.UUID, _ time.Time) (float64, error) {
	return f.qty[id], nil
}

func TestSyncUS_IsIdempotentAndFetchesEachSymbolOnce(t *testing.T) {
	a, b, c := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeRepo{
		holdings: []USHolding{{InvestmentID: a, Symbol: "AAPL"}, {InvestmentID: b, Symbol: "AAPL"}, {InvestmentID: c, Symbol: "MSFT"}},
		qty:      map[uuid.UUID]float64{a: 10, b: 0, c: 4},
		stored:   map[string]bool{},
	}
	calls := map[string]int{}
	svc := &dividendService{
		repo: repo,
		now:  func() time.Time { return time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC) },
		fetch: func(_ context.Context, symbol string, _, _ time.Time) ([]externalapi.FinnhubDividend, error) {
			calls[symbol]++
			return []externalapi.FinnhubDividend{{Date: "2026-08-11", PayDate: "2026-08-14", Amount: 0.5}}, nil
		},
	}

	n, err := svc.SyncUS(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 { // b held 0 shares → skipped
		t.Fatalf("inserted = %d, want 2", n)
	}
	if calls["AAPL"] != 1 || calls["MSFT"] != 1 {
		t.Fatalf("expected one fetch per symbol, got %v", calls)
	}
	if n2, _ := svc.SyncUS(context.Background(), nil); n2 != 0 {
		t.Fatalf("second sync inserted %d, want 0", n2)
	}
}
