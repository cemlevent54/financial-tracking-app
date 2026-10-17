package aiinsights

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"finans-app-backend/internal/apperr"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

const (
	// DefaultClaudeModel is used when the user didn't pick a model.
	DefaultClaudeModel = "claude-opus-5-5"
	// DefaultGeminiModel can be overridden per key from the settings page.
	DefaultGeminiModel = "gemini-2.5-flash"
)

var ErrRefused = apperr.Define("aiinsights.refused", http.StatusBadGateway, "model declined to produce a portfolio commentary", "Model portföy yorumu üretmeyi reddetti.")

// Generator produces a single text completion.
type Generator interface {
	Generate(ctx context.Context, apiKey, model, system, prompt string) (string, error)
}

// ---------------------------------------------------------------------------
// Claude (Anthropic Go SDK)
// ---------------------------------------------------------------------------

type ClaudeGenerator struct {
	// BaseURL overrides the API endpoint (tests). Empty → SDK default.
	BaseURL string
}

// serverFallbackModels accept the server-side refusal fallback ("default"
// routing): a declined request is re-served by a fallback model in the same call.
var serverFallbackModels = map[string]bool{
	"claude-opus-5-5":   true,
	"claude-opus-5":     true,
	"claude-fable-5-1":  true,
	"claude-sonnet-5-5": true,
}

func (g *ClaudeGenerator) Generate(ctx context.Context, apiKey, model, system, prompt string) (string, error) {
	if model == "" {
		model = DefaultClaudeModel
	}
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if g.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(g.BaseURL))
	}
	client := anthropic.NewClient(opts...)

	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: system}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt)),
		},
	}
	if serverFallbackModels[model] {
		params.Fallbacks = anthropic.BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		// Aylık yorum rutin bir analiz; medium effort maliyet/kalite dengesi için yeterli.
		params.OutputConfig = anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium}
	}

	resp, err := client.Beta.Messages.New(ctx, params)
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			return "", fmt.Errorf("claude api error (status %d)", apierr.StatusCode)
		}
		return "", fmt.Errorf("claude request failed: %w", err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return "", ErrRefused
	}
	var b strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return "", errors.New("claude returned an empty response")
	}
	return text, nil
}

// ---------------------------------------------------------------------------
// Gemini (REST generateContent)
// ---------------------------------------------------------------------------

type GeminiGenerator struct {
	BaseURL string
	HTTP    *http.Client
}

func NewGeminiGenerator() *GeminiGenerator {
	return &GeminiGenerator{
		BaseURL: "https://generativelanguage.googleapis.com/v1beta",
		HTTP:    &http.Client{Timeout: 2 * time.Minute},
	}
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

func (g *GeminiGenerator) Generate(ctx context.Context, apiKey, model, system, prompt string) (string, error) {
	if model == "" {
		model = DefaultGeminiModel
	}
	body, err := json.Marshal(map[string]any{
		"systemInstruction": geminiContent{Parts: []geminiPart{{Text: system}}},
		"contents":          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: prompt}}}},
	})
	if err != nil {
		return "", err
	}
	endpoint := fmt.Sprintf("%s/models/%s:generateContent", strings.TrimRight(g.BaseURL, "/"), url.PathEscape(model))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	resp, err := g.HTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	var out struct {
		Candidates []struct {
			Content geminiContent `json:"content"`
		} `json:"candidates"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK {
		msg := resp.Status
		if out.Error != nil && out.Error.Message != "" {
			msg = out.Error.Message
		}
		return "", fmt.Errorf("gemini api error: %s", msg)
	}
	var b strings.Builder
	for _, c := range out.Candidates {
		for _, p := range c.Content.Parts {
			b.WriteString(p.Text)
		}
		break
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return "", errors.New("gemini returned an empty response")
	}
	return text, nil
}
