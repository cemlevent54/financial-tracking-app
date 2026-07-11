package accounts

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

type accountReq struct {
	Name        string `json:"name"`
	AccountType string `json:"account_type"`
	Currency    string `json:"currency"`
}

// List godoc
// @Summary      Hesapları listele
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /accounts [get]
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
	response.OK(w, list, "Accounts fetched")
}

// Create godoc
// @Summary      Hesap oluştur
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body accountReq true "Hesap bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /accounts [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req accountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	a, err := h.svc.Create(r.Context(), userID, req.Name, req.AccountType, req.Currency)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidCurrency, ErrInvalidAccountType:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, a, "Account created")
}

// Get godoc
// @Summary      Hesap getir
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hesap ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /accounts/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid account id")
		return
	}

	a, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrAccountNotFound {
			response.Error(w, http.StatusNotFound, "Account not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, a, "Account fetched")
}

// Update godoc
// @Summary      Hesap güncelle
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hesap ID"
// @Param        body body accountReq true "Hesap bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /accounts/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid account id")
		return
	}

	var req accountReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	a, err := h.svc.Update(r.Context(), id, userID, req.Name, req.AccountType, req.Currency)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidCurrency, ErrInvalidAccountType:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrAccountNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(w, a, "Account updated")
}

// Delete godoc
// @Summary      Hesap sil (soft delete)
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hesap ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /accounts/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid account id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrAccountNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, nil, "Account deleted")
}

type balanceReq struct {
	Balance     float64 `json:"balance"`
	Currency    string  `json:"currency"`
	BalanceDate string  `json:"balance_date"`
	Note        *string `json:"note"`
}

// ListBalances godoc
// @Summary      Hesap bakiye geçmişi
// @Tags         accounts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hesap ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /accounts/{id}/balances [get]
func (h *Handler) ListBalances(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	accountID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid account id")
		return
	}

	list, err := h.svc.ListBalances(r.Context(), accountID, userID)
	if err != nil {
		if err == ErrAccountNotFound {
			response.Error(w, http.StatusNotFound, "Account not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, list, "Balances fetched")
}

// CreateBalance godoc
// @Summary      Yeni bakiye girişi ekle
// @Tags         accounts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hesap ID"
// @Param        body body balanceReq true "Bakiye bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /accounts/{id}/balances [post]
func (h *Handler) CreateBalance(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	accountID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid account id")
		return
	}

	var req balanceReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	var balanceDate time.Time
	if req.BalanceDate != "" {
		balanceDate, err = time.Parse("2006-01-02", req.BalanceDate)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid balance_date, expected YYYY-MM-DD")
			return
		}
	} else {
		balanceDate = time.Now()
	}

	b, err := h.svc.AddBalance(r.Context(), accountID, userID, req.Balance, req.Currency, balanceDate, req.Note)
	if err != nil {
		switch err {
		case ErrInvalidCurrency:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrAccountNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, b, "Balance recorded")
}
