-- Pasif gelir (temettü) takibi. ABD hisseleri için Finnhub /stock/dividend
-- ile otomatik (source='finnhub'), TR hisseleri için manuel (source='manual')
-- girilir. amount = o ödemede alınan toplam tutar (hisse başı × adet).
CREATE TABLE dividends (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    investment_id   UUID NOT NULL REFERENCES investments(id) ON DELETE CASCADE,
    amount          NUMERIC(16,4) NOT NULL CHECK (amount > 0),
    per_share       NUMERIC(16,6) NULL CHECK (per_share IS NULL OR per_share > 0),
    currency        TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    payment_date    DATE NOT NULL,
    ex_date         DATE NULL,
    source          TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','finnhub')),
    note            TEXT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_dividends_investment_id ON dividends(investment_id);
CREATE INDEX idx_dividends_payment_date ON dividends(payment_date);
-- Otomatik çekim idempotent olsun: aynı yatırım + ex-date için tek finnhub kaydı.
CREATE UNIQUE INDEX uq_dividends_finnhub ON dividends(investment_id, ex_date) WHERE source = 'finnhub';
