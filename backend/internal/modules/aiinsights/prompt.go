package aiinsights

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// TypeSlice is one investment type's share of the portfolio (Yatırım
// Türleri Dağılımı donut'unun verisi).
type TypeSlice struct {
	Name     string
	ValueTRY float64
}

// InvestmentMove is one investment's value change over the period.
type InvestmentMove struct {
	Name     string
	StartTRY float64
	EndTRY   float64
}

// PortfolioSummary is the anonymised, aggregated input sent to the LLM — no
// names, emails or account identifiers, only amounts and labels.
type PortfolioSummary struct {
	PeriodStart time.Time
	PeriodEnd   time.Time
	Allocation  []TypeSlice
	Moves       []InvestmentMove
	// From the Portföy Geçmişi series (first and last day of the period).
	PortfolioStartTRY, PortfolioEndTRY float64
	NetWorthStartTRY, NetWorthEndTRY   float64
	CashTRY, DebtTRY                   float64
	USDTRY                             float64
	MissingUSDRate                     bool
}

const SystemPrompt = `Sen kişisel finans uygulaması "Finans" içindeki portföy yorumcususun.
Kullanıcıya Türkçe, sade ve samimi bir dille, en fazla ~250 kelimelik aylık bir portföy değerlendirmesi yaz.
Yapı:
1. Kısa özet (1-2 cümle): dönem performansı ve net varlık değişimi.
2. Dağılım: türlere göre ağırlıklar, yoğunlaşma (tek türün %50'den fazla olması gibi) ve kur riski (USD varlıklar).
3. Öne çıkanlar: en çok artan/azalan yatırımlar.
4. Dikkat edilecek 2-3 somut nokta (ör. nakit oranı, borç/varlık oranı, çeşitlendirme).
Kurallar: Yalnızca verilen verilere dayan, sayı uydurma. Belirli bir hisse/fon alım-satım tavsiyesi verme.
Son satıra "Bu yorum yatırım tavsiyesi değildir." ekle. Düz metin yaz; başlıklar için kısa satırlar kullan, tablo kullanma.`

func fmtTRY(v float64) string {
	neg := v < 0
	s := fmt.Sprintf("%.0f", math.Abs(math.Round(v)))
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-₺" + b.String()
	}
	return "₺" + b.String()
}

func pctChange(start, end float64) string {
	if start == 0 {
		return "—"
	}
	return fmt.Sprintf("%+.1f%%", (end-start)/math.Abs(start)*100)
}

// BuildPrompt renders the summary as the user message for the LLM.
func BuildPrompt(s PortfolioSummary) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Dönem: %s – %s\n", s.PeriodStart.Format("02.01.2006"), s.PeriodEnd.Format("02.01.2006"))
	if s.USDTRY > 0 {
		fmt.Fprintf(&b, "USDTRY kuru: %.4f\n", s.USDTRY)
	}
	fmt.Fprintf(&b, "\nPortföy değeri: %s → %s (%s)\n", fmtTRY(s.PortfolioStartTRY), fmtTRY(s.PortfolioEndTRY),
		pctChange(s.PortfolioStartTRY, s.PortfolioEndTRY))
	fmt.Fprintf(&b, "Net varlık: %s → %s (%s)\n", fmtTRY(s.NetWorthStartTRY), fmtTRY(s.NetWorthEndTRY),
		pctChange(s.NetWorthStartTRY, s.NetWorthEndTRY))
	fmt.Fprintf(&b, "Nakit: %s, Toplam borç: %s\n", fmtTRY(s.CashTRY), fmtTRY(s.DebtTRY))

	alloc := append([]TypeSlice(nil), s.Allocation...)
	sort.Slice(alloc, func(i, j int) bool { return alloc[i].ValueTRY > alloc[j].ValueTRY })
	var total float64
	for _, a := range alloc {
		total += a.ValueTRY
	}
	b.WriteString("\nYatırım türlerine göre dağılım:\n")
	if len(alloc) == 0 || total <= 0 {
		b.WriteString("- (değeri girilmiş yatırım yok)\n")
	}
	for _, a := range alloc {
		if total <= 0 {
			break
		}
		fmt.Fprintf(&b, "- %s: %s (%%%.1f)\n", a.Name, fmtTRY(a.ValueTRY), a.ValueTRY/total*100)
	}

	moves := append([]InvestmentMove(nil), s.Moves...)
	sort.Slice(moves, func(i, j int) bool {
		return math.Abs(moves[i].EndTRY-moves[i].StartTRY) > math.Abs(moves[j].EndTRY-moves[j].StartTRY)
	})
	if len(moves) > 8 {
		moves = moves[:8]
	}
	if len(moves) > 0 {
		b.WriteString("\nYatırım bazında değişim (en büyük hareketler):\n")
		for _, m := range moves {
			fmt.Fprintf(&b, "- %s: %s → %s (%s)\n", m.Name, fmtTRY(m.StartTRY), fmtTRY(m.EndTRY), pctChange(m.StartTRY, m.EndTRY))
		}
	}
	if s.MissingUSDRate {
		b.WriteString("\nNot: Bazı günlerde USDTRY kuru eksik olduğu için USD varlıklar o günlerde hesaba katılmadı.\n")
	}
	b.WriteString("\nBu verilere göre aylık portföy yorumunu yaz.")
	return b.String()
}
