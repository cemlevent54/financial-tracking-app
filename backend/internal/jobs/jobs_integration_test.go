//go:build integration

package jobs

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	appdb "finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/modules/aiinsights"
	"finans-app-backend/internal/modules/dividends"
	"finans-app-backend/internal/secrets"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type recordingSender struct{ byChat map[string][]string }

func (s *recordingSender) SendMessage(_ context.Context, token, chat, text string) error {
	s.byChat[chat] = append(s.byChat[chat], token+" "+text)
	return nil
}

// Görevlerin SQL'i güncel şemayla (liabilities, user_integrations,
// pricing_class) çalışıyor ve doğru satırları seçiyor.
func TestJobsAgainstSchema(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL yok")
	}
	t.Setenv("DATABASE_POOL_URL", url)
	// Anahtar yokken fetch görevleri dış isteğe çıkmadan durur.
	for _, k := range []string{"COLLECTAPI_KEY", "FONOLOJI_API_KEY", "FINNHUB_API_KEY"} {
		t.Setenv(k, "")
	}
	ctx := context.Background()
	db, err := appdb.NewPostgresPool(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	box, _ := secrets.NewBox("k")
	token, _ := box.Encrypt("1:TOKEN")

	user, card, loan := uuid.New(), uuid.New(), uuid.New()
	chat, code := user.String(), "T"+strings.ToUpper(user.String()[:8])
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	defer db.Exec(ctx, `DELETE FROM instrument_prices WHERE instrument_code = $1`, code)
	defer db.Exec(ctx, `DELETE FROM users WHERE id = $1`, user)
	defer db.Exec(ctx, `DELETE FROM investments WHERE user_id = $1`, user)

	exec(`INSERT INTO users (id, email, password_hash, name, notify_days_before_due) VALUES ($1,$2,'x','t',5)`, user, chat+"@example.com")
	exec(`INSERT INTO user_integrations (user_id, provider, encrypted_secret, config) VALUES ($1,'telegram',$2, jsonb_build_object('chat_id', $3::text))`, user, token, chat)
	exec(`INSERT INTO liabilities (id, user_id, kind, name) VALUES ($1,$3,'card','Kart'), ($2,$3,'loan','Kredi')`, card, loan, user)
	// 4 gün sonrası pencerede, 6 gün sonrası değil; kredinin satırı hiç bildirilmez.
	exec(`INSERT INTO liability_balances (liability_id, balance, snapshot_date, due_date) VALUES
		($1, 100, CURRENT_DATE, CURRENT_DATE + 4), ($1, 200, CURRENT_DATE, CURRENT_DATE + 6), ($2, 300, CURRENT_DATE, CURRENT_DATE + 1)`, card, loan)

	// Tür adı sınıfla ilgisiz: seçim yalnızca pricing_class'a bakmalı.
	addInvestment := func(typeName string, class *string, market string) uuid.UUID {
		typeID, id := uuid.New(), uuid.New()
		exec(`INSERT INTO investment_types (id, user_id, name, color_hex, pricing_class) VALUES ($1,$2,$3,'#fff',$4)`, typeID, user, typeName, class)
		exec(`INSERT INTO investments (id, user_id, investment_type_id, name, symbol_code, instrument_market) VALUES ($1,$2,$3,'Y',$4,$5)`, id, user, typeID, code, market)
		exec(`INSERT INTO investment_unit_transactions (investment_id, quantity_delta, transaction_date) VALUES ($1, 3, CURRENT_DATE)`, id)
		return id
	}
	hisse := "hisse"
	priced := addInvestment("Borsa", &hisse, "TR")
	manual := addInvestment("Hisse (elle)", nil, "TR")
	usPriced := addInvestment("ABD ETF", &hisse, "US")
	addInvestment("ABD Hisse", nil, "US")
	exec(`INSERT INTO instrument_prices (instrument_code, instrument_type, market, price, price_date, source) VALUES ($1,'hisse','TR',10,CURRENT_DATE,'manual')`, code)
	exec(`INSERT INTO price_alerts (user_id, instrument_code, instrument_type, direction, threshold) VALUES ($1,$2,'hisse','above',5)`, user, code)

	count := func(q string, args ...any) (n int) {
		t.Helper()
		if err := db.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	for i := 0; i < 2; i++ { // ikinci çalıştırma aynı gün yeni bildirim üretmez
		if err := CheckDueDates(ctx, db, time.Now().UTC()); err != nil {
			t.Fatal(err)
		}
	}
	if n := count(`SELECT count(*) FROM notifications WHERE user_id = $1`, user); n != 1 {
		t.Errorf("bildirim sayısı %d, beklenen 1", n)
	}

	if err := ComputeInstrumentInvestmentValues(ctx, db, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM investment_values WHERE investment_id = $1 AND value = 30`, priced); n != 1 {
		t.Errorf("sınıfı seçili yatırımın değeri hesaplanmadı")
	}
	if n := count(`SELECT count(*) FROM investment_values WHERE investment_id = $1`, manual); n != 0 {
		t.Errorf("elle fiyatlanan türe otomatik değer yazıldı")
	}

	sender := &recordingSender{byChat: map[string][]string{}}
	if err := CheckPriceAlerts(ctx, db, box, sender); err != nil {
		t.Fatal(err)
	}
	if err := SendTelegramDailySummaries(ctx, db, box, sender, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got := sender.byChat[chat]; len(got) != 2 || !strings.HasPrefix(got[0], "1:TOKEN ") {
		t.Errorf("telegram mesajları: %q", got)
	}
	exec(`UPDATE user_integrations SET is_enabled = FALSE WHERE user_id = $1`, user)
	if targets, err := telegramTargets(ctx, db, box); err != nil {
		t.Fatal(err)
	} else {
		for _, tg := range targets {
			if tg.userID == user {
				t.Error("kapalı Telegram hedef listesinde")
			}
		}
	}

	holdings, err := dividends.NewRepository(db).ListUSHoldings(ctx, &user)
	if err != nil || len(holdings) != 1 || holdings[0].InvestmentID != usPriced {
		t.Errorf("ABD temettü yatırımları: %+v err=%v", holdings, err)
	}

	users, err := aiinsights.NewRepository(db).UsersWithLLMKey(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range users {
		if id == user {
			t.Error("yalnızca Telegram'ı olan kullanıcı LLM listesinde")
		}
	}
	if err := aiinsights.NewRepository(db).Notify(ctx, user, uuid.New(), "t", "m"); err != nil {
		t.Error(err)
	}

	for name, job := range map[string]func(context.Context, *pgxpool.Pool) error{
		"stock": FetchStockPrices, "us_stock": FetchUSStockPrices, "fund": FetchFundPrices,
		"exchange": FetchExchangePrices, "gold": FetchGoldPrices,
	} {
		var pgErr *pgconn.PgError
		if err := job(ctx, db); errors.As(err, &pgErr) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
