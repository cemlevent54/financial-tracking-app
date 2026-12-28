package jobs

import (
	"context"
	"finans-app-backend/internal/modules/analytics"
	"finans-app-backend/internal/modules/exchangerates"
	"finans-app-backend/internal/modules/networth"
	"finans-app-backend/internal/modules/pricealerts"
	"finans-app-backend/internal/modules/telegram"
	"finans-app-backend/internal/secrets"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type telegramTarget struct {
	userID   uuid.UUID
	botToken string
	chatID   string
}

// telegramTargets returns users whose Telegram channel is enabled and fully
// configured, with the bot token decrypted. Rows whose token can't be
// decrypted (e.g. the encryption key changed) are skipped.
func telegramTargets(ctx context.Context, db *pgxpool.Pool, box *secrets.Box) ([]telegramTarget, error) {
	rows, err := db.Query(ctx, `
		SELECT ui.user_id, ui.encrypted_secret, ui.config->>'chat_id'
		FROM user_integrations ui
		JOIN users u ON u.id = ui.user_id AND u.is_active = TRUE
		WHERE ui.provider = 'telegram' AND ui.is_enabled = TRUE
		  AND COALESCE(ui.encrypted_secret, '') <> ''
		  AND COALESCE(ui.config->>'chat_id', '') <> ''
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []telegramTarget
	for rows.Next() {
		var t telegramTarget
		var enc string
		if err := rows.Scan(&t.userID, &enc, &t.chatID); err != nil {
			return nil, err
		}
		if t.botToken, err = box.Decrypt(enc); err != nil {
			log.Printf("telegram: %s için bot token çözülemedi, atlanıyor", t.userID)
			continue
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// formatTRYPlain formats 12345.6 as "₺12.346" (tr-TR binlik ayırıcı, kuruşsuz).
func formatTRYPlain(v float64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = -v
	}
	digits := fmt.Sprintf("%.0f", math.Round(v))
	var b strings.Builder
	for i, r := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	return sign + "₺" + b.String()
}

// FormatDailySummary builds the Telegram daily summary text from today's and
// yesterday's portfolio-history points (yesterday may be nil).
func FormatDailySummary(day time.Time, today analytics.PortfolioHistoryPoint, yesterday *analytics.PortfolioHistoryPoint) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📊 Günlük Finans Özeti — %s\n\n", day.Format("02.01.2006"))
	fmt.Fprintf(&b, "Net varlık: %s\n", formatTRYPlain(today.NetWorthTRY))
	if yesterday != nil {
		diff := today.NetWorthTRY - yesterday.NetWorthTRY
		sign := "+"
		if diff < 0 {
			sign = "-"
		}
		change := fmt.Sprintf("%s%s", sign, strings.TrimPrefix(formatTRYPlain(math.Abs(diff)), "-"))
		if yesterday.NetWorthTRY != 0 {
			pct := diff / math.Abs(yesterday.NetWorthTRY) * 100
			change += strings.Replace(fmt.Sprintf(" (%s%%%.1f)", sign, math.Abs(pct)), ".", ",", 1)
		}
		fmt.Fprintf(&b, "Günün değişimi: %s\n", change)
	}
	fmt.Fprintf(&b, "\nPortföy: %s\nNakit: %s\nBorç: %s",
		formatTRYPlain(today.TotalPortfolioTRY), formatTRYPlain(today.CashTRY), formatTRYPlain(today.DebtTRY))
	if today.MissingUsdRate {
		b.WriteString("\n\n⚠️ USDTRY kuru eksik olduğu için bazı USD varlıklar dahil edilmedi.")
	}
	return b.String()
}

// SendTelegramDailySummaries sends every Telegram-enabled user their net
// worth and its change versus yesterday. Values come from the same
// ledger-based portfolio history the Portföy Geçmişi chart uses, so today
// and yesterday are computed with identical formulas.
func SendTelegramDailySummaries(ctx context.Context, db *pgxpool.Pool, box *secrets.Box, sender telegram.Sender, now time.Time) error {
	targets, err := telegramTargets(ctx, db, box)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return nil
	}

	rateSvc := exchangerates.NewService(exchangerates.NewRepository(db))
	nwSvc := networth.NewService(networth.NewRepository(db), rateSvc)
	analyticsSvc := analytics.NewService(analytics.NewRepository(db), rateSvc, nwSvc)

	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	sent := 0
	for _, t := range targets {
		res, err := analyticsSvc.PortfolioHistory(ctx, t.userID, today.AddDate(0, 0, -1), today.AddDate(0, 0, 1))
		if err != nil || len(res.Points) == 0 {
			log.Printf("telegram_daily_summary: %s için özet hesaplanamadı: %v", t.userID, err)
			continue
		}
		points := res.Points
		cur := points[len(points)-1]
		var prev *analytics.PortfolioHistoryPoint
		if len(points) > 1 {
			prev = &points[len(points)-2]
		}
		if err := sender.SendMessage(ctx, t.botToken, t.chatID, FormatDailySummary(today, cur, prev)); err != nil {
			log.Printf("telegram_daily_summary: %s için gönderilemedi: %v", t.userID, err)
			continue
		}
		sent++
	}
	log.Printf("telegram_daily_summary: %d kullanıcıya özet gönderildi", sent)
	return nil
}

// CheckPriceAlerts compares every pending price alert against the latest
// instrument_prices row and, when the threshold is crossed, sends a Telegram
// message once and marks the alert triggered. Alerts of users without a
// working Telegram setup stay pending.
func CheckPriceAlerts(ctx context.Context, db *pgxpool.Pool, box *secrets.Box, sender telegram.Sender) error {
	rows, err := db.Query(ctx, `
		SELECT pa.id, pa.instrument_code, pa.instrument_type, pa.direction, pa.threshold,
		       lp.price, lp.currency, ui.encrypted_secret, ui.config->>'chat_id'
		FROM price_alerts pa
		JOIN user_integrations ui ON ui.user_id = pa.user_id AND ui.provider = 'telegram'
		JOIN LATERAL (
			SELECT ip.price, ip.currency FROM instrument_prices ip
			WHERE ip.instrument_code = pa.instrument_code AND ip.instrument_type = pa.instrument_type
			ORDER BY ip.price_date DESC, ip.fetched_at DESC LIMIT 1
		) lp ON true
		WHERE pa.is_active = TRUE AND pa.triggered_at IS NULL
		  AND ui.is_enabled = TRUE
		  AND COALESCE(ui.encrypted_secret, '') <> ''
		  AND COALESCE(ui.config->>'chat_id', '') <> ''
	`)
	if err != nil {
		return err
	}
	type pending struct {
		id                         uuid.UUID
		code, itype, dir, currency string
		threshold, price           float64
		token, chat                string // token: şifreli (user_integrations.encrypted_secret)
	}
	var list []pending
	for rows.Next() {
		var p pending
		if err := rows.Scan(&p.id, &p.code, &p.itype, &p.dir, &p.threshold, &p.price, &p.currency, &p.token, &p.chat); err != nil {
			rows.Close()
			return err
		}
		list = append(list, p)
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return rowsErr
	}

	fired := 0
	for _, p := range list {
		if !pricealerts.Crossed(p.dir, p.price, p.threshold) {
			continue
		}
		verb := "üstüne çıktı"
		if p.dir == "below" {
			verb = "altına indi"
		}
		msg := fmt.Sprintf("🔔 Fiyat alarmı: %s (%s) %.4g %s — eşik %.4g %s %s.",
			p.code, p.itype, p.price, p.currency, p.threshold, p.currency, verb)
		token, err := box.Decrypt(p.token)
		if err != nil {
			log.Printf("check_price_alerts: %s alarmının bot token'ı çözülemedi, atlanıyor", p.id)
			continue
		}
		if err := sender.SendMessage(ctx, token, p.chat, msg); err != nil {
			log.Printf("check_price_alerts: %s alarmı gönderilemedi: %v", p.id, err)
			continue
		}
		if _, err := db.Exec(ctx, `UPDATE price_alerts SET triggered_at = now(), triggered_price = $2 WHERE id = $1`, p.id, p.price); err != nil {
			return err
		}
		fired++
	}
	if fired > 0 {
		log.Printf("check_price_alerts: %d alarm tetiklendi", fired)
	}
	return nil
}
