package auth

import (
	"encoding/json"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/middleware"
	"finans-app-backend/internal/http/response"
	"net/http"
	"os"
	"time"

	"github.com/google/uuid"
)

type Handler struct {
	svc Service
}

func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// cookieSecure reports whether refresh-token cookies should carry the Secure
// attribute. Controlled via COOKIE_SECURE so it can be off for local http
// development and on in production (https).
func cookieSecure() bool {
	return os.Getenv("COOKIE_SECURE") == "true"
}

type registerReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// Register godoc
// @Summary      Kullanıcı kaydı
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body registerReq true "Kayıt bilgileri"
// @Success      201 {object} response.APIResponse
// @Failure      400 {object} response.APIResponse
// @Router       /auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}

	user, err := h.svc.Register(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		response.Fail(w, err)
		return
	}

	response.Created(w, user, "User registered successfully")
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// Login godoc
// @Summary      Giriş yap
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body loginReq true "Giriş bilgileri"
// @Success      200 {object} response.APIResponse
// @Failure      401 {object} response.APIResponse
// @Router       /auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperr.InvalidJSON)
		return
	}

	userAgent := r.UserAgent()
	ip := r.RemoteAddr // normally extract from headers if proxy

	accessToken, refreshToken, err := h.svc.Login(r.Context(), req.Email, req.Password, userAgent, ip)
	if err != nil {
		if err == ErrInvalidCredentials {
			response.Error(w, http.StatusUnauthorized, apperr.InvalidCredentials)
		} else {
			response.Fail(w, err)
		}
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth", // restrict to auth endpoints
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	response.OK(w, map[string]string{"access_token": accessToken}, "Login successful")
}

// Refresh godoc
// @Summary      Access token yenile
// @Tags         auth
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Failure      401 {object} response.APIResponse
// @Router       /auth/refresh [post]
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		response.Error(w, http.StatusUnauthorized, apperr.RefreshTokenMissing)
		return
	}

	userAgent := r.UserAgent()
	ip := r.RemoteAddr

	accessToken, newRefreshToken, err := h.svc.Refresh(r.Context(), cookie.Value, userAgent, ip)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, apperr.RefreshTokenInvalid)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    newRefreshToken,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   cookieSecure(),
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(7 * 24 * time.Hour),
	})

	response.OK(w, map[string]string{"access_token": accessToken}, "Token refreshed")
}

// Logout godoc
// @Summary      Çıkış yap
// @Tags         auth
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /auth/logout [post]
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err == nil && cookie.Value != "" {
		_ = h.svc.Logout(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   cookieSecure(),
		MaxAge:   -1,
	})

	response.OK(w, nil, "Logged out successfully")
}

// Me godoc
// @Summary      Mevcut kullanıcı bilgisi
// @Tags         auth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} response.APIResponse
// @Failure      401 {object} response.APIResponse
// @Router       /auth/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userIDStr, ok := r.Context().Value(middleware.UserIDKey).(string)
	if !ok {
		response.Error(w, http.StatusUnauthorized, apperr.Unauthorized)
		return
	}

	uid, err := uuid.Parse(userIDStr)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, apperr.TokenInvalid)
		return
	}

	user, err := h.svc.Me(r.Context(), uid)
	if err != nil {
		response.Fail(w, err)
		return
	}

	response.OK(w, user, "User fetched")
}
