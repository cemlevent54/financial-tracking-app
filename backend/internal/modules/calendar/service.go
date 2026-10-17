package calendar

import (
	"context"
	"finans-app-backend/internal/apperr"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidMonth = apperr.OutOfRange.Field("month").With("min", 1).With("max", 12)

const dateKeyLayout = "2006-01-02"

type Service interface {
	Build(ctx context.Context, userID uuid.UUID, year, month int) (map[string][]Entry, error)
}

type calendarService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &calendarService{repo: repo}
}

func (s *calendarService) Build(ctx context.Context, userID uuid.UUID, year, month int) (map[string][]Entry, error) {
	if month < 1 || month > 12 {
		return nil, ErrInvalidMonth
	}

	monthStart := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)

	days := map[string][]Entry{}

	txns, err := s.repo.ListTransactions(ctx, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	materializedRules := map[uuid.UUID]bool{}
	for _, t := range txns {
		key := t.Date.Format(dateKeyLayout)
		entry := Entry{
			Type:        t.Type,
			ID:          t.ID.String(),
			Title:       t.CategoryName,
			Amount:      t.Amount,
			Currency:    t.Currency,
			IsRecurring: t.IsRecurring,
		}
		if t.Type == "transfer" {
			entry.TransferDirection = t.TransferDirection
		}
		days[key] = append(days[key], entry)
		if t.RecurringRuleID != nil {
			materializedRules[*t.RecurringRuleID] = true
		}
	}

	rules, err := s.repo.ListActiveRecurringRules(ctx, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	lastDay := monthEnd.AddDate(0, 0, -1).Day()
	for _, rule := range rules {
		if materializedRules[rule.ID] {
			continue
		}
		if rule.Frequency == "yearly" && rule.StartDate.Month() != monthStart.Month() {
			continue
		}
		day := rule.DayOfMonth
		if day > lastDay {
			day = lastDay
		}
		occDate := time.Date(monthStart.Year(), monthStart.Month(), day, 0, 0, 0, 0, time.UTC)
		key := occDate.Format(dateKeyLayout)
		days[key] = append(days[key], Entry{
			Type:        rule.Type,
			ID:          rule.ID.String(),
			Title:       rule.CategoryName,
			Amount:      rule.Amount,
			Currency:    rule.Currency,
			IsRecurring: true,
			Projected:   true,
		})
	}

	dues, err := s.repo.ListCreditCardDues(ctx, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	for _, d := range dues {
		key := d.DueDate.Format(dateKeyLayout)
		days[key] = append(days[key], Entry{
			Type:     "credit_card_due",
			ID:       d.ID.String(),
			Title:    fmt.Sprintf("%s ekstre", d.CardName),
			Amount:   d.Balance,
			Currency: d.Currency,
		})
	}

	divs, err := s.repo.ListDividends(ctx, userID, monthStart, monthEnd)
	if err != nil {
		return nil, err
	}
	for _, d := range divs {
		key := d.PaymentDate.Format(dateKeyLayout)
		days[key] = append(days[key], Entry{
			Type:     "dividend",
			ID:       d.ID.String(),
			Title:    fmt.Sprintf("%s temettü", d.InvestmentName),
			Amount:   d.Amount,
			Currency: d.Currency,
		})
	}

	return days, nil
}
