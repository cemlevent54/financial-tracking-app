package investments

import (
	"context"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/instrumentprices"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestConvertUSDToTRY(t *testing.T) {
	if v, err := ConvertUSDToTRY(200, 40); err != nil || v != 8000 {
		t.Fatalf("got %v, %v", v, err)
	}
	for _, rate := range []float64{0, -1} {
		if _, err := ConvertUSDToTRY(200, rate); err != ErrExchangeRateUnavailable {
			t.Fatalf("rate %v: expected ErrExchangeRateUnavailable, got %v", rate, err)
		}
	}
}

type fakeInvRepo struct {
	Repository
	inv         *models.Investment
	upsertCalls int
	value       float64
}

func (f *fakeInvRepo) GetByID(context.Context, uuid.UUID, uuid.UUID) (*models.Investment, error) {
	return f.inv, nil
}
func (f *fakeInvRepo) GetInstrumentType(context.Context, uuid.UUID) (string, error) { return "hisse", nil }
func (f *fakeInvRepo) SumQuantity(context.Context, uuid.UUID) (float64, error)      { return 2, nil }
func (f *fakeInvRepo) UpsertAutoValue(_ context.Context, _ uuid.UUID, value float64, _ time.Time) (*models.InvestmentValue, error) {
	f.upsertCalls++
	f.value = value
	return &models.InvestmentValue{}, nil
}

type noRates struct{}

func (noRates) Create(context.Context, string, float64, time.Time) (*models.ExchangeRate, error) {
	return nil, nil
}
func (noRates) List(context.Context, string) ([]models.ExchangeRate, error) { return nil, nil }
func (noRates) Latest(context.Context, string) (*models.ExchangeRate, error) {
	return nil, exchangerates.ErrExchangeRateNotFound
}

// Regresyon (Aşama 1): kur yokken US enstrümanının ham USD fiyatı TRY gibi
// kaydedilmemeli — hata dönmeli ve UpsertAutoValue hiç çağrılmamalı.
func TestComputeValue_USWithoutRateFailsWithoutWriting(t *testing.T) {
	sym, market := "AAPL", "US"
	repo := &fakeInvRepo{inv: &models.Investment{SymbolCode: &sym, InstrumentMarket: &market}}
	svc := NewService(repo, nil, noRates{}, nil)

	_, err := svc.ComputeValue(context.Background(), uuid.New(), uuid.New())
	if err != ErrExchangeRateUnavailable {
		t.Fatalf("expected ErrExchangeRateUnavailable, got %v", err)
	}
	if repo.upsertCalls != 0 {
		t.Fatalf("UpsertAutoValue called %d times", repo.upsertCalls)
	}
}

type fakeTypeRepo struct {
	Repository
	saved      *models.InvestmentType
	setPricing bool
}

func (f *fakeTypeRepo) CreateType(_ context.Context, t *models.InvestmentType) error {
	f.saved = t
	return nil
}
func (f *fakeTypeRepo) UpdateType(_ context.Context, t *models.InvestmentType, setPricing bool) error {
	f.saved, f.setPricing = t, setPricing
	return nil
}

func TestPricingClassOnTypes(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		name string
		in   *string
		want string // "" → nil
		set  bool
		err  error
	}{
		{"alan yok: güncellemede korunur", nil, "", false, nil},
		{"boş: elle", str(""), "", true, nil},
		{"geçerli", str("altin"), "altin", true, nil},
		{"geçersiz", str("Hisse"), "", false, ErrInvalidPricingClass},
	}
	for _, c := range cases {
		repo := &fakeTypeRepo{}
		svc := NewService(repo, nil, noRates{}, nil)
		check := func(op string, err error) {
			if err != c.err {
				t.Fatalf("%s/%s: err = %v, want %v", c.name, op, err, c.err)
			}
			if err != nil {
				if repo.saved != nil {
					t.Fatalf("%s/%s: hatalı değer kaydedildi", c.name, op)
				}
				return
			}
			got := ""
			if repo.saved.PricingClass != nil {
				got = *repo.saved.PricingClass
			}
			if got != c.want {
				t.Fatalf("%s/%s: class = %q, want %q", c.name, op, got, c.want)
			}
		}
		_, err := svc.CreateType(context.Background(), uuid.New(), "ABD ETF", "#fff", c.in)
		check("create", err)
		_, err = svc.UpdateType(context.Background(), uuid.New(), uuid.New(), "ABD ETF", "#fff", c.in)
		check("update", err)
		if repo.setPricing != c.set {
			t.Fatalf("%s: setPricing = %v, want %v", c.name, repo.setPricing, c.set)
		}
	}
}

type fakePrices struct {
	instrumentprices.Service
	price *models.InstrumentPrice
}

func (f fakePrices) Latest(context.Context, string, string) (*models.InstrumentPrice, error) {
	if f.price == nil {
		return nil, instrumentprices.ErrInstrumentPriceNotFound
	}
	return f.price, nil
}

// DEMO_MODE: değer kayıtlı fiyatla hesaplanır; fiyat yoksa anlaşılır hata döner.
func TestComputeValue_StoredPrices(t *testing.T) {
	code, market := "THYAO", "TR"
	newRepo := func() *fakeInvRepo {
		return &fakeInvRepo{inv: &models.Investment{SymbolCode: &code, InstrumentMarket: &market}}
	}
	repo := newRepo()
	svc := NewService(repo, fakePrices{price: &models.InstrumentPrice{Price: 342.75, Market: "TR"}}, noRates{}, nil, WithStoredPrices(true))
	if _, err := svc.ComputeValue(context.Background(), uuid.New(), uuid.New()); err != nil || repo.upsertCalls != 1 || repo.value != 685.5 {
		t.Fatalf("err=%v calls=%d value=%v", err, repo.upsertCalls, repo.value)
	}
	for name, p := range map[string]*models.InstrumentPrice{"fiyat yok": nil, "başka piyasa": {Price: 1, Market: "US"}} {
		repo := newRepo()
		svc := NewService(repo, fakePrices{price: p}, noRates{}, nil, WithStoredPrices(true))
		if _, err := svc.ComputeValue(context.Background(), uuid.New(), uuid.New()); err != ErrDemoPriceNotAvailable || repo.upsertCalls != 0 {
			t.Fatalf("%s: err=%v calls=%d", name, err, repo.upsertCalls)
		}
	}
}
