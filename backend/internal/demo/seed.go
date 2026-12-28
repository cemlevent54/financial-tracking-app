// Package demo creates a demo user with about six months of sample data. It
// replays the period day by day through the application's own services, so
// balances, investment values and net worth come from the same code as real
// data. All names, amounts and prices are made up.
package demo

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"finans-app-backend/internal/asof"
	"finans-app-backend/internal/jobs"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/modules/accounts"
	"finans-app-backend/internal/modules/aiinsights"
	"finans-app-backend/internal/modules/apikeys"
	"finans-app-backend/internal/modules/auth"
	"finans-app-backend/internal/modules/categories"
	"finans-app-backend/internal/modules/creditcards"
	"finans-app-backend/internal/modules/debts"
	"finans-app-backend/internal/modules/dividends"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/goals"
	"finans-app-backend/internal/modules/investments"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/pricealerts"
	"finans-app-backend/internal/modules/recurringrules"
	"finans-app-backend/internal/modules/transactions"
	"finans-app-backend/internal/secrets"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	Email    = "demo@example.com"
	Password = "demo12345"
)

type Options struct {
	Today time.Time
	Reset bool // delete the demo user's data first
	// Optional LLM keys, stored encrypted for the demo user. Box is only
	// needed when one is set.
	ClaudeKey, GeminiKey string
	Box                  *secrets.Box
}

// Run seeds the demo user. It returns false without changing anything when the
// user already has a complete data set and Reset is not set. The user stays
// inactive while seeding, so an interrupted run is detected and redone.
func Run(ctx context.Context, db *pgxpool.Pool, opt Options) (bool, error) {
	userRepo := auth.NewRepository(db)
	user, err := userRepo.GetUserByEmail(ctx, Email)
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		if user, err = auth.NewService(userRepo).Register(ctx, Email, Password, "Demo Kullanıcı"); err != nil {
			return false, err
		}
	case err != nil:
		return false, err
	case user.IsActive && !opt.Reset:
		return false, nil
	}

	if err := clearData(ctx, db, user.ID); err != nil {
		return false, fmt.Errorf("demo verisi silinemedi: %w", err)
	}
	s := newSeeder(db, user.ID, buildPlan(opt.Today))
	if err := s.run(ctx, opt); err != nil {
		return false, err
	}
	_, err = db.Exec(ctx, `UPDATE users SET is_active = TRUE WHERE id = $1`, user.ID)
	return true, err
}

