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
	Summary(ctx context.Context, userID uuid.UUID, from, to time.Time) (*Summary, error)
}

type dashboardService struct {
	repo        Repository
	rateSvc     exchangerates.Service
	netWorthSvc networth.Service
}

func NewService(repo Repository, rateSvc exchangerates.Service, netWorthSvc networth.Service) Service {
	return &dashboardService{repo: repo, rateSvc: rateSvc, netWorthSvc: netWorthSvc}
}

func (s *dashboardService) Summary(ctx context.Context, userID uuid.UUID, from, to time.Time) (*Summary, error) {
	usdRate := 1.0
	if rate, err := s.rateSvc.Latest(ctx, usdtryPair); err == nil {
		usdRate = rate.Rate
	} else if !errors.Is(err, exchangerates.ErrExchangeRateNotFound) {
		return nil, err
	}

	income, expense, pendingIncome, pendingExpense, err := s.repo.SumIncomeExpenseTRY(ctx, userID, from, to, usdRate)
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

	breakdown, err := s.repo.ExpenseByCategoryTRY(ctx, userID, from, to, usdRate)
	if err != nil {
		return nil, err
	}

	return &Summary{
		From:               from.Format("2006-01-02"),
		To:                 to.AddDate(0, 0, -1).Format("2006-01-02"),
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
