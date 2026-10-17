package apperr

import "net/http"

// Modüller arası ortak kodlar. Alan hataları {field} ayrıntısını taşır
// (ör. Required.Field("name")); alan adlarının etiketleri fields.go'dadır.
var (
	Internal     = Define("common.internal", http.StatusInternalServerError, "Internal server error", "Sunucuda beklenmeyen bir hata oluştu. Biraz sonra tekrar dene.")
	BadRequest   = Define("common.bad_request", http.StatusBadRequest, "Invalid request", "İstek geçersiz.")
	Unauthorized = Define("common.unauthorized", http.StatusUnauthorized, "Unauthorized", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	Forbidden    = Define("common.forbidden", http.StatusForbidden, "Forbidden", "Bu işlem için yetkin yok.")
	NotFound     = Define("common.not_found", http.StatusNotFound, "Not found", "Kayıt bulunamadı.")
	Conflict     = Define("common.conflict", http.StatusConflict, "Conflict", "Bu kayıt zaten mevcut.")
	RateLimited  = Define("common.rate_limited", http.StatusTooManyRequests, "Too many requests", "Çok fazla istek gönderildi. Biraz bekleyip tekrar dene.")
	Upstream     = Define("common.upstream_error", http.StatusBadGateway, "External service error", "Dış servis yanıt vermedi. Biraz sonra tekrar dene.")
	Unavailable  = Define("common.unavailable", http.StatusServiceUnavailable, "Service unavailable", "Servis şu anda kullanılamıyor. Biraz sonra tekrar dene.")

	InvalidJSON     = Define("common.invalid_json", http.StatusBadRequest, "Invalid JSON payload", "Gönderilen veri okunamadı. Alanları kontrol edip tekrar dene.")
	InvalidID       = Define("common.invalid_id", http.StatusBadRequest, "Invalid {field}", "Geçersiz kayıt kimliği ({field}).")
	InvalidValue    = Define("common.invalid_value", http.StatusBadRequest, "Invalid {field}", "{field} geçersiz.")
	InvalidDate     = Define("common.invalid_date", http.StatusBadRequest, "Invalid {field}, expected YYYY-MM-DD", "{field} geçersiz; beklenen biçim YYYY-AA-GG.")
	InvalidDateTime = Define("common.invalid_datetime", http.StatusBadRequest, "Invalid {field}, expected RFC3339", "{field} geçersiz; beklenen biçim ISO 8601 tarih-saat.")
	InvalidRange    = Define("common.invalid_range", http.StatusBadRequest, "from must be before to", "Başlangıç tarihi bitiş tarihinden önce olmalı.")
	Required        = Define("common.required", http.StatusBadRequest, "{field} is required", "{field} alanı zorunlu.")
	MustBePositive  = Define("common.must_be_positive", http.StatusBadRequest, "{field} must be greater than zero", "{field} sıfırdan büyük olmalı.")
	MustBeNonNeg    = Define("common.must_be_non_negative", http.StatusBadRequest, "{field} must be zero or greater", "{field} sıfır veya daha büyük olmalı.")
	MustNotBeZero   = Define("common.must_not_be_zero", http.StatusBadRequest, "{field} must not be zero", "{field} sıfır olamaz.")
	OutOfRange      = Define("common.out_of_range", http.StatusBadRequest, "{field} must be between {min} and {max}", "{field} {min} ile {max} arasında olmalı.")
	InvalidEnum     = Define("common.invalid_enum", http.StatusBadRequest, "{field} must be one of: {allowed}", "{field} için geçersiz değer (izin verilen: {allowed}).")
)

// Kimlik doğrulama kodları hem auth modülünde hem middleware'de kullanılır.
var (
	InvalidCredentials  = Define("auth.invalid_credentials", http.StatusUnauthorized, "invalid email or password", "E-posta veya parola hatalı.")
	EmailExists         = Define("auth.email_exists", http.StatusConflict, "email already exists", "Bu e-posta ile kayıtlı bir hesap zaten var.")
	UserNotFound        = Define("auth.user_not_found", http.StatusUnauthorized, "user not found", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	MissingAuthHeader   = Define("auth.missing_token", http.StatusUnauthorized, "Missing or invalid Authorization header", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	TokenExpired        = Define("auth.token_expired", http.StatusUnauthorized, "token expired", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	TokenInvalid        = Define("auth.token_invalid", http.StatusUnauthorized, "invalid token", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	RefreshTokenMissing = Define("auth.refresh_token_missing", http.StatusUnauthorized, "Refresh token missing", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	RefreshTokenInvalid = Define("auth.refresh_token_invalid", http.StatusUnauthorized, "Invalid or expired refresh token", "Oturumun sona erdi, lütfen tekrar giriş yap.")
	APIKeyInvalid       = Define("auth.api_key_invalid", http.StatusUnauthorized, "Invalid or expired API key", "API anahtarı geçersiz veya süresi dolmuş.")
)

// ByStatus returns the generic code for an HTTP status (errors without their own code).
func ByStatus(status int) *Error {
	switch status {
	case http.StatusBadRequest:
		return BadRequest
	case http.StatusUnauthorized:
		return Unauthorized
	case http.StatusForbidden:
		return Forbidden
	case http.StatusNotFound:
		return NotFound
	case http.StatusConflict:
		return Conflict
	case http.StatusTooManyRequests:
		return RateLimited
	case http.StatusBadGateway:
		return Upstream
	case http.StatusServiceUnavailable:
		return Unavailable
	}
	if status >= 500 {
		return Internal
	}
	return BadRequest
}
