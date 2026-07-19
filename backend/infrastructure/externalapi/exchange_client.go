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
	"strconv"
	"strings"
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
//
// NOTE: "calculated" is unreliable — the trial key returns a constant value
// for it regardless of the requested "int" amount (confirmed by comparing
// live responses for int=1 and int=370: identical "calculated", but "rate"
// scaled correctly). We parse the real rate out of the "rate" string instead
// (e.g. "17,448.510455 TRY" -> 17448.510455), which is the actual per-unit
// TRY conversion since we always request int=1.
type collectAPIExchangeResponse struct {
	Success bool `json:"success"`
	Result  []struct {
		Base string `json:"base"`
		Data []struct {
			Code string `json:"code"`
			Name string `json:"name"`
			Rate string `json:"rate"`
		} `json:"data"`
	} `json:"result"`
}

// parseExchangeRateString extracts the numeric TRY amount from CollectAPI's
// "rate" field, e.g. "17,448.510455 TRY" -> 17448.510455.
func parseExchangeRateString(raw string) (float64, error) {
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return 0, fmt.Errorf("empty rate string")
	}
	numeric := strings.ReplaceAll(fields[0], ",", "")
	return strconv.ParseFloat(numeric, 64)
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
	price, err := parseExchangeRateString(d.Rate)
	if err != nil {
		return nil, fmt.Errorf("collectapi exchange rate parse failed for %s: %w", code, err)
	}
	if price <= 0 {
		return nil, fmt.Errorf("collectapi exchange reported non-positive rate for %s", code)
	}

	return &ExchangeRate{Code: code, Name: d.Name, Price: price}, nil
}
