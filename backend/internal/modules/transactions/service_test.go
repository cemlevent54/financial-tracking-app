package transactions

import (
	"context"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSignedAmount(t *testing.T) {
	cases := []struct {
		typ, dir string
		want     float64
	}{
		{"income", "", 100},
		{"expense", "", -100},
		{"transfer", "out", -100},
		{"transfer", "", -100}, // eski kayıtlar: varsayılan kasadan çıkış
		{"transfer", "in", 100},
		{"expense", "in", -100}, // yön sadece transfer için anlamlı
	}
	for _, c := range cases {
		if got := signedAmount(c.typ, c.dir, 100); got != c.want {
			t.Errorf("signedAmount(%s,%s) = %v, want %v", c.typ, c.dir, got, c.want)
		}
	}
}

func TestNormalizeTransferDirection(t *testing.T) {
	if d, _ := normalizeTransferDirection("transfer", ""); d != TransferOut {
		t.Errorf("default = %q", d)
	}
	if d, _ := normalizeTransferDirection("income", "in"); d != TransferOut {
		t.Errorf("non-transfer must normalize to out, got %q", d)
	}
	if _, err := normalizeTransferDirection("transfer", "up"); err != ErrInvalidTransferDirection {
		t.Errorf("expected ErrInvalidTransferDirection, got %v", err)
	}
}

// --- fakes ---------------------------------------------------------------

type adjustCall struct {
	delta    float64
	currency string
}

type fakeRepo struct {
	accountCurrency string
	adjusts         []adjustCall
	stored          map[uuid.UUID]*models.Transaction
}

func newFakeRepo(cur string) *fakeRepo {
	return &fakeRepo{accountCurrency: cur, stored: map[uuid.UUID]*models.Transaction{}}
}

func (f *fakeRepo) Create(_ context.Context, t *models.Transaction) error {
	cp := *t
	f.stored[t.ID] = &cp
	return nil
}
func (f *fakeRepo) List(context.Context, uuid.UUID, ListFilter) ([]models.Transaction, error) {
	return nil, nil
}
func (f *fakeRepo) GetByID(_ context.Context, id, _ uuid.UUID) (*models.Transaction, error) {
	t, ok := f.stored[id]
	if !ok {
		return nil, ErrTransactionNotFound
	}
	cp := *t
	return &cp, nil
}
func (f *fakeRepo) Update(_ context.Context, t *models.Transaction) error {
	cp := *t
	f.stored[t.ID] = &cp
	return nil
}
func (f *fakeRepo) UpdateStatus(_ context.Context, id, _ uuid.UUID, status string) (*models.Transaction, error) {
	f.stored[id].Status = status
	cp := *f.stored[id]
	return &cp, nil
}
func (f *fakeRepo) Delete(_ context.Context, id, _ uuid.UUID) error {
	delete(f.stored, id)
	return nil
}
func (f *fakeRepo) AdjustAccountBalance(_ context.Context, _ uuid.UUID, delta float64, currency, _ string) error {
	f.adjusts = append(f.adjusts, adjustCall{delta, currency})
	return nil
}
func (f *fakeRepo) GetAccountCurrency(context.Context, uuid.UUID) (string, error) {
	return f.accountCurrency, nil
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

func create(t *testing.T, svc Service, in CreateInput) *models.Transaction {
	t.Helper()
	tx, err := svc.Create(context.Background(), uuid.New(), in)
	if err != nil {
		t.Fatal(err)
	}
	return tx
}

func TestCreate_TransferDirectionsAdjustCash(t *testing.T) {
	repo := newFakeRepo("TRY")
	svc := NewService(repo, fakeRates{rate: 40})
	acc := uuid.New()
	base := CreateInput{Type: "transfer", CategoryID: uuid.New(), AccountID: &acc, Amount: 300, Currency: "TRY", Status: "paid"}

	create(t, svc, base) // varsayılan: out
	in := base
	in.TransferDirection = "in"
	in.Amount = 50
	create(t, svc, in)

	if len(repo.adjusts) != 2 || repo.adjusts[0].delta != -300 || repo.adjusts[1].delta != 50 {
		t.Fatalf("adjusts = %+v", repo.adjusts)
	}
}

func TestCreate_CrossCurrencyConversion(t *testing.T) {
	acc := uuid.New()

	// USD işlem, TRY hesap → kurla çarpılır.
	repo := newFakeRepo("TRY")
	create(t, NewService(repo, fakeRates{rate: 40}), CreateInput{Type: "expense", CategoryID: uuid.New(), AccountID: &acc,
		Amount: 10, Currency: "USD", Status: "paid"})
	if repo.adjusts[0].delta != -400 || repo.adjusts[0].currency != "TRY" {
		t.Fatalf("USD→TRY adjust = %+v", repo.adjusts[0])
	}

	// TRY işlem, USD hesap → kura bölünür.
	repo = newFakeRepo("USD")
	create(t, NewService(repo, fakeRates{rate: 40}), CreateInput{Type: "income", CategoryID: uuid.New(), AccountID: &acc,
		Amount: 400, Currency: "TRY", Status: "paid"})
	if repo.adjusts[0].delta != 10 || repo.adjusts[0].currency != "USD" {
		t.Fatalf("TRY→USD adjust = %+v", repo.adjusts[0])
	}

	// Kur yoksa çapraz işlem bakiyeye yansıtılamaz → hata.
	repo = newFakeRepo("TRY")
	_, err := NewService(repo, fakeRates{}).Create(context.Background(), uuid.New(), CreateInput{Type: "expense",
		CategoryID: uuid.New(), AccountID: &acc, Amount: 10, Currency: "USD", Status: "paid"})
	if err == nil {
		t.Fatal("expected error without USDTRY rate")
	}
}

func TestPendingTransactionDoesNotTouchBalanceUntilPaid(t *testing.T) {
	repo := newFakeRepo("TRY")
	svc := NewService(repo, fakeRates{rate: 40})
	acc := uuid.New()
	tx := create(t, svc, CreateInput{Type: "transfer", TransferDirection: "in", CategoryID: uuid.New(), AccountID: &acc,
		Amount: 75, Currency: "TRY"})
	if len(repo.adjusts) != 0 {
		t.Fatalf("pending must not adjust: %+v", repo.adjusts)
	}
	if _, err := svc.UpdateStatus(context.Background(), tx.ID, tx.UserID, "paid"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(context.Background(), tx.ID, tx.UserID); err != nil {
		t.Fatal(err)
	}
	// paid → +75, delete → -75 (geri alınır)
	if len(repo.adjusts) != 2 || repo.adjusts[0].delta != 75 || repo.adjusts[1].delta != -75 {
		t.Fatalf("adjusts = %+v", repo.adjusts)
	}
}
