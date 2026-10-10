-- Şifreli değerler düz metne çevrilemez; geri dönüşte token'lar silinir.
UPDATE notification_settings
SET telegram_bot_token_encrypted = NULL,
    telegram_enabled = FALSE
WHERE telegram_bot_token_encrypted IS NOT NULL;

ALTER TABLE notification_settings RENAME COLUMN telegram_bot_token_encrypted TO telegram_bot_token;
