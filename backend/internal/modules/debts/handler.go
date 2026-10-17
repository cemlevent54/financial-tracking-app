package debts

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

const dateLayout = "2006-01-02"

type debtReq struct {
	Name     string  `json:"name"`
	DebtType string  `json:"debt_type"` // loan | personal
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
	Lender   *string `json:"lender"`
	DueDate  *string `json:"due_date"` // YYYY-MM-DD
	Note     *string `json:"note"`
}

var errInvalidDueDate = apperr.InvalidDate.Field("due_date")

func (req debtReq) toInput() (Input, error) {
	in := Input{
		Name:     req.Name,
		DebtType: req.DebtType,
		Balance:  req.Balance,
		Currency: req.Currency,
		Lender:   req.Lender,
		Note:     req.Note,
	}
	if req.DueDate != nil && *req.DueDate != "" {
		d, err := time.Parse(dateLayout, *req.DueDate)
		if err != nil {
			return in, errInvalidDueDate
		}
		in.DueDate = &d
	}
	return in, nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNameRequired), errors.Is(err, ErrInvalidType),
		errors.Is(err, ErrInvalidCurrency), errors.Is(err, ErrInvalidBalance):
		response.Error(w, http.StatusBadRequest, err)
	case errors.Is(err, ErrDebtNotFound):
		response.Error(w, http.StatusNotFound, err)
	default:
		response.Fail(w, err)
	}
}

// List godoc
// @Summary      Genel borçları listele (kredi/kişisel borç)
// @Tags         debts
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /debts [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, list, "Debts fetched")
}

// Create godoc
// @Summary      Genel borç oluştur
// @Tags         debts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body debtReq true "Borç bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /debts [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	var req debtReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	in, err := req.toInput()
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}
	d, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Created(w, d, "Debt created")
}

// Get godoc
// @Summary      Genel borç getir
// @Tags         debts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Borç ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /debts/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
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
	d, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, d, "Debt fetched")
}

// Update godoc
// @Summary      Genel borç güncelle (kalan bakiye dahil)
// @Tags         debts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Borç ID"
// @Param        body body debtReq true "Borç bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /debts/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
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
	var req debtReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	in, err := req.toInput()
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}
	d, err := h.svc.Update(r.Context(), id, userID, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, d, "Debt updated")
}

// Delete godoc
// @Summary      Genel borç sil (soft delete)
// @Tags         debts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Borç ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /debts/{id} [delete]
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
		writeServiceError(w, err)
		return
	}
	response.OK(w, nil, "Debt deleted")
}
