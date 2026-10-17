package auditlogs

import (
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"time"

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

const auditDateLayout = "2006-01-02"

// List godoc
// @Summary      Audit loglarını listele
// @Tags         audit-logs
// @Produce      json
// @Security     BearerAuth
// @Param        actor_type query string false "user, api_key veya system"
// @Param        api_key_id query string false "API anahtarı ID"
// @Param        from query string false "YYYY-MM-DD"
// @Param        to query string false "YYYY-MM-DD"
// @Param        endpoint query string false "Endpoint alt dizesi"
// @Success      200 {object} response.APIResponse
// @Router       /audit-logs [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	q := r.URL.Query()
	filter := ListFilter{
		ActorType: q.Get("actor_type"),
		Endpoint:  q.Get("endpoint"),
	}

	if raw := q.Get("api_key_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidID.Field("api_key_id"))
			return
		}
		filter.APIKeyID = &id
	}

	if raw := q.Get("from"); raw != "" {
		t, err := time.Parse(auditDateLayout, raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("from"))
			return
		}
		filter.From = &t
	}

	if raw := q.Get("to"); raw != "" {
		t, err := time.Parse(auditDateLayout, raw)
		if err != nil {
			response.Error(w, http.StatusBadRequest, apperr.InvalidDate.Field("to"))
			return
		}
		filter.To = &t
	}

	list, err := h.svc.List(r.Context(), userID, filter)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, list, "Audit logs fetched")
}
