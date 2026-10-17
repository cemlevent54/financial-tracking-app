package networth

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrSnapshotNotFound = apperr.Define("networth.snapshot_not_found", http.StatusNotFound, "net worth snapshot not found", "Henüz net varlık kaydı yok.")

type Repository interface {
	SumCashTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)
	SumInvestmentTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)
	SumDebtTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error)

	UpsertSnapshot(ctx context.Context, s *models.NetWorthSnapshot) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.NetWorthSnapshot, error)
	LatestByUser(ctx context.Context, userID uuid.UUID) (*models.NetWorthSnapshot, error)
}

type netWorthRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &netWorthRepository{db: db}
}

func (r *netWorthRepository) SumCashTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error) {
	q := `
		SELECT COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance ELSE latest.balance * $2 END), 0)
		FROM (
			SELECT DISTINCT ON (cb.account_id) cb.balance, cb.currency
			FROM cash_balances cb
			JOIN accounts a ON a.id = cb.account_id
			WHERE a.user_id = $1 AND a.is_active = TRUE
			ORDER BY cb.account_id, cb.balance_date DESC, cb.entered_at DESC
		) latest
	`
	var total float64
	err := r.db.QueryRow(ctx, q, userID, usdRate).Scan(&total)
	return total, err
}

func (r *netWorthRepository) SumInvestmentTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error) {
	// symbol_code'lu (otomatik fiyatlanan Hisse/Fon/Döviz/Altın) yatırımların
	// değeri CollectAPI/Fonoloji'den zaten TRY olarak hesaplanıp kaydediliyor
	// — i.currency sadece kullanıcının o yatırımı hangi birimde tuttuğunu
	// gösterir (ör. Döviz için "USD"), tekrar kur çarpmaya gerek yok (bkz.
	// investment-manager.tsx'teki aynı mantık).
	q := `
		SELECT COALESCE(SUM(
			CASE
				WHEN latest.symbol_code IS NOT NULL THEN latest.value
				WHEN latest.currency = 'TRY' THEN latest.value
				ELSE latest.value * $2
			END
		), 0)
		FROM (
			SELECT DISTINCT ON (iv.investment_id) iv.value, i.currency, i.symbol_code
			FROM investment_values iv
			JOIN investments i ON i.id = iv.investment_id
			WHERE i.user_id = $1 AND i.is_active = TRUE
			ORDER BY iv.investment_id, iv.entered_at DESC
		) latest
	`
	var total float64
	err := r.db.QueryRow(ctx, q, userID, usdRate).Scan(&total)
	return total, err
}

// SumDebtTRY sums every liability in TRY: the latest statement balance of
// each active credit card plus the outstanding balance of each active general
// debt (debts table — bank loans, personal debts).
func (r *netWorthRepository) SumDebtTRY(ctx context.Context, userID uuid.UUID, usdRate float64) (float64, error) {
	q := `
		SELECT COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance ELSE latest.balance * $2 END), 0)
		FROM (
			SELECT DISTINCT ON (ccb.credit_card_id) ccb.balance, ccb.currency
			FROM credit_card_balances ccb
			JOIN credit_cards cc ON cc.id = ccb.credit_card_id
			WHERE cc.user_id = $1 AND cc.is_active = TRUE
			ORDER BY ccb.credit_card_id, ccb.snapshot_date DESC, ccb.entered_at DESC
		) latest
	`
	var cardTotal float64
	if err := r.db.QueryRow(ctx, q, userID, usdRate).Scan(&cardTotal); err != nil {
		return 0, err
	}

	var generalTotal float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN currency = 'TRY' THEN balance ELSE balance * $2 END), 0)
		FROM debts
		WHERE user_id = $1 AND is_active = TRUE
	`, userID, usdRate).Scan(&generalTotal)
	if err != nil {
		return 0, err
	}
	return cardTotal + generalTotal, nil
}

// UpsertSnapshot inserts a new snapshot, or — if one already exists for this
// user+day — overwrites it in place instead of appending a duplicate row
// (SPEC §2.16: "Şimdi Hesapla" aynı gün için tek kayıt tutar).
func (r *netWorthRepository) UpsertSnapshot(ctx context.Context, s *models.NetWorthSnapshot) error {
	q := `INSERT INTO net_worth_snapshots
		(id, user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try, net_worth_try, exchange_rate_used, source, note)
	      VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
	      ON CONFLICT (user_id, snapshot_date) DO UPDATE SET
	          total_cash_try = EXCLUDED.total_cash_try,
	          total_investment_try = EXCLUDED.total_investment_try,
	          total_debt_try = EXCLUDED.total_debt_try,
	          net_worth_try = EXCLUDED.net_worth_try,
	          exchange_rate_used = EXCLUDED.exchange_rate_used,
	          source = EXCLUDED.source,
	          note = EXCLUDED.note,
	          created_at = now()
	      RETURNING id, created_at`
	return r.db.QueryRow(ctx, q, s.ID, s.UserID, s.SnapshotDate, s.TotalCashTRY, s.TotalInvestmentTRY,
		s.TotalDebtTRY, s.NetWorthTRY, s.ExchangeRateUsed, s.Source, s.Note).Scan(&s.ID, &s.CreatedAt)
}

func (r *netWorthRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.NetWorthSnapshot, error) {
	q := `SELECT id, user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try,
	      net_worth_try, exchange_rate_used, source, note, created_at
	      FROM net_worth_snapshots WHERE user_id = $1 ORDER BY snapshot_date DESC, created_at DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.NetWorthSnapshot{}
	for rows.Next() {
		var s models.NetWorthSnapshot
		if err := rows.Scan(&s.ID, &s.UserID, &s.SnapshotDate, &s.TotalCashTRY, &s.TotalInvestmentTRY,
			&s.TotalDebtTRY, &s.NetWorthTRY, &s.ExchangeRateUsed, &s.Source, &s.Note, &s.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *netWorthRepository) LatestByUser(ctx context.Context, userID uuid.UUID) (*models.NetWorthSnapshot, error) {
	q := `SELECT id, user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try,
	      net_worth_try, exchange_rate_used, source, note, created_at
	      FROM net_worth_snapshots WHERE user_id = $1
	      ORDER BY snapshot_date DESC, created_at DESC LIMIT 1`
	var s models.NetWorthSnapshot
	err := r.db.QueryRow(ctx, q, userID).Scan(
		&s.ID, &s.UserID, &s.SnapshotDate, &s.TotalCashTRY, &s.TotalInvestmentTRY,
		&s.TotalDebtTRY, &s.NetWorthTRY, &s.ExchangeRateUsed, &s.Source, &s.Note, &s.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSnapshotNotFound
		}
		return nil, err
	}
	return &s, nil
}
