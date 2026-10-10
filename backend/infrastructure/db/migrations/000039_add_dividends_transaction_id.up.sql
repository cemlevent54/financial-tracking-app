-- Temettüyü kasaya yansıtma: ödeme, seçilen nakit hesaba "Temettü"
-- kategorisinde bir gelir işlemi olarak yazılır ve iki kayıt bağlanır.
-- İşlem İşlemler sayfasından silinirse bağ kopar (temettü kaydı kalır).
ALTER TABLE dividends
    ADD COLUMN transaction_id UUID NULL REFERENCES transactions(id) ON DELETE SET NULL;

CREATE UNIQUE INDEX uq_dividends_transaction_id ON dividends(transaction_id) WHERE transaction_id IS NOT NULL;
