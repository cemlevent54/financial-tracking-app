-- SPEC §2.16 — net_worth_snapshots tablosu.
CREATE TABLE net_worth_snapshots (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    snapshot_date        DATE NOT NULL,
    total_cash_try       NUMERIC(16,2) NOT NULL,
    total_investment_try NUMERIC(16,2) NOT NULL,
    total_debt_try       NUMERIC(16,2) NOT NULL,
    net_worth_try        NUMERIC(16,2) NOT NULL,
    exchange_rate_used   NUMERIC(10,4) NOT NULL,
    source               TEXT NOT NULL DEFAULT 'cron' CHECK (source IN ('cron','manual')),
    note                 TEXT NULL,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_net_worth_snapshots_user_id_snapshot_date ON net_worth_snapshots(user_id, snapshot_date);
