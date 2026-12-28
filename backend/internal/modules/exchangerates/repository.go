package exchangerates

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/asof"
	"finans-app-backend/internal/models"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrExchangeRateNotFound = apperr.Define("exchangerates.not_found", http.StatusNotFound, "exchange rate not found", "Döviz kuru bulunamadı.")

type Repository interface {
	Create(ctx context.Context, e *models.ExchangeRate) error
	List(ctx context.Context, currencyPair string) ([]models.ExchangeRate, error)
	Latest(ctx context.Context, currencyPair string) (*models.ExchangeRate, error)
}

type exchangeRateRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &exchangeRateRepository{db: db}
}

func (r *exchangeRateRepository) Create(ctx context.Context, e *models.ExchangeRate) error {
	q := `INSERT INTO exchange_rates (id, currency_pair, rate, effective_date, source)
	      VALUES ($1,$2,$3,$4,$5) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, e.ID, e.CurrencyPair, e.Rate, e.EffectiveDate, e.Source).Scan(&e.EnteredAt)
}

func (r *exchangeRateRepository) List(ctx context.Context, currencyPair string) ([]models.ExchangeRate, error) {
	q := `SELECT id, currency_pair, rate, effective_date, source, entered_at FROM exchange_rates`
	args := []any{}
	if currencyPair != "" {
		q += ` WHERE currency_pair = $1`
		args = append(args, currencyPair)
	}
	q += ` ORDER BY effective_date DESC, entered_at DESC`

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.ExchangeRate{}
	for rows.Next() {
		var e models.ExchangeRate
		if err := rows.Scan(&e.ID, &e.CurrencyPair, &e.Rate, &e.EffectiveDate, &e.Source, &e.EnteredAt); err != nil {
			return nil, err
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

func (r *exchangeRateRepository) Latest(ctx context.Context, currencyPair string) (*models.ExchangeRate, error) {
	q := `SELECT id, currency_pair, rate, effective_date, source, entered_at
	      FROM exchange_rates
	      WHERE currency_pair = $1 AND ($2::date IS NULL OR effective_date <= $2::date)
	      ORDER BY effective_date DESC, entered_at DESC LIMIT 1`
	var e models.ExchangeRate
	err := r.db.QueryRow(ctx, q, currencyPair, asof.Date(ctx)).Scan(
		&e.ID, &e.CurrencyPair, &e.Rate, &e.EffectiveDate, &e.Source, &e.EnteredAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrExchangeRateNotFound
		}
		return nil, err
	}
	return &e, nil
}
