-- SPEC §2.8 — recurring_rules tablosu.
CREATE TABLE recurring_rules (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type         TEXT NOT NULL CHECK (type IN ('income','expense')),
    category_id  UUID NOT NULL REFERENCES categories(id),
    account_id   UUID NULL REFERENCES accounts(id),
    amount       NUMERIC(14,2) NOT NULL,
    currency     TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    frequency    TEXT NOT NULL DEFAULT 'monthly' CHECK (frequency IN ('monthly','yearly')),
    day_of_month SMALLINT NOT NULL CHECK (day_of_month BETWEEN 1 AND 31),
    start_date   DATE NOT NULL,
    end_date     DATE NULL,
    is_active    BOOLEAN NOT NULL DEFAULT TRUE,
    note         TEXT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_recurring_rules_user_id ON recurring_rules(user_id);

-- transactions.recurring_rule_id migration 000007'de FK'sız eklenmişti; şimdi bağlanıyor.
ALTER TABLE transactions
    ADD CONSTRAINT fk_transactions_recurring_rule
    FOREIGN KEY (recurring_rule_id) REFERENCES recurring_rules(id);
