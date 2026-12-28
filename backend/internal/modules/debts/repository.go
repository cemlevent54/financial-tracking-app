package debts

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/asof"
	"finans-app-backend/internal/models"
	"math"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDebtNotFound = apperr.Define("debts.not_found", http.StatusNotFound, "debt not found", "Borç bulunamadı.")

type Repository interface {
	Create(ctx context.Context, d *models.Debt) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Debt, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error)
	Update(ctx context.Context, d *models.Debt) error
	SoftDelete(ctx context.Context, id, userID uuid.UUID) error
}

type debtRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &debtRepository{db: db}
}

// Genel borçlar liabilities tablosunda kind IN ('loan','personal') satırlarıdır;
// buradaki her sorgu kind ile sınırlıdır, böylece bir kart ID'sine /debts'ten
// erişilemez. Güncel bakiye en son liability_balances satırıdır.
const selectDebts = `SELECT l.id, l.user_id, l.name, l.kind, b.balance, b.currency, l.lender, l.due_date, l.note,
		l.is_active, l.created_at, l.updated_at
	FROM liabilities l
	JOIN LATERAL (` + latestBalance + `) b ON true
	WHERE l.kind IN ('loan','personal') AND l.is_active = TRUE`

const latestBalance = `SELECT lb.balance, lb.currency FROM liability_balances lb
		WHERE lb.liability_id = l.id
		ORDER BY lb.snapshot_date DESC, lb.entered_at DESC LIMIT 1`

func scanDebt(row pgx.Row) (*models.Debt, error) {
	var d models.Debt
	if err := row.Scan(&d.ID, &d.UserID, &d.Name, &d.DebtType, &d.Balance, &d.Currency, &d.Lender,
		&d.DueDate, &d.Note, &d.IsActive, &d.CreatedAt, &d.UpdatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrDebtNotFound
		}
		return nil, err
	}
	return &d, nil
}

func insertBalance(ctx context.Context, tx pgx.Tx, id uuid.UUID, d *models.Debt) error {
	_, err := tx.Exec(ctx, `INSERT INTO liability_balances (id, liability_id, balance, currency, snapshot_date, status)
	      VALUES ($1,$2,$3,$4,COALESCE($5::date, CURRENT_DATE),'pending')`, id, d.ID, d.Balance, d.Currency, asof.Date(ctx))
	return err
}

func (r *debtRepository) Create(ctx context.Context, d *models.Debt) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := `INSERT INTO liabilities (id, user_id, kind, name, currency, lender, due_date, note, is_active)
		      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		      RETURNING created_at, updated_at`
		if err := tx.QueryRow(ctx, q, d.ID, d.UserID, d.DebtType, d.Name, d.Currency, d.Lender,
			d.DueDate, d.Note, d.IsActive).Scan(&d.CreatedAt, &d.UpdatedAt); err != nil {
			return err
		}
		// İlk bakiyenin ID'si borcun ID'sidir (000040 ile aynı kural).
		return insertBalance(ctx, tx, d.ID, d)
	})
}

func (r *debtRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.Debt, error) {
	q := selectDebts + ` AND l.user_id = $1 ORDER BY l.created_at DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.Debt{}
	for rows.Next() {
		d, err := scanDebt(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *d)
	}
	return list, rows.Err()
}

func (r *debtRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.Debt, error) {
	return scanDebt(r.db.QueryRow(ctx, selectDebts+` AND l.id = $1 AND l.user_id = $2`, id, userID))
}

// Update writes the debt and, only when its balance or currency changed,
// appends a liability_balances row so the previous balance stays as history.
func (r *debtRepository) Update(ctx context.Context, d *models.Debt) error {
	return pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := `UPDATE liabilities SET name=$1, kind=$2, currency=$3, lender=$4, due_date=$5, note=$6
		      WHERE id=$7 AND user_id=$8 AND kind IN ('loan','personal') AND is_active = TRUE
		      RETURNING is_active, created_at, updated_at`
		err := tx.QueryRow(ctx, q, d.Name, d.DebtType, d.Currency, d.Lender, d.DueDate, d.Note,
			d.ID, d.UserID).Scan(&d.IsActive, &d.CreatedAt, &d.UpdatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrDebtNotFound
		}
		if err != nil {
			return err
		}

		var balance float64
		var currency string
		if err := tx.QueryRow(ctx, `SELECT b.balance, b.currency FROM liabilities l
			JOIN LATERAL (`+latestBalance+`) b ON true WHERE l.id = $1`, d.ID).Scan(&balance, &currency); err != nil {
			return err
		}
		if !balanceChanged(balance, currency, d.Balance, d.Currency) {
			return nil
		}
		return insertBalance(ctx, tx, uuid.New(), d)
	})
}

// balanceChanged compares at the column's 2-decimal precision, so re-sending a
// value that rounds to the stored one doesn't append a history row.
func balanceChanged(oldBalance float64, oldCurrency string, newBalance float64, newCurrency string) bool {
	return oldCurrency != newCurrency || math.Round(oldBalance*100) != math.Round(newBalance*100)
}

func (r *debtRepository) SoftDelete(ctx context.Context, id, userID uuid.UUID) error {
	cmd, err := r.db.Exec(ctx, `UPDATE liabilities SET is_active = FALSE
		WHERE id = $1 AND user_id = $2 AND kind IN ('loan','personal') AND is_active = TRUE`, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrDebtNotFound
	}
	return nil
}
