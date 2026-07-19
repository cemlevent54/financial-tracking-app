package externalapi

// CollectAPI /economy/exchange istemcisi (Faz 2.5 — "Döviz" yatırım tipi).
// base={code}, to=TRY, int=1 ile 1 birim yabancı paranın TRY karşılığını döner.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

const collectAPIExchangeURL = "https://api.collectapi.com/economy/exchange"

type ExchangeRate struct {
	Code  string
	Name  string
	Price float64 // 1 birim Code'un TRY karşılığı
}

// collectAPIExchangeResponse mirrors the real /economy/exchange shape
// (verified via Postman): "result" is an array with one entry per base
// currency requested (we only ever request one), and each entry nests the
// actual conversions under "data".
type collectAPIExchangeResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		Base string `json:"base"`
		Data []struct {
			Code       string  `json:"code"`
			Name       string  `json:"name"`
			Calculated float64 `json:"calculated"`
		} `json:"data"`
	} `json:"result"`
}

// FetchExchangeRate returns how many TRY one unit of the given currency
// code (e.g. "USD", "EUR") is worth, via CollectAPI's /economy/exchange
// endpoint. Requires COLLECTAPI_KEY.
func FetchExchangeRate(ctx context.Context, code string) (*ExchangeRate, error) {
	apiKey := os.Getenv("COLLECTAPI_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("COLLECTAPI_KEY is not set")
	}

	q := url.Values{}
	q.Set("int", "1")
	q.Set("base", code)
	q.Set("to", "TRY")
	reqURL := collectAPIExchangeURL + "?" + q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "apikey "+apiKey)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("collectapi exchange request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("collectapi exchange returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("collectapi exchange response read failed: %w", err)
	}

	var parsed collectAPIExchangeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("collectapi exchange json parse failed: %w", err)
	}
	if !parsed.Success {
		return nil, fmt.Errorf("collectapi exchange reported success=false")
	}
	if len(parsed.Result) == 0 || len(parsed.Result[0].Data) == 0 {
		return nil, fmt.Errorf("collectapi exchange returned no data for %s", code)
	}

	d := parsed.Result[0].Data[0]
	if d.Calculated <= 0 {
		return nil, fmt.Errorf("collectapi exchange reported non-positive rate for %s", code)
	}

	return &ExchangeRate{Code: code, Name: d.Name, Price: d.Calculated}, nil
}
