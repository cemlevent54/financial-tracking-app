package jobs

import (
	"context"
	"finans-app-backend/internal/modules/networth"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SnapshotNetWorth, her aktif kullanıcı için nakit+yatırım−borç (kredi kartı +
// genel borçlar) hesaplayıp net_worth_snapshots'a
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

	nwRepo := networth.NewRepository(db)
	created := 0
	for _, userID := range userIDs {
		// Net Varlık ekranıyla birebir aynı formül: networth repository'si.
		cash, err := nwRepo.SumCashTRY(ctx, userID, rate)
		if err != nil {
			return err
		}
		investment, err := nwRepo.SumInvestmentTRY(ctx, userID, rate)
		if err != nil {
			return err
		}
		debt, err := nwRepo.SumDebtTRY(ctx, userID, rate)
		if err != nil {
			return err
		}

		netWorth := cash + investment - debt

		_, err = db.Exec(ctx, `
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
