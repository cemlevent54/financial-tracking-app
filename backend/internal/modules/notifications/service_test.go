package notifications

import (
	"context"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/secrets"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeRepo struct {
	Repository
	stored *models.NotificationSettings
}

func (f *fakeRepo) GetSettings(_ context.Context, userID uuid.UUID) (*models.NotificationSettings, error) {
	if f.stored == nil {
		return &models.NotificationSettings{UserID: userID, NotifyDaysBeforeDue: 3}, nil
	}
	cp := *f.stored
	return &cp, nil
}

func (f *fakeRepo) UpsertSettings(_ context.Context, s *models.NotificationSettings) (*models.NotificationSettings, error) {
	cp := *s
	cp.TelegramBotTokenSet = cp.TelegramBotTokenEncrypted != nil
	f.stored = &cp
	return &cp, nil
}

type fakeSender struct{ token, chat string }

func (f *fakeSender) SendMessage(_ context.Context, token, chat, _ string) error {
	f.token, f.chat = token, chat
	return nil
}

func strp(s string) *string { return &s }

func TestTelegramTokenIsEncryptedKeptAndCleared(t *testing.T) {
	box, _ := secrets.NewBox("k")
	repo := &fakeRepo{}
	sender := &fakeSender{}
	svc := NewService(repo, sender, box)
	ctx, user := context.Background(), uuid.New()

	// Kaydet: DB'ye düz metin gitmez.
	if _, err := svc.UpdateSettings(ctx, user, SettingsUpdate{TelegramEnabled: true,
		TelegramBotToken: strp(" 123:SECRET "), TelegramChatID: strp("42")}); err != nil {
		t.Fatal(err)
	}
	enc := *repo.stored.TelegramBotTokenEncrypted
	if strings.Contains(enc, "SECRET") {
		t.Fatalf("token stored in plaintext: %q", enc)
	}

	// Token gönderilmeden güncelle: mevcut şifreli değer korunur.
	if _, err := svc.UpdateSettings(ctx, user, SettingsUpdate{NotifyDaysBeforeDue: 5, TelegramEnabled: true,
		TelegramChatID: strp("42")}); err != nil {
		t.Fatal(err)
	}
	if repo.stored.TelegramBotTokenEncrypted == nil || *repo.stored.TelegramBotTokenEncrypted != enc {
		t.Fatal("token should be kept when omitted")
	}

	// Test mesajı çözülmüş (ve trim'lenmiş) token ile gönderilir.
	if err := svc.SendTelegramTest(ctx, user); err != nil {
		t.Fatal(err)
	}
	if sender.token != "123:SECRET" || sender.chat != "42" {
		t.Fatalf("sent with token=%q chat=%q", sender.token, sender.chat)
	}

	// "" token'ı siler.
	if _, err := svc.UpdateSettings(ctx, user, SettingsUpdate{TelegramBotToken: strp("")}); err != nil {
		t.Fatal(err)
	}
	if repo.stored.TelegramBotTokenEncrypted != nil {
		t.Fatal("empty token should clear it")
	}
	if err := svc.SendTelegramTest(ctx, user); err != ErrTelegramNotConfigured {
		t.Fatalf("expected ErrTelegramNotConfigured, got %v", err)
	}
}

func TestTelegramTokenFromAnotherKeyIsNotUsable(t *testing.T) {
	other, _ := secrets.NewBox("old-key")
	enc, _ := other.Encrypt("123:SECRET")
	repo := &fakeRepo{stored: &models.NotificationSettings{TelegramBotTokenEncrypted: &enc, TelegramChatID: strp("42")}}
	box, _ := secrets.NewBox("new-key")
	if err := NewService(repo, &fakeSender{}, box).SendTelegramTest(context.Background(), uuid.New()); err != ErrTelegramNotConfigured {
		t.Fatalf("expected ErrTelegramNotConfigured, got %v", err)
	}
}

func TestNotifyDaysRange(t *testing.T) {
	box, _ := secrets.NewBox("k")
	for days, ok := range map[int]bool{-1: false, 0: true, 365: true, 366: false} {
		repo := &fakeRepo{}
		_, err := NewService(repo, &fakeSender{}, box).UpdateSettings(context.Background(), uuid.New(), SettingsUpdate{NotifyDaysBeforeDue: days})
		if ok && (err != nil || repo.stored.NotifyDaysBeforeDue != days) {
			t.Errorf("%d: unexpected err %v", days, err)
		}
		if !ok && (err != ErrInvalidNotifyDays || repo.stored != nil) {
			t.Errorf("%d: expected ErrInvalidNotifyDays without a write, got %v", days, err)
		}
	}
}
