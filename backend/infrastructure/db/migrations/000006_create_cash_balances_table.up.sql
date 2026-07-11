-- SPEC §2.6 — cash_balances tablosu. Her güncelleme yeni satır, var olan satır değiştirilmez.
CREATE TABLE cash_balances (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id   UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    balance      NUMERIC(14,2) NOT NULL,
    currency     TEXT NOT NULL CHECK (currency IN ('TRY','USD')),
    balance_date DATE NOT NULL,
    entered_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    note         TEXT
);

CREATE INDEX idx_cash_balances_account_id_balance_date ON cash_balances(account_id, balance_date);
