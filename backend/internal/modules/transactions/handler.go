package transactions

import (
	"encoding/json"
	"errors"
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

type transactionReq struct {
	Type string `json:"type"`
	// TransferDirection: 'out' (varsayılan, kasadan çıkış) veya 'in' (kasaya giriş); sadece type='transfer' için.
	TransferDirection string  `json:"transfer_direction"`
	CategoryID        string  `json:"category_id"`
	AccountID         *string `json:"account_id"`
	Amount            float64 `json:"amount"`
	Currency          string  `json:"currency"`
	TransactionDate   string  `json:"transaction_date"`
	Status            string  `json:"status"`
	Note              *string `json:"note"`
}

func parseTransactionReq(req transactionReq) (categoryID uuid.UUID, accountID *uuid.UUID, txDate time.Time, err error) {
	categoryID, err = uuid.Parse(req.CategoryID)
	if err != nil {
		return uuid.UUID{}, nil, time.Time{}, errors.New("invalid category_id")
	}
	if req.AccountID != nil && *req.AccountID != "" {
		id, aerr := uuid.Parse(*req.AccountID)
		if aerr != nil {
			return uuid.UUID{}, nil, time.Time{}, errors.New("invalid account_id")
		}
		accountID = &id
	}
	if req.TransactionDate != "" {
		txDate, err = time.Parse(dateLayout, req.TransactionDate)
		if err != nil {
			return uuid.UUID{}, nil, time.Time{}, errors.New("invalid transaction_date, expected YYYY-MM-DD")
		}
	} else {
		txDate = time.Now()
	}
	return categoryID, accountID, txDate, nil
}

// List godoc
// @Summary      İşlemleri listele
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        type query string false "income, expense veya transfer"
// @Param        category_id query string false "Kategori ID"
// @Param        status query string false "pending veya paid"
// @Param        from query string false "YYYY-MM-DD"
// @Param        to query string false "YYYY-MM-DD"
// @Success      200 {object} response.APIResponse
// @Router       /transactions [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	q := r.URL.Query()
	filter := ListFilter{
		Type:   q.Get("type"),
		Status: q.Get("status"),
	}
	if catStr := q.Get("category_id"); catStr != "" {
		catID, err := uuid.Parse(catStr)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid category_id")
			return
		}
		filter.CategoryID = &catID
	}
	if fromStr := q.Get("from"); fromStr != "" {
		from, err := time.Parse(dateLayout, fromStr)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid from date, expected YYYY-MM-DD")
			return
		}
		filter.From = &from
	}
	if toStr := q.Get("to"); toStr != "" {
		to, err := time.Parse(dateLayout, toStr)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "Invalid to date, expected YYYY-MM-DD")
			return
		}
		filter.To = &to
	}

	list, err := h.svc.List(r.Context(), userID, filter)
	if err != nil {
		if err == ErrInvalidType || err == ErrInvalidStatus {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, list, "Transactions fetched")
}

// Create godoc
// @Summary      İşlem oluştur
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body transactionReq true "İşlem bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /transactions [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req transactionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	categoryID, accountID, txDate, err := parseTransactionReq(req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.svc.Create(r.Context(), userID, CreateInput{
		Type:              req.Type,
		TransferDirection: req.TransferDirection,
		CategoryID:        categoryID,
		AccountID:         accountID,
		Amount:            req.Amount,
		Currency:          req.Currency,
		TransactionDate:   txDate,
		Status:            req.Status,
		Note:              req.Note,
	})
	if err != nil {
		switch err {
		case ErrInvalidType, ErrInvalidStatus, ErrInvalidCurrency, ErrInvalidAmount, ErrCategoryRequired, ErrInvalidTransferDirection:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.Created(w, t, "Transaction created")
}

// Get godoc
// @Summary      İşlem getir
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "İşlem ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /transactions/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid transaction id")
		return
	}

	t, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrTransactionNotFound {
			response.Error(w, http.StatusNotFound, "Transaction not found")
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, t, "Transaction fetched")
}

// Update godoc
// @Summary      İşlem güncelle
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "İşlem ID"
// @Param        body body transactionReq true "İşlem bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /transactions/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid transaction id")
		return
	}

	var req transactionReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	categoryID, accountID, txDate, err := parseTransactionReq(req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	t, err := h.svc.Update(r.Context(), id, userID, UpdateInput{
		Type:              req.Type,
		TransferDirection: req.TransferDirection,
		CategoryID:        categoryID,
		AccountID:         accountID,
		Amount:            req.Amount,
		Currency:          req.Currency,
		TransactionDate:   txDate,
		Status:            req.Status,
		Note:              req.Note,
	})
	if err != nil {
		switch err {
		case ErrInvalidType, ErrInvalidStatus, ErrInvalidCurrency, ErrInvalidAmount, ErrCategoryRequired, ErrInvalidTransferDirection:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrTransactionNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, t, "Transaction updated")
}

type statusReq struct {
	Status string `json:"status"`
}

// UpdateStatus godoc
// @Summary      İşlem durumunu güncelle (pending/paid)
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "İşlem ID"
// @Param        body body statusReq true "Durum"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /transactions/{id}/status [patch]
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid transaction id")
		return
	}

	var req statusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	t, err := h.svc.UpdateStatus(r.Context(), id, userID, req.Status)
	if err != nil {
		switch err {
		case ErrInvalidStatus:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrTransactionNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, t, "Transaction status updated")
}

// Delete godoc
// @Summary      İşlem sil
// @Tags         transactions
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "İşlem ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /transactions/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid transaction id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrTransactionNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, nil, "Transaction deleted")
}
