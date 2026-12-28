// Package quickadd turns a sentence ("dün migros 450 tl kartla") into a draft
// transaction using the user's own LLM key. It never writes a transaction: the
// user reviews the draft in the form and saves it through /transactions.
package quickadd

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/apikeys"
	"log"
	"net/http"
	"strings"
	"time"
	_ "time/tzdata" // Europe/Istanbul, tzdata'sı olmayan imajlarda da bulunsun
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	maxTextLength = 300
	// llmTimeout bounds the whole call including SDK retries; the user is waiting.
	llmTimeout = 20 * time.Second
	// maxOutputTokens leaves room for models whose thinking can't be turned off.
	maxOutputTokens = 2048
	// defaultGeminiModel: ayrıştırma basit bir iş, model seçilmemişse hafif model yeter.
	defaultGeminiModel = "gemini-3.1-flash-lite"
)

var (
	ErrInvalidText = apperr.Define("quickadd.invalid_text", http.StatusBadRequest, "text must be between 1 and 300 characters", "Cümle 1 ile 300 karakter arasında olmalı.")
	ErrNoLLMKey    = apperr.Define("quickadd.no_llm_key", http.StatusBadRequest, "no LLM API key configured; add a Claude or Gemini key in Settings > Connections", "Yapay zeka anahtarı tanımlı değil. Ayarlar > Bağlantılar'dan Claude veya Gemini anahtarı ekle.")
	ErrUnparseable = apperr.Define("quickadd.unparseable", http.StatusUnprocessableEntity, "no transaction could be understood from this sentence", "Bu cümleden bir işlem çıkarılamadı. Tutarı ve ne olduğunu yazıp tekrar dene.")
	// ErrProvider deliberately carries no provider text (it may quote the key or the request).
	ErrProvider = apperr.Define("quickadd.provider_error", http.StatusBadGateway, "the AI provider did not respond; check your key and quota or try again later", "Yapay zeka servisi yanıt vermedi. Anahtarını ve kotanı kontrol et ya da biraz sonra tekrar dene.")
)

var istanbul = mustLoadLocation("Europe/Istanbul")

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// Draft is a parsed, server-validated transaction suggestion. Fields that could
// not be determined are null; Missing names the ones the user should check.
type Draft struct {
	Type *string `json:"type" enums:"income,expense,transfer" extensions:"x-nullable"`
	// TransferDirection yalnızca type=transfer iken doludur.
	TransferDirection *string    `json:"transfer_direction" enums:"in,out" extensions:"x-nullable"`
	Amount            *float64   `json:"amount" example:"450" extensions:"x-nullable"`
	Currency          *string    `json:"currency" enums:"TRY,USD" extensions:"x-nullable"`
	TransactionDate   *string    `json:"transaction_date" example:"2026-03-17" extensions:"x-nullable"`
	CategoryID        *uuid.UUID `json:"category_id" swaggertype:"string" format:"uuid" extensions:"x-nullable"`
	AccountID         *uuid.UUID `json:"account_id" swaggertype:"string" format:"uuid" extensions:"x-nullable"`
	// Status sunucuda hesaplanır: bugün ve geçmiş paid, gelecek pending.
	Status *string `json:"status" enums:"paid,pending" extensions:"x-nullable"`
	Note   *string `json:"note" extensions:"x-nullable"`
	// Missing: emin olunamayan alan adları; cümlede birden çok işlem varsa ayrıca multiple_transactions.
	Missing []string `json:"missing" enums:"type,transfer_direction,amount,currency,transaction_date,category_id,account_id,multiple_transactions"`
}

type CredentialSource interface {
	Credential(ctx context.Context, userID uuid.UUID) (*apikeys.LLMCredential, error)
}

// CategoryLister and AccountLister return the user's active records only.
type CategoryLister interface {
	ListByUser(ctx context.Context, userID uuid.UUID, categoryType string) ([]models.Category, error)
}

type AccountLister interface {
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Account, error)
}

type Service interface {
	Parse(ctx context.Context, userID uuid.UUID, text string) (*Draft, error)
}

type service struct {
	keys       CredentialSource
	categories CategoryLister
	accounts   AccountLister
	generators map[string]llm.Generator
	now        func() time.Time
}

func NewService(keys CredentialSource, categories CategoryLister, accounts AccountLister, generators map[string]llm.Generator) Service {
	return &service{keys: keys, categories: categories, accounts: accounts, generators: generators, now: time.Now}
}

func (s *service) Parse(ctx context.Context, userID uuid.UUID, text string) (*Draft, error) {
	text = strings.TrimSpace(text)
	if n := utf8.RuneCountInString(text); n == 0 || n > maxTextLength {
		return nil, ErrInvalidText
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

	cats, err := s.categories.ListByUser(ctx, userID, "")
	if err != nil {
		return nil, err
	}
	accs, err := s.accounts.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	today := dateOnly(s.now().In(istanbul))
	prompt, err := buildPrompt(today, cats, accs, text)
	if err != nil {
		return nil, err
	}
	model := cred.Model
	if model == "" {
		model = llm.DefaultClaudeModel
		if cred.Provider == llm.ProviderGemini {
			model = defaultGeminiModel
		}
	}

	llmCtx, cancel := context.WithTimeout(ctx, llmTimeout)
	defer cancel()
	res, err := llm.Complete(llmCtx, gen, llm.Request{
		APIKey: cred.APIKey, Model: model, System: systemPrompt, Prompt: prompt,
		Options: llm.Options{MaxTokens: maxOutputTokens, Light: true, JSON: true},
	})
	if err != nil {
		if errors.Is(err, llm.ErrRefused) {
			return nil, ErrUnparseable
		}
		logProviderError(cred.Provider, err)
		return nil, ErrProvider
	}

	raw, multiple, ok := extractJSON(res.Text)
	if !ok {
		return nil, ErrUnparseable
	}
	return buildDraft(raw, multiple, today, cats, accs)
}

// logProviderError records only the kind of failure, never the provider's text.
func logProviderError(provider string, err error) {
	var apiErr *llm.APIError
	switch {
	case errors.As(err, &apiErr):
		log.Printf("quickadd: %s status %d", provider, apiErr.Status)
	case errors.Is(err, context.DeadlineExceeded):
		log.Printf("quickadd: %s zaman aşımı", provider)
	default:
		log.Printf("quickadd: %s isteği başarısız", provider)
	}
}

// dateOnly drops the clock, keeping the local calendar day (as UTC midnight).
func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
