package dashboard

import (
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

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

func parseRange(r *http.Request) (from, to time.Time, err error) {
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	now := time.Now()

	if fromStr != "" {
		from, err = time.Parse(dateLayout, fromStr)
		if err != nil {
			return from, to, err
		}
	} else {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	}

	if toStr != "" {
		to, err = time.Parse(dateLayout, toStr)
		if err != nil {
			return from, to, err
		}
		to = to.AddDate(0, 0, 1)
	} else {
		to = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	}

	return from, to, nil
}

// Summary godoc
// @Summary      Özet verisi (tarih aralığı destekli)
// @Tags         dashboard
// @Produce      json
// @Security     BearerAuth
// @Param        from query string false "YYYY-MM-DD (varsayılan: bu ayın 1'i)"
// @Param        to query string false "YYYY-MM-DD (varsayılan: bugün)"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /dashboard/summary [get]
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	from, to, err := parseRange(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid from/to, expected YYYY-MM-DD")
		return
	}

	s, err := h.svc.Summary(r.Context(), userID, from, to)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, s, "Dashboard summary fetched")
}
