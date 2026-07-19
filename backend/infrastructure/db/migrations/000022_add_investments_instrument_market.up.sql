-- SPEC §2.12 (Faz 2.5) — symbol_code dolu olduğunda hangi piyasaya ait olduğunu belirtir.
ALTER TABLE investments ADD COLUMN instrument_market TEXT NULL CHECK (instrument_market IN ('TR','US'));
