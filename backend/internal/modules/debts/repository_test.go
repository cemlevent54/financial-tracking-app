package debts

import "testing"

func TestBalanceChanged(t *testing.T) {
	cases := []struct {
		name string
		oldB float64
		oldC string
		newB float64
		newC string
		want bool
	}{
		{"same", 100.10, "TRY", 100.10, "TRY", false},
		{"sub-cent", 100.10, "TRY", 100.101, "TRY", false},
		{"amount", 100, "TRY", 99.99, "TRY", true},
		{"paid off", 100, "TRY", 0, "TRY", true},
		{"currency", 100, "TRY", 100, "USD", true},
	}
	for _, c := range cases {
		if got := balanceChanged(c.oldB, c.oldC, c.newB, c.newC); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
