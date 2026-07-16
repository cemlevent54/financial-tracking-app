-- SPEC §2.20 — notification_settings tablosu + updated_at trigger.
CREATE TABLE notification_settings (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id                 UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notify_days_before_due  INT NOT NULL DEFAULT 3,
    email_enabled           BOOLEAN NOT NULL DEFAULT FALSE,
    push_enabled            BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TRIGGER trg_notification_settings_updated_at
    BEFORE UPDATE ON notification_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
