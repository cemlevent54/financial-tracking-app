package externalapi

// CollectAPI /economy/goldPrice istemcisi (Faz 2.5 — "Altın" yatırım tipi).
// Tek çağrıda tüm altın tiplerini (ONS, Gram Altın, Çeyrek Altın, ...) döner;
// eşleştirme yatırımın symbol_code'una (gold tipinin adı, ör. "Gram Altın")
// göre isim bazlı yapılır.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const collectAPIGoldURL = "https://api.collectapi.com/economy/goldPrice"

type GoldPrice struct {
	Name string
	Buy  float64
}

// collectAPIGoldResponse mirrors the real /economy/goldPrice shape: the
// numeric price lives in "buying" (a JSON number), not "buy" — "buyingstr"
// is just its comma-decimal string twin, same pattern as hisseSenedi's
// lastprice/lastpricestr.
type collectAPIGoldResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		Name   string  `json:"name"`
		Buying float64 `json:"buying"`
	} `json:"result"`
}

// FetchGoldPrices calls CollectAPI's /economy/goldPrice endpoint once and
// returns every gold type it reports with a parsable buy price. Requires
// COLLECTAPI_KEY.
func FetchGoldPrices(ctx context.Context) ([]GoldPrice, error) {
	apiKey := os.Getenv("COLLECTAPI_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("COLLECTAPI_KEY is not set")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, collectAPIGoldURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "apikey "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("collectapi gold request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("collectapi gold returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("collectapi gold response read failed: %w", err)
	}

	var parsed collectAPIGoldResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("collectapi gold json parse failed: %w", err)
	}
	if !parsed.Success {
		return nil, fmt.Errorf("collectapi gold reported success=false")
	}

	prices := make([]GoldPrice, 0, len(parsed.Result))
	for _, item := range parsed.Result {
		if item.Buying <= 0 {
			continue
		}
		prices = append(prices, GoldPrice{Name: item.Name, Buy: item.Buying})
	}

	return prices, nil
}

// FindGoldPrice looks up an exact (case-insensitive) name match — e.g.
// "Gram Altın", "Çeyrek Altın" — from an already-fetched price list.
func FindGoldPrice(prices []GoldPrice, name string) (float64, bool) {
	for _, p := range prices {
		if strings.EqualFold(p.Name, name) {
			return p.Buy, true
		}
	}
	return 0, false
}
