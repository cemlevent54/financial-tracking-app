package apikeys

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/models"
	"time"

	"github.com/google/uuid"
)

var ErrNameRequired = apperr.Required.Field("name")

const keyPrefixLen = 14

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, name string, expiresAt *time.Time) (*models.APIKey, string, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.APIKey, error)
	Update(ctx context.Context, id, userID uuid.UUID, name string, isActive bool, expiresAt *time.Time) (*models.APIKey, error)
	Regenerate(ctx context.Context, id, userID uuid.UUID) (*models.APIKey, string, error)
	Delete(ctx context.Context, id, userID uuid.UUID) error
}

type apiKeyService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &apiKeyService{repo: repo}
}

// generateRawKey produces a Bearer-usable secret in the ft_app_{hex} format
// (SPEC §2.17): 24 random bytes hex-encoded gives 48 chars, well over the
// documented 32+ character minimum.
func generateRawKey() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "ft_app_" + hex.EncodeToString(buf), nil
}

func hashKey(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *apiKeyService) Create(ctx context.Context, userID uuid.UUID, name string, expiresAt *time.Time) (*models.APIKey, string, error) {
	if name == "" {
		return nil, "", ErrNameRequired
	}

	raw, err := generateRawKey()
	if err != nil {
		return nil, "", err
	}

	k := &models.APIKey{
		ID:        uuid.New(),
		UserID:    userID,
		Name:      name,
		KeyPrefix: raw[:keyPrefixLen],
		KeyHash:   hashKey(raw),
		ExpiresAt: expiresAt,
		IsActive:  true,
	}
	if err := s.repo.Create(ctx, k); err != nil {
		return nil, "", err
	}
	return k, raw, nil
}

func (s *apiKeyService) List(ctx context.Context, userID uuid.UUID) ([]models.APIKey, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *apiKeyService) Update(ctx context.Context, id, userID uuid.UUID, name string, isActive bool, expiresAt *time.Time) (*models.APIKey, error) {
	if name == "" {
		return nil, ErrNameRequired
	}
	return s.repo.UpdateMeta(ctx, id, userID, name, isActive, expiresAt)
}

// Regenerate revokes the existing key and issues a brand new secret under a
// new row, preserving the original name and expiry (SPEC §16: "eskisini
// geçersiz kılar, yenisini üretir").
func (s *apiKeyService) Regenerate(ctx context.Context, id, userID uuid.UUID) (*models.APIKey, string, error) {
	existing, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, "", err
	}

	if err := s.repo.Revoke(ctx, id, userID); err != nil {
		return nil, "", err
	}

	return s.Create(ctx, userID, existing.Name, existing.ExpiresAt)
}

func (s *apiKeyService) Delete(ctx context.Context, id, userID uuid.UUID) error {
	return s.repo.Revoke(ctx, id, userID)
}
