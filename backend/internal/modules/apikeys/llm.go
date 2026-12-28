package apikeys

import (
	"context"
	"finans-app-backend/internal/apperr"
	"finans-app-backend/internal/llm"
	"finans-app-backend/internal/models"
	"finans-app-backend/internal/secrets"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LLM sağlayıcı anahtarları (AI Portföy Yorumcusu ve cümleyle işlem ekleme için). user_integrations
// tablosunda claude/gemini satırlarıdır; telegram satırları burada görünmez.

const (
	ProviderClaude = llm.ProviderClaude
	ProviderGemini = llm.ProviderGemini
)

var (
	ErrInvalidProvider = apperr.InvalidEnum.Field("provider").With("allowed", "claude, gemini")
	ErrLLMKeyRequired  = apperr.Required.Field("api_key")
	ErrLLMKeyNotFound  = apperr.Define("apikeys.llm_key_not_found", http.StatusNotFound, "llm api key not found", "Yapay zeka anahtarı bulunamadı.")
)

func ValidProvider(p string) bool { return p == ProviderClaude || p == ProviderGemini }

type LLMKeyRepository interface {
	Upsert(ctx context.Context, k *models.LLMAPIKey) error
	ListByUser(ctx context.Context, userID uuid.UUID) ([]models.LLMAPIKey, error)
	Delete(ctx context.Context, userID uuid.UUID, provider string) error
}

type llmKeyRepository struct {
	db *pgxpool.Pool
}

func NewLLMKeyRepository(db *pgxpool.Pool) LLMKeyRepository {
	return &llmKeyRepository{db: db}
}

func (r *llmKeyRepository) Upsert(ctx context.Context, k *models.LLMAPIKey) error {
	q := `INSERT INTO user_integrations (id, user_id, provider, encrypted_secret, key_hint, config)
	      VALUES ($1,$2,$3,$4,$5, jsonb_strip_nulls(jsonb_build_object('model', $6::text)))
	      ON CONFLICT (user_id, provider) DO UPDATE SET
	          encrypted_secret = EXCLUDED.encrypted_secret,
	          key_hint = EXCLUDED.key_hint,
	          config = EXCLUDED.config
	      RETURNING id, created_at, updated_at`
	return r.db.QueryRow(ctx, q, uuid.New(), k.UserID, k.Provider, k.EncryptedKey, k.KeyHint, k.Model).
		Scan(&k.ID, &k.CreatedAt, &k.UpdatedAt)
}

func (r *llmKeyRepository) ListByUser(ctx context.Context, userID uuid.UUID) ([]models.LLMAPIKey, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, provider, encrypted_secret, key_hint, config->>'model', created_at, updated_at
		FROM user_integrations WHERE user_id = $1 AND provider IN ('claude','gemini') ORDER BY provider`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []models.LLMAPIKey{}
	for rows.Next() {
		var k models.LLMAPIKey
		if err := rows.Scan(&k.ID, &k.UserID, &k.Provider, &k.EncryptedKey, &k.KeyHint, &k.Model,
			&k.CreatedAt, &k.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, k)
	}
	return list, rows.Err()
}

func (r *llmKeyRepository) Delete(ctx context.Context, userID uuid.UUID, provider string) error {
	cmd, err := r.db.Exec(ctx, `DELETE FROM user_integrations
		WHERE user_id = $1 AND provider = $2 AND provider IN ('claude','gemini')`, userID, provider)
	if err != nil {
		return err
	}
	if cmd.RowsAffected() == 0 {
		return ErrLLMKeyNotFound
	}
	return nil
}

// LLMCredential is a decrypted key ready to call a provider.
type LLMCredential struct {
	Provider string
	APIKey   string
	Model    string // empty → provider default
}

type LLMKeyService interface {
	Set(ctx context.Context, userID uuid.UUID, provider, apiKey string, model *string) (*models.LLMAPIKey, error)
	List(ctx context.Context, userID uuid.UUID) ([]models.LLMAPIKey, error)
	Delete(ctx context.Context, userID uuid.UUID, provider string) error
	// Credential returns the user's preferred decrypted credential (Claude
	// first, then Gemini), or ErrLLMKeyNotFound.
	Credential(ctx context.Context, userID uuid.UUID) (*LLMCredential, error)
}

type llmKeyService struct {
	repo LLMKeyRepository
	box  *secrets.Box
}

func NewLLMKeyService(repo LLMKeyRepository, box *secrets.Box) LLMKeyService {
	return &llmKeyService{repo: repo, box: box}
}

func (s *llmKeyService) Set(ctx context.Context, userID uuid.UUID, provider, apiKey string, model *string) (*models.LLMAPIKey, error) {
	if !ValidProvider(provider) {
		return nil, ErrInvalidProvider
	}
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil, ErrLLMKeyRequired
	}
	if model != nil {
		m := strings.TrimSpace(*model)
		if m == "" {
			model = nil
		} else {
			model = &m
		}
	}
	enc, err := s.box.Encrypt(apiKey)
	if err != nil {
		return nil, err
	}
	k := &models.LLMAPIKey{
		UserID:       userID,
		Provider:     provider,
		EncryptedKey: enc,
		KeyHint:      secrets.Hint(apiKey),
		Model:        model,
	}
	if err := s.repo.Upsert(ctx, k); err != nil {
		return nil, err
	}
	return k, nil
}

func (s *llmKeyService) List(ctx context.Context, userID uuid.UUID) ([]models.LLMAPIKey, error) {
	return s.repo.ListByUser(ctx, userID)
}

func (s *llmKeyService) Delete(ctx context.Context, userID uuid.UUID, provider string) error {
	if !ValidProvider(provider) {
		return ErrInvalidProvider
	}
	return s.repo.Delete(ctx, userID, provider)
}

func (s *llmKeyService) Credential(ctx context.Context, userID uuid.UUID) (*LLMCredential, error) {
	keys, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	var chosen *models.LLMAPIKey
	for i := range keys {
		if keys[i].Provider == ProviderClaude {
			chosen = &keys[i]
			break
		}
		if chosen == nil {
			chosen = &keys[i]
		}
	}
	if chosen == nil {
		return nil, ErrLLMKeyNotFound
	}
	key, err := s.box.Decrypt(chosen.EncryptedKey)
	if err != nil {
		return nil, err
	}
	cred := &LLMCredential{Provider: chosen.Provider, APIKey: key}
	if chosen.Model != nil {
		cred.Model = *chosen.Model
	}
	return cred, nil
}
