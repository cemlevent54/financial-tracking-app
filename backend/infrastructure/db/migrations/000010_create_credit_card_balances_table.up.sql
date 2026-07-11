-- SPEC §2.10 — credit_card_balances tablosu. Her ekstre/bakiye girişi her zaman yeni satır.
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
