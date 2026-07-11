package categories

import (
	"encoding/json"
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

type categoryReq struct {
	Name     string  `json:"name"`
	Type     string  `json:"type"`
	ColorHex string  `json:"color_hex"`
	Icon     *string `json:"icon"`
}

// List godoc
// @Summary      Kategorileri listele
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        type query string false "income veya expense"
// @Success      200 {object} response.APIResponse
// @Router       /categories [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	categoryType := r.URL.Query().Get("type")
	list, err := h.svc.List(r.Context(), userID, categoryType)
	if err != nil {
		if err == ErrInvalidType {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, list, "Categories fetched")
}

// Create godoc
// @Summary      Kategori oluştur
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body categoryReq true "Kategori bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /categories [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req categoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	c, err := h.svc.Create(r.Context(), userID, req.Name, req.Type, req.ColorHex, req.Icon)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidType:
			response.Error(w, http.StatusBadRequest, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.Created(w, c, "Category created")
}

// Get godoc
// @Summary      Kategori getir
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kategori ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /categories/{id} [get]
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category id")
		return
	}

	c, err := h.svc.Get(r.Context(), id, userID)
	if err != nil {
		if err == ErrCategoryNotFound {
			response.Error(w, http.StatusNotFound, "Category not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, c, "Category fetched")
}

// Update godoc
// @Summary      Kategori güncelle
// @Tags         categories
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kategori ID"
// @Param        body body categoryReq true "Kategori bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /categories/{id} [put]
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category id")
		return
	}

	var req categoryReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	c, err := h.svc.Update(r.Context(), id, userID, req.Name, req.Type, req.ColorHex, req.Icon)
	if err != nil {
		switch err {
		case ErrNameRequired, ErrInvalidType:
			response.Error(w, http.StatusBadRequest, err.Error())
		case ErrCategoryNotFound:
			response.Error(w, http.StatusNotFound, err.Error())
		default:
			response.Error(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	response.OK(w, c, "Category updated")
}

// Delete godoc
// @Summary      Kategori sil (soft delete)
// @Tags         categories
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Kategori ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /categories/{id} [delete]
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category id")
		return
	}

	if err := h.svc.Delete(r.Context(), id, userID); err != nil {
		if err == ErrCategoryNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	response.OK(w, nil, "Category deleted")
}
