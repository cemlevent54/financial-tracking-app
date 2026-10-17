package middleware

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/http/response"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	APIKeyIDKey contextKey = "api_key_id"
)

// NewAuth builds the Authorization-header middleware. Bearer tokens starting
// with "ft_app_" (SPEC §2.17) are validated as API keys against the
// api_keys table; everything else is parsed as a JWT access token.
func NewAuth(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, apperr.MissingAuthHeader)
				return
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			if strings.HasPrefix(tokenString, "ft_app_") {
				userID, apiKeyID, err := authenticateAPIKey(r.Context(), pool, tokenString)
				if err != nil {
					response.Error(w, http.StatusUnauthorized, apperr.APIKeyInvalid)
					return
				}
				ctx := context.WithValue(r.Context(), UserIDKey, userID)
				ctx = context.WithValue(ctx, APIKeyIDKey, apiKeyID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// JWT Logic
			secret := os.Getenv("JWT_SECRET")

			token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				if errors.Is(err, jwt.ErrTokenExpired) {
					response.Error(w, http.StatusUnauthorized, apperr.TokenExpired)
					return
				}
				response.Error(w, http.StatusUnauthorized, apperr.TokenInvalid)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				response.Error(w, http.StatusUnauthorized, apperr.TokenInvalid)
				return
			}

			sub, err := claims.GetSubject()
			if err != nil || sub == "" {
				response.Error(w, http.StatusUnauthorized, apperr.TokenInvalid)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, sub)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// authenticateAPIKey looks up the key by its SHA-256 hash and returns the
// owning user id + key id as strings, matching the JWT path's convention of
// storing uuids as strings under UserIDKey.
func authenticateAPIKey(ctx context.Context, pool *pgxpool.Pool, rawKey string) (string, string, error) {
	sum := sha256.Sum256([]byte(rawKey))
	hashHex := hex.EncodeToString(sum[:])

	var id, userID uuid.UUID
	var isActive bool
	var expiresAt *time.Time
	var revokedAt *time.Time

	err := pool.QueryRow(ctx, `
		SELECT id, user_id, is_active, expires_at, revoked_at
		FROM api_keys WHERE key_hash = $1
	`, hashHex).Scan(&id, &userID, &isActive, &expiresAt, &revokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", fmt.Errorf("api key not found")
		}
		return "", "", err
	}

	if !isActive || revokedAt != nil {
		return "", "", fmt.Errorf("api key revoked")
	}
	if expiresAt != nil && time.Now().After(*expiresAt) {
		return "", "", fmt.Errorf("api key expired")
	}

	if _, err := pool.Exec(ctx, `UPDATE api_keys SET last_used_at = now() WHERE id = $1`, id); err != nil {
		return "", "", err
	}

	return userID.String(), id.String(), nil
}
