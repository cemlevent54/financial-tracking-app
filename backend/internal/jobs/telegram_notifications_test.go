package jobs

import (
	"finans-app-backend/internal/modules/analytics"
	"strings"
	"testing"
	"time"
)

func TestFormatTRYPlain(t *testing.T) {
	cases := map[float64]string{0: "₺0", 999: "₺999", 1000: "₺1.000", 1234567.6: "₺1.234.568", -2500: "-₺2.500"}
	for in, want := range cases {
		if got := formatTRYPlain(in); got != want {
			t.Errorf("formatTRYPlain(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatDailySummary(t *testing.T) {
	day := time.Date(2026, 10, 10, 0, 0, 0, 0, time.UTC)
	today := analytics.PortfolioHistoryPoint{NetWorthTRY: 10200, TotalPortfolioTRY: 8000, CashTRY: 3000, DebtTRY: 800}
	yesterday := analytics.PortfolioHistoryPoint{NetWorthTRY: 10000}

	msg := FormatDailySummary(day, today, &yesterday)
	for _, want := range []string{"10.10.2026", "Net varlık: ₺10.200", "Günün değişimi: +₺200 (+%2,0)", "Portföy: ₺8.000", "Borç: ₺800"} {
		if !strings.Contains(msg, want) {
			t.Errorf("summary missing %q:\n%s", want, msg)
		}
	}

	down := FormatDailySummary(day, analytics.PortfolioHistoryPoint{NetWorthTRY: 9500}, &yesterday)
	if !strings.Contains(down, "Günün değişimi: -₺500 (-%5,0)") {
		t.Errorf("negative change wrong:\n%s", down)
	}

	noPrev := FormatDailySummary(day, today, nil)
	if strings.Contains(noPrev, "Günün değişimi") {
		t.Errorf("no previous point should omit change:\n%s", noPrev)
	}
}
