package recurringrules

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

type recurringRuleReq struct {
	Type       string  `json:"type"`
	CategoryID string  `json:"category_id"`
	AccountID  *string `json:"account_id"`
	Amount     float64 `json:"amount"`
	Currency   string  `json:"currency"`
	Frequency  string  `json:"frequency"`
	DayOfMonth int16   `json:"day_of_month"`
	StartDate  string  `json:"start_date"`
	EndDate    *string `json:"end_date"`
	Note       *string `json:"note"`
}

func parseRecurringRuleReq(req recurringRuleReq) (categoryID uuid.UUID, accountID *uuid.UUID, startDate time.Time, endDate *time.Time, err error) {
	categoryID, err = uuid.Parse(req.CategoryID)
	if err != nil {
		return uuid.UUID{}, nil, time.Time{}, nil, errors.New("invalid category_id")
	}
	if req.AccountID != nil && *req.AccountID != "" {
		id, aerr := uuid.Parse(*req.AccountID)
		if aerr != nil {
			return uuid.UUID{}, nil, time.Time{}, nil, errors.New("invalid account_id")
		}
		accountID = &id
	}
	if req.StartDate == "" {
		return uuid.UUID{}, nil, time.Time{}, nil, errors.New("start_date is required")
	}
	startDate, err = time.Parse(dateLayout, req.StartDate)
	if err != nil {
		return uuid.UUID{}, nil, time.Time{}, nil, errors.New("invalid start_date, expected YYYY-MM-DD")
	}
	if req.EndDate != nil && *req.EndDate != "" {
		ed, eerr := time.Parse(dateLayout, *req.EndDate)
		if eerr != nil {
			return uuid.UUID{}, nil, time.Time{}, nil, errors.New("invalid end_date, expected YYYY-MM-DD")
		}
		endDate = &ed
	}
	return categoryID, accountID, startDate, endDate, nil
}

// List godoc
// @Summary      Tekrarlayan kuralları listele
// @Tags         recurring-rules
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /recurring-rules [get]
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
	response.OK(w, list, "Recurring rules fetched")
}

// Create godoc
// @Summary      Tekrarlayan kural oluştur
// @Tags         recurring-rules
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body recurringRuleReq true "Kural bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /recurring-rules [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req recurringRuleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	categoryID, accountID, startDate, endDate, err := parseRecurringRuleReq(req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	rr, err := h.svc.Create(r.Context(), userID, CreateInput{
		Type:       req.Type,
		CategoryID: categoryID,
		AccountID:  accountID,
		Amount:     req.Amount,
		Currency:   req.Currency,
		Frequency:  req.Frequency,
		DayOfMonth: req.DayOfMonth,
		StartDate:  startDate,
		EndDate:    endDate,
		Note:       req.Note,
	})
	if err != nil {
		switch err {
		case ErrInvalidType, ErrInvalidCurrency, ErrInvalidFrequency, ErrInvalidDayOfMonth, ErrInvalidAmount, ErrCategoryRequired, ErrStartDateRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, rr, "Recurring rule created")
}

// Get godoc
// @Summary      Tekrarlayan kural getir
// @Tags         recurring-rules
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kural ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /recurring-rules/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid recurring rule id")
		return
	}

	rr, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrRecurringRuleNotFound {
			response.Error(w, http.StatusNotFound, "Recurring rule not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, rr, "Recurring rule fetched")
}

// Update godoc
// @Summary      Tekrarlayan kural güncelle
// @Tags         recurring-rules
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kural ID"
// @Param        body body recurringRuleReq true "Kural bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /recurring-rules/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid recurring rule id")
		return
	}

	var req recurringRuleReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	categoryID, accountID, startDate, endDate, err := parseRecurringRuleReq(req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	rr, err := h.svc.Update(r.Context(), id, userID, UpdateInput{
		Type:       req.Type,
		CategoryID: categoryID,
		AccountID:  accountID,
		Amount:     req.Amount,
		Currency:   req.Currency,
		Frequency:  req.Frequency,
		DayOfMonth: req.DayOfMonth,
		StartDate:  startDate,
		EndDate:    endDate,
		Note:       req.Note,
	})
	if err != nil {
		switch err {
		case ErrInvalidType, ErrInvalidCurrency, ErrInvalidFrequency, ErrInvalidDayOfMonth, ErrInvalidAmount, ErrCategoryRequired, ErrStartDateRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrRecurringRuleNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(w, rr, "Recurring rule updated")
}

// Delete godoc
// @Summary      Tekrarlayan kural sil (soft delete)
// @Tags         recurring-rules
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kural ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /recurring-rules/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid recurring rule id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrRecurringRuleNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, nil, "Recurring rule deleted")
}
