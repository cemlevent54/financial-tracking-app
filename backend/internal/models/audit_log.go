package models

import (
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	ID         uuid.UUID  `json:"id"`
	UserID     *uuid.UUID `json:"user_id"`
	APIKeyID   *uuid.UUID `json:"api_key_id"`
	ActorType  string     `json:"actor_type"`
	HTTPMethod string     `json:"http_method"`
	Endpoint   string     `json:"endpoint"`
	StatusCode int        `json:"status_code"`
	IPAddress  *string    `json:"ip_address"`
	EntityType *string    `json:"entity_type"`
	EntityID   *uuid.UUID `json:"entity_id"`
	Action     *string    `json:"action"`
	CreatedAt  time.Time  `json:"created_at"`
}
