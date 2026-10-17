package pricealerts

import (
	"encoding/json"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"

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

type priceAlertReq struct {
	InstrumentCode string  `json:"instrument_code"`
	InstrumentType string  `json:"instrument_type"` // hisse | fon | doviz | altin
	Direction      string  `json:"direction"`       // above | below
	Threshold      float64 `json:"threshold"`
}

// List godoc
// @Summary      Fiyat alarmlarını listele
// @Tags         price-alerts
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /price-alerts [get]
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
	response.OK(w, list, "Price alerts fetched")
}

// Create godoc
// @Summary      Fiyat-eşik alarmı oluştur (Telegram ile bildirilir)
// @Tags         price-alerts
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body priceAlertReq true "Alarm"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /price-alerts [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	var req priceAlertReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	a, err := h.svc.Create(r.Context(), userID, req.InstrumentCode, req.InstrumentType, req.Direction, req.Threshold)
	if err != nil {
		switch {
		case errors.Is(err, ErrCodeRequired), errors.Is(err, ErrInvalidType),
			errors.Is(err, ErrInvalidDirection), errors.Is(err, ErrInvalidThreshold):
			response.Error(w, http.StatusBadRequest, err)
		default:
			response.Fail(w, err)
		}
		return
	}
	response.Created(w, a, "Price alert created")
}

// Delete godoc
// @Summary      Fiyat alarmını sil
// @Tags         price-alerts
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Alarm ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /price-alerts/{id} [delete]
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
		if errors.Is(err, ErrAlertNotFound) {
			response.Error(w, http.StatusNotFound, err)
			return
		}
		response.Fail(w, err)
		return
	}
	response.OK(w, nil, "Price alert deleted")
}
