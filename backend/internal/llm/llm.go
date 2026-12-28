// Package llm holds the text-completion clients (Claude, Gemini) shared by the
// modules that call the user's own LLM key.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

// Provider names, as stored in user_integrations.provider.
const (
	ProviderClaude = "claude"
	ProviderGemini = "gemini"
)

const (
	// DefaultClaudeModel is used when the user didn't pick a model.
	DefaultClaudeModel = "claude-opus-5-5"
	// DefaultGeminiModel can be overridden per key from the settings page.
	DefaultGeminiModel = "gemini-3.5-flash-lite"
)

// ErrRefused means the model declined to answer. Modules map it to their own error code.
var ErrRefused = errors.New("model declined the request")

// APIError is a non-2xx provider response. Message may quote the provider, so
// show or log it only where that is intended.
type APIError struct {
	Provider string
	Status   int
	Message  string
}

func (e *APIError) Error() string { return e.Message }

// Generator produces a single text completion.
type Generator interface {
	Generate(ctx context.Context, apiKey, model, system, prompt string) (string, error)
}

// Request is a completion call with optional tuning; zero options behave like Generate.
type Request struct {
	APIKey, Model, System, Prompt string
	Options
}

type Options struct {
	// MaxTokens caps the output (thinking included). 0 → provider default.
	MaxTokens int
	// Light asks for the least reasoning the model allows; for simple extraction.
	Light bool
	// JSON asks for a JSON-only response where the provider has such a switch (Gemini).
	JSON bool
}

// Usage is the billed token count; OutputTokens includes thinking.
type Usage struct {
	InputTokens  int64
	OutputTokens int64
}

type Result struct {
	Text  string
	Usage Usage
}

// Completer is implemented by generators that support Options and report usage.
type Completer interface {
	Complete(ctx context.Context, req Request) (Result, error)
}

// Complete uses gen's Completer when it has one; otherwise it falls back to
// Generate, ignoring the options and leaving Usage empty.
func Complete(ctx context.Context, gen Generator, req Request) (Result, error) {
	if c, ok := gen.(Completer); ok {
		return c.Complete(ctx, req)
	}
	text, err := gen.Generate(ctx, req.APIKey, req.Model, req.System, req.Prompt)
	return Result{Text: text}, err
}

// DefaultGenerators wires the production Claude and Gemini clients by provider name.
func DefaultGenerators() map[string]Generator {
	return map[string]Generator{
		ProviderClaude: &ClaudeGenerator{},
		ProviderGemini: NewGeminiGenerator(),
	}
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

// lightEffortModels accept output_config.effort; Light sends "low" to them.
var lightEffortModels = map[string]bool{
	"claude-opus-5-6":   true,
	"claude-opus-5-5":   true,
	"claude-opus-5":     true,
	"claude-opus-4-8":   true,
	"claude-opus-4-7":   true,
	"claude-opus-4-6":   true,
	"claude-fable-5-2":  true,
	"claude-fable-5-1":  true,
	"claude-fable-5":    true,
	"claude-sonnet-5-6": true,
	"claude-sonnet-5-5": true,
	"claude-sonnet-5":   true,
	"claude-sonnet-4-6": true,
	"claude-haiku-5-5":  true,
}

func (g *ClaudeGenerator) Generate(ctx context.Context, apiKey, model, system, prompt string) (string, error) {
	res, err := g.Complete(ctx, Request{APIKey: apiKey, Model: model, System: system, Prompt: prompt})
	return res.Text, err
}

func (g *ClaudeGenerator) Complete(ctx context.Context, req Request) (Result, error) {
	model := req.Model
	if model == "" {
		model = DefaultClaudeModel
	}
	opts := []option.RequestOption{option.WithAPIKey(req.APIKey)}
	if g.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(g.BaseURL))
	}
	client := anthropic.NewClient(opts...)

	maxTokens := int64(16000)
	if req.MaxTokens > 0 {
		maxTokens = int64(req.MaxTokens)
	}
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: maxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: req.System}},
		Messages: []anthropic.BetaMessageParam{
			anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(req.Prompt)),
		},
	}
	if serverFallbackModels[model] {
		params.Fallbacks = anthropic.BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
		params.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		// Aylık yorum rutin bir analiz; medium effort maliyet/kalite dengesi için yeterli.
		params.OutputConfig = anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortMedium}
	}
	if req.Light && lightEffortModels[model] {
		params.OutputConfig = anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffortLow}
	}

	resp, err := client.Beta.Messages.New(ctx, params)
	if err != nil {
		var apierr *anthropic.Error
		if errors.As(err, &apierr) {
			return Result{}, &APIError{Provider: ProviderClaude, Status: apierr.StatusCode,
				Message: fmt.Sprintf("claude api error (status %d)", apierr.StatusCode)}
		}
		return Result{}, fmt.Errorf("claude request failed: %w", err)
	}
	if resp.StopReason == anthropic.BetaStopReasonRefusal {
		return Result{}, ErrRefused
	}
	var b strings.Builder
	for _, block := range resp.Content {
		if t, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			b.WriteString(t.Text)
		}
	}
	text := strings.TrimSpace(b.String())
	if text == "" {
		return Result{}, errors.New("claude returned an empty response")
	}
	u := resp.Usage
	return Result{Text: text, Usage: Usage{
		InputTokens:  u.InputTokens + u.CacheCreationInputTokens + u.CacheReadInputTokens,
		OutputTokens: u.OutputTokens,
	}}, nil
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
	res, err := g.Complete(ctx, Request{APIKey: apiKey, Model: model, System: system, Prompt: prompt})
	return res.Text, err
}

