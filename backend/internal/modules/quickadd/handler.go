package quickadd

import (
	"encoding/json"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"

	"github.com/google/uuid"
)

// maxBodyBytes fits 300 characters even when fully \u-escaped.
const maxBodyBytes = 8 << 10

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

type parseReq struct {
	Text string `json:"text" minLength:"1" maxLength:"300" example:"dün migros 450 tl kartla"`
}

// Parse godoc
// @Summary      Cümleyi işlem taslağına çevir (kaydetmez)
// @Description  Kullanıcının LLM anahtarıyla cümleyi ayrıştırır ve sunucuda doğrular. Belirlenemeyen alanlar null döner, kontrol edilmesi gerekenler missing içinde listelenir. İşlem kaydedilmez; kullanıcı onaylayınca POST /transactions çağrılır. Kullanıcı başına dakikada 20 istek.
// @Tags         transactions
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body parseReq true "Cümle (1-300 karakter)"
// @Success      200 {object} response.APIResponse{data=Draft}
// @Failure      400 {object} response.APIResponse "quickadd.invalid_text, quickadd.no_llm_key"
// @Failure      422 {object} response.APIResponse "quickadd.unparseable"
// @Failure      429 {object} response.APIResponse "common.rate_limited"
// @Failure      502 {object} response.APIResponse "quickadd.provider_error"
// @Router       /transactions/parse [post]
func (h *Handler) Parse(w http.ResponseWriter, r *http.Request) {
	idStr, _ := r.Context().Value(middleware.UserIDKey).(string)
	userID, err := uuid.Parse(idStr)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}
	var req parseReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}
	draft, err := h.svc.Parse(r.Context(), userID, req.Text)
	if err != nil {
		response.Fail(w, err)
		return
	}
	response.OK(w, draft, "Transaction parsed")
}
