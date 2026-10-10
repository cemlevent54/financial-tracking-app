package notifications

import (
	"encoding/json"
	"errors"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"strconv"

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

// List godoc
// @Summary      Bildirimleri listele
// @Tags         notifications
// @Produce      json
// @Security     BearerAuth
// @Param        unread_only query bool false "sadece okunmamışlar"
// @Success      200 {object} response.APIResponse
// @Router       /notifications [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	onlyUnread, _ := strconv.ParseBool(r.URL.Query().Get("unread_only"))

	list, err := h.svc.List(r.Context(), userID, onlyUnread)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, list, "Notifications fetched")
}

// MarkRead godoc
// @Summary      Bildirimi okundu işaretle
// @Tags         notifications
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "Bildirim ID"
// @Success      200 {object} response.APIResponse
// @Failure      404 {object} response.APIResponse
// @Router       /notifications/{id}/read [patch]
func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid notification id")
		return
	}

	if err := h.svc.MarkRead(r.Context(), id, userID); err != nil {
		if err == ErrNotificationNotFound {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, nil, "Notification marked as read")
}

// GetSettings godoc
// @Summary      Bildirim ayarlarını getir
// @Tags         notifications
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Router       /settings/notifications [get]
func (h *Handler) GetSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	settings, err := h.svc.GetSettings(r.Context(), userID)
	if err != nil {
		response.InternalError(w, err)
		return
	}
	response.OK(w, settings, "Notification settings fetched")
}

type notificationSettingsReq struct {
	NotifyDaysBeforeDue int  `json:"notify_days_before_due"`
	EmailEnabled        bool `json:"email_enabled"`
	PushEnabled         bool `json:"push_enabled"`
	TelegramEnabled     bool `json:"telegram_enabled"`
	// TelegramBotToken: gönderilmezse (null) mevcut token korunur, "" ise silinir.
	TelegramBotToken *string `json:"telegram_bot_token"`
	TelegramChatID   *string `json:"telegram_chat_id"`
}

// UpdateSettings godoc
// @Summary      Bildirim ayarlarını güncelle
// @Tags         notifications
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body body notificationSettingsReq true "Bildirim ayarları"
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /settings/notifications [put]
func (h *Handler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req notificationSettingsReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}

	settings, err := h.svc.UpdateSettings(r.Context(), userID, SettingsUpdate{
		NotifyDaysBeforeDue: req.NotifyDaysBeforeDue,
		EmailEnabled:        req.EmailEnabled,
		PushEnabled:         req.PushEnabled,
		TelegramEnabled:     req.TelegramEnabled,
		TelegramBotToken:    req.TelegramBotToken,
		TelegramChatID:      req.TelegramChatID,
	})
	if err != nil {
		if err == ErrInvalidNotifyDays {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		response.InternalError(w, err)
		return
	}

	response.OK(w, settings, "Notification settings updated")
}

// TestTelegram godoc
// @Summary      Kayıtlı Telegram ayarlarıyla test mesajı gönder
// @Tags         notifications
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Failure      502 {object} response.APIResponse
// @Router       /settings/notifications/telegram/test [post]
func (h *Handler) TestTelegram(w http.ResponseWriter, r *http.Request) {
	userID, ok := userIDFromContext(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	if err := h.svc.SendTelegramTest(r.Context(), userID); err != nil {
		if errors.Is(err, ErrTelegramNotConfigured) {
			response.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		// Telegram API hatası (ör. geçersiz token / chat id) — kullanıcıya göster.
		response.Error(w, http.StatusBadGateway, err.Error())
		return
	}
	response.OK(w, nil, "Telegram test message sent")
}
