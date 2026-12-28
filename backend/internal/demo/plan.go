package demo

import (
	"math"
	"math/rand"
	"sort"
	"time"
)

const (
	randSeed   = 42
	fullMonths = 6 // full calendar months before the current one

	// Accounts and cards.
	checking  = "Vadesiz Hesap"
	savings   = "Birikim Hesabı"
	usdAcct   = "USD Hesabı"
	bonusCard = "Bonus Kart"
	axessCard = "Axess Kart"

	// Categories used by the plan.
	catSalary     = "Maaş"
	catFreelance  = "Serbest Çalışma"
	catDividend   = "Temettü"
	catRent       = "Kira"
	catGroceries  = "Market"
	catFood       = "Yemek"
	catTransport  = "Ulaşım"
	catBills      = "Faturalar"
	catSubs       = "Abonelik"
	catFun        = "Eğlence"
	catHealth     = "Sağlık"
	catInvest     = "Yatırım"
	catDebtPay    = "Borç Ödemesi"
	catOwnAccount = "Hesaplar Arası"

	loanInstallment = 7842.65
	loanOpening     = 118436.90
	loanMonthlyRate = 0.0289
)

var openingBalances = []struct {
	name, currency string
	balance        float64
}{
	{checking, "TRY", 58372.65},
	{savings, "TRY", 238560.20},
	{usdAcct, "USD", 3215.40},
}

// txn is one planned transaction. An empty account means paid by card: cash is
// untouched until the card statement is paid.
type txn struct {
	date      time.Time
	kind      string // income | expense | transfer
	direction string // in | out, transfers only
	category  string
	account   string
	card      string
	amount    float64
	currency  string
	pending   bool
	note      string
}

// trade is a buy (+) or sell (−); its cash side is a transfer in the plan.
type trade struct {
	date time.Time
	code string
	qty  float64
}

type statement struct {
	card      string
	date, due time.Time
	amount    float64
	paid      bool
}

type loanPoint struct {
	date    time.Time
	balance float64
}

type recurring struct {
	kind, category string
	amount         float64
	day            int
	note           string
}

type holding struct {
	instrument
	name, typeName, custody string
	openingQty              float64
}

var holdings = []holding{
	{thyao, "Türk Hava Yolları", "Hisse", "Midas", 160},
	{bimas, "BİM Mağazalar", "Hisse", "Midas", 55},
	{voo, "Vanguard S&P 500 ETF", "ABD ETF", "Midas", 9},
	{mac, "Marmara Capital Hisse Senedi Fonu", "Fon", "TEFAS", 74500},
	{gold, "Gram Altın", "Altın", "Banka", 31.5},
	{eur, "Euro", "Döviz", "Banka", 1150},
}

var recurringRules = []recurring{
	{"income", catSalary, 84650.75, 1, "Aylık maaş"},
	{"expense", catRent, 36500, 3, "Ev kirası"},
	{"expense", catSubs, 289.99, 12, "Dizi platformu"},
	{"expense", catSubs, 119.90, 18, "Müzik üyeliği"},
}

