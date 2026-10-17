package analytics

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/networth"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidGroupBy = apperr.InvalidEnum.Field("group_by").With("allowed", "week, month")
	ErrInvalidRange   = apperr.InvalidRange
	ErrInvalidMonth   = apperr.OutOfRange.Field("month").With("min", 1).With("max", 12)
)

const usdtryPair = "USDTRY"

type Service interface {
	ExpensesByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, groupBy string) (*ExpensesByCategoryResult, error)
	MonthlyOverview(ctx context.Context, userID uuid.UUID, year, month int) (*MonthlyOverview, error)
	IncomeSources(ctx context.Context, userID uuid.UUID, from, to time.Time) (*IncomeSourcesResult, error)
	NetWorthHistory(ctx context.Context, userID uuid.UUID, from, to time.Time) (*NetWorthHistoryResult, error)
	PortfolioHistory(ctx context.Context, userID uuid.UUID, from, to time.Time) (*PortfolioHistoryResult, error)
}

type analyticsService struct {
	repo        Repository
	rateSvc     exchangerates.Service
	netWorthSvc networth.Service
}

func NewService(repo Repository, rateSvc exchangerates.Service, netWorthSvc networth.Service) Service {
	return &analyticsService{repo: repo, rateSvc: rateSvc, netWorthSvc: netWorthSvc}
}

func (s *analyticsService) usdRate(ctx context.Context) (float64, error) {
	rate, err := s.rateSvc.Latest(ctx, usdtryPair)
	if err != nil {
		if errors.Is(err, exchangerates.ErrExchangeRateNotFound) {
			return 1.0, nil
		}
		return 0, err
	}
	return rate.Rate, nil
}

func (s *analyticsService) ExpensesByCategory(ctx context.Context, userID uuid.UUID, from, to time.Time, groupBy string) (*ExpensesByCategoryResult, error) {
	if groupBy == "" {
		groupBy = "month"
	}
	if groupBy != "week" && groupBy != "month" {
		return nil, ErrInvalidGroupBy
	}
	if !from.Before(to) {
		return nil, ErrInvalidRange
	}

	rate, err := s.usdRate(ctx)
	if err != nil {
		return nil, err
	}

	rows, err := s.repo.ExpensesByCategory(ctx, userID, from, to, groupBy, rate)
	if err != nil {
		return nil, err
	}

	order := []string{}
	byPeriod := map[string]*ExpenseBucket{}
	for _, row := range rows {
		b, ok := byPeriod[row.Period]
		if !ok {
			b = &ExpenseBucket{Period: row.Period, Categories: []CategoryAmount{}}
			byPeriod[row.Period] = b
			order = append(order, row.Period)
		}
		b.Categories = append(b.Categories, CategoryAmount{
			CategoryID: row.CategoryID,
			Name:       row.Name,
			ColorHex:   row.ColorHex,
			AmountTRY:  row.AmountTRY,
		})
		b.TotalTRY += row.AmountTRY
	}

	buckets := make([]ExpenseBucket, 0, len(order))
	for _, period := range order {
		buckets = append(buckets, *byPeriod[period])
	}

	return &ExpensesByCategoryResult{GroupBy: groupBy, Buckets: buckets}, nil
}

func (s *analyticsService) MonthlyOverview(ctx context.Context, userID uuid.UUID, year, month int) (*MonthlyOverview, error) {
	if month < 1 || month > 12 {
		return nil, ErrInvalidMonth
	}

	rate, err := s.usdRate(ctx)
	if err != nil {
		return nil, err
	}

	monthStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)

	daily, err := s.repo.DailyIncomeExpense(ctx, userID, monthStart, monthEnd, rate)
	if err != nil {
		return nil, err
	}

	var totalIncome, totalExpense float64
	for _, d := range daily {
		totalIncome += d.IncomeTRY
		totalExpense += d.ExpenseTRY
	}

	return &MonthlyOverview{
		Year:            year,
		Month:           month,
		TotalIncomeTRY:  totalIncome,
		TotalExpenseTRY: totalExpense,
		NetTRY:          totalIncome - totalExpense,
		Daily:           daily,
	}, nil
}

