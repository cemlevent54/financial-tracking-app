-- AI Portföy Yorumcusu çıktıları (aylık cron veya isteğe bağlı üretim).
CREATE TABLE ai_insights (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider     TEXT NOT NULL CHECK (provider IN ('claude','gemini')),
    model        TEXT NOT NULL,
    period_start DATE NOT NULL,
    period_end   DATE NOT NULL,
    content      TEXT NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_ai_insights_user_created ON ai_insights(user_id, created_at DESC);
