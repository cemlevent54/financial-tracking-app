package creditcards

import (
	"encoding/json"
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

const dateLayout = "2006-01-02"

type creditCardReq struct {
	Name         string  `json:"name"`
	BankName     *string `json:"bank_name"`
	StatementDay *int16  `json:"statement_day"`
	DueDay       *int16  `json:"due_day"`
}

// List godoc
// @Summary      Kredi kartlarını listele
// @Tags         credit-cards
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /credit-cards [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(w, list, "Credit cards fetched")
}

// Create godoc
// @Summary      Kredi kartı oluştur
// @Tags         credit-cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body creditCardReq true "Kart bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /credit-cards [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req creditCardReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	c, err := h.svc.Create(r.Context(), userID, req.Name, req.BankName, req.StatementDay, req.DueDay)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidDay:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, c, "Credit card created")
}

// Get godoc
// @Summary      Kredi kartı getir
// @Tags         credit-cards
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}

	c, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrCreditCardNotFound {
			response.Error(w, http.StatusNotFound, "Credit card not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, c, "Credit card fetched")
}

// Update godoc
// @Summary      Kredi kartı güncelle
// @Tags         credit-cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Param        body body creditCardReq true "Kart bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}

	var req creditCardReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	c, err := h.svc.Update(r.Context(), id, userID, req.Name, req.BankName, req.StatementDay, req.DueDay)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidDay:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrCreditCardNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(w, c, "Credit card updated")
}

// Delete godoc
// @Summary      Kredi kartı sil (soft delete)
// @Tags         credit-cards
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrCreditCardNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, nil, "Credit card deleted")
}

type balanceReq struct {
	Balance      float64 `json:"balance"`
	Currency     string  `json:"currency"`
	SnapshotDate string  `json:"snapshot_date"`
	DueDate      *string `json:"due_date"`
	Status       string  `json:"status"`
	Note         *string `json:"note"`
}

// ListBalances godoc
// @Summary      Kart ekstre/bakiye geçmişi
// @Tags         credit-cards
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id}/balances [get]
func (h *Handler) ListBalances(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	cardID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}

	list, err := h.svc.ListBalances(r.Context(), cardID, userID)
	if err != nil {
		if err == ErrCreditCardNotFound {
			response.Error(w, http.StatusNotFound, "Credit card not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, list, "Balances fetched")
}

// CreateBalance godoc
// @Summary      Yeni ekstre/bakiye girişi ekle
// @Tags         credit-cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Param        body body balanceReq true "Ekstre bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id}/balances [post]
func (h *Handler) CreateBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	cardID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}

	var req balanceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var snapshotDate time.Time
	if req.SnapshotDate != "" {
		snapshotDate, err = time.Parse(dateLayout, req.SnapshotDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid snapshot_date, expected YYYY-MM-DD")
			return
		}
	} else {
		snapshotDate = time.Now()
	}

	var dueDate *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		d, derr := time.Parse(dateLayout, *req.DueDate)
		if derr != nil {
			response.Error(w, http.StatusBadRequest, "Invalid due_date, expected YYYY-MM-DD")
			return
		}
		dueDate = &d
	}

	b, err := h.svc.AddBalance(r.Context(), cardID, userID, req.Balance, req.Currency, snapshotDate, dueDate, req.Status, req.Note)
	if err != nil {
		switch err {
		case ErrInvalidCurrency, ErrInvalidStatus:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrCreditCardNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, b, "Balance recorded")
}

type balanceStatusReq struct {
	Status string `json:"status"`
}

// UpdateBalanceStatus godoc
// @Summary      Ekstre ödeme durumunu güncelle (pending/paid)
// @Tags         credit-cards
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kart ID"
// @Param        balanceId path string true "Ekstre/bakiye ID"
// @Param        body body balanceStatusReq true "Durum"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /credit-cards/{id}/balances/{balanceId}/status [patch]
func (h *Handler) UpdateBalanceStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	cardID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid credit card id")
		return
	}
	balanceID, err := uuid.Parse(chi.URLParam(r, "balanceId"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid balance id")
		return
	}

	var req balanceStatusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	b, err := h.svc.UpdateBalanceStatus(r.Context(), cardID, balanceID, userID, req.Status)
	if err != nil {
		switch err {
		case ErrInvalidStatus:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrCreditCardNotFound, ErrCreditCardBalanceNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(w, b, "Balance status updated")
}
