-- SPEC §2.18 — audit_logs tablosu.
CREATE TABLE audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NULL REFERENCES users(id) ON DELETE SET NULL,
    api_key_id  UUID NULL REFERENCES api_keys(id) ON DELETE SET NULL,
    actor_type  TEXT NOT NULL CHECK (actor_type IN ('user','api_key','system')),
    http_method TEXT NOT NULL,
    endpoint    TEXT NOT NULL,
    status_code INT NOT NULL,
    ip_address  TEXT NULL,
    entity_type TEXT NULL,
    entity_id   UUID NULL,
    action      TEXT NULL CHECK (action IN ('create','read','update','delete')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_audit_logs_user_id_created_at ON audit_logs(user_id, created_at);
CREATE INDEX idx_audit_logs_api_key_id_created_at ON audit_logs(api_key_id, created_at);
CREATE INDEX idx_audit_logs_endpoint ON audit_logs(endpoint);