// lightThinking is the lowest thinking setting of the flash models: 2.5 takes a
// token budget, 3.x a level. Other models keep their default.
func lightThinking(model string) map[string]any {
	switch {
	case strings.HasPrefix(model, "gemini-2.5-flash"):
		return map[string]any{"thinkingBudget": 0}
	case strings.HasPrefix(model, "gemini-3") && strings.Contains(model, "flash"):
		return map[string]any{"thinkingLevel": "minimal"}
	}
	return nil
}

func (g *GeminiGenerator) Complete(ctx context.Context, req Request) (Result, error) {
	model := req.Model
	if model == "" {
		model = DefaultGeminiModel
	}
	payload := map[string]any{
		"systemInstruction": geminiContent{Parts: []geminiPart{{Text: req.System}}},
		"contents":          []geminiContent{{Role: "user", Parts: []geminiPart{{Text: req.Prompt}}}},
	}
	config := map[string]any{}
	if req.MaxTokens > 0 {
		config["maxOutputTokens"] = req.MaxTokens
	}
	if req.JSON {
		config["responseMimeType"] = "application/json"
	}
	if req.Light {
		if t := lightThinking(model); t != nil {
			config["thinkingConfig"] = t
		}
	}
	if len(config) > 0 {
		payload["generationConfig"] = config
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, err
	}
	endpoint := fmt.Sprintf("%s/models/%s:generateContent", strings.TrimRight(g.BaseURL, "/"), url.PathEscape(model))
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return Result{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-goog-api-key", req.APIKey)

	resp, err := g.HTTP.Do(httpReq)
	if err != nil {
		return Result{}, fmt.Errorf("gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	var out struct {
		Candidates []struct {
			Content geminiContent `json:"content"`
		} `json:"candidates"`
		Usage struct {
			Prompt     int64 `json:"promptTokenCount"`
			Candidates int64 `json:"candidatesTokenCount"`
			Thoughts   int64 `json:"thoughtsTokenCount"`
		} `json:"usageMetadata"`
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
		return Result{}, &APIError{Provider: ProviderGemini, Status: resp.StatusCode, Message: "gemini api error: " + msg}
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
		return Result{}, errors.New("gemini returned an empty response")
	}
	return Result{Text: text, Usage: Usage{
		InputTokens:  out.Usage.Prompt,
		OutputTokens: out.Usage.Candidates + out.Usage.Thoughts,
	}}, nil
}
