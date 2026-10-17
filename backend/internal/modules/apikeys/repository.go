package apikeys

import (
	"context"
	"errors"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAPIKeyNotFound = apperr.Define("apikeys.not_found", http.StatusNotFound, "api key not found", "API anahtarı bulunamadı.")

type Repository interface {
	Create(ctx context.Context, k *models.APIKey) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.APIKey, error)
	GetByID(ctx context.Context, id, userID uuid.UUID) (*models.APIKey, error)
	UpdateMeta(ctx context.Context, id, userID uuid.UUID, name string, isActive bool, expiresAt *time.Time) (*models.APIKey, error)
	Revoke(ctx context.Context, id, userID uuid.UUID) error
}

type apiKeyRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &apiKeyRepository{db: db}
}

func (r *apiKeyRepository) Create(ctx context.Context, k *models.APIKey) error {
	q := `INSERT INTO api_keys (id, user_id, name, key_prefix, key_hash, expires_at, is_active)
	      VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING created_at`
	return r.db.QueryRow(ctx, q, k.ID, k.UserID, k.Name, k.KeyPrefix, k.KeyHash, k.ExpiresAt, k.IsActive).
		Scan(&k.CreatedAt)
}

func (r *apiKeyRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.APIKey, error) {
	q := `SELECT id, user_id, name, key_prefix, expires_at, is_active, last_used_at, revoked_at, created_at
	      FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []models.APIKey{}
	for rows.Next() {
		var k models.APIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.ExpiresAt, &k.IsActive, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt); err != nil {
			return nil, err
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (r *apiKeyRepository) GetByID(ctx context.Context, id, userID uuid.UUID) (*models.APIKey, error) {
	q := `SELECT id, user_id, name, key_prefix, expires_at, is_active, last_used_at, revoked_at, created_at
	      FROM api_keys WHERE id = $1 AND user_id = $2`
	var k models.APIKey
	err := r.db.QueryRow(ctx, q, id, userID).Scan(
		&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.ExpiresAt, &k.IsActive, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, err
	}
	return &k, nil
}

func (r *apiKeyRepository) UpdateMeta(ctx context.Context, id, userID uuid.UUID, name string, isActive bool, expiresAt *time.Time) (*models.APIKey, error) {
	q := `UPDATE api_keys SET name = $1, is_active = $2, expires_at = $3
	      WHERE id = $4 AND user_id = $5
	      RETURNING id, user_id, name, key_prefix, expires_at, is_active, last_used_at, revoked_at, created_at`
	var k models.APIKey
	err := r.db.QueryRow(ctx, q, name, isActive, expiresAt, id, userID).Scan(
		&k.ID, &k.UserID, &k.Name, &k.KeyPrefix, &k.ExpiresAt, &k.IsActive, &k.LastUsedAt, &k.RevokedAt, &k.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAPIKeyNotFound
		}
		return nil, err
	}
	return &k, nil
}

func (r *apiKeyRepository) Revoke(ctx context.Context, id, userID uuid.UUID) error {
	q := `UPDATE api_keys SET is_active = FALSE, revoked_at = now()
	      WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`
	cmd, err := r.db.Exec(ctx, q, id, userID)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrAPIKeyNotFound
	}
	return nil
}
