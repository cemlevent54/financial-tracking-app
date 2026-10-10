-- Telegram bildirim kanalı: kullanıcı kendi bot token'ı ve chat_id'si ile
-- günlük özet / fiyat alarmı mesajları alır. Token API yanıtlarında asla
-- döndürülmez (yalnızca "ayarlı mı" bilgisi).
ALTER TABLE notification_settings
    ADD COLUMN telegram_enabled   BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN telegram_bot_token TEXT NULL,
    ADD COLUMN telegram_chat_id   TEXT NULL;