func (s *analyticsService) IncomeSources(ctx context.Context, userID uuid.UUID, from, to time.Time) (*IncomeSourcesResult, error) {
	if !from.Before(to) {
		return nil, ErrInvalidRange
	}

	rate, err := s.usdRate(ctx)
	if err != nil {
		return nil, err
	}

	sources, err := s.repo.IncomeByCategory(ctx, userID, from, to, rate)
	if err != nil {
		return nil, err
	}

	var total float64
	for _, c := range sources {
		total += c.AmountTRY
	}

	return &IncomeSourcesResult{Sources: sources, TotalTRY: total}, nil
}

func (s *analyticsService) NetWorthHistory(ctx context.Context, userID uuid.UUID, from, to time.Time) (*NetWorthHistoryResult, error) {
	if !from.Before(to) {
		return nil, ErrInvalidRange
	}

	snapshots, err := s.netWorthSvc.List(ctx, userID)
	if err != nil {
		return nil, err
	}

	filtered := make([]NetWorthPoint, 0, len(snapshots))
	for i := len(snapshots) - 1; i >= 0; i-- {
		snap := snapshots[i]
		if snap.SnapshotDate.Before(from) || !snap.SnapshotDate.Before(to) {
			continue
		}
		filtered = append(filtered, NetWorthPoint{
			SnapshotDate:     snap.SnapshotDate.Format("2006-01-02"),
			NetWorthTRY:      snap.NetWorthTRY,
			ExchangeRateUsed: snap.ExchangeRateUsed,
		})
	}

	for i := 1; i < len(filtered); i++ {
		prev := filtered[i-1].NetWorthTRY
		if prev == 0 {
			continue
		}
		pct := ((filtered[i].NetWorthTRY - prev) / prev) * 100
		filtered[i].ChangePct = &pct
	}

	return &NetWorthHistoryResult{Points: filtered}, nil
}

// PortfolioHistory forward-fills each active investment's TRY value plus
// cash/debt/net-worth totals for every day in [from, to) — computed live from
// the append-only ledgers (see Repository.PortfolioHistory) so it works for
// any historical date, not just days a snapshot happened to be taken.
func (s *analyticsService) PortfolioHistory(ctx context.Context, userID uuid.UUID, from, to time.Time) (*PortfolioHistoryResult, error) {
	if !from.Before(to) {
		return nil, ErrInvalidRange
	}
	toInclusive := to.AddDate(0, 0, -1)

	rows, err := s.repo.PortfolioHistory(ctx, userID, from, toInclusive)
	if err != nil {
		return nil, err
	}

	order := []string{}
	byDay := map[string]*PortfolioHistoryPoint{}
	for _, row := range rows {
		p, ok := byDay[row.Day]
		if !ok {
			p = &PortfolioHistoryPoint{
				Date:        row.Day,
				Investments: []InvestmentSeriesPoint{},
				CashTRY:     row.CashTRY,
				DebtTRY:     row.DebtTRY,
			}
			byDay[row.Day] = p
			order = append(order, row.Day)
		}
		if row.MissingUsdRate {
			p.MissingUsdRate = true
		}
		if row.InvestmentID == nil {
			continue
		}
		p.Investments = append(p.Investments, InvestmentSeriesPoint{
			InvestmentID: row.InvestmentID,
			Name:         row.Name,
			ColorHex:     row.ColorHex,
			ValueTRY:     row.ValueTRY,
		})
		if row.ValueTRY != nil {
			p.TotalPortfolioTRY += *row.ValueTRY
		}
	}

	points := make([]PortfolioHistoryPoint, 0, len(order))
	for _, day := range order {
		p := byDay[day]
		p.NetWorthTRY = p.TotalPortfolioTRY + p.CashTRY - p.DebtTRY
		points = append(points, *p)
	}

	return &PortfolioHistoryResult{Points: points}, nil
}
