-- Eski üç tabloyu geri kurar. debts yalnızca güncel bakiyeyi tutabildiği için
-- borçların en son bakiyesi dönülür, önceki bakiye satırları kaybolur.
CREATE TABLE credit_cards (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    bank_name      TEXT NULL,
    statement_day  SMALLINT NULL,
    due_day        SMALLINT NULL,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_credit_cards_user_id ON credit_cards(user_id);

CREATE TABLE credit_card_balances (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_card_id  UUID NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE,
    balance         NUMERIC(14,2) NOT NULL,
    currency        TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    snapshot_date   DATE NOT NULL,
    due_date        DATE NULL,
    status          TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid')),
    note            TEXT NULL,
    entered_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_credit_card_balances_card_id_snapshot_date ON credit_card_balances(credit_card_id, snapshot_date);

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

INSERT INTO credit_cards (id, user_id, name, bank_name, statement_day, due_day, is_active, created_at)
SELECT id, user_id, name, lender, statement_day, due_day, is_active, created_at
FROM liabilities WHERE kind = 'card';

INSERT INTO credit_card_balances (id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at)
SELECT lb.id, lb.liability_id, lb.balance, lb.currency, lb.snapshot_date, lb.due_date, lb.status, lb.note, lb.entered_at
FROM liability_balances lb
JOIN liabilities l ON l.id = lb.liability_id
WHERE l.kind = 'card';

INSERT INTO debts (id, user_id, name, debt_type, balance, currency, lender, due_date, note, is_active, created_at, updated_at)
SELECT l.id, l.user_id, l.name, l.kind, COALESCE(latest.balance, 0), COALESCE(latest.currency, l.currency),
       l.lender, l.due_date, l.note, l.is_active, l.created_at, l.updated_at
FROM liabilities l
LEFT JOIN LATERAL (
    SELECT lb.balance, lb.currency FROM liability_balances lb
    WHERE lb.liability_id = l.id
    ORDER BY lb.snapshot_date DESC, lb.entered_at DESC LIMIT 1
) latest ON true
WHERE l.kind IN ('loan','personal');

DROP TABLE liability_balances;
DROP TABLE liabilities;
