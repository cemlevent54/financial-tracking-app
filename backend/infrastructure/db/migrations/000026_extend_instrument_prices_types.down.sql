ALTER TABLE instrument_prices DROP CONSTRAINT IF EXISTS instrument_prices_instrument_type_check;
ALTER TABLE instrument_prices ADD CONSTRAINT instrument_prices_instrument_type_check
    CHECK (instrument_type IN ('hisse','fon'));
