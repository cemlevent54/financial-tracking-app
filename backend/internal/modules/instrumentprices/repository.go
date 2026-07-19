package instrumentprices

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInstrumentPriceNotFound = errors.New("instrument price not found")

type Repository interface {
	Latest(ctx context.Context, instrumentType, code string) (*models.InstrumentPrice, error)
	ByDate(ctx context.Context, instrumentType, code string, date time.Time) (*models.InstrumentPrice, error)
}

type instrumentPriceRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &instrumentPriceRepository{db: db}
}

const selectColumns = `id, instrument_code, instrument_type, market, price, currency, price_date, source, fetched_at`

func scan(row pgx.Row) (*models.InstrumentPrice, error) {
	var p models.InstrumentPrice
	err := row.Scan(
		&p.ID, &p.InstrumentCode, &p.InstrumentType, &p.Market, &p.Price, &p.Currency, &p.PriceDate, &p.Source, &p.FetchedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInstrumentPriceNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *instrumentPriceRepository) Latest(ctx context.Context, instrumentType, code string) (*models.InstrumentPrice, error) {
	q := `SELECT ` + selectColumns + ` FROM instrument_prices
	      WHERE instrument_type = $1 AND instrument_code = $2
	      ORDER BY price_date DESC, fetched_at DESC LIMIT 1`
	return scan(r.db.QueryRow(ctx, q, instrumentType, code))
}

func (r *instrumentPriceRepository) ByDate(ctx context.Context, instrumentType, code string, date time.Time) (*models.InstrumentPrice, error) {
	q := `SELECT ` + selectColumns + ` FROM instrument_prices
	      WHERE instrument_type = $1 AND instrument_code = $2 AND price_date = $3`
	return scan(r.db.QueryRow(ctx, q, instrumentType, code, date))
}
