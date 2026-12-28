package demo

import (
	"math"
	"math/rand"
	"time"
)

// instrument is a priced symbol. target is the sample price on the seeding
// day; prices are plausible but made up.
type instrument struct {
	code, class, market, currency string
	target                        float64
	growth                        float64 // total change over the seeded period
	dailyVol                      float64
}

var (
	thyao = instrument{"THYAO", "hisse", "TR", "TRY", 342.75, 0.13, 0.014}
	bimas = instrument{"BIMAS", "hisse", "TR", "TRY", 618.50, 0.08, 0.011}
	voo   = instrument{"VOO", "hisse", "US", "USD", 641.32, 0.07, 0.007}
	mac   = instrument{"MAC", "fon", "TR", "TRY", 0.8437, 0.16, 0.009}
	gold  = instrument{"Gram Altın", "altin", "TR", "TRY", 6874.35, 0.15, 0.008}
	eur   = instrument{"EUR", "doviz", "TR", "TRY", 52.86, 0.09, 0.003}

	instruments = []instrument{thyao, bimas, voo, mac, gold, eur}

	usdtry = instrument{code: "USDTRY", target: 45.62, growth: 0.085, dailyVol: 0.0015}
)

type pricePoint struct {
	Date  time.Time
	Price float64
}

func isBusinessDay(d time.Time) bool {
	return d.Weekday() != time.Saturday && d.Weekday() != time.Sunday
}

// nextBusinessDay returns d itself or the following Monday.
func nextBusinessDay(d time.Time) time.Time {
	for !isBusinessDay(d) {
		d = d.AddDate(0, 0, 1)
	}
	return d
}

// priceSeries builds one price per business day in [from, to]: a random walk
// that starts growth below target and ends exactly on it.
func priceSeries(rng *rand.Rand, in instrument, from, to time.Time) []pricePoint {
	var days []time.Time
	for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
		if isBusinessDay(d) {
			days = append(days, d)
		}
	}
	n := len(days)
	walk := make([]float64, n)
	for i := 1; i < n; i++ {
		walk[i] = walk[i-1] + rng.NormFloat64()*in.dailyVol
	}
	points := make([]pricePoint, n)
	for i, d := range days {
		left := 0.0 // share of the period still ahead
		if n > 1 {
			left = float64(n-1-i) / float64(n-1)
		}
		noise := walk[i] - (1-left)*walk[n-1]
		p := in.target * math.Exp(noise-left*math.Log(1+in.growth))
		points[i] = pricePoint{d, math.Round(p*1e4) / 1e4}
	}
	return points
}

// priceOn returns the last price on or before day.
func priceOn(series []pricePoint, day time.Time) float64 {
	p := 0.0
	for _, pt := range series {
		if pt.Date.After(day) {
			break
		}
		p = pt.Price
	}
	return p
}
