package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendMessage_PostsToBotAPI(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	if err := c.SendMessage(context.Background(), "123:abc", "42", "merhaba"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/bot123:abc/sendMessage" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody["chat_id"] != "42" || gotBody["text"] != "merhaba" {
		t.Fatalf("body = %v", gotBody)
	}
}

func TestSendMessage_APIErrorDoesNotLeakToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
	}))
	defer srv.Close()

	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	err := c.SendMessage(context.Background(), "secret-token", "42", "x")
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") {
		t.Fatalf("expected API error, got %v", err)
	}
	if strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("error leaks token: %v", err)
	}
}

func TestSendMessage_NetworkErrorDoesNotLeakToken(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1", HTTP: http.DefaultClient}
	err := c.SendMessage(context.Background(), "secret-token", "42", "x")
	if err == nil || strings.Contains(err.Error(), "secret-token") {
		t.Fatalf("expected sanitized error, got %v", err)
	}
}

func TestSendMessage_RequiresConfig(t *testing.T) {
	if err := NewClient().SendMessage(context.Background(), "", "42", "x"); err != ErrNotConfigured {
		t.Fatalf("got %v", err)
	}
}
