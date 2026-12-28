package demo

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func date(s string) time.Time {
	d, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return d
}

// Ay başı, ay sonu, artık yıl ve kısa ay: plan her gün çalıştırılabilmeli.
var todays = []string{"2026-12-28", "2027-01-01", "2027-03-02", "2027-03-31", "2028-02-29", "2027-05-30", "2027-07-06"}

func forEachToday(t *testing.T, fn func(t *testing.T, p *plan)) {
	for _, d := range todays {
		t.Run(d, func(t *testing.T) { fn(t, buildPlan(date(d))) })
	}
}

func TestPriceSeriesIsDeterministicAndEndsOnTarget(t *testing.T) {
	from, to := date("2026-06-01"), date("2026-12-28")
	a := priceSeries(rand.New(rand.NewSource(1)), thyao, from, to)
	b := priceSeries(rand.New(rand.NewSource(1)), thyao, from, to)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("aynı tohum farklı seri üretti")
	}
	if !a[0].Date.Equal(from) || a[len(a)-1].Price != thyao.target {
		t.Fatalf("uçlar yanlış: %+v … %+v", a[0], a[len(a)-1])
	}
	for i, p := range a {
		if !isBusinessDay(p.Date) || p.Price <= 0 {
			t.Fatalf("geçersiz nokta: %+v", p)
		}
		if i > 0 && math.Abs(p.Price/a[i-1].Price-1) > 0.08 {
			t.Fatalf("gerçekçi olmayan sıçrama: %v → %v", a[i-1], p)
		}
	}
}

func TestPlanIsDeterministic(t *testing.T) {
	if !reflect.DeepEqual(buildPlan(date(todays[0])), buildPlan(date(todays[0]).Add(15*time.Hour))) {
		t.Fatal("aynı gün için farklı plan")
	}
}

func TestPlanDatesAndCounts(t *testing.T) {
	forEachToday(t, func(t *testing.T, p *plan) {
		if p.start.Day() != 1 || !p.start.AddDate(0, fullMonths+1, 0).After(p.today) {
			t.Fatalf("başlangıç %v", p.start)
		}
		pending := 0
		for _, x := range p.txns {
			if x.date.Before(p.start) || x.date.After(p.today) != x.pending {
				t.Errorf("tarih dışı: %+v", x)
			}
			if x.pending {
				pending++
			}
			if x.amount <= 0 || x.amount != round2(x.amount) {
				t.Errorf("tutar: %+v", x)
			}
		}
		if pending != 3 {
			t.Errorf("%d bekleyen işlem", pending)
		}
		if n := len(p.txns) + fullMonths*len(recurringRules); n < 140 || n > 190 {
			t.Errorf("%d işlem", n)
		}
	})
}

func TestTransfersHaveADirectionAndMatchTrades(t *testing.T) {
	forEachToday(t, func(t *testing.T, p *plan) {
		net := 0.0 // hesaplar arası transfer toplamı sıfırlanmalı
		invest := 0
		for _, x := range p.txns {
			if x.kind != "transfer" {
				if x.direction != "" {
					t.Errorf("yön yalnız transferde olur: %+v", x)
				}
				continue
			}
			if (x.direction != "in" && x.direction != "out") || x.account == "" {
				t.Errorf("yönsüz ya da hesapsız transfer: %+v", x)
			}
			switch x.category {
			case catOwnAccount:
				if x.direction == "in" {
					net += x.amount
				} else {
					net -= x.amount
				}
			case catInvest:
				tr := p.trades[invest]
				if !tr.date.Equal(x.date) || (tr.qty > 0) != (x.direction == "out") {
					t.Errorf("%+v ile %+v uyuşmuyor", tr, x)
				}
				invest++
			case catDebtPay:
				if x.direction != "out" {
					t.Errorf("borç ödemesi kasadan çıkmalı: %+v", x)
				}
			}
		}
		if invest != 4 || math.Abs(net) > 0.001 {
			t.Errorf("yatırım transferi %d, hesaplar arası fark %v", invest, net)
		}
	})
}

// Hiçbir hesap, hiçbir gün eksiye düşmez.
func TestCashNeverGoesNegative(t *testing.T) {
	forEachToday(t, func(t *testing.T, p *plan) {
		cash := map[string]float64{}
		for _, a := range openingBalances {
			cash[a.name] = a.balance
		}
		for day := p.start; !day.After(p.today); day = day.AddDate(0, 0, 1) {
			for _, r := range recurringRules {
				if r.day == day.Day() {
					if r.kind == "income" {
						cash[checking] += r.amount
					} else {
						cash[checking] -= r.amount
					}
				}
			}
			for _, x := range p.txns {
				if x.account == "" || x.pending || !x.date.Equal(day) {
					continue
				}
				if x.kind == "income" || x.direction == "in" {
					cash[x.account] += x.amount
				} else {
					cash[x.account] -= x.amount
				}
			}
			for name, v := range cash {
				if v < 1000 {
					t.Fatalf("%s: %s bakiyesi %.2f", day.Format("2006-01-02"), name, v)
				}
			}
		}
	})
}

func TestStatements(t *testing.T) {
	forEachToday(t, func(t *testing.T, p *plan) {
		open := map[string]int{}
		for _, s := range p.statements {
			if s.amount <= 0 || !s.due.After(s.date) || s.date.After(p.today) {
				t.Errorf("ekstre: %+v", s)
			}
			if s.paid == s.due.After(p.today) {
				t.Errorf("son ödemesi geçen ödenmiş, gelmeyen açık olmalı: %+v", s)
			}
			if !s.paid {
				open[s.card]++
			}
		}
		if open[bonusCard] != 1 || open[axessCard] != 1 {
			t.Errorf("her kartın bir açık ekstresi olmalı: %v", open)
		}
		for _, l := range p.loan {
			if l.balance <= 0 || l.balance >= loanOpening {
				t.Errorf("kredi bakiyesi: %+v", l)
			}
		}
	})
}
