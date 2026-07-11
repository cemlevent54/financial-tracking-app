-- SPEC §2.5 — accounts tablosu.
CREATE TABLE accounts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name         TEXT NOT NULL,
    account_type TEXT NOT NULL DEFAULT 'cash' CHECK (account_type IN ('cash','other')),
    currency     TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
