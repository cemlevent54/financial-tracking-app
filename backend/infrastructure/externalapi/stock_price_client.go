package externalapi

// CollectAPI /hisseSenedi istemcisi (Faz 2.5, SPEC §3.4, §Faz 2.5). Tüm BIST
// hisselerini tek çağrıda döner — ücretsiz plan (100 istek/ay) için günde
// bir kez çağrılması yeterli, kod başına ayrı istek atılmaz.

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

const collectAPIStockURL = "https://api.collectapi.com/economy/hisseSenedi"

type StockPrice struct {
	Code      string
	Name      string
	LastPrice float64
}

type collectAPIStockResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		Code      string `json:"code"`
		Text      string `json:"text"`
		LastPrice string `json:"lastprice"`
	} `json:"result"`
}

// FetchBISTStocks calls CollectAPI's /economy/hisseSenedi endpoint and
// returns every BIST stock it reports. Requires COLLECTAPI_KEY.
func FetchBISTStocks(ctx context.Context) ([]StockPrice, error) {
	apiKey := os.Getenv("COLLECTAPI_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("COLLECTAPI_KEY is not set")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, collectAPIStockURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "apikey "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("collectapi request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("collectapi returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("collectapi response read failed: %w", err)
	}

	var parsed collectAPIStockResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("collectapi json parse failed: %w", err)
	}
	if !parsed.Success {
		return nil, fmt.Errorf("collectapi reported success=false")
	}

	stocks := make([]StockPrice, 0, len(parsed.Result))
	for _, item := range parsed.Result {
		raw := strings.ReplaceAll(strings.TrimSpace(item.LastPrice), ",", ".")
		price, err := strconv.ParseFloat(raw, 64)
		if err != nil || price <= 0 {
			continue
		}
		stocks = append(stocks, StockPrice{
			Code:      item.Code,
			Name:      item.Text,
			LastPrice: price,
		})
	}

	return stocks, nil
}
