-- Kullanıcının üçüncü taraf bağlantıları (Claude, Gemini, Telegram) tek tabloda.
-- Şifreli değerler olduğu gibi taşınır (yeniden şifreleme yok), ID'ler korunur.
-- notification_settings.email_enabled / push_enabled taşınmaz: hiçbir gönderim
-- yapmıyorlardı.
CREATE TABLE user_integrations (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider          TEXT NOT NULL CHECK (provider IN ('claude','gemini','telegram')),
    encrypted_secret  TEXT NULL,
    key_hint          TEXT NULL,
    config            JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_enabled        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, provider),
    -- Telegram satırı token girilmeden de var olabilir; LLM satırı olamaz.
    CONSTRAINT user_integrations_llm_secret_check
        CHECK (provider = 'telegram' OR (encrypted_secret IS NOT NULL AND key_hint IS NOT NULL))
);

CREATE TRIGGER trg_user_integrations_updated_at
    BEFORE UPDATE ON user_integrations
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO user_integrations (id, user_id, provider, encrypted_secret, key_hint, config, created_at, updated_at)
SELECT id, user_id, provider, encrypted_key, key_hint,
       jsonb_strip_nulls(jsonb_build_object('model', model)), created_at, updated_at
FROM llm_api_keys;

-- Telegram'ı hiç ayarlanmamış satırlar da taşınır ki down aynı satırları geri getirsin.
INSERT INTO user_integrations (id, user_id, provider, encrypted_secret, config, is_enabled, created_at, updated_at)
SELECT id, user_id, 'telegram', telegram_bot_token_encrypted,
       jsonb_strip_nulls(jsonb_build_object('chat_id', telegram_chat_id)), telegram_enabled, updated_at, updated_at
FROM notification_settings;

ALTER TABLE users
    ADD COLUMN notify_days_before_due SMALLINT NOT NULL DEFAULT 3
        CONSTRAINT users_notify_days_before_due_check CHECK (notify_days_before_due BETWEEN 0 AND 365);

-- users.updated_at veri taşıma yüzünden değişmesin.
ALTER TABLE users DISABLE TRIGGER trg_users_updated_at;
UPDATE users u
SET notify_days_before_due = GREATEST(LEAST(ns.notify_days_before_due, 365), 0)
FROM notification_settings ns
WHERE ns.user_id = u.id AND ns.notify_days_before_due <> 3;
ALTER TABLE users ENABLE TRIGGER trg_users_updated_at;

DROP TABLE llm_api_keys;
DROP TABLE notification_settings;
