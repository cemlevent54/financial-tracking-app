-- up sonrası yeni tabloları, eski tabloların legacy şemasındaki kopyasıyla
-- karşılaştırır. Fark varsa hata verip durur.
CREATE FUNCTION pg_temp.assert_same(label text, expected text, actual text) RETURNS void AS $$
DECLARE
    n bigint;
BEGIN
    EXECUTE format('SELECT count(*) FROM ((%1$s EXCEPT ALL %2$s) UNION ALL (%2$s EXCEPT ALL %1$s)) d',
                   '(' || expected || ')', '(' || actual || ')') INTO n;
    IF n <> 0 THEN
        RAISE EXCEPTION '%: % satır farklı', label, n;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- 000040: kartlar ve borçlar → liabilities + liability_balances
SELECT pg_temp.assert_same('kartlar',
    $$SELECT id, user_id, name, bank_name, statement_day, due_day, is_active, created_at FROM legacy.credit_cards$$,
    $$SELECT id, user_id, name, lender, statement_day, due_day, is_active, created_at FROM liabilities WHERE kind = 'card'$$);
SELECT pg_temp.assert_same('kart ekstreleri',
    $$SELECT id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at FROM legacy.credit_card_balances$$,
    $$SELECT b.id, b.liability_id, b.balance, b.currency, b.snapshot_date, b.due_date, b.status, b.note, b.entered_at
      FROM liability_balances b JOIN liabilities l ON l.id = b.liability_id WHERE l.kind = 'card'$$);
SELECT pg_temp.assert_same('borçlar',
    $$SELECT id, user_id, debt_type, name, lender, due_date, note, is_active, created_at, updated_at, balance, currency, id, updated_at FROM legacy.debts$$,
    $$SELECT l.id, l.user_id, l.kind, l.name, l.lender, l.due_date, l.note, l.is_active, l.created_at, l.updated_at, b.balance, b.currency, b.id, b.entered_at
      FROM liabilities l JOIN liability_balances b ON b.liability_id = l.id WHERE l.kind IN ('loan','personal')$$);

-- 000041: LLM anahtarları, Telegram ve hatırlatma günü → user_integrations + users
SELECT pg_temp.assert_same('LLM anahtarları',
    $$SELECT id, user_id, provider, encrypted_key, key_hint, model, created_at, updated_at FROM legacy.llm_api_keys$$,
    $$SELECT id, user_id, provider, encrypted_secret, key_hint, config->>'model', created_at, updated_at
      FROM user_integrations WHERE provider IN ('claude','gemini')$$);
SELECT pg_temp.assert_same('Telegram ayarları',
    $$SELECT id, user_id, telegram_enabled, telegram_bot_token_encrypted, telegram_chat_id, updated_at FROM legacy.notification_settings$$,
    $$SELECT id, user_id, is_enabled, encrypted_secret, config->>'chat_id', updated_at FROM user_integrations WHERE provider = 'telegram'$$);
SELECT pg_temp.assert_same('hatırlatma günü ve users.updated_at',
    $$SELECT u.id, COALESCE(ns.notify_days_before_due, 3), u.updated_at
      FROM legacy.users u LEFT JOIN legacy.notification_settings ns ON ns.user_id = u.id$$,
    $$SELECT id, notify_days_before_due::int, updated_at FROM users$$);

-- 000044: fiyatlama sınıfı eski ad kuralıyla doldu; türler başka bir şey kaybetmedi
SELECT pg_temp.assert_same('fiyatlama sınıfı',
    $$SELECT * FROM (VALUES ('TR Hisse', 'hisse'), ('ABD HİSSE/ETF', 'hisse'), ('Yatırım Fonu', 'fon'), ('DÖVİZ', 'doviz'),
             ('doviz hesabı', 'doviz'), ('ALTIN', 'altin'), ('altin', 'altin'), ('ABD ETF', NULL), ('Kripto', NULL)) v$$,
    $$SELECT name, pricing_class FROM investment_types$$);
SELECT pg_temp.assert_same('yatırım türleri',
    $$SELECT id, user_id, name, color_hex, created_at FROM legacy.investment_types$$,
    $$SELECT id, user_id, name, color_hex, created_at FROM investment_types$$);
