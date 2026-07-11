-- SPEC §2.12 — investments tablosu.
CREATE TABLE investments (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    investment_type_id UUID NOT NULL REFERENCES investment_types(id),
    name               TEXT NOT NULL,
    custody_name       TEXT NULL,
    currency           TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    is_active          BOOLEAN NOT NULL DEFAULT TRUE,
    note               TEXT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_investments_user_id ON investments(user_id);
