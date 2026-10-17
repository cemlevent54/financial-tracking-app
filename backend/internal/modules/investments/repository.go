package investments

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

var (
	ErrInvestmentTypeNotFound  = apperr.Define("investments.type_not_found", http.StatusNotFound, "investment type not found", "Yatırım türü bulunamadı.")
	ErrInvestmentNotFound      = apperr.Define("investments.not_found", http.StatusNotFound, "investment not found", "Yatırım bulunamadı.")
	ErrInvestmentValueNotFound = apperr.Define("investments.value_not_found", http.StatusNotFound, "investment value not found", "Yatırım değeri bulunamadı.")
)

type Repository interface {
	CreateType(ctx context.Context, t *models.InvestmentType) error
	ListTypesByUser(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error)
	UpdateType(ctx context.Context, t *models.InvestmentType) error

	Create(ctx context.Context, inv *models.Investment) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Investment, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error)
	Update(ctx context.Context, inv *models.Investment) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error

	CreateValue(ctx context.Context, v *models.InvestmentValue) error
	ListValues(ctx context.Context, investmentID uuid.UUID) ([]models.InvestmentValue, error)
	UpdateValue(ctx context.Context, v *models.InvestmentValue) error
	DeleteValue(ctx context.Context, valueID, investmentID uuid.UUID) error

	// CreateUnitTransaction appends a new quantity movement (Faz 2.5, SPEC §2.21).
	CreateUnitTransaction(ctx context.Context, t *models.InvestmentUnitTransaction) error
	ListUnitTransactions(ctx context.Context, investmentID uuid.UUID) ([]models.InvestmentUnitTransaction, error)
	// SumQuantity returns the current held quantity: the sum of all
	// quantity_delta rows for the investment (0 if none exist yet).
	SumQuantity(ctx context.Context, investmentID uuid.UUID) (float64, error)
	// GetInstrumentType returns the lowercase investment_types.name for the
	// given investment — used to route price lookups to 'hisse' or 'fon'.
	GetInstrumentType(ctx context.Context, investmentID uuid.UUID) (string, error)
	// UpsertAutoValue writes an automatically computed value for today:
	// updates the existing source='auto' row for this investment+date if one
	// already exists, otherwise inserts a new one — repeated "Şimdi Hesapla"
	// clicks or cron re-runs on the same day don't pile up duplicate rows.
	UpsertAutoValue(ctx context.Context, investmentID uuid.UUID, value float64, valueDate time.Time) (*models.InvestmentValue, error)
}

type investmentRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &investmentRepository{db: db}
}

func (r *investmentRepository) CreateType(ctx context.Context, t *models.InvestmentType) error {
	q := `INSERT INTO investment_types (id, user_id, name, color_hex) VALUES ($1,$2,$3,$4) RETURNING created_at`
	return r.db.QueryRow(ctx, q, t.ID, t.UserID, t.Name, t.ColorHex).Scan(&t.CreatedAt)
}

