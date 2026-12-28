//go:build integration

package debts_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	appdb "finans-app-backend/infrastructure/db"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/creditcards"
	"finans-app-backend/internal/modules/debts"
	"finans-app-backend/internal/modules/networth"

	"github.com/google/uuid"
)

func TestDebtBalanceHistoryAndKindIsolation(t *testing.T) {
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

	svc := debts.NewService(debts.NewRepository(db))
	cards := creditcards.NewService(creditcards.NewRepository(db))
	in := debts.Input{Name: "Kredi", DebtType: "loan", Balance: 1000}
	d, err := svc.Create(ctx, user, in)
	if err != nil {
		t.Fatal(err)
	}
	rows := func() (n int) {
		if err := db.QueryRow(ctx, `SELECT count(*) FROM liability_balances WHERE liability_id = $1`, d.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	in.Name = "Yeni ad"
	if _, err := svc.Update(ctx, d.ID, user, in); err != nil || rows() != 1 {
		t.Fatalf("ad değişikliği satır eklememeli: rows=%d err=%v", rows(), err)
	}

	// Taşınmış borç: oluşturulma tarihi ilk bakiye satırından eski.
	if _, err := db.Exec(ctx, `UPDATE liabilities SET created_at = now() - interval '10 days' WHERE id = $1`, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE liability_balances SET snapshot_date = CURRENT_DATE - 5 WHERE liability_id = $1`, d.ID); err != nil {
		t.Fatal(err)
	}
	in.Balance = 750.5
	if _, err := svc.Update(ctx, d.ID, user, in); err != nil || rows() != 2 {
		t.Fatalf("bakiye değişikliği satır eklemeli: rows=%d err=%v", rows(), err)
	}
	got, err := svc.Get(ctx, d.ID, user)
	if err != nil || got.Balance != 750.5 || got.Name != "Yeni ad" {
		t.Fatalf("got %+v err=%v", got, err)
	}

	card, err := cards.Create(ctx, user, "Kart", nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cards.AddBalance(ctx, card.ID, user, 100, "USD", time.Time{}, nil, "", nil); err != nil {
		t.Fatal(err)
	}
	if sum, err := networth.NewRepository(db).SumDebtTRY(ctx, user, 40); err != nil || sum != 4750.5 {
		t.Fatalf("SumDebtTRY = %v, %v", sum, err)
	}

	var today time.Time
	if err := db.QueryRow(ctx, `SELECT CURRENT_DATE`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	if _, err := cards.UpdateBalanceStatus(ctx, card.ID, uuid.New(), user, "paid"); !errors.Is(err, creditcards.ErrCreditCardBalanceNotFound) {
		t.Fatalf("err = %v", err)
	}
	if err := cards.Delete(ctx, card.ID, user); err != nil {
		t.Fatal(err)
	}
	history, err := analytics.NewRepository(db).PortfolioHistory(ctx, user, today.AddDate(0, 0, -12), today)
	if err != nil || len(history) != 13 {
		t.Fatalf("history %d gün, err=%v", len(history), err)
	}
	for i, row := range history {
		want := 1000.0
		switch {
		case i < 2: // borç henüz yok
			want = 0
		case i == 12:
			want = 750.5
		}
		if row.DebtTRY != want {
			t.Errorf("%s: borç %v, beklenen %v", row.Day, row.DebtTRY, want)
		}
	}

	// Borç ID'si /credit-cards'tan, kart ID'si /debts'ten erişilemez.
	if _, err := cards.Get(ctx, d.ID, user); !errors.Is(err, creditcards.ErrCreditCardNotFound) {
		t.Errorf("cards.Get(borç) = %v", err)
	}
	if err := cards.Delete(ctx, d.ID, user); !errors.Is(err, creditcards.ErrCreditCardNotFound) {
		t.Errorf("cards.Delete(borç) = %v", err)
	}
	if _, err := cards.Update(ctx, d.ID, user, "x", nil, nil, nil); !errors.Is(err, creditcards.ErrCreditCardNotFound) {
		t.Errorf("cards.Update(borç) = %v", err)
	}
	if _, err := svc.Update(ctx, card.ID, user, in); !errors.Is(err, debts.ErrDebtNotFound) {
		t.Errorf("debts.Update(kart) = %v", err)
	}
}
