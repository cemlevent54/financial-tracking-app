-- "Transfer" işlem tipi — kasadan portföye (veya başka bir varlık kovasına)
-- para taşımayı gelir/gider raporlarını kirletmeden kaydetmek için.
-- Net varlık hesaplaması zaten sadece type='income'/'expense' filtreleyen
-- sorgular yerine ham kasa/portföy bakiyelerini kullandığından etkilenmez;
-- analytics/dashboard sorguları type='income' veya type='expense' filtreli
-- olduğundan transfer kayıtları otomatik olarak dışarıda kalır.
ALTER TABLE categories DROP CONSTRAINT IF EXISTS categories_type_check;
ALTER TABLE categories ADD CONSTRAINT categories_type_check
    CHECK (type IN ('income','expense','transfer'));

ALTER TABLE transactions DROP CONSTRAINT IF EXISTS transactions_type_check;
ALTER TABLE transactions ADD CONSTRAINT transactions_type_check
    CHECK (type IN ('income','expense','transfer'));

ALTER TABLE recurring_rules DROP CONSTRAINT IF EXISTS recurring_rules_type_check;
ALTER TABLE recurring_rules ADD CONSTRAINT recurring_rules_type_check
    CHECK (type IN ('income','expense','transfer'));
