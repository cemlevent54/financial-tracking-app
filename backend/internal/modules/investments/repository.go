package investments

import (
	"context"
	"errors"
	"finans-app-backend/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvestmentTypeNotFound  = errors.New("investment type not found")
	ErrInvestmentNotFound      = errors.New("investment not found")
	ErrInvestmentValueNotFound = errors.New("investment value not found")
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
	q := `INSERT INTO investments (id, user_id, investment_type_id, name, custody_name, currency, is_active, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING created_at`
	return r.db.QueryRow(ctx, q, inv.ID, inv.UserID, inv.InvestmentTypeID, inv.Name, inv.CustodyName,
		inv.Currency, inv.IsActive, inv.Note).Scan(&inv.CreatedAt)
}

func (r *investmentRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Investment, error) {
	q := `SELECT id, user_id, investment_type_id, name, custody_name, currency, is_active, note, created_at
	      FROM investments WHERE user_id = $1 AND is_active = TRUE ORDER BY name ASC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Investment{}
	for rows.Next() {
		var inv models.Investment
		if err := rows.Scan(&inv.ID, &inv.UserID, &inv.InvestmentTypeID, &inv.Name, &inv.CustodyName,
			&inv.Currency, &inv.IsActive, &inv.Note, &inv.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, inv)
	}
	return list, rows.Err()
}

func (r *investmentRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Investment, error) {
	q := `SELECT id, user_id, investment_type_id, name, custody_name, currency, is_active, note, created_at
	      FROM investments WHERE id = $1 AND user_id = $2`
	var inv models.Investment
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&inv.ID, &inv.UserID, &inv.InvestmentTypeID, &inv.Name, &inv.CustodyName,
		&inv.Currency, &inv.IsActive, &inv.Note, &inv.CreatedAt,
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
	q := `UPDATE investments SET investment_type_id=$1, name=$2, custody_name=$3, currency=$4, note=$5
	      WHERE id=$6 AND user_id=$7`
	cmd, err := r.db.Exec(ctx, q, inv.InvestmentTypeID, inv.Name, inv.CustodyName, inv.Currency, inv.Note, inv.ID, inv.UserID)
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
	q := `INSERT INTO investment_values (id, investment_id, value, value_date, note)
	      VALUES ($1,$2,$3,$4,$5) RETURNING entered_at`
	return r.db.QueryRow(ctx, q, v.ID, v.InvestmentID, v.Value, v.ValueDate, v.Note).Scan(&v.EnteredAt)
}

func (r *investmentRepository) ListValues(ctx context.Context, investmentID uuid.UUID) ([]models.InvestmentValue, error) {
	q := `SELECT id, investment_id, value, value_date, entered_at, note
	      FROM investment_values WHERE investment_id = $1 ORDER BY entered_at DESC`
	rows, err := r.db.Query(ctx, q, investmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.InvestmentValue{}
	for rows.Next() {
		var v models.InvestmentValue
		if err := rows.Scan(&v.ID, &v.InvestmentID, &v.Value, &v.ValueDate, &v.EnteredAt, &v.Note); err != nil {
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
