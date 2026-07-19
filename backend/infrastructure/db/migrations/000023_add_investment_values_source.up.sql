-- SPEC §2.13 (Faz 2.5) — auto: compute_instrument_investment_values cron'unun yazdığı satır; manual: kullanıcı girişi.
ALTER TABLE investment_values ADD COLUMN source TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','auto'));
