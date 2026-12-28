-- llm_api_keys ve notification_settings'i geri kurar. email_enabled ve
-- push_enabled FALSE döner (up'ta taşınmadıkları için eski değerleri kayıptır).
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

CREATE TABLE notification_settings (
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                      UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notify_days_before_due       INT NOT NULL DEFAULT 3,
    email_enabled                BOOLEAN NOT NULL DEFAULT FALSE,
    push_enabled                 BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at                   TIMESTAMPTZ NOT NULL DEFAULT now(),
    telegram_enabled             BOOLEAN NOT NULL DEFAULT FALSE,
    telegram_bot_token_encrypted TEXT NULL,
    telegram_chat_id             TEXT NULL
);

CREATE TRIGGER trg_notification_settings_updated_at
    BEFORE UPDATE ON notification_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

INSERT INTO llm_api_keys (id, user_id, provider, encrypted_key, key_hint, model, created_at, updated_at)
SELECT id, user_id, provider, encrypted_secret, key_hint, config->>'model', created_at, updated_at
FROM user_integrations WHERE provider IN ('claude','gemini');

INSERT INTO notification_settings (id, user_id, notify_days_before_due, updated_at,
                                   telegram_enabled, telegram_bot_token_encrypted, telegram_chat_id)
SELECT ui.id, ui.user_id, u.notify_days_before_due, ui.updated_at, ui.is_enabled, ui.encrypted_secret, ui.config->>'chat_id'
FROM user_integrations ui
JOIN users u ON u.id = ui.user_id
WHERE ui.provider = 'telegram';

-- Telegram satırı olmadan gün sayısını değiştirmiş kullanıcılar.
INSERT INTO notification_settings (user_id, notify_days_before_due, updated_at)
SELECT u.id, u.notify_days_before_due, u.updated_at
FROM users u
WHERE u.notify_days_before_due <> 3
  AND NOT EXISTS (SELECT 1 FROM user_integrations ui WHERE ui.user_id = u.id AND ui.provider = 'telegram');

ALTER TABLE users DROP COLUMN notify_days_before_due;
DROP TABLE user_integrations;
