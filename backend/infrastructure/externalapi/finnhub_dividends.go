package externalapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"
)

// FinnhubDividend is one row of Finnhub /stock/dividend.
type FinnhubDividend struct {
	Symbol   string  `json:"symbol"`
	Date     string  `json:"date"` // ex-dividend date (YYYY-MM-DD)
	Amount   float64 `json:"amount"`
	PayDate  string  `json:"payDate"`
	Currency string  `json:"currency"`
}

// finnhubBaseURL is overridable in tests.
var finnhubBaseURL = "https://finnhub.io/api/v1"

// FetchUSDividends returns the dividends Finnhub reports for symbol with an
// ex-date in [from, to].
func FetchUSDividends(ctx context.Context, symbol string, from, to time.Time) ([]FinnhubDividend, error) {
	apiKey := os.Getenv("FINNHUB_API_KEY")
	if apiKey == "" {
		return nil, ErrFinnhubTokenMissing
	}
	q := url.Values{}
	q.Set("symbol", symbol)
	q.Set("from", from.Format("2006-01-02"))
	q.Set("to", to.Format("2006-01-02"))
	q.Set("token", apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, finnhubBaseURL+"/stock/dividend?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("finnhub dividend request build failed")
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		// url.Error token'lı URL'i içerir; yalnızca altta yatan hatayı döndür.
		if uerr, ok := err.(*url.Error); ok {
			err = uerr.Err
		}
		return nil, fmt.Errorf("finnhub dividend request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("finnhub dividend api returned status %d", resp.StatusCode)
	}
	var out []FinnhubDividend
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("finnhub dividend decode failed: %w", err)
	}
	return out, nil
}
