package investments

import (
	"context"
	"errors"
	"finans-app-backend/infrastructure/externalapi"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/instrumentprices"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNameRequired           = apperr.Required.Field("name")
	ErrColorHexRequired       = apperr.Required.Field("color_hex")
	ErrInvalidCurrency        = apperr.InvalidEnum.Field("currency").With("allowed", "TRY, USD")
	ErrInvalidPricingClass    = apperr.InvalidEnum.Field("pricing_class").With("allowed", "hisse, fon, doviz, altin")
	ErrInvestmentTypeRequired = apperr.Required.Field("investment_type_id")
	ErrInvalidValue           = apperr.MustBePositive.Field("value")

	// Faz 2.5 — symbol_code / instrument_market / unit-transaction errors.
	ErrInstrumentMarketRequired   = apperr.Define("investments.market_required", http.StatusBadRequest, "instrument_market is required when symbol_code is set", "Sembol kodu girildiğinde piyasa (TR/US) zorunlu.")
	ErrInstrumentMarketNotAllowed = apperr.Define("investments.market_not_allowed", http.StatusBadRequest, "instrument_market must be empty when symbol_code is not set", "Sembol kodu yoksa piyasa boş bırakılmalı.")
	ErrInvalidInstrumentMarket    = apperr.InvalidEnum.Field("instrument_market").With("allowed", "TR, US")
	ErrSymbolCodeRequired         = apperr.Define("investments.symbol_code_required", http.StatusBadRequest, "this investment has no symbol_code; unit transactions are only for stock/fund investments", "Bu yatırımın sembol kodu yok; adet hareketi yalnızca hisse/fon yatırımlarında kullanılır.")
	ErrInvalidQuantityDelta       = apperr.MustNotBeZero.Field("quantity_delta")
	ErrNotInstrumentBacked        = apperr.Define("investments.not_instrument_backed", http.StatusBadRequest, "the investment type has no pricing class; select one for automatic pricing", "Otomatik fiyatlama için yatırım türünün fiyatlama sınıfı seçilmeli (Ayarlar > Kategoriler).")
	ErrNoQuantity                 = apperr.Define("investments.no_quantity", http.StatusBadRequest, "no unit transactions recorded yet for this investment", "Bu yatırım için henüz adet hareketi yok.")
	ErrPriceNotAvailable          = apperr.Define("investments.price_not_available", http.StatusBadRequest, "symbol_code was not found in the live CollectAPI price list", "Sembol kodu canlı fiyat listesinde bulunamadı.")
	// ErrDemoPriceNotAvailable: demo mode never calls a provider, so only
	// instruments with a stored price can be valued.
	ErrDemoPriceNotAvailable = apperr.Define("investments.demo_price_not_available", http.StatusBadRequest, "demo mode uses stored prices only and there is none for this symbol_code", "Demo modunda yalnızca kayıtlı örnek fiyatlar kullanılır; bu sembol için kayıtlı fiyat yok.")
	// ErrExchangeRateUnavailable is returned for US-market instruments when no
	// valid USDTRY rate exists in exchange_rates — the USD price must never be
	// stored as if it were TRY.
	ErrExchangeRateUnavailable = apperr.Define("investments.usd_rate_unavailable", http.StatusBadRequest, "USDTRY exchange rate is not available; US instrument value cannot be converted to TRY", "USD/TRY kuru olmadığı için ABD varlığının değeri TL'ye çevrilemedi.")
)

const defaultCurrency = "TRY"
const manualSource = "manual"

