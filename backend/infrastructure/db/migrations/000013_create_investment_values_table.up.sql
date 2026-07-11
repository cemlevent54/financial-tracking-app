-- SPEC §2.13 — investment_values tablosu. Her zaman yeni satır eklenebilir.
-- "Güncel değer" = en son entered_at (aynı value_date için birden fazla kayıt olabilir).
CREATE TABLE investment_values (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    investment_id UUID NOT NULL REFERENCES investments(id) ON DELETE CASCADE,
    value         NUMERIC(16,2) NOT NULL,
    value_date    DATE NOT NULL,
    entered_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    note          TEXT NULL
);

CREATE INDEX idx_investment_values_investment_id_value_date_entered_at
    ON investment_values(investment_id, value_date, entered_at);
