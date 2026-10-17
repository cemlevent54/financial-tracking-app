package calendar

import (
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"strconv"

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

// Get godoc
// @Summary      Aylık takvim görünümü
// @Tags         calendar
// @Produce      json
// @Security     BearerAuth
// @Param        year query int true "ör. 2026"
// @Param        month query int true "1-12"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /calendar [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	q := r.URL.Query()
	year, err := strconv.Atoi(q.Get("year"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidValue.Field("year"))
		return
	}
	month, err := strconv.Atoi(q.Get("month"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidValue.Field("month"))
		return
	}

	days, err := h.svc.Build(r.Context(), userID, year, month)
	if err != nil {
		if err == ErrInvalidMonth {
			response.Error(w, http.StatusBadRequest, err)
			return
		}
		response.Fail(w, err)
		return
	}

	response.OK(w, days, "Calendar fetched")
}
