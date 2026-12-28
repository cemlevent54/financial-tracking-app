package aiinsights

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/modules/exchangerates"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNoLLMKey = apperr.Define("aiinsights.no_llm_key", http.StatusBadRequest, "no LLM API key configured; add a Claude or Gemini key in Ayarlar", "Yapay zeka anahtarı tanımlı değil; Ayarlar > Bağlantılar'dan Claude veya Gemini anahtarı ekle.")
	ErrRefused  = apperr.Define("aiinsights.refused", http.StatusBadGateway, "model declined to produce a portfolio commentary", "Model portföy yorumu üretmeyi reddetti.")
	// ErrGenerationFailed wraps LLM provider errors (invalid key, quota, ...) shown to the user via {reason}.
	ErrGenerationFailed = apperr.Define("aiinsights.generation_failed", http.StatusBadGateway, "AI commentary could not be generated: {reason}", "AI yorumu üretilemedi: {reason}")
	ErrTooSoon          = apperr.Define("aiinsights.too_soon", http.StatusTooManyRequests, "a commentary was generated recently; please wait a few minutes", "Kısa süre önce bir yorum üretildi; birkaç dakika bekleyip tekrar dene.")
)

// minRegenerateInterval throttles on-demand generation (each call costs the
// user LLM credits).
const minRegenerateInterval = 10 * time.Minute

type Service interface {
	List(ctx context.Context, userID uuid.UUID) ([]models.AIInsight, error)
	// Generate builds a portfolio summary for [from, to) and asks the user's LLM for a commentary.
	Generate(ctx context.Context, userID uuid.UUID, from, to time.Time, throttle bool) (*models.AIInsight, error)
	// GenerateMonthly runs for every user with an LLM key, covering the previous calendar month.
	GenerateMonthly(ctx context.Context, now time.Time) (int, error)
}

type insightService struct {
	repo       Repository
	keys       apikeys.LLMKeyService
	analytics  analytics.Service
	rates      exchangerates.Service
	generators map[string]llm.Generator
	now        func() time.Time
}

func NewService(repo Repository, keys apikeys.LLMKeyService, analyticsSvc analytics.Service, rates exchangerates.Service, generators map[string]llm.Generator) Service {
	return &insightService{repo: repo, keys: keys, analytics: analyticsSvc, rates: rates, generators: generators, now: time.Now}
}

func (s *insightService) List(ctx context.Context, userID uuid.UUID) ([]models.AIInsight, error) {
	return s.repo.ListByUser(ctx, userID, 12)
}

// summarize aggregates allocation + period movement from existing data sources.
func (s *insightService) summarize(ctx context.Context, userID uuid.UUID, from, to time.Time) (PortfolioSummary, error) {
	sum := PortfolioSummary{PeriodStart: from, PeriodEnd: to.AddDate(0, 0, -1)}
	if rate, err := s.rates.Latest(ctx, "USDTRY"); err == nil && rate != nil {
		sum.USDTRY = rate.Rate
	}
	alloc, err := s.repo.Allocation(ctx, userID, sum.USDTRY)
	if err != nil {
		return sum, err
	}
	sum.Allocation = alloc

	hist, err := s.analytics.PortfolioHistory(ctx, userID, from, to)
	if err != nil {
		return sum, err
	}
	if n := len(hist.Points); n > 0 {
		first, last := hist.Points[0], hist.Points[n-1]
		sum.PortfolioStartTRY, sum.PortfolioEndTRY = first.TotalPortfolioTRY, last.TotalPortfolioTRY
		sum.NetWorthStartTRY, sum.NetWorthEndTRY = first.NetWorthTRY, last.NetWorthTRY
		sum.CashTRY, sum.DebtTRY = last.CashTRY, last.DebtTRY
		for _, p := range hist.Points {
			if p.MissingUsdRate {
				sum.MissingUSDRate = true
			}
		}
		start := map[string]float64{}
		for _, inv := range first.Investments {
			if inv.InvestmentID != nil && inv.ValueTRY != nil {
				start[inv.InvestmentID.String()] = *inv.ValueTRY
			}
		}
		for _, inv := range last.Investments {
			if inv.InvestmentID == nil || inv.ValueTRY == nil || inv.Name == nil {
				continue
			}
			sum.Moves = append(sum.Moves, InvestmentMove{
				Name:     *inv.Name,
				StartTRY: start[inv.InvestmentID.String()],
				EndTRY:   *inv.ValueTRY,
			})
		}
	}
	return sum, nil
}

func (s *insightService) Generate(ctx context.Context, userID uuid.UUID, from, to time.Time, throttle bool) (*models.AIInsight, error) {
	if throttle {
		last, err := s.repo.LatestCreatedAt(ctx, userID)
		if err != nil {
			return nil, err
		}
		if last != nil && s.now().Sub(*last) < minRegenerateInterval {
			return nil, ErrTooSoon
		}
	}
	cred, err := s.keys.Credential(ctx, userID)
	if err != nil {
		if errors.Is(err, apikeys.ErrLLMKeyNotFound) {
			return nil, ErrNoLLMKey
		}
		return nil, err
	}
	gen, ok := s.generators[cred.Provider]
	if !ok {
		return nil, ErrNoLLMKey
	}

	summary, err := s.summarize(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	model := cred.Model
	if model == "" {
		model = llm.DefaultClaudeModel
		if cred.Provider == apikeys.ProviderGemini {
			model = llm.DefaultGeminiModel
		}
	}
	text, err := gen.Generate(ctx, cred.APIKey, model, SystemPrompt, BuildPrompt(summary))
	if err != nil {
		if errors.Is(err, llm.ErrRefused) {
			return nil, ErrRefused
		}
		return nil, err
	}

	insight := &models.AIInsight{
		ID:          uuid.New(),
		UserID:      userID,
		Provider:    cred.Provider,
		Model:       model,
		PeriodStart: summary.PeriodStart,
		PeriodEnd:   summary.PeriodEnd,
		Content:     text,
	}
	if err := s.repo.Insert(ctx, insight); err != nil {
		return nil, err
	}
	if err := s.repo.Notify(ctx, userID, insight.ID, "AI portföy yorumun hazır",
		"Portföyün için yeni bir yapay zeka değerlendirmesi oluşturuldu. Varlıklarım > Portföy sekmesinden okuyabilirsin."); err != nil {
		log.Printf("ai_insights: bildirim yazılamadı: %v", err)
	}
	return insight, nil
}

// PreviousMonth returns [first day of last month, first day of this month).
func PreviousMonth(now time.Time) (time.Time, time.Time) {
	thisMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	return thisMonth.AddDate(0, -1, 0), thisMonth
}

func (s *insightService) GenerateMonthly(ctx context.Context, now time.Time) (int, error) {
	users, err := s.repo.UsersWithLLMKey(ctx)
	if err != nil {
		return 0, err
	}
	from, to := PreviousMonth(now)
	done := 0
	for _, uid := range users {
		if _, err := s.Generate(ctx, uid, from, to, false); err != nil {
			log.Printf("ai_insights: %s için aylık yorum üretilemedi: %v", uid, err)
			continue
		}
		done++
	}
	return done, nil
}
