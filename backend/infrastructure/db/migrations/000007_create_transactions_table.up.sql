-- SPEC §2.7 — transactions tablosu.
-- Not: recurring_rule_id, recurring_rules tablosu henüz oluşturulmadığı için FK kısıtı olmadan
-- eklenir; ilgili FK, recurring_rules migration'ında ALTER TABLE ile sonradan bağlanacak.
CREATE TABLE transactions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type              TEXT NOT NULL CHECK (type IN ('income','expense')),
    category_id       UUID NOT NULL REFERENCES categories(id),
    account_id        UUID NULL REFERENCES accounts(id),
    amount            NUMERIC(14,2) NOT NULL,
    currency          TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    transaction_date  DATE NOT NULL,
    status            TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid')),
    is_recurring      BOOLEAN NOT NULL DEFAULT FALSE,
    recurring_rule_id UUID NULL,
    note              TEXT,
    entered_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user_id_transaction_date ON transactions(user_id, transaction_date);
CREATE INDEX idx_transactions_user_id_type_category_id ON transactions(user_id, type, category_id);
CREATE INDEX idx_transactions_status ON transactions(status);

CREATE TRIGGER trg_transactions_updated_at
    BEFORE UPDATE ON transactions
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
