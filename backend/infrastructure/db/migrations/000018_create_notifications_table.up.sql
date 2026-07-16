-- SPEC §2.19 — notifications tablosu (in-app bildirimler).
CREATE TABLE notifications (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type                TEXT NOT NULL CHECK (type IN ('credit_card_due','recurring_upcoming','custom')),
    title               TEXT NOT NULL,
    message             TEXT NOT NULL,
    related_entity_type TEXT NULL,
    related_entity_id   UUID NULL,
    channel             TEXT NOT NULL DEFAULT 'in_app' CHECK (channel IN ('in_app','email','push')),
    is_read             BOOLEAN NOT NULL DEFAULT FALSE,
    scheduled_for       TIMESTAMPTZ NULL,
    sent_at             TIMESTAMPTZ NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user_id_created_at ON notifications(user_id, created_at);
CREATE INDEX idx_notifications_user_id_is_read ON notifications(user_id, is_read);
