package calendar

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidMonth = errors.New("month must be between 1 and 12")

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
	for _, t := range txns {
		key := t.Date.Format(dateKeyLayout)
		days[key] = append(days[key], Entry{
			Type:        t.Type,
			ID:          t.ID.String(),
			Title:       t.CategoryName,
			Amount:      t.Amount,
			Currency:    t.Currency,
			IsRecurring: t.IsRecurring,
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

	return days, nil
}
