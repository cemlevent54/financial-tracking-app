package externalapi

// Harici döviz kuru sağlayıcı istemcisi (SPEC §3.4). TCMB günlük kur XML
// servisinden USDTRY Döviz Satış değerini çeker.

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const tcmbURL = "https://www.tcmb.gov.tr/kurlar/today.xml"

type tcmbCurrency struct {
	CurrencyCode string `xml:"CurrencyCode,attr"`
	ForexSelling string `xml:"ForexSelling"`
}

type tcmbDoc struct {
	XMLName    xml.Name       `xml:"Tarih_Date"`
	Currencies []tcmbCurrency `xml:"Currency"`
}

// FetchUSDTRY fetches today's TCMB USD selling rate (Döviz Satış).
func FetchUSDTRY(ctx context.Context) (float64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tcmbURL, nil)
	if err != nil {
		return 0, err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("tcmb request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("tcmb returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("tcmb response read failed: %w", err)
	}

	var doc tcmbDoc
	if err := xml.Unmarshal(body, &doc); err != nil {
		return 0, fmt.Errorf("tcmb xml parse failed: %w", err)
	}

	for _, c := range doc.Currencies {
		if c.CurrencyCode != "USD" {
			continue
		}
		raw := strings.ReplaceAll(strings.TrimSpace(c.ForexSelling), ",", ".")
		rate, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return 0, fmt.Errorf("tcmb USD rate parse failed: %w", err)
		}
		if rate <= 0 {
			return 0, fmt.Errorf("tcmb USD rate is not positive: %v", rate)
		}
		return rate, nil
	}

	return 0, fmt.Errorf("USD not found in tcmb response")
}
