-- Otomatik fiyatlama sınıfı artık türün adından çıkarılmaz, kolonda tutulur.
-- NULL = elle fiyatlanan tür. Mevcut satırlar eski ad kuralıyla doldurulur.
ALTER TABLE investment_types
    ADD COLUMN pricing_class TEXT NULL CHECK (pricing_class IN ('hisse','fon','doviz','altin'));

UPDATE investment_types
SET pricing_class = CASE
    WHEN LOWER(name) LIKE '%hisse%' THEN 'hisse'
    WHEN LOWER(name) LIKE '%fon%' THEN 'fon'
    WHEN LOWER(name) LIKE '%döviz%' OR LOWER(name) LIKE '%doviz%' THEN 'doviz'
    WHEN LOWER(name) LIKE '%altın%' OR LOWER(name) LIKE '%altin%' THEN 'altin'
END;
