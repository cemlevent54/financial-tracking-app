//go:build integration

package demo

import (
	"context"
	"math"
	"os"
	"testing"

	appdb "finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/secrets"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// rowCounts returns the row count of every table (for one user where possible).
func rowCounts(t *testing.T, db *pgxpool.Pool, user uuid.UUID) map[string]int {
	t.Helper()
	ctx := context.Background()
	rows, err := db.Query(ctx, `
		SELECT t.tablename, EXISTS (SELECT 1 FROM information_schema.columns c
			WHERE c.table_schema = 'public' AND c.table_name = t.tablename AND c.column_name = 'user_id')
		FROM pg_tables t WHERE t.schemaname = 'public' AND t.tablename NOT IN ('schema_migrations', 'users')`)
	if err != nil {
		t.Fatal(err)
	}
	scoped := map[string]bool{}
	for rows.Next() {
		var name string
		var ok bool
		if err := rows.Scan(&name, &ok); err != nil {
			t.Fatal(err)
		}
		scoped[name] = ok
	}
	counts := map[string]int{}
	for name, ok := range scoped {
		q, args := `SELECT count(*) FROM `+name, []any{}
		if ok {
			q, args = q+` WHERE user_id = $1`, []any{user}
		}
		n := 0
		if err := db.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		counts[name] = n
	}
	return counts
}

func TestSeed(t *testing.T) {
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
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	// Başka bir kullanıcının verisi ve mevcut bir fiyat hiç değişmemeli.
	other, today := uuid.New(), date("2026-12-28")
	exec(`INSERT INTO users (id, email, password_hash, name) VALUES ($1,$2,'x','t')`, other, other.String()+"@example.com")
	defer db.Exec(ctx, `DELETE FROM users WHERE id = $1`, other)
	exec(`INSERT INTO accounts (user_id, name) VALUES ($1, 'Kasa')`, other)
	exec(`DELETE FROM instrument_prices WHERE instrument_code = 'EUR' AND price_date = '2026-09-01'`)
	exec(`INSERT INTO instrument_prices (instrument_code, instrument_type, price, price_date, source) VALUES ('EUR','doviz',49.1234,'2026-09-01','collectapi')`)
	defer db.Exec(ctx, `DELETE FROM instrument_prices WHERE instrument_code = 'EUR' AND price_date = '2026-09-01'`)

	box, _ := secrets.NewBox("k")
	opt := Options{Today: today, Reset: true, ClaudeKey: "sk-test-1234", Box: box}
	if ok, err := Run(ctx, db, opt); err != nil || !ok {
		t.Fatalf("ilk çalıştırma: %v %v", ok, err)
	}
	var user uuid.UUID
	if err := db.QueryRow(ctx, `SELECT id FROM users WHERE email = $1 AND is_active`, Email).Scan(&user); err != nil {
		t.Fatal(err)
	}
	first := rowCounts(t, db, user)
	for _, table := range []string{"transactions", "cash_balances", "liability_balances", "investment_values", "dividends",
		"financial_goals", "ai_insights", "price_alerts", "user_integrations", "exchange_rates", "instrument_prices"} {
		if first[table] == 0 {
			t.Errorf("%s boş", table)
		}
	}

	same := func(label string) {
		t.Helper()
		for table, n := range rowCounts(t, db, user) {
			if n != first[table] {
				t.Errorf("%s: %s %d → %d", label, table, first[table], n)
			}
		}
	}
	// Ertesi gün yeniden çalıştırmak hiçbir şey eklemez; --reset aynı veriyi kurar.
	if ok, err := Run(ctx, db, Options{Today: today.AddDate(0, 0, 1)}); err != nil || ok {
		t.Fatalf("ikinci çalıştırma: %v %v", ok, err)
	}
	same("ikinci çalıştırma")
	if ok, err := Run(ctx, db, opt); err != nil || !ok {
		t.Fatalf("reset: %v %v", ok, err)
	}
	same("reset")

	// Yarıda kalan bir çalıştırma (kullanıcı pasif) kendiliğinden tamamlanır.
	exec(`UPDATE users SET is_active = FALSE WHERE id = $1`, user)
	exec(`DELETE FROM net_worth_snapshots WHERE user_id = $1`, user)
	if ok, err := Run(ctx, db, opt); err != nil || !ok {
		t.Fatalf("yarım kalan: %v %v", ok, err)
	}
	same("yarım kalan")

	var price float64
	if err := db.QueryRow(ctx, `SELECT price FROM instrument_prices WHERE instrument_code = 'EUR' AND price_date = '2026-09-01'`).Scan(&price); err != nil || price != 49.1234 {
		t.Errorf("mevcut fiyat değişti: %v %v", price, err)
	}
	if n := rowCounts(t, db, other)["accounts"]; n != 1 {
		t.Errorf("diğer kullanıcının hesabı: %d", n)
	}

	// Her snapshot, aynı günün defter kayıtlarından hesaplanan geçmişle aynı.
	rates := exchangerates.NewService(exchangerates.NewRepository(db))
	worth := networth.NewService(networth.NewRepository(db), rates)
	history, err := analytics.NewService(analytics.NewRepository(db), rates, worth).
		PortfolioHistory(ctx, user, date("2026-06-01"), today.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	byDay := map[string]analytics.PortfolioHistoryPoint{}
	for _, p := range history.Points {
		if p.CashTRY <= 0 || p.DebtTRY <= 0 || p.TotalPortfolioTRY <= 0 || p.MissingUsdRate {
			t.Errorf("%s boş görünüyor: %+v", p.Date, p)
		}
		byDay[p.Date] = p
	}
	snaps, err := worth.List(ctx, user)
	if err != nil || len(snaps) != fullMonths+2 {
		t.Fatalf("%d snapshot, %v", len(snaps), err)
	}
	for _, s := range snaps {
		p := byDay[s.SnapshotDate.Format("2006-01-02")]
		if math.Abs(p.NetWorthTRY-s.NetWorthTRY) > 0.05 {
			t.Errorf("%s: snapshot %.2f, geçmiş %.2f", p.Date, s.NetWorthTRY, p.NetWorthTRY)
		}
		t.Logf("%s nakit %.0f yatırım %.0f borç %.0f net %.0f", p.Date, s.TotalCashTRY, s.TotalInvestmentTRY, s.TotalDebtTRY, s.NetWorthTRY)
	}
}
