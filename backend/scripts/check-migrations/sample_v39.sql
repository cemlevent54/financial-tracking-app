-- 39. sürüm şemasına örnek veri (check-migrations.sh). Her tabloda en az bir
-- satır vardır; şifreli değerler sahte metinlerdir.
BEGIN;

INSERT INTO users (id, email, password_hash, name, is_active, created_at, updated_at) VALUES
('a0000000-0000-4000-8000-000000000001', 'full@example.com',     'x', 'Dolu Ayar',    TRUE,  '2026-01-05 09:00+03', '2026-02-01 09:00+03'),
('a0000000-0000-4000-8000-000000000002', 'empty@example.com',    'x', 'Boş Ayar',     TRUE,  '2026-01-06 09:00+03', '2026-02-02 09:00+03'),
('a0000000-0000-4000-8000-000000000003', 'none@example.com',     'x', 'Ayarsız',      TRUE,  '2026-01-07 09:00+03', '2026-02-03 09:00+03'),
('a0000000-0000-4000-8000-000000000004', 'days@example.com',     'x', 'Sadece Gün',   FALSE, '2026-01-08 09:00+03', '2026-02-04 09:00+03');

INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES
('a0000000-0000-4000-8000-000000000001', 'hash', '2027-01-01');

INSERT INTO categories (id, user_id, name, type) VALUES
('c0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Market', 'expense'),
('c0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Temettü', 'income');

INSERT INTO accounts (id, user_id, name, account_type, currency, is_active) VALUES
('ac000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Vadesiz', 'cash',  'TRY', TRUE),
('ac000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Cüzdan',  'other', 'USD', TRUE),
('ac000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', 'Eski',    'cash',  'TRY', FALSE);

INSERT INTO cash_balances (account_id, balance, currency, balance_date) VALUES
('ac000000-0000-4000-8000-000000000001', 12847.50, 'TRY', '2026-06-01'),
('ac000000-0000-4000-8000-000000000002', 310.25, 'USD', '2026-06-02');

