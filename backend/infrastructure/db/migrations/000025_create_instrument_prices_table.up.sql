-- SPEC §2.22 (Faz 2.5) — CollectAPI (TR hisse) + Fonoloji (TR fon) ortak, global fiyat önbelleği.
CREATE TABLE instrument_prices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    instrument_code TEXT NOT NULL,
    instrument_type TEXT NOT NULL CHECK (instrument_type IN ('hisse','fon')),
    market          TEXT NOT NULL DEFAULT 'TR' CHECK (market IN ('TR','US')),
    price           NUMERIC(14,4) NOT NULL,
    currency        TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    price_date      DATE NOT NULL,
    source          TEXT NOT NULL CHECK (source IN ('collectapi','fonoloji','manual','finnhub')),
    fetched_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (instrument_code, instrument_type, price_date)
);
