package dashboard

import (
	"context"
	"errors"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/networth"
	"time"

	"github.com/google/uuid"
)

const (
	usdtryPair            = "USDTRY"
	upcomingPaymentsLimit = 5
)

type Service interface {
	Summary(ctx context.Context, userID uuid.UUID) (*Summary, error)
}

type dashboardService struct {
	repo        Repository
	rateSvc     exchangerates.Service
	netWorthSvc networth.Service
}

func NewService(repo Repository, rateSvc exchangerates.Service, netWorthSvc networth.Service) Service {
	return &dashboardService{repo: repo, rateSvc: rateSvc, netWorthSvc: netWorthSvc}
}

func (s *dashboardService) Summary(ctx context.Context, userID uuid.UUID) (*Summary, error) {
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)

	usdRate := 1.0
	if rate, err := s.rateSvc.Latest(ctx, usdtryPair); err == nil {
		usdRate = rate.Rate
	} else if !errors.Is(err, exchangerates.ErrExchangeRateNotFound) {
		return nil, err
	}

	income, expense, pendingIncome, pendingExpense, err := s.repo.SumIncomeExpenseTRY(ctx, userID, monthStart, monthEnd, usdRate)
	if err != nil {
		return nil, err
	}

	var currentNetWorth float64
	if snap, err := s.netWorthSvc.Latest(ctx, userID); err == nil {
		currentNetWorth = snap.NetWorthTRY
	} else if !errors.Is(err, networth.ErrSnapshotNotFound) {
		return nil, err
	}

	payments, err := s.repo.UpcomingCreditCardPayments(ctx, userID, upcomingPaymentsLimit)
	if err != nil {
		return nil, err
	}

	breakdown, err := s.repo.ExpenseByCategoryTRY(ctx, userID, monthStart, monthEnd, usdRate)
	if err != nil {
		return nil, err
	}

	return &Summary{
		Month:              monthStart.Format("2006-01"),
		TotalIncomeTRY:     income,
		TotalExpenseTRY:    expense,
		PendingIncomeTRY:   pendingIncome,
		PendingExpenseTRY:  pendingExpense,
		NetCashFlowTRY:     income - expense,
		CurrentNetWorthTRY: currentNetWorth,
		UpcomingPayments:   payments,
		ExpenseByCategory:  breakdown,
	}, nil
}