func (r *investmentRepository) ListTypesByUser(ctx context.Context, userID uuid.UUID) ([]models.InvestmentType, error) {
	q := `SELECT id, user_id, name, color_hex, created_at FROM investment_types WHERE user_id = $1 ORDER BY name ASC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.InvestmentType{}
	for rows.Next() {
		var t models.InvestmentType
		if err := rows.Scan(&t.ID, &t.UserID, &t.Name, &t.ColorHex, &t.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *investmentRepository) UpdateType(ctx context.Context, t *models.InvestmentType) error {
	q := `UPDATE investment_types SET name = $1, color_hex = $2 WHERE id = $3 AND user_id = $4`
	cmd, err := r.db.Exec(ctx, q, t.Name, t.ColorHex, t.ID, t.UserID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrInvestmentTypeNotFound
	}
	return nil
}

func (r *investmentRepository) Create(ctx context.Context, inv *models.Investment) error {
	q := `INSERT INTO investments (id, user_id, investment_type_id, name, custody_name, currency, symbol_code, instrument_market, is_active, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) RETURNING created_at`
	return r.db.QueryRow(ctx, q, inv.ID, inv.UserID, inv.InvestmentTypeID, inv.Name, inv.CustodyName,
		inv.Currency, inv.SymbolCode, inv.InstrumentMarket, inv.IsActive, inv.Note).Scan(&inv.CreatedAt)
}

func (r *investmentRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Investment, error) {
	// latest.value: this investment's most recent investment_values row
	// (by entered_at) — a portfolio-total convenience so the frontend
	// doesn't have to fetch each investment's full value history just to
	// sum "what is everything worth right now".
	q := `SELECT i.id, i.user_id, i.investment_type_id, i.name, i.custody_name, i.currency,
	             i.symbol_code, i.instrument_market, i.is_active, i.note, i.created_at, latest.value
	      FROM investments i
	      LEFT JOIN LATERAL (
	          SELECT iv.value
	          FROM investment_values iv
	          WHERE iv.investment_id = i.id
	          ORDER BY iv.entered_at DESC
	          LIMIT 1
	      ) latest ON TRUE
	      WHERE i.user_id = $1 AND i.is_active = TRUE
	      ORDER BY i.name ASC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Investment{}
	for rows.Next() {
		var inv models.Investment
		if err := rows.Scan(&inv.ID, &inv.UserID, &inv.InvestmentTypeID, &inv.Name, &inv.CustodyName,
			&inv.Currency, &inv.SymbolCode, &inv.InstrumentMarket, &inv.IsActive, &inv.Note, &inv.CreatedAt,
			&inv.LatestValue); err != nil {
			return nil, err
		}
		list = append(list, inv)
	}
	return list, rows.Err()
}

func (r *investmentRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error) {
	q := `SELECT id, user_id, investment_type_id, name, custody_name, currency, symbol_code, instrument_market, is_active, note, created_at
	      FROM investments WHERE id = $1 AND user_id = $2`
	var inv models.Investment
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&inv.ID, &inv.UserID, &inv.InvestmentTypeID, &inv.Name, &inv.CustodyName,
		&inv.Currency, &inv.SymbolCode, &inv.InstrumentMarket, &inv.IsActive, &inv.Note, &inv.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvestmentNotFound
		}
		return nil, err
	}
	return &inv, nil
}

func (r *investmentRepository) Update(ctx context.Context, inv *models.Investment) error {
	q := `UPDATE investments SET investment_type_id=$1, name=$2, custody_name=$3, currency=$4, symbol_code=$5, instrument_market=$6, note=$7
	      WHERE id=$8 AND user_id=$9`
	cmd, err := r.db.Exec(ctx, q, inv.InvestmentTypeID, inv.Name, inv.CustodyName, inv.Currency,
		inv.SymbolCode, inv.InstrumentMarket, inv.Note, inv.ID, inv.UserID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrInvestmentNotFound
	}
	return nil
}

func (r *investmentRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE investments SET is_active = FALSE WHERE id = $1 AND user_id = $2 AND is_active = TRUE`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrInvestmentNotFound
	}
	return nil
}

func (r *investmentRepository) CreateValue(ctx context.Context, v *models.InvestmentValue) error {
	q := `INSERT INTO investment_values (id, investment_id, value, value_date, source, note)
	      VALUES ($1,$2,$3,$4,$5,$6) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, v.ID, v.InvestmentID, v.Value, v.ValueDate, v.Source, v.Note).Scan(&v.EnteredAt)
}