// clearData deletes the demo user's rows (children before the rows they point to)
// and marks the user as being seeded. Global market data is left alone.
func clearData(ctx context.Context, db *pgxpool.Pool, userID uuid.UUID) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE users SET is_active = FALSE WHERE id = $1`, userID); err != nil {
			return err
		}
		for _, table := range []string{
			"transactions", "recurring_rules", "investments", "investment_types", "accounts", "categories",
			"liabilities", "financial_goals", "price_alerts", "ai_insights", "notifications",
			"net_worth_snapshots", "user_integrations", "audit_logs", "api_keys", "refresh_tokens",
		} {
			if _, err := tx.Exec(ctx, `DELETE FROM `+table+` WHERE user_id = $1`, userID); err != nil {
				return fmt.Errorf("%s: %w", table, err)
			}
		}
		return nil
	})
}

type seeder struct {
	db   *pgxpool.Pool
	user uuid.UUID
	plan *plan

	txSvc    transactions.Service
	accSvc   accounts.Service
	cardSvc  creditcards.Service
	debtSvc  debts.Service
	invSvc   investments.Service
	divSvc   dividends.Service
	worthSvc networth.Service
	rateSvc  exchangerates.Service

	categories, accounts, cards, investments map[string]uuid.UUID
	unpaid                                   []openStatement
	loan                                     debts.Input
	loanID                                   uuid.UUID
}

type openStatement struct {
	cardID, id uuid.UUID
	due        time.Time
}

func newSeeder(db *pgxpool.Pool, userID uuid.UUID, p *plan) *seeder {
	rateSvc := exchangerates.NewService(exchangerates.NewRepository(db))
	txSvc := transactions.NewService(transactions.NewRepository(db), rateSvc)
	return &seeder{
		db: db, user: userID, plan: p,
		txSvc:       txSvc,
		accSvc:      accounts.NewService(accounts.NewRepository(db)),
		cardSvc:     creditcards.NewService(creditcards.NewRepository(db)),
		debtSvc:     debts.NewService(debts.NewRepository(db)),
		invSvc:      investments.NewService(investments.NewRepository(db), nil, rateSvc, nil),
		divSvc:      dividends.NewService(dividends.NewRepository(db), txSvc),
		worthSvc:    networth.NewService(networth.NewRepository(db), rateSvc),
		rateSvc:     rateSvc,
		categories:  map[string]uuid.UUID{},
		accounts:    map[string]uuid.UUID{},
		cards:       map[string]uuid.UUID{},
		investments: map[string]uuid.UUID{},
	}
}

func (s *seeder) run(ctx context.Context, opt Options) error {
	steps := []struct {
		name string
		fn   func(context.Context) error
	}{
		{"piyasa verisi", s.marketData},
		{"kategoriler", s.createCategories},
		{"hesaplar", s.createAccounts},
		{"tekrarlayan kurallar", s.createRules},
		{"kart ve kredi", s.createLiabilities},
		{"yatırımlar", s.createInvestments},
		{"günler", s.replayDays},
		{"hedefler ve yorum", s.createExtras},
		{"LLM anahtarı", func(ctx context.Context) error { return s.storeLLMKeys(ctx, opt) }},
	}
	for _, step := range steps {
		if err := step.fn(ctx); err != nil {
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	return nil
}

// marketData adds sample prices and rates only for days that have none: the
// tables are shared by all users.
func (s *seeder) marketData(ctx context.Context) error {
	batch := &pgx.Batch{}
	for _, r := range s.plan.rates {
		batch.Queue(`
			INSERT INTO exchange_rates (currency_pair, rate, effective_date, source)
			SELECT 'USDTRY', $1::numeric, $2::date, 'manual'
			WHERE NOT EXISTS (SELECT 1 FROM exchange_rates WHERE currency_pair = 'USDTRY' AND effective_date = $2::date)
		`, r.Price, r.Date)
	}
	for _, in := range instruments {
		for _, pt := range s.plan.prices[in.code] {
			batch.Queue(`
				INSERT INTO instrument_prices (instrument_code, instrument_type, market, price, currency, price_date, source)
				VALUES ($1,$2,$3,$4,$5,$6,'manual')
				ON CONFLICT (instrument_code, instrument_type, price_date) DO NOTHING
			`, in.code, in.class, in.market, pt.Price, in.currency, pt.Date)
		}
	}
	return s.db.SendBatch(ctx, batch).Close()
}

func (s *seeder) createCategories(ctx context.Context) error {
	svc := categories.NewService(categories.NewRepository(s.db))
	for _, c := range []struct{ name, kind, color string }{
		{catSalary, "income", "#22C55E"},
		{catFreelance, "income", "#14B8A6"},
		{catDividend, "income", "#0EA5E9"},
		{catRent, "expense", "#EF4444"},
		{catGroceries, "expense", "#F97316"},
		{catFood, "expense", "#F59E0B"},
		{catTransport, "expense", "#3B82F6"},
		{catBills, "expense", "#6366F1"},
		{catSubs, "expense", "#A855F7"},
		{catFun, "expense", "#EC4899"},
		{catHealth, "expense", "#10B981"},
		{catInvest, "transfer", "#0891B2"},
		{catDebtPay, "transfer", "#64748B"},
		{catOwnAccount, "transfer", "#94A3B8"},
	} {
		created, err := svc.Create(ctx, s.user, c.name, c.kind, c.color, nil)
		if err != nil {
			return err
		}
		s.categories[c.name] = created.ID
	}
	return nil
}

func (s *seeder) createAccounts(ctx context.Context) error {
	note := "Başlangıç bakiyesi"
	for _, a := range openingBalances {
		acc, err := s.accSvc.Create(ctx, s.user, a.name, a.currency)
		if err != nil {
			return err
		}
		s.accounts[a.name] = acc.ID
		if _, err := s.accSvc.AddBalance(ctx, acc.ID, s.user, a.balance, a.currency, s.plan.start, &note); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) createRules(ctx context.Context) error {
	svc := recurringrules.NewService(recurringrules.NewRepository(s.db))
	account := s.accounts[checking]
	for _, r := range recurringRules {
		if _, err := svc.Create(ctx, s.user, recurringrules.CreateInput{
			Type: r.kind, CategoryID: s.categories[r.category], AccountID: &account, Amount: r.amount,
			DayOfMonth: int16(r.day), StartDate: s.plan.start, Note: &r.note,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) createLiabilities(ctx context.Context) error {
	banks := map[string]string{bonusCard: "Garanti BBVA", axessCard: "Akbank"}
	for _, st := range s.plan.statements {
		if _, ok := s.cards[st.card]; ok {
			continue
		}
		bank, closing, due := banks[st.card], int16(st.date.Day()), int16(s.plan.dueDays[st.card])
		card, err := s.cardSvc.Create(ctx, s.user, st.card, &bank, &closing, &due)
		if err != nil {
			return err
		}
		s.cards[st.card] = card.ID
	}

	lender := "Ziraat Bankası"
	end := s.plan.start.AddDate(0, 20, 9)
	s.loan = debts.Input{Name: "İhtiyaç Kredisi", DebtType: "loan", Balance: loanOpening, Currency: "TRY", Lender: &lender, DueDate: &end}
	loan, err := s.debtSvc.Create(asof.With(ctx, s.plan.start), s.user, s.loan)
	if err != nil {
		return err
	}
	s.loanID = loan.ID
	return nil
}

func (s *seeder) createInvestments(ctx context.Context) error {
	types := map[string]uuid.UUID{}
	for _, t := range []struct{ name, color, class string }{
		{"Hisse", "#3B82F6", "hisse"},
		{"ABD ETF", "#8B5CF6", "hisse"},
		{"Fon", "#14B8A6", "fon"},
		{"Altın", "#F59E0B", "altin"},
		{"Döviz", "#22C55E", "doviz"},
	} {
		created, err := s.invSvc.CreateType(ctx, s.user, t.name, t.color, &t.class)
		if err != nil {
			return err
		}
		types[t.name] = created.ID
	}
	opening := "Başlangıç adedi"
	for _, h := range holdings {
		inv, err := s.invSvc.Create(ctx, s.user, types[h.typeName], h.name, &h.custody, h.currency, &h.code, &h.market, nil)
		if err != nil {
			return err
		}
		s.investments[h.code] = inv.ID
		if _, err := s.invSvc.AddUnitTransaction(ctx, inv.ID, s.user, h.openingQty, s.plan.start, &opening); err != nil {
			return err
		}
	}
	return nil
}

// replayDays runs every day in order. Rows are inserted chronologically, so
// entered_at agrees with the dates, as queries on the newest row expect.
func (s *seeder) replayDays(ctx context.Context) error {
	for day := s.plan.start; !day.After(s.plan.today); day = day.AddDate(0, 0, 1) {
		if err := s.replayDay(asof.With(ctx, day), day); err != nil {
			return fmt.Errorf("%s: %w", day.Format("2006-01-02"), err)
		}
	}
	for _, t := range s.plan.txns {
		if t.pending {
			if err := s.createTxn(ctx, t); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *seeder) replayDay(ctx context.Context, day time.Time) error {
	if err := s.payRecurring(ctx, day); err != nil {
		return err
	}
	for _, t := range s.plan.txns {
		if !t.pending && t.date.Equal(day) {
			if err := s.createTxn(ctx, t); err != nil {
				return err
			}
		}
	}
	for _, t := range s.plan.trades {
		if t.date.Equal(day) {
			if _, err := s.invSvc.AddUnitTransaction(ctx, s.investments[t.code], s.user, t.qty, day, nil); err != nil {
				return err
			}
		}
	}
	if err := s.updateDebts(ctx, day); err != nil {
		return err
	}
	if err := s.payDividends(ctx, day); err != nil {
		return err
	}
	if isBusinessDay(day) || day.Equal(s.plan.start) {
		if err := jobs.ComputeUserInvestmentValuesOn(ctx, s.db, s.user, day); err != nil {
			return err
		}
	}
	if day.Day() == 1 || day.Equal(s.plan.today) {
		if _, err := s.worthSvc.Compute(ctx, s.user, day, "cron", nil); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) payRecurring(ctx context.Context, day time.Time) error {
	if err := jobs.GenerateUserRecurring(ctx, s.db, s.user, day); err != nil {
		return err
	}
	due, err := s.txSvc.List(ctx, s.user, transactions.ListFilter{Status: "pending", To: &day})
	if err != nil {
		return err
	}
	for _, t := range due {
		if _, err := s.txSvc.UpdateStatus(ctx, t.ID, s.user, "paid"); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) createTxn(ctx context.Context, t txn) error {
	in := transactions.CreateInput{
		Type: t.kind, TransferDirection: t.direction, CategoryID: s.categories[t.category], Amount: t.amount,
		Currency: t.currency, TransactionDate: t.date, Status: "paid", Note: &t.note,
	}
	if t.pending {
		in.Status = "pending"
	}
	if t.account != "" {
		id := s.accounts[t.account]
		in.AccountID = &id
	}
	_, err := s.txSvc.Create(ctx, s.user, in)
	return err
}

func (s *seeder) updateDebts(ctx context.Context, day time.Time) error {
	for _, st := range s.plan.statements {
		// İlk ekstre dönemin başından öncedir; ilk gün eklenir.
		if !st.date.Equal(day) && !(day.Equal(s.plan.start) && st.date.Before(day)) {
			continue
		}
		row, err := s.cardSvc.AddBalance(ctx, s.cards[st.card], s.user, st.amount, "TRY", st.date, &st.due, "pending", nil)
		if err != nil {
			return err
		}
		if st.paid {
			s.unpaid = append(s.unpaid, openStatement{s.cards[st.card], row.ID, st.due})
		}
	}
	open := s.unpaid[:0]
	for _, u := range s.unpaid {
		if u.due.After(day) {
			open = append(open, u)
			continue
		}
		if _, err := s.cardSvc.UpdateBalanceStatus(ctx, u.cardID, u.id, s.user, "paid"); err != nil {
			return err
		}
	}
	s.unpaid = open

	for _, l := range s.plan.loan {
		if l.date.Equal(day) {
			s.loan.Balance = l.balance
			if _, err := s.debtSvc.Update(ctx, s.loanID, s.user, s.loan); err != nil {
				return err
			}
		}
	}
	return nil
}

// payDividends records a THYAO dividend into cash and a VOO one that is only tracked.
func (s *seeder) payDividends(ctx context.Context, day time.Time) error {
	account := s.accounts[checking]
	for _, d := range []struct {
		daysAgo  int
		in       instrument
		perShare float64
		account  *uuid.UUID
	}{
		{74, thyao, 6.8842, &account},
		{18, voo, 1.7424, nil},
	} {
		if !day.Equal(nextBusinessDay(s.plan.today.AddDate(0, 0, -d.daysAgo))) {
			continue
		}
		qty := 0.0
		units, err := s.invSvc.ListUnitTransactions(ctx, s.investments[d.in.code], s.user)
		if err != nil {
			return err
		}
		for _, u := range units {
			qty += u.QuantityDelta
		}
		ex := day.AddDate(0, 0, -3)
		if _, err := s.divSvc.CreateManual(ctx, s.user, dividends.ManualInput{
			InvestmentID: s.investments[d.in.code], Amount: round2(qty * d.perShare), PerShare: &d.perShare,
			Currency: d.in.currency, PaymentDate: day, ExDate: &ex, AccountID: d.account,
		}); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) createExtras(ctx context.Context) error {
	goalSvc := goals.NewService(goals.NewRepository(s.db), networth.NewRepository(s.db), s.rateSvc)
	saved := 38450.75
	holiday, worth := s.plan.today.AddDate(0, 5, 0), s.plan.today.AddDate(0, 10, 0)
	for _, g := range []goals.Input{
		{Name: "Yaz tatili", TargetAmount: 65000, CurrentAmount: &saved, TrackingMode: "manual", Currency: "TRY", TargetDate: &holiday},
		{Name: "Net varlık hedefi", TargetAmount: 1500000, TrackingMode: "net_worth", Currency: "TRY", TargetDate: &worth},
	} {
		if _, err := goalSvc.Create(ctx, s.user, g); err != nil {
			return err
		}
	}

	alertSvc := pricealerts.NewService(pricealerts.NewRepository(s.db))
	for _, a := range []struct {
		in        instrument
		direction string
		threshold float64
	}{{thyao, "above", 375}, {voo, "below", 590}} {
		if _, err := alertSvc.Create(ctx, s.user, a.in.code, a.in.class, a.direction, a.threshold); err != nil {
			return err
		}
	}

	from, to := aiinsights.PreviousMonth(s.plan.today)
	return aiinsights.NewRepository(s.db).Insert(ctx, &models.AIInsight{
		ID: uuid.New(), UserID: s.user, Provider: "claude", Model: "örnek veri", PeriodStart: from, PeriodEnd: to.AddDate(0, 0, -1),
		Content: "Örnek yorum: Portföyün altı varlığa dağılmış; en büyük pay VOO'da, bu yüzden değeri USD/TRY'ye duyarlı.",
	})
}

func (s *seeder) storeLLMKeys(ctx context.Context, opt Options) error {
	for provider, key := range map[string]string{apikeys.ProviderClaude: opt.ClaudeKey, apikeys.ProviderGemini: opt.GeminiKey} {
		if key == "" {
			continue
		}
		if opt.Box == nil {
			return errors.New("SECRETS_ENCRYPTION_KEY ya da JWT_SECRET gerekli")
		}
		if _, err := apikeys.NewLLMKeyService(apikeys.NewLLMKeyRepository(s.db), opt.Box).Set(ctx, s.user, provider, key, nil); err != nil {
			return err
		}
		log.Printf("demo: %s anahtarı şifreli kaydedildi", provider)
	}
	return nil
}
