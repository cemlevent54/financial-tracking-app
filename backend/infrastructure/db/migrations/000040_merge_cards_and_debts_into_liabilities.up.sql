-- Kredi kartları ve genel borçlar tek modelde: liabilities (kind) + her bakiye
-- girişi yeni satır olan liability_balances. Mevcut ID'ler aynen korunur.
CREATE TABLE liabilities (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('card','loan','personal')),
    name           TEXT NOT NULL,
    lender         TEXT NULL,
    statement_day  SMALLINT NULL,
    due_day        SMALLINT NULL,
    due_date       DATE NULL,
    currency       TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    note           TEXT NULL,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_liabilities_user_id ON liabilities(user_id);

CREATE TRIGGER trg_liabilities_updated_at
    BEFORE UPDATE ON liabilities
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE liability_balances (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    liability_id   UUID NOT NULL REFERENCES liabilities(id) ON DELETE CASCADE,
    balance        NUMERIC(14,2) NOT NULL,
    currency       TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    snapshot_date  DATE NOT NULL,
    due_date       DATE NULL,
    status         TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid')),
    note           TEXT NULL,
    entered_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_liability_balances_liability_id_snapshot_date ON liability_balances(liability_id, snapshot_date);

INSERT INTO liabilities (id, user_id, kind, name, lender, statement_day, due_day, is_active, created_at, updated_at)
SELECT id, user_id, 'card', name, bank_name, statement_day, due_day, is_active, created_at, created_at
FROM credit_cards;

INSERT INTO liability_balances (id, liability_id, balance, currency, snapshot_date, due_date, status, note, entered_at)
SELECT id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at
FROM credit_card_balances;

INSERT INTO liabilities (id, user_id, kind, name, lender, due_date, currency, note, is_active, created_at, updated_at)
SELECT id, user_id, debt_type, name, lender, due_date, currency, note, is_active, created_at, updated_at
FROM debts;

-- Borcun güncel bakiyesi tek satır olur; satırın ID'si borcun ID'sidir, böylece
-- up/down/up sonrasında da aynı kalır.
INSERT INTO liability_balances (id, liability_id, balance, currency, snapshot_date, status, entered_at)
SELECT id, id, balance, currency, updated_at::date, 'pending', updated_at
FROM debts;

DROP TABLE credit_card_balances;
DROP TABLE credit_cards;
DROP TABLE debts;
