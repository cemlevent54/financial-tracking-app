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
	"strconv"
	"strings"
	"time"
)

const collectAPIGoldURL = "https://api.collectapi.com/economy/goldPrice"

type GoldPrice struct {
	Name string
	Buy  float64
}

type collectAPIGoldResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		Name string `json:"name"`
		Buy  string `json:"buy"`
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
		raw := strings.ReplaceAll(strings.TrimSpace(item.Buy), ",", ".")
		buy, err := strconv.ParseFloat(raw, 64)
		if err != nil || buy <= 0 {
			continue // "-" gibi parse edilemeyenler (ör. ONS'un sell'i) atlanır
		}
		prices = append(prices, GoldPrice{Name: item.Name, Buy: buy})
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
