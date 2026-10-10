-- Fiyat-eşik alarmları: instrument_prices'taki son fiyat eşiği geçince
-- Telegram'a tek seferlik mesaj gönderilir (triggered_at dolar).
CREATE TABLE price_alerts (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    instrument_code TEXT NOT NULL,
    instrument_type TEXT NOT NULL CHECK (instrument_type IN ('hisse','fon','doviz','altin')),
    direction       TEXT NOT NULL CHECK (direction IN ('above','below')),
    threshold       NUMERIC(18,6) NOT NULL CHECK (threshold > 0),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    triggered_at    TIMESTAMPTZ NULL,
    triggered_price NUMERIC(18,6) NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_price_alerts_user_id ON price_alerts(user_id);
CREATE INDEX idx_price_alerts_pending ON price_alerts(is_active) WHERE triggered_at IS NULL;
