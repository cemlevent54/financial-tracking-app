package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClaudeGenerator_RequestShapeAndText(t *testing.T) {
	var body map[string]any
	var beta, apiKey, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		beta = r.Header.Get("anthropic-beta")
		apiKey = r.Header.Get("x-api-key")
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
			"content":[{"type":"text","text":"Portföyün dengeli."}],
			"stop_reason":"end_turn","usage":{"input_tokens":10,"output_tokens":5}}`))
	}))
	defer srv.Close()

	g := &ClaudeGenerator{BaseURL: srv.URL}
	text, err := g.Generate(context.Background(), "sk-test", "", "sys", "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if text != "Portföyün dengeli." {
		t.Fatalf("text = %q", text)
	}
	if path != "/v1/messages" || apiKey != "sk-test" {
		t.Fatalf("path=%q key=%q", path, apiKey)
	}
	if body["model"] != DefaultClaudeModel || body["fallbacks"] != "default" {
		t.Fatalf("body = %v", body)
	}
	if !strings.Contains(beta, "server-side-fallback-2026-07-01") {
		t.Fatalf("beta header = %q", beta)
	}
	if oc, _ := body["output_config"].(map[string]any); oc["effort"] != "medium" {
		t.Fatalf("output_config = %v", body["output_config"])
	}
}

func TestClaudeGenerator_NoFallbackForOtherModelsAndRefusal(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-5-5",
			"content":[],"stop_reason":"refusal","usage":{"input_tokens":1,"output_tokens":0}}`))
	}))
	defer srv.Close()

	_, err := (&ClaudeGenerator{BaseURL: srv.URL}).Generate(context.Background(), "k", "claude-haiku-5-5", "s", "p")
	if err != ErrRefused {
		t.Fatalf("expected ErrRefused, got %v", err)
	}
	if _, has := body["fallbacks"]; has {
		t.Fatal("fallbacks must only be sent for supported models")
	}
}

func TestGeminiGenerator(t *testing.T) {
	var gotKey, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-goog-api-key")
		gotPath = r.URL.Path
		w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"Merhaba "},{"text":"dünya"}]}}]}`))
	}))
	defer srv.Close()

	g := &GeminiGenerator{BaseURL: srv.URL, HTTP: srv.Client()}
	text, err := g.Generate(context.Background(), "g-key", "", "s", "p")
	if err != nil || text != "Merhaba dünya" {
		t.Fatalf("text=%q err=%v", text, err)
	}
	if gotKey != "g-key" || gotPath != "/models/"+DefaultGeminiModel+":generateContent" {
		t.Fatalf("key=%q path=%q", gotKey, gotPath)
	}
}

func TestClaudeComplete_LightOptionsAndUsage(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5",
			"content":[{"type":"text","text":"{}"}],
			"stop_reason":"end_turn","usage":{"input_tokens":10,"output_tokens":5}}`))
	}))
	defer srv.Close()

	res, err := Complete(context.Background(), &ClaudeGenerator{BaseURL: srv.URL},
		Request{APIKey: "k", System: "s", Prompt: "p", Options: Options{MaxTokens: 2048, Light: true, JSON: true}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Usage != (Usage{InputTokens: 10, OutputTokens: 5}) {
		t.Fatalf("usage = %+v", res.Usage)
	}
	if oc, _ := body["output_config"].(map[string]any); oc["effort"] != "low" || body["max_tokens"] != 2048.0 {
		t.Fatalf("body = %v", body)
	}
}

func TestGeminiComplete_LightOptionsAndUsage(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body = nil
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{}"}]}}],
			"usageMetadata":{"promptTokenCount":7,"candidatesTokenCount":3,"thoughtsTokenCount":2}}`))
	}))
	defer srv.Close()
	g := &GeminiGenerator{BaseURL: srv.URL, HTTP: srv.Client()}

	res, err := g.Complete(context.Background(), Request{Model: "gemini-3.1-flash-lite",
		Options: Options{MaxTokens: 2048, Light: true, JSON: true}})
	if err != nil || res.Usage != (Usage{InputTokens: 7, OutputTokens: 5}) {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	cfg, _ := body["generationConfig"].(map[string]any)
	thinking, _ := cfg["thinkingConfig"].(map[string]any)
	if cfg["maxOutputTokens"] != 2048.0 || cfg["responseMimeType"] != "application/json" || thinking["thinkingLevel"] != "minimal" {
		t.Fatalf("generationConfig = %v", cfg)
	}

	if _, err := g.Generate(context.Background(), "k", "", "s", "p"); err != nil {
		t.Fatal(err)
	}
	if _, has := body["generationConfig"]; has {
		t.Fatal("Generate must not send a generationConfig")
	}
}

func TestGeminiAPIErrorKeepsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		w.Write([]byte(`{"error":{"message":"quota"}}`))
	}))
	defer srv.Close()
	_, err := (&GeminiGenerator{BaseURL: srv.URL, HTTP: srv.Client()}).Generate(context.Background(), "k", "", "s", "p")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 429 || err.Error() != "gemini api error: quota" {
		t.Fatalf("err = %#v", err)
	}
}
