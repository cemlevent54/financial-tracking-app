DROP INDEX IF EXISTS uq_dividends_transaction_id;
ALTER TABLE dividends DROP COLUMN IF EXISTS transaction_id;
