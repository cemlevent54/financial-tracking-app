// Package telegram is a thin wrapper around the Telegram Bot API
// (https://core.telegram.org/bots/api#sendmessage) used for the daily
// summary and price-alert notifications.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"finans-app-backend/internal/apperr"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://api.telegram.org"

var ErrNotConfigured = apperr.Define("telegram.not_configured", http.StatusBadRequest, "telegram bot token and chat id are required", "Telegram için bot token ve chat ID zorunlu.")

// Sender sends a plain-text message to a chat with the given bot token.
type Sender interface {
	SendMessage(ctx context.Context, botToken, chatID, text string) error
}

type Client struct {
	BaseURL string
	HTTP    *http.Client
}

func NewClient() *Client {
	return &Client{BaseURL: defaultBaseURL, HTTP: &http.Client{Timeout: 10 * time.Second}}
}

type apiResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
}

// SendMessage POSTs to /bot{token}/sendMessage. Errors never include the
// request URL, because it embeds the bot token.
func (c *Client) SendMessage(ctx context.Context, botToken, chatID, text string) error {
	botToken, chatID = strings.TrimSpace(botToken), strings.TrimSpace(chatID)
	if botToken == "" || chatID == "" {
		return ErrNotConfigured
	}
	body, err := json.Marshal(map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": true,
	})
	if err != nil {
		return err
	}
	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", strings.TrimRight(c.BaseURL, "/"), botToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.New("telegram: request build failed")
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(req)
	if err != nil {
		var uerr *url.Error
		if errors.As(err, &uerr) {
			err = uerr.Err // url.Error.Error() token'lı URL'i içerir
		}
		return fmt.Errorf("telegram: request failed: %w", err)
	}
	defer resp.Body.Close()

	var out apiResponse
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != http.StatusOK || !out.OK {
		if out.Description == "" {
			out.Description = resp.Status
		}
		return fmt.Errorf("telegram: %s", out.Description)
	}
	return nil
}
