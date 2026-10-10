-- Kullanıcının kendi LLM sağlayıcı anahtarları (AI Portföy Yorumcusu).
-- Uygulamanın kendi api_keys'inin aksine bu anahtarlar sağlayıcıya
-- gönderilmek zorunda olduğundan hash'lenmez; AES-256-GCM ile şifreli saklanır
-- (SECRETS_ENCRYPTION_KEY). API yalnızca key_hint (son 4 karakter) döner.
CREATE TABLE llm_api_keys (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider      TEXT NOT NULL CHECK (provider IN ('claude','gemini')),
    encrypted_key TEXT NOT NULL,
    key_hint      TEXT NOT NULL,
    model         TEXT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, provider)
);

CREATE TRIGGER trg_llm_api_keys_updated_at
    BEFORE UPDATE ON llm_api_keys
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