type Service interface {
	CreateType(ctx context.Context, userID uuid.UUID, name, colorHex string, pricingClass *string) (*models.InvestmentType, error)
	ListTypes(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error)
	// UpdateType keeps the stored pricing class when pricingClass is nil and
	// clears it (priced by hand) when it is "".
	UpdateType(ctx context.Context, id, userID uuid.UUID, name, colorHex string, pricingClass *string) (*models.InvestmentType, error)

	Create(ctx context.Context, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, symbolCode, instrumentMarket, note *string) (*models.Investment, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.Investment, error)
	Get(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error)
	Update(ctx context.Context, id, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, symbolCode, instrumentMarket, note *string) (*models.Investment, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error

	AddValue(ctx context.Context, investmentID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error)
	ListValues(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentValue, error)
	UpdateValue(ctx context.Context, investmentID, valueID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error)
	DeleteValue(ctx context.Context, investmentID, valueID, userID uuid.UUID) error

	// AddUnitTransaction records a quantity movement (Faz 2.5) — only allowed
	// for investments that have a symbol_code (Hisse/Fon).
	AddUnitTransaction(ctx context.Context, investmentID, userID uuid.UUID, quantityDelta float64, transactionDate time.Time, note *string) (*models.InvestmentUnitTransaction, error)
	ListUnitTransactions(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentUnitTransaction, error)

	// ComputeValue computes quantity × latest instrument price right now and
	// upserts it as today's source='auto' investment_values row, instead of
	// waiting for the daily cron.
	ComputeValue(ctx context.Context, investmentID, userID uuid.UUID) (*models.InvestmentValue, error)

	// StartComputeAll registers a background task owned by userID, starts it
	// in a goroutine and returns the task immediately.
	StartComputeAll(ctx context.Context, userID uuid.UUID) (*ComputeTask, error)
	// GetComputeTask returns the task only if it belongs to userID; otherwise
	// ErrTaskNotFound (task IDs of other users are never revealed).
	GetComputeTask(ctx context.Context, taskID string, userID uuid.UUID) (*ComputeTask, error)
	ProcessComputeAllAsync(ctx context.Context, taskID string, userID uuid.UUID)
}

type investmentService struct {
	repo      Repository
	priceSvc  instrumentprices.Service
	rateSvc   exchangerates.Service
	taskStore TaskStore
	// computeDelay throttles ProcessComputeAllAsync between instruments to
	// respect external API rate limits.
	computeDelay time.Duration
	// storedPrices: value with the latest instrument_prices row instead of
	// fetching a live price (DEMO_MODE).
	storedPrices bool
}

type Option func(*investmentService)

// WithStoredPrices turns off live price requests when enabled (DEMO_MODE).
func WithStoredPrices(enabled bool) Option {
	return func(s *investmentService) {
		if enabled {
			s.storedPrices = true
			s.computeDelay = 0
		}
	}
}

// NewService wires the investments service. rateSvc is the TCMB-backed
// exchange_rates source — the same one Net Varlık / Portföy Geçmişi use — so
// US instrument values are converted with a single, consistent USDTRY rate.
// taskStore holds "Tümünü Hesapla" task state; nil falls back to an
// in-memory store.
func NewService(repo Repository, priceSvc instrumentprices.Service, rateSvc exchangerates.Service, taskStore TaskStore, opts ...Option) Service {
	if taskStore == nil {
		taskStore = NewMemoryTaskStore(DefaultTaskTTL)
	}
	s := &investmentService{repo: repo, priceSvc: priceSvc, rateSvc: rateSvc, taskStore: taskStore, computeDelay: time.Second}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ConvertUSDToTRY converts a USD amount to TRY with the given USDTRY rate. It
// fails instead of silently returning the USD amount when the rate is unusable.
func ConvertUSDToTRY(usdAmount, usdTryRate float64) (float64, error) {
	if usdTryRate <= 0 {
		return 0, ErrExchangeRateUnavailable
	}
	return usdAmount * usdTryRate, nil
}

// usdTryRate reads the latest USDTRY rate from exchange_rates (TCMB feed).
func (s *investmentService) usdTryRate(ctx context.Context) (float64, error) {
	if s.rateSvc == nil {
		return 0, ErrExchangeRateUnavailable
	}
	rate, err := s.rateSvc.Latest(ctx, "USDTRY")
	if err != nil || rate == nil || rate.Rate <= 0 {
		return 0, ErrExchangeRateUnavailable
	}
	return rate.Rate, nil
}

func validateCurrency(c string) error {
	if c != "TRY" && c != "USD" {
		return ErrInvalidCurrency
	}
	return nil
}

// validateSymbolMarket enforces SPEC §2.6: instrument_market is set iff
// symbol_code is set, and when set must be 'TR' or 'US'.
func validateSymbolMarket(symbolCode, instrumentMarket *string) error {
	hasSymbol := symbolCode != nil && *symbolCode != ""
	hasMarket := instrumentMarket != nil && *instrumentMarket != ""

	if hasSymbol && !hasMarket {
		return ErrInstrumentMarketRequired
	}
	if !hasSymbol && hasMarket {
		return ErrInstrumentMarketNotAllowed
	}
	if hasMarket && *instrumentMarket != "TR" && *instrumentMarket != "US" {
		return ErrInvalidInstrumentMarket
	}
	return nil
}

func validPricingClass(c string) bool {
	return c == "hisse" || c == "fon" || c == "doviz" || c == "altin"
}

// normalizePricingClass maps nil and "" to nil (priced by hand) and rejects
// unknown classes.
func normalizePricingClass(c *string) (*string, error) {
	if c == nil || *c == "" {
		return nil, nil
	}
	if !validPricingClass(*c) {
		return nil, ErrInvalidPricingClass
	}
	return c, nil
}

func (s *investmentService) CreateType(ctx context.Context, userID uuid.UUID, name, colorHex string, pricingClass *string) (*models.InvestmentType, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if colorHex == "" {
		return nil, ErrColorHexRequired
	}
	class, err := normalizePricingClass(pricingClass)
	if err != nil {
		return nil, err
	}

	t := &models.InvestmentType{
		ID:           uuid.New(),
		UserID:       userID,
		Name:         name,
		ColorHex:     colorHex,
		PricingClass: class,
	}
	if err := s.repo.CreateType(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *investmentService) ListTypes(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error) {
	return s.repo.ListTypesByUser(ctx, userID)
}

func (s *investmentService) UpdateType(ctx context.Context, id, userID uuid.UUID, name, colorHex string, pricingClass *string) (*models.InvestmentType, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if colorHex == "" {
		return nil, ErrColorHexRequired
	}
	class, err := normalizePricingClass(pricingClass)
	if err != nil {
		return nil, err
	}

	t := &models.InvestmentType{
		ID:           id,
		UserID:       userID,
		Name:         name,
		ColorHex:     colorHex,
		PricingClass: class,
	}
	if err := s.repo.UpdateType(ctx, t, pricingClass != nil); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *investmentService) Create(ctx context.Context, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, symbolCode, instrumentMarket, note *string) (*models.Investment, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if investmentTypeID == uuid.Nil {
		return nil, ErrInvestmentTypeRequired
	}
	if currency == "" {
		currency = defaultCurrency
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}
	if err := validateSymbolMarket(symbolCode, instrumentMarket); err != nil {
		return nil, err
	}

	inv := &models.Investment{
		ID:               uuid.New(),
		UserID:           userID,
		InvestmentTypeID: investmentTypeID,
		Name:             name,
		CustodyName:      custodyName,
		Currency:         currency,
		SymbolCode:       symbolCode,
		InstrumentMarket: instrumentMarket,
		IsActive:         true,
		Note:             note,
	}
	if err := s.repo.Create(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *investmentService) List(ctx context.Context, userID uuid.UUID) ([]models.Investment, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *investmentService) Get(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *investmentService) Update(ctx context.Context, id, userID, investmentTypeID uuid.UUID, name string, custodyName *string, currency string, symbolCode, instrumentMarket, note *string) (*models.Investment, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	if investmentTypeID == uuid.Nil {
		return nil, ErrInvestmentTypeRequired
	}
	if err := validateCurrency(currency); err != nil {
		return nil, err
	}
	if err := validateSymbolMarket(symbolCode, instrumentMarket); err != nil {
		return nil, err
	}

	inv := &models.Investment{
		ID:               id,
		UserID:           userID,
		InvestmentTypeID: investmentTypeID,
		Name:             name,
		CustodyName:      custodyName,
		Currency:         currency,
		SymbolCode:       symbolCode,
		InstrumentMarket: instrumentMarket,
		Note:             note,
	}
	if err := s.repo.Update(ctx, inv); err != nil {
		return nil, err
	}
	return inv, nil
}

func (s *investmentService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id, userID)
}

func (s *investmentService) AddValue(ctx context.Context, investmentID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	if value <= 0 {
		return nil, ErrInvalidValue
	}
	if valueDate.IsZero() {
		valueDate = time.Now()
	}

	v := &models.InvestmentValue{
		ID:           uuid.New(),
		InvestmentID: investmentID,
		Value:        value,
		ValueDate:    valueDate,
		Source:       manualSource,
		Note:         note,
	}
	if err := s.repo.CreateValue(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *investmentService) ListValues(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListValues(ctx, investmentID)
}

func (s *investmentService) UpdateValue(ctx context.Context, investmentID, valueID, userID uuid.UUID, value float64, valueDate time.Time, note *string) (*models.InvestmentValue, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	if value <= 0 {
		return nil, ErrInvalidValue
	}
	if valueDate.IsZero() {
		valueDate = time.Now()
	}

	v := &models.InvestmentValue{
		ID:           valueID,
		InvestmentID: investmentID,
		Value:        value,
		ValueDate:    valueDate,
		Note:         note,
	}
	if err := s.repo.UpdateValue(ctx, v); err != nil {
		return nil, err
	}
	return v, nil
}

func (s *investmentService) DeleteValue(ctx context.Context, investmentID, valueID, userID uuid.UUID) error {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return err
	}
	return s.repo.DeleteValue(ctx, valueID, investmentID)
}

func (s *investmentService) AddUnitTransaction(ctx context.Context, investmentID, userID uuid.UUID, quantityDelta float64, transactionDate time.Time, note *string) (*models.InvestmentUnitTransaction, error) {
	inv, err := s.repo.GetByID(ctx, investmentID, userID)
	if err != nil {
		return nil, err
	}
	if inv.SymbolCode == nil || *inv.SymbolCode == "" {
		return nil, ErrSymbolCodeRequired
	}
	if quantityDelta == 0 {
		return nil, ErrInvalidQuantityDelta
	}
	if transactionDate.IsZero() {
		transactionDate = time.Now()
	}

	t := &models.InvestmentUnitTransaction{
		ID:              uuid.New(),
		InvestmentID:    investmentID,
		QuantityDelta:   quantityDelta,
		TransactionDate: transactionDate,
		Note:            note,
	}
	if err := s.repo.CreateUnitTransaction(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *investmentService) ListUnitTransactions(ctx context.Context, investmentID, userID uuid.UUID) ([]models.InvestmentUnitTransaction, error) {
	if _, err := s.repo.GetByID(ctx, investmentID, userID); err != nil {
		return nil, err
	}
	return s.repo.ListUnitTransactions(ctx, investmentID)
}

// ComputeValue fetches the instrument's price live (CollectAPI for hisse,
// Fonoloji for fon) right now rather than reading from the instrument_prices
// cache — so "Şimdi Hesapla" works even if the daily cron hasn't run yet.
// The fetched price is also written into instrument_prices so the cache and
// the /instrument-prices endpoint stay consistent.
func (s *investmentService) ComputeValue(ctx context.Context, investmentID, userID uuid.UUID) (*models.InvestmentValue, error) {
	inv, err := s.repo.GetByID(ctx, investmentID, userID)
	if err != nil {
		return nil, err
	}
	if inv.SymbolCode == nil || *inv.SymbolCode == "" {
		return nil, ErrSymbolCodeRequired
	}

	instrumentType, err := s.repo.GetInstrumentType(ctx, investmentID)
	if err != nil {
		return nil, err
	}
	if !validPricingClass(instrumentType) {
		return nil, ErrNotInstrumentBacked
	}

	quantity, err := s.repo.SumQuantity(ctx, investmentID)
	if err != nil {
		return nil, err
	}
	if quantity == 0 {
		today := time.Now().Truncate(24 * time.Hour)
		return s.repo.UpsertAutoValue(ctx, investmentID, 0, today)
	}

	market := "TR"
	if inv.InstrumentMarket != nil && *inv.InstrumentMarket != "" {
		market = *inv.InstrumentMarket
	}

	// US fiyatları USD'dir; kur yoksa hiçbir şey yazma (ham USD fiyatı TRY gibi
	// kaydedilmemeli) ve fiyat API'sine boşuna istek atma.
	var usdTry float64
	if market == "US" {
		usdTry, err = s.usdTryRate(ctx)
		if err != nil {
			return nil, err
		}
	}

	var price float64
	if s.storedPrices {
		price, err = s.storedPrice(ctx, instrumentType, market, *inv.SymbolCode)
	} else {
		price, err = s.refreshPrice(ctx, instrumentType, market, *inv.SymbolCode)
	}
	if err != nil {
		return nil, err
	}

	autoValue := quantity * price
	if market == "US" {
		autoValue, err = ConvertUSDToTRY(autoValue, usdTry)
		if err != nil {
			return nil, err
		}
	}

	today := time.Now().Truncate(24 * time.Hour)
	return s.repo.UpsertAutoValue(ctx, investmentID, autoValue, today)
}

// storedPrice returns the latest instrument_prices row for the instrument.
func (s *investmentService) storedPrice(ctx context.Context, instrumentType, market, symbolCode string) (float64, error) {
	p, err := s.priceSvc.Latest(ctx, instrumentType, symbolCode)
	if errors.Is(err, instrumentprices.ErrInstrumentPriceNotFound) || (err == nil && p.Market != market) {
		return 0, ErrDemoPriceNotAvailable
	}
	if err != nil {
		return 0, err
	}
	return p.Price, nil
}

// refreshPrice fetches the live price and stores it in instrument_prices.
func (s *investmentService) refreshPrice(ctx context.Context, instrumentType, market, symbolCode string) (float64, error) {
	price, priceDate, err := s.fetchLivePrice(ctx, instrumentType, market, symbolCode)
	if err != nil {
		return 0, err
	}

	source := "collectapi"
	if instrumentType == "fon" {
		source = "fonoloji"
	}
	if market == "US" {
		source = "finnhub"
	}

	currency := "TRY"
	if market == "US" {
		currency = "USD"
	}

	if err := s.priceSvc.Upsert(ctx, &models.InstrumentPrice{
		InstrumentCode: symbolCode,
		InstrumentType: instrumentType,
		Market:         market,
		Price:          price,
		Currency:       currency,
		PriceDate:      priceDate,
		Source:         source,
	}); err != nil {
		return 0, err
	}
	return price, nil
}

// fetchLivePrice calls the right CollectAPI/Fonoloji endpoint for the given
// instrument type and returns the price plus the date it's quoted for:
// hisse (CollectAPI /hisseSenedi or Finnhub for US), fon (Fonoloji /v1/funds/{code}), doviz
// (CollectAPI /economy/exchange), altin (CollectAPI /economy/goldPrice).
func (s *investmentService) fetchLivePrice(ctx context.Context, instrumentType, market, symbolCode string) (float64, time.Time, error) {
	today := time.Now().Truncate(24 * time.Hour)

	switch instrumentType {
	case "hisse":
		if market == "US" {
			quote, err := externalapi.FetchUSStockPrice(ctx, symbolCode)
			if err != nil {
				return 0, time.Time{}, err
			}
			return quote.C, today, nil
		}

		stocks, err := externalapi.FetchBISTStocks(ctx)
		if err != nil {
			return 0, time.Time{}, err
		}
		for _, stock := range stocks {
			if stock.Code == symbolCode {
				return stock.LastPrice, today, nil
			}
		}
		return 0, time.Time{}, ErrPriceNotAvailable

	case "fon":
		if market == "US" {
			quote, err := externalapi.FetchUSStockPrice(ctx, symbolCode)
			if err != nil {
				return 0, time.Time{}, err
			}
			return quote.C, today, nil
		}

		fund, err := externalapi.FetchFundPrice(ctx, symbolCode)
		if err != nil {
			return 0, time.Time{}, err
		}
		priceDate := today
		if fund.CurrentDate != "" {
			if parsed, err := time.Parse("2006-01-02", fund.CurrentDate); err == nil {
				priceDate = parsed
			}
		}
		return fund.CurrentPrice, priceDate, nil

	case "doviz":
		rate, err := externalapi.FetchExchangeRate(ctx, symbolCode)
		if err != nil {
			return 0, time.Time{}, err
		}
		return rate.Price, today, nil

	case "altin":
		prices, err := externalapi.FetchGoldPrices(ctx)
		if err != nil {
			return 0, time.Time{}, err
		}
		price, ok := externalapi.FindGoldPrice(prices, symbolCode)
		if !ok {
			return 0, time.Time{}, ErrPriceNotAvailable
		}
		return price, today, nil

	default:
		return 0, time.Time{}, ErrNotInstrumentBacked
	}
}

func (s *investmentService) StartComputeAll(ctx context.Context, userID uuid.UUID) (*ComputeTask, error) {
	task := NewComputeTask(userID)
	if err := s.taskStore.Create(ctx, task); err != nil {
		return nil, err
	}
	// İstek bağlamı yanıt dönünce iptal olur; arka plan işi kendi bağlamıyla çalışır.
	go s.ProcessComputeAllAsync(context.Background(), task.ID, userID)
	return task, nil
}

func (s *investmentService) GetComputeTask(ctx context.Context, taskID string, userID uuid.UUID) (*ComputeTask, error) {
	task, err := s.taskStore.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if task.UserID != userID {
		return nil, ErrTaskNotFound
	}
	return task, nil
}

func (s *investmentService) updateTask(ctx context.Context, taskID string, fn func(t *ComputeTask)) {
	if err := s.taskStore.Update(ctx, taskID, fn); err != nil {
		log.Printf("investments: compute task %s güncellenemedi: %v", taskID, err)
	}
}

func (s *investmentService) ProcessComputeAllAsync(ctx context.Context, taskID string, userID uuid.UUID) {
	// Goroutine içinde çalıştığı için recovery mekanizması
	defer func() {
		if r := recover(); r != nil {
			log.Printf("investments: compute task %s panic: %v", taskID, r)
			s.updateTask(ctx, taskID, func(t *ComputeTask) {
				t.Status = TaskStatusFailed
			})
		}
	}()

	investments, err := s.List(ctx, userID)
	if err != nil {
		s.updateTask(ctx, taskID, func(t *ComputeTask) {
			t.Status = TaskStatusFailed
		})
		return
	}

	var computeableInvs []models.Investment
	for _, inv := range investments {
		if inv.IsActive && inv.SymbolCode != nil && *inv.SymbolCode != "" {
			computeableInvs = append(computeableInvs, inv)
		}
	}

	s.updateTask(ctx, taskID, func(t *ComputeTask) {
		t.Total = len(computeableInvs)
	})

	for i, inv := range computeableInvs {
		// Hafif bekleme (Rate limit için)
		if i > 0 && s.computeDelay > 0 {
			time.Sleep(s.computeDelay)
		}

		_, err := s.ComputeValue(ctx, inv.ID, userID)
		s.updateTask(ctx, taskID, func(t *ComputeTask) {
			t.Processed++
			if err != nil {
				t.ErrorCount++
			} else {
				t.SuccessCount++
			}
		})
	}

	s.updateTask(ctx, taskID, func(t *ComputeTask) {
		t.Status = TaskStatusCompleted
	})
}
