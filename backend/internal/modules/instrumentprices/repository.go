package instrumentprices

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrInstrumentPriceNotFound = apperr.Define("instrumentprices.not_found", http.StatusNotFound, "instrument price not found", "Enstrüman fiyatı bulunamadı.")

type Repository interface {
	Latest(ctx context.Context, instrumentType, code string) (*models.InstrumentPrice, error)
	ByDate(ctx context.Context, instrumentType, code string, date time.Time) (*models.InstrumentPrice, error)
	// Upsert writes a live-fetched price, updating the row for
	// (instrument_code, instrument_type, price_date) if it already exists.
	Upsert(ctx context.Context, p *models.InstrumentPrice) error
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

func (r *instrumentPriceRepository) Upsert(ctx context.Context, p *models.InstrumentPrice) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	q := `INSERT INTO instrument_prices (id, instrument_code, instrument_type, market, price, currency, price_date, source)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
	      ON CONFLICT (instrument_code, instrument_type, price_date) DO UPDATE SET
	          price = EXCLUDED.price,
	          fetched_at = now()
	      RETURNING fetched_at`
	return r.db.QueryRow(ctx, q, p.ID, p.InstrumentCode, p.InstrumentType, p.Market, p.Price, p.Currency, p.PriceDate, p.Source).
		Scan(&p.FetchedAt)
}
