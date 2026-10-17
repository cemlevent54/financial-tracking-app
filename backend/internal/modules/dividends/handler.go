package dividends

import (
	"encoding/json"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

func userIDFromContext(r *http.Request) (uuid.UUID, bool) {
	idStr, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		return uuid.UUID{}, false
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.UUID{}, false
	}
	return id, true
}

type dividendReq struct {
	InvestmentID string   `json:"investment_id"`
	Amount       float64  `json:"amount"`    // alınan toplam tutar
	PerShare     *float64 `json:"per_share"` // opsiyonel
	Currency     string   `json:"currency"`  // boşsa yatırımın para birimi
	PaymentDate  string   `json:"payment_date"`
	ExDate       *string  `json:"ex_date"`
	Note         *string  `json:"note"`
	// AccountID (opsiyonel): verilirse ödeme bu nakit hesaba gelir olarak da yazılır.
	AccountID *string `json:"account_id"`
}

type recordCashReq struct {
	AccountID string `json:"account_id"`
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidAmount), errors.Is(err, ErrInvalidPerShare),
		errors.Is(err, ErrInvalidCurrency), errors.Is(err, ErrPaymentDateRequired):
		response.Error(w, http.StatusBadRequest, err)
	case errors.Is(err, ErrAlreadyRecorded):
		response.Error(w, http.StatusConflict, err)
	case errors.Is(err, ErrInvestmentNotFound), errors.Is(err, ErrDividendNotFound), errors.Is(err, ErrAccountNotFound):
		response.Error(w, http.StatusNotFound, err)
	default:
		response.Fail(w, err)
	}
}

func parseOptionalDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// List godoc
// @Summary      Temettü ödemelerini listele
// @Tags         dividends
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "Başlangıç (YYYY-MM-DD, dahil)"
// @Param        to query string false "Bitiş (YYYY-MM-DD, hariç)"
// @Success      200 {object} response.APIResponse
// @Router       /dividends [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	from, err := parseOptionalDate(r.URL.Query().Get("from"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("from"))
		return
	}
	to, err := parseOptionalDate(r.URL.Query().Get("to"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("to"))
		return
	}
	list, err := h.svc.List(r.Context(), userID, from, to)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, list, "Dividends fetched")
}

// Create godoc
// @Summary      Manuel temettü kaydı ekle (ör. BIST hisseleri)
// @Tags         dividends
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body dividendReq true "Temettü"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /dividends [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	var req dividendReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	invID, err := uuid.Parse(req.InvestmentID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("investment_id"))
		return
	}
	payDate, err := time.Parse(dateLayout, req.PaymentDate)
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("payment_date"))
		return
	}
	var exDate *time.Time
	if req.ExDate != nil {
		if exDate, err = parseOptionalDate(*req.ExDate); err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("ex_date"))
			return
		}
	}
	var accountID *uuid.UUID
	if req.AccountID != nil && *req.AccountID != "" {
		id, err := uuid.Parse(*req.AccountID)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("account_id"))
			return
		}
		accountID = &id
	}
	d, err := h.svc.CreateManual(r.Context(), userID, ManualInput{
		InvestmentID: invID,
		Amount:       req.Amount,
		PerShare:     req.PerShare,
		Currency:     req.Currency,
		PaymentDate:  payDate,
		ExDate:       exDate,
		Note:         req.Note,
		AccountID:    accountID,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	response.Created(w, d, "Dividend created")
}

// Delete godoc
// @Summary      Temettü kaydını sil
// @Tags         dividends
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Temettü ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /dividends/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("id"))
		return
	}
	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		writeError(w, err)
		return
	}
	response.OK(w, nil, "Dividend deleted")
}

// RecordCash godoc
// @Summary      Temettüyü nakit hesaba gelir olarak yansıt
// @Description  "Temettü" kategorisinde gelir işlemi oluşturur (yoksa kategori açılır) ve temettüye bağlar. Ödeme tarihi gelecekteyse işlem "bekliyor" olarak yazılır.
// @Tags         dividends
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Temettü ID"
// @Param        body body recordCashReq true "Hesap"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Failure      409 {object} response.APIResponse
// @Router       /dividends/{id}/record-cash [post]
func (h *Handler) RecordCash(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("id"))
		return
	}
	var req recordCashReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	accountID, err := uuid.Parse(req.AccountID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("account_id"))
		return
	}
	d, err := h.svc.RecordCash(r.Context(), id, userID, accountID)
	if err != nil {
		writeError(w, err)
		return
	}
	response.OK(w, d, "Dividend recorded in cash account")
}

// SyncUS godoc
// @Summary      ABD hisseleri için temettüleri Finnhub'dan şimdi çek
// @Tags         dividends
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /dividends/sync [post]
func (h *Handler) SyncUS(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	n, err := h.svc.SyncUS(r.Context(), &userID)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, map[string]int{"inserted": n}, "Dividends synced")
}
