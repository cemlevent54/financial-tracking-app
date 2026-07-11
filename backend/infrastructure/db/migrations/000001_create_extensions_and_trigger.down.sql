-- pgcrypto extension'ı düşürülmez (gen_random_uuid tüm tablolarca kullanılır) — no-op.
DROP FUNCTION IF EXISTS set_updated_at();
