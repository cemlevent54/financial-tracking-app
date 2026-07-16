package jobs

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SnapshotNetWorth, her aktif kullanıcı için nakit+yatırım−borç hesaplayıp net_worth_snapshots'a
// yeni bir satır ekler (SPEC §3.4). En güncel USDTRY kuru kullanılır; kur hiç girilmemişse
// hesaplama güvenilir olmayacağı için tüm çalıştırma atlanır.
func SnapshotNetWorth(ctx context.Context, db *pgxpool.Pool, snapshotDate time.Time) error {
	var rate float64
	err := db.QueryRow(ctx, `
		SELECT rate FROM exchange_rates WHERE currency_pair = 'USDTRY'
		ORDER BY effective_date DESC, entered_at DESC LIMIT 1
	`).Scan(&rate)
	if err != nil {
		log.Printf("snapshot_net_worth: USDTRY kuru bulunamadı, atlanıyor: %v", err)
		return nil
	}

	rows, err := db.Query(ctx, `SELECT id FROM users WHERE is_active = TRUE`)
	if err != nil {
		return err
	}
	var userIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		userIDs = append(userIDs, id)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	created := 0
	for _, userID := range userIDs {
		var cash, investment, debt float64

		if err := db.QueryRow(ctx, `
			SELECT COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance ELSE latest.balance * $2 END), 0)
			FROM (
				SELECT DISTINCT ON (cb.account_id) cb.balance, cb.currency
				FROM cash_balances cb
				JOIN accounts a ON a.id = cb.account_id
				WHERE a.user_id = $1 AND a.is_active = TRUE
				ORDER BY cb.account_id, cb.balance_date DESC, cb.entered_at DESC
			) latest
		`, userID, rate).Scan(&cash); err != nil {
			return err
		}

		if err := db.QueryRow(ctx, `
			SELECT COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.value ELSE latest.value * $2 END), 0)
			FROM (
				SELECT DISTINCT ON (iv.investment_id) iv.value, i.currency
				FROM investment_values iv
				JOIN investments i ON i.id = iv.investment_id
				WHERE i.user_id = $1 AND i.is_active = TRUE
				ORDER BY iv.investment_id, iv.entered_at DESC
			) latest
		`, userID, rate).Scan(&investment); err != nil {
			return err
		}

		if err := db.QueryRow(ctx, `
			SELECT COALESCE(SUM(CASE WHEN latest.currency = 'TRY' THEN latest.balance ELSE latest.balance * $2 END), 0)
			FROM (
				SELECT DISTINCT ON (ccb.credit_card_id) ccb.balance, ccb.currency
				FROM credit_card_balances ccb
				JOIN credit_cards cc ON cc.id = ccb.credit_card_id
				WHERE cc.user_id = $1 AND cc.is_active = TRUE
				ORDER BY ccb.credit_card_id, ccb.snapshot_date DESC, ccb.entered_at DESC
			) latest
		`, userID, rate).Scan(&debt); err != nil {
			return err
		}

		netWorth := cash + investment - debt

		_, err := db.Exec(ctx, `
			INSERT INTO net_worth_snapshots
				(id, user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try, net_worth_try, exchange_rate_used, source)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'cron')
			ON CONFLICT (user_id, snapshot_date) DO UPDATE SET
				total_cash_try = EXCLUDED.total_cash_try,
				total_investment_try = EXCLUDED.total_investment_try,
				total_debt_try = EXCLUDED.total_debt_try,
				net_worth_try = EXCLUDED.net_worth_try,
				exchange_rate_used = EXCLUDED.exchange_rate_used,
				source = EXCLUDED.source,
				created_at = now()
		`, uuid.New(), userID, snapshotDate, cash, investment, debt, netWorth, rate)
		if err != nil {
			return err
		}
		created++
	}

	log.Printf("snapshot_net_worth: %d snapshot(s) created for %s", created, snapshotDate.Format("2006-01-02"))
	return nil
}