func (r *investmentRepository) ListValues(ctx context.Context, investmentID uuid.UUID) ([]models.InvestmentValue, error) {
	q := `SELECT id, investment_id, value, value_date, entered_at, source, note
	      FROM investment_values WHERE investment_id = $1 ORDER BY entered_at DESC`
	rows, err := r.db.Query(ctx, q, investmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.InvestmentValue{}
	for rows.Next() {
		var v models.InvestmentValue
		if err := rows.Scan(&v.ID, &v.InvestmentID, &v.Value, &v.ValueDate, &v.EnteredAt, &v.Source, &v.Note); err != nil {
			return nil, err
		}
		list = append(list, v)
	}
	return list, rows.Err()
}

func (r *investmentRepository) UpdateValue(ctx context.Context, v *models.InvestmentValue) error {
	q := `UPDATE investment_values SET value=$1, value_date=$2, note=$3 WHERE id=$4 AND investment_id=$5`
	cmd, err := r.db.Exec(ctx, q, v.Value, v.ValueDate, v.Note, v.ID, v.InvestmentID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrInvestmentValueNotFound
	}
	return nil
}

func (r *investmentRepository) DeleteValue(ctx context.Context, valueID, investmentID uuid.UUID) error {
	q := `DELETE FROM investment_values WHERE id=$1 AND investment_id=$2`
	cmd, err := r.db.Exec(ctx, q, valueID, investmentID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrInvestmentValueNotFound
	}
	return nil
}

func (r *investmentRepository) CreateUnitTransaction(ctx context.Context, t *models.InvestmentUnitTransaction) error {
	q := `INSERT INTO investment_unit_transactions (id, investment_id, quantity_delta, transaction_date, note)
	      VALUES ($1,$2,$3,$4,$5) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, t.ID, t.InvestmentID, t.QuantityDelta, t.TransactionDate, t.Note).Scan(&t.EnteredAt)
}

func (r *investmentRepository) ListUnitTransactions(ctx context.Context, investmentID uuid.UUID) ([]models.InvestmentUnitTransaction, error) {
	q := `SELECT id, investment_id, quantity_delta, transaction_date, entered_at, note
	      FROM investment_unit_transactions WHERE investment_id = $1 ORDER BY transaction_date DESC, entered_at DESC`
	rows, err := r.db.Query(ctx, q, investmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.InvestmentUnitTransaction{}
	for rows.Next() {
		var t models.InvestmentUnitTransaction
		if err := rows.Scan(&t.ID, &t.InvestmentID, &t.QuantityDelta, &t.TransactionDate, &t.EnteredAt, &t.Note); err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

func (r *investmentRepository) SumQuantity(ctx context.Context, investmentID uuid.UUID) (float64, error) {
	var total float64
	q := `SELECT COALESCE(SUM(quantity_delta), 0) FROM investment_unit_transactions WHERE investment_id = $1`
	err := r.db.QueryRow(ctx, q, investmentID).Scan(&total)
	return total, err
}

// GetInstrumentType classifies the investment's type name as 'hisse', 'fon',
// 'doviz' or 'altin' by substring match (case-insensitive, Turkish
// diacritics optional) — so "Hisse Senedi", "BIST Hisse", "Yatırım Fonu",
// "Döviz"/"Doviz", "Altın"/"Altin" etc. are all recognized, not just an
// exact name. Falls back to the raw lowercased name (which the caller then
// rejects) if nothing matches.
func (r *investmentRepository) GetInstrumentType(ctx context.Context, investmentID uuid.UUID) (string, error) {
	var name string
	q := `SELECT CASE
	          WHEN LOWER(it.name) LIKE '%hisse%' THEN 'hisse'
	          WHEN LOWER(it.name) LIKE '%fon%' THEN 'fon'
	          WHEN LOWER(it.name) LIKE '%döviz%' OR LOWER(it.name) LIKE '%doviz%' THEN 'doviz'
	          WHEN LOWER(it.name) LIKE '%altın%' OR LOWER(it.name) LIKE '%altin%' THEN 'altin'
	          ELSE LOWER(it.name)
	      END
	      FROM investments i
	      JOIN investment_types it ON it.id = i.investment_type_id
	      WHERE i.id = $1`
	err := r.db.QueryRow(ctx, q, investmentID).Scan(&name)
	return name, err
}

func (r *investmentRepository) UpsertAutoValue(ctx context.Context, investmentID uuid.UUID, value float64, valueDate time.Time) (*models.InvestmentValue, error) {
	var v models.InvestmentValue
	err := r.db.QueryRow(ctx, `
		UPDATE investment_values SET value = $1, entered_at = now()
		WHERE investment_id = $2 AND value_date = $3 AND source = 'auto'
		RETURNING id, investment_id, value, value_date, entered_at, source, note
	`, value, investmentID, valueDate).Scan(
		&v.ID, &v.InvestmentID, &v.Value, &v.ValueDate, &v.EnteredAt, &v.Source, &v.Note,
	)
	if err == nil {
		return &v, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	v = models.InvestmentValue{
		ID:           uuid.New(),
		InvestmentID: investmentID,
		Value:        value,
		ValueDate:    valueDate,
		Source:       "auto",
	}
	if err := r.CreateValue(ctx, &v); err != nil {
		return nil, err
	}
	return &v, nil
}
