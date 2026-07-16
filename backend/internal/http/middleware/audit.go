package middleware

import (
	"context"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(status int) {
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}

// NewAudit builds a middleware that records every mutating request
// (POST/PUT/PATCH/DELETE) to audit_logs (SPEC §2.18). Reads are not logged —
// only state-changing requests matter for an audit trail. Must be mounted
// after NewAuth in the same route group so UserIDKey/APIKeyIDKey are already
// in the request context by the time this runs.
func NewAudit(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isMutation(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			var userID *string
			if uid, ok := r.Context().Value(UserIDKey).(string); ok && uid != "" {
				userID = &uid
			}
			var apiKeyID *string
			if kid, ok := r.Context().Value(APIKeyIDKey).(string); ok && kid != "" {
				apiKeyID = &kid
			}

			actorType := "system"
			switch {
			case apiKeyID != nil:
				actorType = "api_key"
			case userID != nil:
				actorType = "user"
			}

			action := actionForMethod(r.Method)
			entityType, entityID := entityFromRoute(r)
			ip := clientIP(r)

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			_, err := pool.Exec(ctx, `
				INSERT INTO audit_logs
					(id, user_id, api_key_id, actor_type, http_method, endpoint, status_code, ip_address, entity_type, entity_id, action)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			`, uuid.New(), userID, apiKeyID, actorType, r.Method, r.URL.Path, rec.status, ip, entityType, entityID, action)
			if err != nil {
				log.Printf("audit middleware: insert failed: %v", err)
			}
		})
	}
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func actionForMethod(method string) string {
	switch method {
	case http.MethodPost:
		return "create"
	case http.MethodPut, http.MethodPatch:
		return "update"
	case http.MethodDelete:
		return "delete"
	default:
		return "read"
	}
}

// entityFromRoute derives a coarse entity_type from the matched route
// pattern's first static segment after /api/v1 (e.g. "accounts",
// "credit-cards"), and entity_id from the "id" URL param when present.
func entityFromRoute(r *http.Request) (*string, *uuid.UUID) {
	var entityType *string
	if rctx := chi.RouteContext(r.Context()); rctx != nil {
		pattern := rctx.RoutePattern()
		segments := strings.Split(strings.Trim(pattern, "/"), "/")
		for i, seg := range segments {
			if i < 2 || seg == "" || strings.HasPrefix(seg, "{") {
				continue
			}
			s := seg
			entityType = &s
			break
		}
	}

	var entityID *uuid.UUID
	if idStr := chi.URLParam(r, "id"); idStr != "" {
		if id, err := uuid.Parse(idStr); err == nil {
			entityID = &id
		}
	}

	return entityType, entityID
}

func clientIP(r *http.Request) *string {
	if xf := r.Header.Get("X-Forwarded-For"); xf != "" {
		ip := strings.TrimSpace(strings.Split(xf, ",")[0])
		return &ip
	}
	if r.RemoteAddr == "" {
		return nil
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		addr := r.RemoteAddr
		return &addr
	}
	return &host
}