// plan is everything the demo account does, derived only from today, so it can
// be tested without a database.
type plan struct {
	start, today time.Time
	rates        []pricePoint
	prices       map[string][]pricePoint
	txns         []txn // sorted by date; future ones are pending
	trades       []trade
	statements   []statement // sorted by date; the last one per card is unpaid
	dueDays      map[string]int
	loan         []loanPoint
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func firstOfMonth(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func buildPlan(today time.Time) *plan {
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(randSeed))
	p := &plan{
		start:   firstOfMonth(today).AddDate(0, -fullMonths, 0),
		today:   today,
		prices:  map[string][]pricePoint{},
		dueDays: map[string]int{},
	}
	// A few extra days so a start on a weekend already has a price.
	from := p.start.AddDate(0, 0, -5)
	p.rates = priceSeries(rng, usdtry, from, today)
	for _, in := range instruments {
		p.prices[in.code] = priceSeries(rng, in, from, today)
	}

	for m := 0; m <= fullMonths; m++ {
		p.addMonth(rng, m, p.start.AddDate(0, m, 0))
	}
	p.addTrades()
	p.addStatements(bonusCard, today.AddDate(0, 0, -6), 11384.70)
	p.addStatements(axessCard, today.AddDate(0, 0, -1), 6927.35)
	p.addUpcoming()

	sort.SliceStable(p.txns, func(i, j int) bool { return p.txns[i].date.Before(p.txns[j].date) })
	sort.SliceStable(p.statements, func(i, j int) bool { return p.statements[i].date.Before(p.statements[j].date) })
	return p
}

// add keeps only what has already happened.
func (p *plan) add(t txn) {
	if t.date.After(p.today) {
		return
	}
	if t.currency == "" {
		t.currency = "TRY"
	}
	p.txns = append(p.txns, t)
}

type merchant struct {
	note     string
	min, max float64
}

var (
	groceries = []merchant{{"Migros", 640, 2350}, {"BİM", 310, 980}, {"CarrefourSA", 720, 2480}, {"Pazar alışverişi", 420, 890}, {"A101", 260, 840}}
	food      = []merchant{{"Öğle yemeği", 285, 520}, {"Kahve", 145, 290}, {"Akşam yemeği", 860, 2140}, {"Yemek siparişi", 390, 760}}
	transport = []merchant{{"İstanbulkart dolum", 400, 650}, {"Taksi", 240, 610}, {"Akaryakıt", 1450, 2380}}
	fun       = []merchant{{"Sinema", 420, 780}, {"Konser bileti", 1250, 2350}, {"Kitap", 340, 910}}
	health    = []merchant{{"Eczane", 285, 940}, {"Diş hekimi", 2450, 4250}}
)

func (p *plan) addMonth(rng *rand.Rand, m int, month time.Time) {
	on := func(day int) time.Time { return month.AddDate(0, 0, day-1) }
	spend := func(category string, list []merchant, day int, card string) {
		item := list[rng.Intn(len(list))]
		t := txn{date: on(day), kind: "expense", category: category, card: card, note: item.note,
			amount: round2(item.min + rng.Float64()*(item.max-item.min))}
		if card == "" {
			t.account = checking
		}
		p.add(t)
	}
	bill := func(day int, note string, base float64) {
		p.add(txn{date: on(day), kind: "expense", category: catBills, account: checking, note: note,
			amount: round2(base * (0.85 + rng.Float64()*0.35))})
	}

	spend(catGroceries, groceries, 1+rng.Intn(3), "")
	spend(catGroceries, groceries, 6+rng.Intn(4), bonusCard)
	spend(catGroceries, groceries, 12+rng.Intn(4), axessCard)
	spend(catGroceries, groceries, 18+rng.Intn(4), bonusCard)
	spend(catGroceries, groceries, 24+rng.Intn(4), "")
	spend(catFood, food, 2+rng.Intn(5), bonusCard)
	spend(catFood, food, 10+rng.Intn(6), axessCard)
	spend(catFood, food, 20+rng.Intn(7), bonusCard)
	spend(catTransport, transport, 4+rng.Intn(6), "")
	spend(catTransport, transport, 17+rng.Intn(8), axessCard)
	spend(catFun, fun, 13+rng.Intn(10), axessCard)
	if m%2 == 0 {
		spend(catHealth, health, 8+rng.Intn(12), bonusCard)
	}
	// Ayları birbirinden ayıran tek seferlik harcamalar.
	switch m {
	case 2:
		p.add(txn{date: on(16), kind: "expense", category: catFun, card: bonusCard, amount: 17480.60, note: "Tatil konaklaması"})
	case 5:
		p.add(txn{date: on(23), kind: "expense", category: catFun, card: axessCard, amount: 6349.90, note: "Kulaklık"})
	}
	bill(9, "Elektrik faturası", 1140)
	bill(14, "Doğalgaz faturası", 865)
	bill(20, "İnternet faturası", 649.90)

	if m%2 == 1 {
		p.add(txn{date: nextBusinessDay(on(15)), kind: "income", category: catFreelance, account: usdAcct, currency: "USD",
			amount: round2(420 + rng.Float64()*460), note: "Web sitesi projesi"})
	}

	// Birikime aktarım: iki bacaklı transfer.
	amount := round2(11500 + rng.Float64()*4200)
	for _, leg := range [][2]string{{checking, "out"}, {savings, "in"}} {
		p.add(txn{date: on(5), kind: "transfer", direction: leg[1], category: catOwnAccount, account: leg[0],
			amount: amount, note: "Aylık birikim"})
	}

	// Kredi taksiti: anapara + faiz.
	balance := loanOpening
	if m > 0 {
		balance = p.loan[m-1].balance
	}
	balance = round2(balance*(1+loanMonthlyRate) - loanInstallment)
	p.loan = append(p.loan, loanPoint{on(10), balance})
	p.add(txn{date: on(10), kind: "transfer", direction: "out", category: catDebtPay, account: checking,
		amount: loanInstallment, note: "İhtiyaç kredisi taksiti"})
}

// addTrades plans three buys and one sale, all in full months, so they are
// always in the past. The cash moves by quantity × that day's price.
func (p *plan) addTrades() {
	for _, t := range []struct {
		month, day int
		in         instrument
		qty        float64
		account    string
	}{
		{1, 16, thyao, 45, checking},
		{2, 8, mac, 21500, savings},
		{4, 21, eur, -350, checking},
		{5, 12, voo, 1, usdAcct},
	} {
		day := nextBusinessDay(p.start.AddDate(0, t.month, t.day-1))
		p.trades = append(p.trades, trade{day, t.in.code, t.qty})
		direction, verb := "out", "alış"
		if t.qty < 0 {
			direction, verb = "in", "satış"
		}
		p.add(txn{date: day, kind: "transfer", direction: direction, category: catInvest, account: t.account,
			amount: round2(math.Abs(t.qty) * priceOn(p.prices[t.in.code], day)), currency: t.in.currency,
			note: t.in.code + " " + verb})
	}
}

// addStatements closes the card monthly, ending on last. Each statement is the
// sum of the card's spending since the previous one; all but the newest are
// paid from the checking account on their due date.
func (p *plan) addStatements(card string, last time.Time, opening float64) {
	// Ay sonları kaymasın diye günler 28'i geçmez; son ödeme bugünden sonradır.
	if last.Day() > 28 {
		last = last.AddDate(0, 0, 28-last.Day())
	}
	dueDay := min(last.AddDate(0, 0, 10).Day(), 28)
	p.dueDays[card] = dueDay

	var dates []time.Time
	for d := last; ; d = d.AddDate(0, -1, 0) {
		dates = append([]time.Time{d}, dates...)
		if !d.After(p.start) {
			break
		}
	}
	for i, d := range dates {
		amount := opening
		if i > 0 {
			amount = 0
			for _, t := range p.txns {
				if t.card == card && t.date.After(dates[i-1]) && !t.date.After(d) {
					amount += t.amount
				}
			}
			if i == 1 { // dönemin başı örnek verinin dışında kalıyor
				amount += opening / 2
			}
		}
		due := time.Date(d.Year(), d.Month(), dueDay, 0, 0, 0, 0, time.UTC)
		if !due.After(d) {
			due = due.AddDate(0, 1, 0)
		}
		s := statement{card: card, date: d, due: due, amount: round2(amount), paid: i < len(dates)-1}
		p.statements = append(p.statements, s)
		if s.paid && !due.Before(p.start) {
			p.add(txn{date: due, kind: "transfer", direction: "out", category: catDebtPay, account: checking,
				amount: s.amount, note: card + " ekstre ödemesi"})
		}
	}
}

// addUpcoming adds one expense for today and a few pending ones after it.
func (p *plan) addUpcoming() {
	p.add(txn{date: p.today, kind: "expense", category: catFood, account: checking, amount: 186.50, note: "Kahve"})
	for _, u := range []struct {
		in       int
		category string
		amount   float64
		note     string
	}{
		{1, catBills, 384.25, "Su faturası"},
		{2, catHealth, 2850, "Diş hekimi randevusu"},
		{4, catFun, 1640.50, "Konser bileti"},
	} {
		p.txns = append(p.txns, txn{date: p.today.AddDate(0, 0, u.in), kind: "expense", category: u.category,
			account: checking, amount: u.amount, currency: "TRY", pending: true, note: u.note})
	}
}
