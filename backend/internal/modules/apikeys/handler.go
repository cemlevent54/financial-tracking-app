package apikeys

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

func parseExpiresAt(raw *string) (*time.Time, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, *raw)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

type apiKeyCreateReq struct {
	Name      string  `json:"name"`
	ExpiresAt *string `json:"expires_at"`
}

type apiKeyUpdateReq struct {
	Name      string  `json:"name"`
	IsActive  bool    `json:"is_active"`
	ExpiresAt *string `json:"expires_at"`
}

// List godoc
// @Summary      API anahtarlarını listele
// @Tags         api-keys
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /api-keys [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, list, "API keys fetched")
}

// Create godoc
// @Summary      Yeni API anahtarı oluştur
// @Tags         api-keys
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body apiKeyCreateReq true "API anahtarı bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /api-keys [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req apiKeyCreateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	expiresAt, err := parseExpiresAt(req.ExpiresAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid expires_at, expected RFC3339")
		return
	}

	k, raw, err := h.svc.Create(r.Context(), userID, req.Name, expiresAt)
	if err != nil {
		if err == ErrNameRequired {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.Created(w, map[string]any{
		"api_key": k,
		"raw_key": raw,
	}, "API key created — store it now, it will not be shown again")
}

// Update godoc
// @Summary      API anahtarını güncelle
// @Tags         api-keys
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "API anahtarı ID"
// @Param        body body apiKeyUpdateReq true "API anahtarı bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /api-keys/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid api key id")
		return
	}

	var req apiKeyUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	expiresAt, err := parseExpiresAt(req.ExpiresAt)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid expires_at, expected RFC3339")
		return
	}

	k, err := h.svc.Update(r.Context(), id, userID, req.Name, req.IsActive, expiresAt)
	if err != nil {
		switch err {
		case ErrNameRequired:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrAPIKeyNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}

	response.OK(w, k, "API key updated")
}

// Regenerate godoc
// @Summary      API anahtarını yenile
// @Tags         api-keys
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "API anahtarı ID"
// @Success      201 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /api-keys/{id}/regenerate [post]
func (h *Handler) Regenerate(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid api key id")
		return
	}

	k, raw, err := h.svc.Regenerate(r.Context(), id, userID)
	if err != nil {
		if err == ErrAPIKeyNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.Created(w, map[string]any{
		"api_key": k,
		"raw_key": raw,
	}, "API key regenerated — store it now, it will not be shown again")
}

// Delete godoc
// @Summary      API anahtarını iptal et
// @Tags         api-keys
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "API anahtarı ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /api-keys/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid api key id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrAPIKeyNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, nil, "API key revoked")
}

// LLMHandler serves the user's own LLM provider keys (AI Portföy Yorumcusu).
type LLMHandler struct {
	svc LLMKeyService
}

func NewLLMHandler(svc LLMKeyService) *LLMHandler {
	return &LLMHandler{svc: svc}
}

type llmKeyReq struct {
	APIKey string  `json:"api_key"`
	Model  *string `json:"model"` // boşsa sağlayıcının varsayılan modeli
}

// ListLLM godoc
// @Summary      LLM sağlayıcı anahtarlarını listele (yalnızca son 4 karakter)
// @Tags         api-keys
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /api-keys/llm [get]
func (h *LLMHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	list, err := h.svc.List(r.Context(), userID)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, list, "LLM keys fetched")
}

// SetLLM godoc
// @Summary      LLM sağlayıcı anahtarını kaydet/değiştir (claude | gemini)
// @Tags         api-keys
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        provider path string true "claude veya gemini"
// @Param        body body llmKeyReq true "Anahtar"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /api-keys/llm/{provider} [put]
func (h *LLMHandler) Set(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	var req llmKeyReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	k, err := h.svc.Set(r.Context(), userID, chi.URLParam(r, "provider"), req.APIKey, req.Model)
	if err != nil {
		if err == ErrInvalidProvider || err == ErrLLMKeyRequired {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}
	response.OK(w, k, "LLM key saved")
}

// DeleteLLM godoc
// @Summary      LLM sağlayıcı anahtarını sil
// @Tags         api-keys
// @Produce      json
// @Security     BearerAuth
// @Param        provider path string true "claude veya gemini"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /api-keys/llm/{provider} [delete]
func (h *LLMHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if err := h.svc.Delete(r.Context(), userID, chi.URLParam(r, "provider")); err != nil {
		switch err {
		case ErrInvalidProvider:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrLLMKeyNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.InternalError(w, err)
		}
		return
	}
	response.OK(w, nil, "LLM key deleted")
}
