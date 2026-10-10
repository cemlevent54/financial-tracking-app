package analytics

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type fakeHistoryRepo struct {
	Repository
	rows      []portfolioHistoryRow
	gotToIncl time.Time
}

func (f *fakeHistoryRepo) PortfolioHistory(_ context.Context, _ uuid.UUID, _, toInclusive time.Time) ([]portfolioHistoryRow, error) {
	f.gotToIncl = toInclusive
	return f.rows, nil
}

func fptr(v float64) *float64 { return &v }
func sptr(s string) *string   { return &s }

func TestPortfolioHistory_GroupsByDayAndComputesNetWorth(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	repo := &fakeHistoryRepo{rows: []portfolioHistoryRow{
		{Day: "2026-10-01", InvestmentID: &a, Name: sptr("A"), ValueTRY: fptr(1000), CashTRY: 500, DebtTRY: 200},
		{Day: "2026-10-01", InvestmentID: &b, Name: sptr("B"), ValueTRY: nil, CashTRY: 500, DebtTRY: 200, MissingUsdRate: true},
		{Day: "2026-10-02", InvestmentID: &a, Name: sptr("A"), ValueTRY: fptr(1100), CashTRY: 400, DebtTRY: 200},
		{Day: "2026-10-02", InvestmentID: &b, Name: sptr("B"), ValueTRY: fptr(50), CashTRY: 400, DebtTRY: 200},
		{Day: "2026-10-03", CashTRY: 400, DebtTRY: 0}, // yatırımsız gün
	}}
	svc := &analyticsService{repo: repo}
	from := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	res, err := svc.PortfolioHistory(context.Background(), uuid.New(), from, from.AddDate(0, 0, 3))
	if err != nil {
		t.Fatal(err)
	}
	if !repo.gotToIncl.Equal(from.AddDate(0, 0, 2)) {
		t.Fatalf("to must be exclusive: repo got %v", repo.gotToIncl)
	}
	if len(res.Points) != 3 {
		t.Fatalf("points = %d", len(res.Points))
	}
	p1, p2, p3 := res.Points[0], res.Points[1], res.Points[2]
	// Kur eksik yatırım toplama girmez (sıfır sayılmaz, boşluk olarak işaretlenir).
	if p1.TotalPortfolioTRY != 1000 || p1.NetWorthTRY != 1300 || !p1.MissingUsdRate {
		t.Fatalf("day1 = %+v", p1)
	}
	if p2.TotalPortfolioTRY != 1150 || p2.NetWorthTRY != 1350 || p2.MissingUsdRate {
		t.Fatalf("day2 = %+v", p2)
	}
	if len(p3.Investments) != 0 || p3.NetWorthTRY != 400 {
		t.Fatalf("day3 = %+v", p3)
	}
}

func TestPortfolioHistory_InvalidRange(t *testing.T) {
	svc := &analyticsService{repo: &fakeHistoryRepo{}}
	now := time.Now()
	if _, err := svc.PortfolioHistory(context.Background(), uuid.New(), now, now); err != ErrInvalidRange {
		t.Fatalf("expected ErrInvalidRange, got %v", err)
	}
}
