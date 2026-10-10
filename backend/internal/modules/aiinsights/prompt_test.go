package aiinsights

import (
	"strings"
	"testing"
	"time"
)

func TestBuildPrompt(t *testing.T) {
	s := PortfolioSummary{
		PeriodStart:       time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		PeriodEnd:         time.Date(2026, 9, 30, 0, 0, 0, 0, time.UTC),
		Allocation:        []TypeSlice{{"Fon", 2500}, {"Hisse", 7500}},
		Moves:             []InvestmentMove{{"AAPL", 4000, 5000}, {"TEFAS X", 2500, 2400}},
		PortfolioStartTRY: 6500, PortfolioEndTRY: 10000,
		NetWorthStartTRY: 8000, NetWorthEndTRY: 12000,
		CashTRY: 3000, DebtTRY: 1000, USDTRY: 40,
	}
	p := BuildPrompt(s)
	for _, want := range []string{
		"Dönem: 01.09.2026 – 30.09.2026",
		"Portföy değeri: ₺6.500 → ₺10.000 (+53.8%)",
		"Net varlık: ₺8.000 → ₺12.000 (+50.0%)",
		"- Hisse: ₺7.500 (%75.0)",
		"- Fon: ₺2.500 (%25.0)",
		"- AAPL: ₺4.000 → ₺5.000 (+25.0%)",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt missing %q\n%s", want, p)
		}
	}
	// Hisse (büyük olan) Fon'dan önce listelenmeli.
	if strings.Index(p, "- Hisse") > strings.Index(p, "- Fon") {
		t.Error("allocation should be sorted by value desc")
	}
}

func TestBuildPrompt_EmptyPortfolio(t *testing.T) {
	p := BuildPrompt(PortfolioSummary{PeriodStart: time.Now(), PeriodEnd: time.Now()})
	if !strings.Contains(p, "değeri girilmiş yatırım yok") {
		t.Error("empty portfolio note missing")
	}
	if !strings.Contains(p, "(—)") {
		t.Error("zero start should render — instead of a percentage")
	}
}
