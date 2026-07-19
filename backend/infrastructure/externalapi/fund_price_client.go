package externalapi

// Fonoloji /v1/funds/{code} istemcisi (Faz 2.5, SPEC §3.4, §Faz 2.5). TEFAS
// fonlarını kod başına tek tek çağırır (Fonoloji TEFAS'ın bot korumasını
// kendi tarafında çözüp hosted API olarak sunuyor). 429/503'te Retry-After
// header'ına göre bir kez bekleyip tekrar dener.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"time"
)

const fonolojiBaseURL = "https://fonoloji.com/v1/funds/"

type FundPrice struct {
	Code         string
	CurrentPrice float64
	CurrentDate  string
}

// fonolojiFundResponse mirrors the real GET /v1/funds/{code} shape: the
// price fields live under a nested "fund" object, alongside a sibling
// "portfolio" object we don't need.
type fonolojiFundResponse struct {
	Fund struct {
		Code         string  `json:"code"`
		CurrentPrice float64 `json:"current_price"`
		CurrentDate  string  `json:"current_date"`
	} `json:"fund"`
}

// FetchFundPrice calls Fonoloji's GET /v1/funds/{code} for a single TEFAS
// fund code. Requires FONOLOJI_API_KEY.
func FetchFundPrice(ctx context.Context, code string) (*FundPrice, error) {
	apiKey := os.Getenv("FONOLOJI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("FONOLOJI_API_KEY is not set")
	}

	client := &http.Client{Timeout: 15 * time.Second}
	url := fonolojiBaseURL + code

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("X-API-Key", apiKey)

		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("fonoloji request failed: %w", err)
		}

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
			resp.Body.Close()
			lastErr = fmt.Errorf("fonoloji rate limited (status %d) for %s", resp.StatusCode, code)
			wait := backoffDuration(resp.Header.Get("Retry-After"))
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(wait):
			}
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("fonoloji returned status %d for %s", resp.StatusCode, code)
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("fonoloji response read failed: %w", err)
		}

		var parsed fonolojiFundResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("fonoloji json parse failed: %w", err)
		}
		if parsed.Fund.CurrentPrice <= 0 {
			return nil, fmt.Errorf("fonoloji reported non-positive price for %s", code)
		}

		return &FundPrice{
			Code:         code,
			CurrentPrice: parsed.Fund.CurrentPrice,
			CurrentDate:  parsed.Fund.CurrentDate,
		}, nil
	}

	return nil, lastErr
}

func backoffDuration(retryAfter string) time.Duration {
	if retryAfter == "" {
		return 3 * time.Second
	}
	if secs, err := strconv.Atoi(retryAfter); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 3 * time.Second
}
