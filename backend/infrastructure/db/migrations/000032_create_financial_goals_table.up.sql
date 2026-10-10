-- Finansal hedefler (Hedefmetre). tracking_mode hedefin ilerlemesinin nasıl
-- ölçüleceğini belirler:
--   manual    → current_amount kullanıcı tarafından girilir
--   net_worth → güncel net varlık (nakit + yatırım − borç) otomatik hesaplanır
--   portfolio → güncel yatırım portföyü toplamı otomatik hesaplanır
--   cash      → güncel nakit toplamı otomatik hesaplanır
CREATE TABLE financial_goals (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name           TEXT NOT NULL,
    target_amount  NUMERIC(16,2) NOT NULL CHECK (target_amount > 0),
    current_amount NUMERIC(16,2) NULL CHECK (current_amount IS NULL OR current_amount >= 0),
    tracking_mode  TEXT NOT NULL DEFAULT 'manual'
                   CHECK (tracking_mode IN ('manual','net_worth','portfolio','cash')),
    currency       TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')),
    target_date    DATE NULL,
    note           TEXT NULL,
    is_active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_financial_goals_user_id ON financial_goals(user_id);

CREATE TRIGGER trg_financial_goals_updated_at
    BEFORE UPDATE ON financial_goals
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
