package pricealerts

import "testing"

func TestCrossed(t *testing.T) {
	cases := []struct {
		dir              string
		price, threshold float64
		want             bool
	}{
		{"above", 101, 100, true},
		{"above", 100, 100, true},
		{"above", 99, 100, false},
		{"below", 99, 100, true},
		{"below", 101, 100, false},
		{"sideways", 1, 1, false},
	}
	for _, c := range cases {
		if got := Crossed(c.dir, c.price, c.threshold); got != c.want {
			t.Errorf("Crossed(%s, %v, %v) = %v, want %v", c.dir, c.price, c.threshold, got, c.want)
		}
	}
}
