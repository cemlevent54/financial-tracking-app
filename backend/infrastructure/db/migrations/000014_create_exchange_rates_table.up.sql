-- SPEC §2.14 — exchange_rates tablosu (global, kullanıcıya bağlı değil).
CREATE TABLE exchange_rates (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    currency_pair  TEXT NOT NULL DEFAULT 'USDTRY',
    rate           NUMERIC(10,4) NOT NULL,
    effective_date DATE NOT NULL,
    source         TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','auto')),
    entered_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_exchange_rates_currency_pair_effective_date ON exchange_rates(currency_pair, effective_date);
