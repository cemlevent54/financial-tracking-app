-- Faz 2.5 genişletme — Döviz ve Altın yatırım tipleri için instrument_type'a yeni değerler.
ALTER TABLE instrument_prices DROP CONSTRAINT IF EXISTS instrument_prices_instrument_type_check;
ALTER TABLE instrument_prices ADD CONSTRAINT instrument_prices_instrument_type_check
    CHECK (instrument_type IN ('hisse','fon','doviz','altin'));
