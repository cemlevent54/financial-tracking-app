package aiinsights

import (
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"log"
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

// List godoc
// @Summary      AI portföy yorumlarını listele (son 12)
// @Tags         ai-insights
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /ai-insights [get]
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
	response.OK(w, list, "AI insights fetched")
}

// Generate godoc
// @Summary      Son 30 gün için AI portföy yorumu üret (kullanıcının LLM anahtarıyla)
// @Tags         ai-insights
// @Produce      json
// @Security     BearerAuth
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      429 {object} response.APIResponse
// @Failure      502 {object} response.APIResponse
// @Router       /ai-insights/generate [post]
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	now := time.Now().UTC()
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, 1)
	from := to.AddDate(0, 0, -30)

	insight, err := h.svc.Generate(r.Context(), userID, from, to, true)
	if err != nil {
		switch {
		case errors.Is(err, ErrNoLLMKey):
			response.Error(w, http.StatusBadRequest, err)
		case errors.Is(err, ErrTooSoon):
			response.Error(w, http.StatusTooManyRequests, err)
		case errors.Is(err, ErrRefused):
			response.Error(w, http.StatusBadGateway, err)
		default:
			// LLM sağlayıcı hataları (geçersiz anahtar, kota vb.) kullanıcıya gösterilir.
			log.Printf("ai_insights: generate failed: %v", err)
			response.Error(w, http.StatusBadGateway, ErrGenerationFailed.With("reason", err.Error()))
		}
		return
	}
	response.Created(w, insight, "AI insight generated")
}
