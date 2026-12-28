//go:build integration

package notifications

import (
	"context"
	"os"
	"testing"

	appdb "finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/secrets"

	"github.com/google/uuid"
)

func TestSettingsAndLLMKeysShareTableWithoutMixing(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL yok")
	}
	t.Setenv("DATABASE_POOL_URL", url)
	ctx := context.Background()
	db, err := appdb.NewPostgresPool(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	user := uuid.New()
	if _, err := db.Exec(ctx, `INSERT INTO users (id, email, password_hash, name) VALUES ($1,$2,'x','t')`, user, user.String()+"@example.com"); err != nil {
		t.Fatal(err)
	}
	defer db.Exec(ctx, `DELETE FROM users WHERE id = $1`, user)

	box, _ := secrets.NewBox("k")
	svc := NewService(NewRepository(db), &fakeSender{}, box)
	llm := apikeys.NewLLMKeyService(apikeys.NewLLMKeyRepository(db), box)

	s, err := svc.GetSettings(ctx, user)
	if err != nil || s.NotifyDaysBeforeDue != 3 || s.TelegramEnabled || s.TelegramBotTokenSet || s.ID != uuid.Nil {
		t.Fatalf("varsayılan: %+v err=%v", s, err)
	}
	s, err = svc.UpdateSettings(ctx, user, SettingsUpdate{NotifyDaysBeforeDue: 7, TelegramEnabled: true,
		TelegramBotToken: strp("1:T"), TelegramChatID: strp(`4"2`)})
	if err != nil || s.NotifyDaysBeforeDue != 7 || !s.TelegramBotTokenSet || *s.TelegramChatID != `4"2` {
		t.Fatalf("kayıt: %+v err=%v", s, err)
	}
	if keys, err := llm.List(ctx, user); err != nil || len(keys) != 0 {
		t.Fatalf("telegram satırı LLM anahtarı gibi görünmemeli: %v %v", keys, err)
	}
	if _, err := llm.Credential(ctx, user); err != apikeys.ErrLLMKeyNotFound {
		t.Fatalf("err = %v", err)
	}
	if _, err := llm.Set(ctx, user, "gemini", "key-1234", strp("m1")); err != nil {
		t.Fatal(err)
	}
	if _, err := llm.Set(ctx, user, "gemini", "key-5678", nil); err != nil {
		t.Fatal(err)
	}
	keys, err := llm.List(ctx, user)
	if err != nil || len(keys) != 1 || keys[0].KeyHint != secrets.Hint("key-5678") || keys[0].Model != nil {
		t.Fatalf("keys = %+v err=%v", keys, err)
	}
	if err := llm.Delete(ctx, user, "gemini"); err != nil {
		t.Fatal(err)
	}
	if s, err = svc.GetSettings(ctx, user); err != nil || !s.TelegramEnabled {
		t.Fatalf("telegram satırı korunmalı: %+v err=%v", s, err)
	}
}
