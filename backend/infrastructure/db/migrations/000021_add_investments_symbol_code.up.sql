-- SPEC §2.12 (Faz 2.5) — Hisse/Fon kodu; NULL ise eski manuel-TL-girişi modeli aynen çalışır.
ALTER TABLE investments ADD COLUMN symbol_code TEXT NULL;