INSERT INTO recurring_rules (id, user_id, type, category_id, account_id, amount, day_of_month, start_date) VALUES
('ee000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'expense', 'c0000000-0000-4000-8000-000000000001', 'ac000000-0000-4000-8000-000000000001', 450.75, 5, '2026-01-01');

INSERT INTO transactions (id, user_id, type, category_id, account_id, amount, transaction_date, status, recurring_rule_id) VALUES
('7a000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'expense', 'c0000000-0000-4000-8000-000000000001', 'ac000000-0000-4000-8000-000000000001', 450.75, '2026-06-05', 'paid', 'ee000000-0000-4000-8000-000000000001'),
('7a000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'income',  'c0000000-0000-4000-8000-000000000002', NULL, 120.10, '2026-06-06', 'pending', NULL);

-- Kartlar: aktif (3 ekstre, ikisi aynı gün), pasif, ekstresiz.
INSERT INTO credit_cards (id, user_id, name, bank_name, statement_day, due_day, is_active, created_at) VALUES
('cc000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Bonus',    'Garanti', 15, 25, TRUE,  '2026-01-10 10:00+03'),
('cc000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Eski Kart', NULL,   NULL, NULL, FALSE, '2026-01-11 10:00+03'),
('cc000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', 'Boş Kart', 'Akbank', 1, 31, TRUE,  '2026-01-12 10:00+03');
INSERT INTO credit_card_balances (id, credit_card_id, balance, currency, snapshot_date, due_date, status, note, entered_at) VALUES
('cb000000-0000-4000-8000-000000000001', 'cc000000-0000-4000-8000-000000000001', 8420.35, 'TRY', '2026-05-15', '2026-05-25', 'paid',    'Mayıs', '2026-05-15 12:00+03'),
('cb000000-0000-4000-8000-000000000002', 'cc000000-0000-4000-8000-000000000001', 9110.00, 'TRY', '2026-06-15', '2026-06-25', 'pending', NULL,    '2026-06-15 12:00+03'),
('cb000000-0000-4000-8000-000000000003', 'cc000000-0000-4000-8000-000000000001', 9215.60, 'TRY', '2026-06-15', '2026-06-25', 'pending', 'Düzeltme', '2026-06-15 13:00+03'),
('cb000000-0000-4000-8000-000000000004', 'cc000000-0000-4000-8000-000000000002', -15.20,  'USD', '2026-03-01', NULL,         'pending', NULL,    '2026-03-01 12:00+03');

INSERT INTO debts (id, user_id, name, debt_type, balance, currency, lender, due_date, note, is_active, created_at, updated_at) VALUES
('de000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'İhtiyaç Kredisi', 'loan',     48250.90, 'TRY', 'Ziraat', '2027-06-01', '24 ay', TRUE,  '2026-02-01 10:00+03', '2026-06-20 10:00+03'),
('de000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Arkadaş',         'personal', 250.00,   'USD', NULL,     NULL,         NULL,    TRUE,  '2026-03-01 10:00+03', '2026-03-01 10:00+03'),
('de000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', 'Kapanan Kredi',   'loan',     0.00,     'TRY', 'İş',     NULL,         NULL,    FALSE, '2026-01-15 10:00+03', '2026-05-01 10:00+03');

INSERT INTO investment_types (id, user_id, name, color_hex) VALUES
('17000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'TR Hisse',      '#111111'),
('17000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'ABD HİSSE/ETF', '#222222'),
('17000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000001', 'Yatırım Fonu',  '#333333'),
('17000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000001', 'DÖVİZ',         '#444444'),
('17000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000001', 'doviz hesabı',  '#555555'),
('17000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000001', 'ALTIN',         '#666666'),
('17000000-0000-4000-8000-000000000007', 'a0000000-0000-4000-8000-000000000001', 'altin',         '#777777'),
('17000000-0000-4000-8000-000000000008', 'a0000000-0000-4000-8000-000000000001', 'ABD ETF',       '#888888'),
('17000000-0000-4000-8000-000000000009', 'a0000000-0000-4000-8000-000000000002', 'Kripto',        '#999999');

INSERT INTO investments (id, user_id, investment_type_id, name, currency, symbol_code, instrument_market) VALUES
('10000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', '17000000-0000-4000-8000-000000000001', 'THY', 'TRY', 'THYAO', 'TR'),
('10000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', '17000000-0000-4000-8000-000000000009', 'BTC', 'USD', NULL, NULL);
INSERT INTO investment_values (investment_id, value, value_date, source) VALUES
('10000000-0000-4000-8000-000000000001', 31250.40, '2026-06-10', 'auto'),
('10000000-0000-4000-8000-000000000002', 900.00, '2026-06-10', 'manual');
INSERT INTO investment_unit_transactions (investment_id, quantity_delta, transaction_date) VALUES
('10000000-0000-4000-8000-000000000001', 100, '2026-06-01');
INSERT INTO instrument_prices (instrument_code, instrument_type, market, price, price_date, source) VALUES
('THYAO', 'hisse', 'TR', 312.5040, '2026-06-10', 'manual');
INSERT INTO dividends (investment_id, amount, payment_date, transaction_id) VALUES
('10000000-0000-4000-8000-000000000001', 120.10, '2026-06-06', '7a000000-0000-4000-8000-000000000002');
INSERT INTO exchange_rates (rate, effective_date) VALUES (41.2500, '2026-06-01');
INSERT INTO net_worth_snapshots (user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try, net_worth_try, exchange_rate_used) VALUES
('a0000000-0000-4000-8000-000000000001', '2026-06-01', 25645.31, 31250.40, 67779.00, -10883.29, 41.25);

INSERT INTO api_keys (id, user_id, name, key_prefix, key_hash) VALUES
('af000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Zapier', 'ft_app_ab12', 'hash');
INSERT INTO audit_logs (user_id, api_key_id, actor_type, http_method, endpoint, status_code) VALUES
('a0000000-0000-4000-8000-000000000001', 'af000000-0000-4000-8000-000000000001', 'api_key', 'GET', '/api/v1/debts', 200);
INSERT INTO notifications (user_id, type, title, message, related_entity_type, related_entity_id, channel, is_read, scheduled_for, sent_at) VALUES
('a0000000-0000-4000-8000-000000000001', 'credit_card_due', 'Kart', 'Yaklaşıyor', 'credit_card_balance', 'cb000000-0000-4000-8000-000000000003', 'in_app', FALSE, NULL, NULL),
('a0000000-0000-4000-8000-000000000001', 'custom', 'Eski', 'Kanal bilgisi olan', NULL, NULL, 'email', TRUE, '2026-06-01', '2026-06-01');

-- Bildirim ayarları: Telegram dolu, tamamen boş, yalnızca chat_id + 0 gün.
-- 000...03 kullanıcısının satırı yoktur.
INSERT INTO notification_settings (id, user_id, notify_days_before_due, email_enabled, push_enabled, telegram_enabled, telegram_bot_token_encrypted, telegram_chat_id, updated_at) VALUES
('f0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 5, TRUE,  FALSE, TRUE,  'enc:telegram-token', '-100123456', '2026-04-01 10:00+03'),
('f0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', 3, FALSE, FALSE, FALSE, NULL, NULL, '2026-04-02 10:00+03'),
('f0000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000004', 0, FALSE, TRUE,  FALSE, NULL, '42', '2026-04-03 10:00+03');

INSERT INTO llm_api_keys (id, user_id, provider, encrypted_key, key_hint, model, created_at, updated_at) VALUES
('11a00000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'claude', 'enc:claude-key', 'ab12', 'model-x', '2026-03-01 10:00+03', '2026-03-02 10:00+03'),
('11a00000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'gemini', 'enc:gemini-key', 'cd34', NULL,      '2026-03-03 10:00+03', '2026-03-03 10:00+03');

INSERT INTO financial_goals (user_id, name, target_amount, current_amount) VALUES
('a0000000-0000-4000-8000-000000000001', 'Acil durum', 100000, 25000);
INSERT INTO price_alerts (user_id, instrument_code, instrument_type, direction, threshold) VALUES
('a0000000-0000-4000-8000-000000000001', 'THYAO', 'hisse', 'above', 350);
INSERT INTO ai_insights (user_id, provider, model, period_start, period_end, content) VALUES
('a0000000-0000-4000-8000-000000000001', 'claude', 'model-x', '2026-05-01', '2026-05-31', 'Yorum');
INSERT INTO background_jobs (id, user_id, kind, status, total) VALUES
('b0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'investments.compute_all', 'completed', 1);

COMMIT;
