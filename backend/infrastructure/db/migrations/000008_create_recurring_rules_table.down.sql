ALTER TABLE transactions DROP CONSTRAINT IF EXISTS fk_transactions_recurring_rule;
DROP TABLE IF EXISTS recurring_rules;
