package goals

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

type goalReq struct {
	Name          string   `json:"name"`
	TargetAmount  float64  `json:"target_amount"`
	CurrentAmount *float64 `json:"current_amount"` // sadece tracking_mode=manual
	TrackingMode  string   `json:"tracking_mode"`  // manual | net_worth | portfolio | cash
	Currency      string   `json:"currency"`
	TargetDate    *string  `json:"target_date"` // YYYY-MM-DD
	Note          *string  `json:"note"`
}

var errInvalidTargetDate = apperr.InvalidDate.Field("target_date")

func (req goalReq) toInput() (Input, error) {
	in := Input{
		Name:          req.Name,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		TrackingMode:  req.TrackingMode,
		Currency:      req.Currency,
		Note:          req.Note,
	}
	if req.TargetDate != nil && *req.TargetDate != "" {
		d, err := time.Parse(dateLayout, *req.TargetDate)
		if err != nil {
			return in, errInvalidTargetDate
		}
		in.TargetDate = &d
	}
	return in, nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNameRequired), errors.Is(err, ErrInvalidTarget), errors.Is(err, ErrInvalidCurrent),
		errors.Is(err, ErrInvalidCurrency), errors.Is(err, ErrInvalidTrackingMode), errors.Is(err, ErrCurrentAmountRequired):
		response.Error(w, http.StatusBadRequest, err)
	case errors.Is(err, ErrGoalNotFound):
		response.Error(w, http.StatusNotFound, err)
	default:
		response.Fail(w, err)
	}
}

func (h *Handler) decode(w http.ResponseWriter, r *http.Request) (Input, bool) {
	var req goalReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return Input{}, false
	}
	in, err := req.toInput()
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return Input{}, false
	}
	return in, true
}

// List godoc
// @Summary      Finansal hedefleri ilerlemeleriyle listele
// @Tags         financial-goals
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /financial-goals [get]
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
	response.OK(w, list, "Financial goals fetched")
}

// Create godoc
// @Summary      Finansal hedef oluştur
// @Tags         financial-goals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body goalReq true "Hedef bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /financial-goals [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	in, ok := h.decode(w, r)
	if !ok {
		return
	}
	g, err := h.svc.Create(r.Context(), userID, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.Created(w, g, "Financial goal created")
}

// Get godoc
// @Summary      Finansal hedef getir
// @Tags         financial-goals
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hedef ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /financial-goals/{id} [get]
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
	g, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, g, "Financial goal fetched")
}

// Update godoc
// @Summary      Finansal hedef güncelle
// @Tags         financial-goals
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hedef ID"
// @Param        body body goalReq true "Hedef bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /financial-goals/{id} [put]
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
	in, ok := h.decode(w, r)
	if !ok {
		return
	}
	g, err := h.svc.Update(r.Context(), id, userID, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response.OK(w, g, "Financial goal updated")
}

// Delete godoc
// @Summary      Finansal hedef sil (soft delete)
// @Tags         financial-goals
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Hedef ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /financial-goals/{id} [delete]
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
	response.OK(w, nil, "Financial goal deleted")
}
