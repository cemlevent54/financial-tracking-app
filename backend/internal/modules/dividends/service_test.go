package dividends

import (
	"context"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/transactions"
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

	// RecordCash / Delete
	dividends   map[uuid.UUID]*models.Dividend
	ownAccounts map[uuid.UUID]bool
	categoryID  uuid.UUID
	deleted     []uuid.UUID
}

func (f *fakeRepo) GetOwned(_ context.Context, id, _ uuid.UUID) (*models.Dividend, error) {
	d, ok := f.dividends[id]
	if !ok {
		return nil, ErrDividendNotFound
	}
	cp := *d
	return &cp, nil
}
func (f *fakeRepo) SetTransaction(_ context.Context, id uuid.UUID, txID *uuid.UUID) error {
	f.dividends[id].TransactionID = txID
	return nil
}
func (f *fakeRepo) AccountOwned(_ context.Context, accountID, _ uuid.UUID) error {
	if !f.ownAccounts[accountID] {
		return ErrAccountNotFound
	}
	return nil
}
func (f *fakeRepo) DividendCategory(context.Context, uuid.UUID) (uuid.UUID, error) {
	return f.categoryID, nil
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
func (f *fakeRepo) Delete(_ context.Context, id, _ uuid.UUID) error {
	f.deleted = append(f.deleted, id)
	delete(f.dividends, id)
	return nil
}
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

type fakeCash struct {
	created []transactions.CreateInput
	deleted []uuid.UUID
}

func (f *fakeCash) Create(_ context.Context, _ uuid.UUID, in transactions.CreateInput) (*models.Transaction, error) {
	f.created = append(f.created, in)
	return &models.Transaction{ID: uuid.New()}, nil
}
func (f *fakeCash) Delete(_ context.Context, id, _ uuid.UUID) error {
	f.deleted = append(f.deleted, id)
	return nil
}

func newCashFixture(payDate time.Time) (*fakeRepo, *fakeCash, *dividendService, uuid.UUID, uuid.UUID) {
	divID, acc := uuid.New(), uuid.New()
	repo := &fakeRepo{
		dividends:   map[uuid.UUID]*models.Dividend{divID: {ID: divID, Amount: 12.5, Currency: "USD", PaymentDate: payDate, InvestmentName: "Apple"}},
		ownAccounts: map[uuid.UUID]bool{acc: true},
		categoryID:  uuid.New(),
	}
	cash := &fakeCash{}
	svc := &dividendService{repo: repo, cash: cash,
		now: func() time.Time { return time.Date(2026, 10, 10, 12, 0, 0, 0, time.UTC) }}
	return repo, cash, svc, divID, acc
}

func TestRecordCash_CreatesLinkedIncomeOnce(t *testing.T) {
	repo, cash, svc, divID, acc := newCashFixture(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	d, err := svc.RecordCash(context.Background(), divID, uuid.New(), acc)
	if err != nil {
		t.Fatal(err)
	}
	in := cash.created[0]
	if in.Type != "income" || in.Amount != 12.5 || in.Currency != "USD" || in.Status != "paid" ||
		*in.AccountID != acc || in.CategoryID != repo.categoryID {
		t.Fatalf("income transaction = %+v", in)
	}
	if d.TransactionID == nil || repo.dividends[divID].TransactionID == nil {
		t.Fatal("dividend should be linked to the transaction")
	}
	if _, err := svc.RecordCash(context.Background(), divID, uuid.New(), acc); err != ErrAlreadyRecorded {
		t.Fatalf("second record: expected ErrAlreadyRecorded, got %v", err)
	}
	if len(cash.created) != 1 {
		t.Fatal("must not create a second transaction")
	}
}

func TestRecordCash_FuturePaymentIsPendingAndForeignAccountRejected(t *testing.T) {
	_, cash, svc, divID, acc := newCashFixture(time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if _, err := svc.RecordCash(context.Background(), divID, uuid.New(), uuid.New()); err != ErrAccountNotFound {
		t.Fatalf("foreign account: expected ErrAccountNotFound, got %v", err)
	}
	if _, err := svc.RecordCash(context.Background(), divID, uuid.New(), acc); err != nil {
		t.Fatal(err)
	}
	if cash.created[0].Status != "pending" {
		t.Fatalf("future payment should be pending, got %q", cash.created[0].Status)
	}
}

func TestDelete_RemovesLinkedTransaction(t *testing.T) {
	repo, cash, svc, divID, acc := newCashFixture(time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC))
	d, _ := svc.RecordCash(context.Background(), divID, uuid.New(), acc)
	if err := svc.Delete(context.Background(), divID, uuid.New()); err != nil {
		t.Fatal(err)
	}
	if len(cash.deleted) != 1 || cash.deleted[0] != *d.TransactionID {
		t.Fatalf("linked transaction not deleted: %v", cash.deleted)
	}
	if len(repo.deleted) != 1 {
		t.Fatal("dividend not deleted")
	}
}

// DEMO_MODE: senkronizasyon Finnhub'a hiç gitmeden reddedilir.
func TestSyncUS_Disabled(t *testing.T) {
	svc := NewService(&fakeRepo{holdings: []USHolding{{Symbol: "VOO"}}}, nil, WithSyncDisabled(true)).(*dividendService)
	svc.fetch = func(context.Context, string, time.Time, time.Time) ([]externalapi.FinnhubDividend, error) {
		t.Fatal("dış istek atıldı")
		return nil, nil
	}
	if _, err := svc.SyncUS(context.Background(), nil); err != ErrSyncDisabled {
		t.Fatalf("err = %v", err)
	}
}
