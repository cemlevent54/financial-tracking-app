package goals

import "testing"

func TestProgressPct(t *testing.T) {
	cases := []struct{ cur, target, want float64 }{
		{7350, 10000, 73.5},
		{0, 100, 0},
		{150, 100, 100}, // hedef aşıldı → 100'de kesilir
		{-50, 100, 0},   // negatif net varlık → 0
		{1, 3, 33.3},
		{10, 0, 0},
	}
	for _, c := range cases {
		if got := ProgressPct(c.cur, c.target); got != c.want {
			t.Errorf("ProgressPct(%v,%v) = %v, want %v", c.cur, c.target, got, c.want)
		}
	}
}

func TestTRYToGoalCurrency(t *testing.T) {
	if v, ok := TRYToGoalCurrency(750, "USD", 40); !ok || v != 18.75 {
		t.Fatalf("got %v %v", v, ok)
	}
	if v, ok := TRYToGoalCurrency(750, "TRY", 0); !ok || v != 750 {
		t.Fatalf("TRY must not need a rate: %v %v", v, ok)
	}
	if _, ok := TRYToGoalCurrency(750, "USD", 0); ok {
		t.Fatal("USD without rate must fail")
	}
}

func TestNormalize(t *testing.T) {
	cur := 10.0
	if _, err := normalize(Input{Name: "x", TargetAmount: 100, TrackingMode: "manual"}); err != ErrCurrentAmountRequired {
		t.Errorf("manual without current: %v", err)
	}
	in, err := normalize(Input{Name: " Ev ", TargetAmount: 100, TrackingMode: "net_worth", CurrentAmount: &cur})
	if err != nil || in.CurrentAmount != nil || in.Name != "Ev" || in.Currency != "TRY" {
		t.Errorf("auto goal normalize = %+v, %v", in, err)
	}
	if _, err := normalize(Input{Name: "x", TargetAmount: 100, TrackingMode: "weekly"}); err != ErrInvalidTrackingMode {
		t.Errorf("bad mode: %v", err)
	}
	if _, err := normalize(Input{Name: "x", TargetAmount: 0}); err != ErrInvalidTarget {
		t.Errorf("zero target: %v", err)
	}
}
