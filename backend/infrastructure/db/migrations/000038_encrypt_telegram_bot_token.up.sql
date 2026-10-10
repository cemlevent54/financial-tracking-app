-- Telegram bot token artık AES-256-GCM ile şifreli saklanıyor
-- (internal/secrets, SECRETS_ENCRYPTION_KEY) — CLAUDE.md'deki sır kuralı.
-- Önceki düz metin token'lar şifreli değere dönüştürülemediği için silinir
-- ve Telegram kanalı kapatılır; kullanıcı token'ı Ayarlar'dan yeniden girer.
ALTER TABLE notification_settings RENAME COLUMN telegram_bot_token TO telegram_bot_token_encrypted;

UPDATE notification_settings
SET telegram_bot_token_encrypted = NULL,
    telegram_enabled = FALSE
WHERE telegram_bot_token_encrypted IS NOT NULL;
