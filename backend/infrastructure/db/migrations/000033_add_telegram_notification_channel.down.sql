ALTER TABLE notification_settings
    DROP COLUMN IF EXISTS telegram_enabled,
    DROP COLUMN IF EXISTS telegram_bot_token,
    DROP COLUMN IF EXISTS telegram_chat_id;
