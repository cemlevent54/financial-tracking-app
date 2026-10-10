-- Genel borçlar (kredi kartı dışı): banka kredisi, kişisel borç vb.
-- credit_cards'tan farklı olarak ekstre geçmişi tutulmaz; güncel kalan
-- bakiye doğrudan satırda saklanır ve net varlıkta borç olarak düşülür.
CREATE TABLE debts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    debt_type   TEXT NOT NULL CHECK (debt_type IN ('loan','personal')),
    balance     NUMERIC(14,2) NOT NULL CHECK (balance >= 0),
    currency    TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    lender      TEXT NULL,
    due_date    DATE NULL,
    note        TEXT NULL,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_debts_user_id ON debts(user_id);

CREATE TRIGGER trg_debts_updated_at
    BEFORE UPDATE ON debts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
