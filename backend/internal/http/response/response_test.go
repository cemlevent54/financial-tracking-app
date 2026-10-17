package response

import (
	"encoding/json"
	"errors"
	"finans-app-backend/internal/apperr"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decode(t *testing.T, rec *httptest.ResponseRecorder) APIResponse {
	t.Helper()
	var body APIResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v (%s)", err, rec.Body.String())
	}
	return body
}

func recorder() *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	rec.Header().Set(HeaderRequestID, "req123")
	rec.Header().Set(HeaderModule, "dividends")
	return rec
}

func TestErrorWithCode(t *testing.T) {
	rec := recorder()
	Error(rec, http.StatusBadRequest, fmt.Errorf("parse: %w", apperr.InvalidDate.Field("payment_date")))
	b := decode(t, rec)
	if rec.Code != 400 || b.Success || b.Error == nil {
		t.Fatalf("unexpected: %d %+v", rec.Code, b)
	}
	if b.Error.Code != "common.invalid_date" || b.Error.Module != "dividends" || b.Error.RequestID != "req123" {
		t.Fatalf("error body = %+v", b.Error)
	}
	if b.Error.Details["field"] != "payment_date" {
		t.Fatalf("details = %v", b.Error.Details)
	}
}

func TestErrorWithoutCodeUsesStatusCode(t *testing.T) {
	rec := recorder()
	Error(rec, http.StatusBadGateway, errors.New("gemini api error: quota"))
	b := decode(t, rec)
	if b.Error.Code != "common.upstream_error" || b.Message != "gemini api error: quota" {
		t.Fatalf("got %+v / %q", b.Error, b.Message)
	}
}

func TestFailUsesCatalogStatus(t *testing.T) {
	rec := recorder()
	Fail(rec, fmt.Errorf("register: %w", apperr.EmailExists))
	if rec.Code != http.StatusConflict || decode(t, rec).Error.Code != "auth.email_exists" {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
}

func TestFailHidesInternalDetails(t *testing.T) {
	rec := recorder()
	Fail(rec, errors.New("pq: column x does not exist"))
	b := decode(t, rec)
	if rec.Code != 500 || b.Message != "Internal server error" || b.Error.Code != "common.internal" {
		t.Fatalf("got %d %+v", rec.Code, b)
	}
}
