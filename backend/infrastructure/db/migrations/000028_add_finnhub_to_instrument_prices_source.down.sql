-- ALTER instrument_prices source check constraint to revert 'finnhub' (Warning: this might fail if there are rows with source='finnhub')
ALTER TABLE instrument_prices DROP CONSTRAINT instrument_prices_source_check;
ALTER TABLE instrument_prices ADD CONSTRAINT instrument_prices_source_check CHECK (source IN ('collectapi','fonoloji','manual'));
