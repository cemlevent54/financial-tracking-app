package externalapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"
)

type FinnhubQuote struct {
	C  float64 `json:"c"`  // Current price
	D  float64 `json:"d"`  // Change
	Dp float64 `json:"dp"` // Percent change
	H  float64 `json:"h"`  // High price of the day
	L  float64 `json:"l"`  // Low price of the day
	O  float64 `json:"o"`  // Open price of the day
	Pc float64 `json:"pc"` // Previous close price
}

var ErrFinnhubTokenMissing = errors.New("FINNHUB_API_KEY ortam değişkeni bulunamadı")

// FetchUSStockPrice retrieves the current price for a US stock/ETF from Finnhub.
func FetchUSStockPrice(ctx context.Context, symbol string) (*FinnhubQuote, error) {
	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		return nil, ErrFinnhubTokenMissing
	}

	url := fmt.Sprintf("https://finnhub.io/api/v1/quote?symbol=%s&token=%s", symbol, apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("finnhub api request build failed: %w", err)
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("finnhub api request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("finnhub api returned status %d", resp.StatusCode)
	}

	var quote FinnhubQuote
	if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
		return nil, fmt.Errorf("finnhub json decode failed: %w", err)
	}

	// Finnhub returns { "c": 0, "d": null, "dp": null } if symbol is not found or invalid
	if quote.C == 0 && quote.Pc == 0 {
		return nil, fmt.Errorf("symbol %q not found or price is 0 on finnhub", symbol)
	}

	return &quote, nil
}
