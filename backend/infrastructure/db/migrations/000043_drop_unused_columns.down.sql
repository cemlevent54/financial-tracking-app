-- Kolonlar varsayılan değerleriyle döner; account_type='other' ve eski
-- channel/scheduled_for/sent_at değerleri geri gelmez.
ALTER TABLE accounts
    ADD COLUMN account_type TEXT NOT NULL DEFAULT 'cash' CHECK (account_type IN ('cash','other'));

ALTER TABLE notifications
    ADD COLUMN channel       TEXT NOT NULL DEFAULT 'in_app' CHECK (channel IN ('in_app','email','push')),
    ADD COLUMN scheduled_for TIMESTAMPTZ NULL,
    ADD COLUMN sent_at       TIMESTAMPTZ NULL;
