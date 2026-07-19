-- SPEC §2.21 (Faz 2.5) — Hisse/Fon adet hareketleri, append-only ledger.
-- Güncel adet = ilgili investment_id için tüm quantity_delta toplamı.
CREATE TABLE investment_unit_transactions (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    investment_id    UUID NOT NULL REFERENCES investments(id) ON DELETE CASCADE,
    quantity_delta   NUMERIC(18,4) NOT NULL,
    transaction_date DATE NOT NULL,
    entered_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    note             TEXT NULL
);

CREATE INDEX idx_investment_unit_transactions_investment_id_date
    ON investment_unit_transactions(investment_id, transaction_date, entered_at);
