# Kişisel Finans Yönetim Uygulaması — Spesifikasyon (Son Durum)

Next.js frontend + Go backend + PostgreSQL (Supabase) ile çalışan, çok kullanıcılı kişisel finans takip uygulamasının **uygulanmış haliyle** teknik dokümanı. Görev listesi (`TODO.md`) kaldırıldı; tamamlanan işler bu dokümana işlendi, açık kalanlar [§10 Açık İşler](#10-açık-işler-ve-gelecek-fazlar) bölümündedir.

## İçindekiler

- [1. Genel Bakış](#1-genel-bakış)
- [2. Veritabanı Tasarımı](#2-veritabanı-tasarımı)
- [3. Backend (Go)](#3-backend-go)
- [4. API](#4-api)
- [5. Arka Plan Görevleri (Worker)](#5-arka-plan-görevleri-worker)
- [6. Dış Entegrasyonlar](#6-dış-entegrasyonlar)
- [7. Frontend (Next.js)](#7-frontend-nextjs)
- [8. Temel İş Kuralları](#8-temel-iş-kuralları)
- [9. Fazlar ve Kararlar](#9-fazlar-ve-kararlar)
- [10. Açık İşler ve Gelecek Fazlar](#10-açık-işler-ve-gelecek-fazlar)
- [11. Repo Yapısı ve Geliştirme Kuralları](#11-repo-yapısı-ve-geliştirme-kuralları)

---

## 1. Genel Bakış

### 1.1 Amaç
Gelir, gider, kredi kartı borcu, genel borçlar ve yatırım portföyünü tek yerden yönetmek; net varlığı (nakit + yatırım − borç) güncel ve geçmişe dönük izlemek. Login ile korunan, çok kullanıcılı bir web uygulaması (PWA olarak telefona kurulabilir).

### 1.2 Teknoloji Yığını

| Katman | Teknoloji |
|---|---|
| Frontend | Next.js 15 (App Router), React 19, TypeScript, Tailwind CSS, Radix UI, Recharts, sonner |
| Backend | Go 1.26+, `chi` router, REST API, Swagger (`swaggo`) |
| Veritabanı | PostgreSQL 15+ (Supabase üzerinde, sadece veritabanı olarak) |
| DB sürücüsü | `jackc/pgx/v5` + `pgxpool` |
| Kimlik doğrulama | JWT access token + opaque refresh token (httpOnly cookie); harici erişim için API anahtarı |
| Zamanlı görevler | Ayrı `cmd/worker` süreci, `robfig/cron` |
| Migration | `golang-migrate` (migration'lar binary'ye gömülü, `cmd/migrate`) |
| Sırların saklanması | AES-256-GCM (`internal/secrets`, `SECRETS_ENCRYPTION_KEY`) |

### 1.3 Temel Tasarım İlkeleri
- **İzole veri:** Her kullanıcı yalnızca kendi verisini görür; kullanıcıya ait tablolarda `user_id` bulunur. Piyasa verisi (`exchange_rates`, `instrument_prices`) globaldir.
- **Tarih ayrımı:** Kayıtlarda "ait olduğu tarih" (`*_date`) ile "sisteme girildiği an" (`entered_at`) ayrı tutulur.
- **Ekleme bazlı geçmiş:** Kasa bakiyesi, kart ekstresi, borç bakiyesi, yatırım değeri ve adet hareketleri her güncellemede **yeni satır** olarak eklenir; böylece geçmiş hiçbir zaman ezilmez ve geçmişe dönük raporlar mümkündür.
- **TRY bazlı hesap:** Tüm toplamlar TRY'dir; USD çevrimleri her yerde `exchange_rates` (USDTRY) üzerinden yapılır. Kur yoksa tahmin yazılmaz (hata ya da `missing_usd_rate` işareti).
- **Sırlar dışarı sızmaz:** Kullanıcıya ait üçüncü taraf sırlar (LLM anahtarı, Telegram bot token) şifreli saklanır ve API yanıtlarında asla dönmez. Uygulamanın kendi API anahtarları yalnızca hash'lenmiş tutulur.
- **Aynı API, farklı kimlik:** API anahtarıyla gelen istekler de aynı `/api/v1/...` uç noktalarını kullanır.
- **Denetlenebilirlik:** Mutasyon istekleri `audit_logs` tablosuna yazılır.

### 1.4 Supabase Kullanımı
Supabase yalnızca **yönetilen PostgreSQL** olarak kullanılır; Supabase Auth/Storage/Realtime/PostgREST kullanılmaz. Go backend Postgres'e `pgx` ile doğrudan bağlanır ve kendi auth'unu yönetir; frontend yalnızca Go API'ye bağımlıdır.

İki bağlantı dizesi vardır:
- **Direct connection** (`DATABASE_URL`, port 5432): migration'lar (DDL + advisory lock).
- **Pooler / Supavisor** (`DATABASE_POOL_URL`, port 6543, transaction modu): API ve worker'ın normal trafiği.

---

## 2. Veritabanı Tasarımı

### 2.1 Ortak Konvansiyonlar
- **Birincil anahtar:** `id UUID PRIMARY KEY DEFAULT gen_random_uuid()` (`pgcrypto`, migration 000001).
- **Enum yerine `TEXT + CHECK`:** Değer eklemek basit bir migration ile `CHECK` kısıtını değiştirmektir (`ALTER TYPE` gerekmez).
- **Zaman:** `TIMESTAMPTZ`; yalnızca tarih için `DATE`.
- **`updated_at`:** Ortak `set_updated_at()` trigger fonksiyonu, `updated_at` olan her tabloya `BEFORE UPDATE` trigger'ı olarak bağlanır.
- **Para:** `NUMERIC(14,2)`; büyük toplamlar `NUMERIC(16,2)`, fiyat/adet daha yüksek hassasiyet.
- **Para birimi:** `currency TEXT CHECK (currency IN ('TRY','USD'))`.

### 2.2 Tablo ve İlişki Özeti

24 tablo (`schema_migrations` hariç):

```
users                  (1) ── (N) kullanıcıya ait tüm tablolar (user_id)
users                  (1) ── (N) refresh_tokens, api_keys, user_integrations
api_keys               (1) ── (N) audit_logs
categories             (1) ── (N) transactions, recurring_rules
accounts               (1) ── (N) cash_balances, transactions
recurring_rules        (1) ── (N) transactions
liabilities            (1) ── (N) liability_balances    (kart, kredi, kişisel borç)
investment_types       (1) ── (N) investments
investments            (1) ── (N) investment_values, investment_unit_transactions, dividends
dividends              (N) ── (0..1) transactions        (kasaya yansıtılan temettü)
financial_goals, price_alerts, ai_insights, notifications, net_worth_snapshots  (kullanıcı bazlı)
exchange_rates, instrument_prices                        (global piyasa verisi)
```

### 2.3 Kullanıcı ve Kimlik

#### `users`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| email | TEXT UNIQUE NOT NULL | Tekrar kayıt `409 auth.email_exists` döner |
| password_hash | TEXT NOT NULL | bcrypt |
| name | TEXT NOT NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| last_login_at | TIMESTAMPTZ NULL | |
| notify_days_before_due | SMALLINT NOT NULL DEFAULT 3 CHECK 0–365 | Kart son ödeme günü kaç gün önceden hatırlatılsın (000041) |
| created_at / updated_at | TIMESTAMPTZ | trigger ile güncellenir |

#### `refresh_tokens`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users ON DELETE CASCADE | |
| token_hash | TEXT NOT NULL | Ham token saklanmaz |
| user_agent, ip_address | TEXT NULL | |
| expires_at | TIMESTAMPTZ NOT NULL | |
| revoked_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ | |

#### `api_keys` (uygulamaya harici erişim)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| name | TEXT NOT NULL | "Zapier" vb. |
| key_prefix | TEXT NOT NULL | ör. `ft_app_ab12` |
| key_hash | TEXT NOT NULL | SHA-256; ham anahtar yalnızca oluşturulurken bir kez gösterilir |
| expires_at | DATE NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| last_used_at, revoked_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ | |

Format: `ft_app_{32+ karakter}`.

#### `user_integrations` (000041 — kullanıcının Claude/Gemini anahtarı ve Telegram bot'u)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users ON DELETE CASCADE | |
| provider | TEXT CHECK IN ('claude','gemini','telegram') | `UNIQUE (user_id, provider)` |
| encrypted_secret | TEXT NULL | AES-256-GCM; sağlayıcıya gönderilmesi gerektiği için hash değil şifreleme. Yalnızca Telegram satırında boş olabilir (CHECK) |
| key_hint | TEXT NULL | LLM anahtarının son 4 karakteri; API yalnızca bunu döner. Telegram'da boştur, API "ayarlı mı" döner |
| config | JSONB DEFAULT '{}' | LLM: `model`; Telegram: `chat_id`. Boş değer yazılmaz |
| is_enabled | BOOLEAN DEFAULT TRUE | Telegram bildirimleri açık mı |
| created_at / updated_at | TIMESTAMPTZ | |

`GET/PUT /settings/notifications` yanıtı `users.notify_days_before_due` ile Telegram satırını birleştirir; güncelleme ikisini tek transaction'da yazar. Telegram satırı yoksa kanal kapalı döner.

### 2.4 Nakit ve İşlemler

#### `categories`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| name | TEXT NOT NULL | |
| type | TEXT CHECK IN ('income','expense','transfer') | `transfer` 000027 ile eklendi |
| color_hex | TEXT NOT NULL DEFAULT '#94A3B8' | |
| icon | TEXT NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | Soft delete |
| created_at / updated_at | TIMESTAMPTZ | |

#### `accounts`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| name | TEXT NOT NULL | |
| currency | TEXT DEFAULT 'TRY' | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| created_at | TIMESTAMPTZ | |

#### `cash_balances` — her güncelleme yeni satır
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| account_id | UUID FK → accounts ON DELETE CASCADE | |
| balance | NUMERIC(14,2) NOT NULL | |
| currency | TEXT | |
| balance_date | DATE NOT NULL | |
| entered_at | TIMESTAMPTZ | |
| note | TEXT NULL | |

Güncel bakiye = hesabın en son (`balance_date`, `entered_at`) satırı. Ödenen işlemler kasaya yeni bakiye satırı olarak yansır (bkz. §8.4).

#### `transactions`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| type | TEXT CHECK IN ('income','expense','transfer') | |
| transfer_direction | TEXT NOT NULL DEFAULT 'out' CHECK IN ('in','out') | 000029; yalnızca `transfer` için anlamlı (alış `out`, satış `in`) |
| category_id | UUID FK → categories | |
| account_id | UUID NULL FK → accounts | |
| amount | NUMERIC(14,2) NOT NULL | |
| currency | TEXT DEFAULT 'TRY' | |
| transaction_date | DATE NOT NULL | |
| status | TEXT DEFAULT 'pending' CHECK IN ('pending','paid') | |
| is_recurring | BOOLEAN DEFAULT FALSE | |
| recurring_rule_id | UUID NULL FK → recurring_rules | |
| note | TEXT NULL | |
| entered_at / updated_at | TIMESTAMPTZ | |

İndeksler: `(user_id, transaction_date)`, `(user_id, type, category_id)`, `(status)`.

#### `recurring_rules`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| type | TEXT CHECK IN ('income','expense','transfer') | |
| category_id | UUID FK → categories | |
| account_id | UUID NULL FK → accounts | |
| amount | NUMERIC(14,2) NOT NULL | |
| currency | TEXT DEFAULT 'TRY' | |
| frequency | TEXT DEFAULT 'monthly' CHECK IN ('monthly','yearly') | `yearly` yalnızca `start_date`'in ayında üretilir |
| day_of_month | SMALLINT CHECK 1–31 | |
| start_date / end_date | DATE / DATE NULL | |
| is_active | BOOLEAN DEFAULT TRUE | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ | |

### 2.5 Borçlar

Kredi kartları ve diğer borçlar tek modeldedir (000040); `/credit-cards` ve `/debts` uçları aynı tabloları `kind` ile ayırarak okur.

#### `liabilities`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users ON DELETE CASCADE | |
| kind | TEXT CHECK IN ('card','loan','personal') | Kredi kartı / banka kredisi / kişisel borç. `/credit-cards` yalnızca `card`, `/debts` yalnızca diğerlerini görür |
| name | TEXT NOT NULL | |
| lender | TEXT NULL | Kartta banka adı (API'de `bank_name`), borçta alacaklı |
| statement_day / due_day | SMALLINT NULL | Yalnızca kart |
| due_date | DATE NULL | Yalnızca borç |
| currency | TEXT DEFAULT 'TRY' | Borcun para birimi; kartta ekstre satırındaki geçerlidir |
| note | TEXT NULL | |
| is_active | BOOLEAN DEFAULT TRUE | Soft delete |
| created_at / updated_at | TIMESTAMPTZ | |

#### `liability_balances` — her ekstre / bakiye değişikliği yeni satır
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| liability_id | UUID FK → liabilities ON DELETE CASCADE | |
| balance | NUMERIC(14,2) NOT NULL | |
| currency | TEXT DEFAULT 'TRY' | |
| snapshot_date | DATE NOT NULL | |
| due_date | DATE NULL | Kart ekstresinin son ödeme günü |
| status | TEXT DEFAULT 'pending' CHECK IN ('pending','paid') | |
| note | TEXT NULL | |
| entered_at | TIMESTAMPTZ | |

Güncel borç = en son (`snapshot_date`, `entered_at`) satırı. Borç güncellemesinde bakiye ya da para birimi değiştiyse yeni satır eklenir; yalnızca ad, not vb. değiştiyse eklenmez.

### 2.6 Yatırımlar

#### `investment_types`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| name | TEXT NOT NULL | |
| color_hex | TEXT NOT NULL | |
| pricing_class | TEXT NULL CHECK IN ('hisse','fon','doviz','altin') | 000044; otomatik fiyatlama sınıfı, NULL = elle (bkz. §8.6) |
| created_at | TIMESTAMPTZ | |

#### `investments`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| investment_type_id | UUID FK → investment_types | |
| name | TEXT NOT NULL | |
| custody_name | TEXT NULL | İş Yatırım, Midas vb. |
| currency | TEXT DEFAULT 'TRY' | Yatırımın tutulduğu birim |
| symbol_code | TEXT NULL | Doluysa otomatik fiyatlanır: BIST/ABD hisse kodu, TEFAS fon kodu, döviz kodu (`EUR`) veya altın adı (`Gram Altın`). NULL ise değer elle girilir |
| instrument_market | TEXT NULL CHECK IN ('TR','US') | `symbol_code` doluysa zorunlu; `US` → Finnhub |
| is_active | BOOLEAN DEFAULT TRUE | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ | |

#### `investment_values` — her değer yeni satır
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| investment_id | UUID FK → investments ON DELETE CASCADE | |
| value | NUMERIC(16,2) NOT NULL | **Kodlu yatırımlarda her zaman TRY** (USD fiyat kurla çevrilmiş) |
| value_date | DATE NOT NULL | |
| entered_at | TIMESTAMPTZ | |
| source | TEXT DEFAULT 'manual' CHECK IN ('manual','auto') | `auto`: adet × fiyat ile hesaplanan |
| note | TEXT NULL | |

Güncel değer = yatırımın en son `entered_at`'li satırı.

#### `investment_unit_transactions` — adet hareketleri (her hareket yeni satır)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| investment_id | UUID FK → investments | |
| quantity_delta | NUMERIC(18,4) NOT NULL | + alış, − satış (kesirli pay desteklenir) |
| transaction_date | DATE NOT NULL | |
| entered_at | TIMESTAMPTZ | |
| note | TEXT NULL | |

Güncel adet = `SUM(quantity_delta)`.

#### `instrument_prices` (global fiyat önbelleği)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| instrument_code | TEXT NOT NULL | |
| instrument_type | TEXT CHECK IN ('hisse','fon','doviz','altin') | 000026 ile genişletildi |
| market | TEXT DEFAULT 'TR' CHECK IN ('TR','US') | |
| price | NUMERIC(14,4) NOT NULL | |
| currency | TEXT DEFAULT 'TRY' | US fiyatları `USD` |
| price_date | DATE NOT NULL | |
| source | TEXT CHECK IN ('collectapi','fonoloji','manual','finnhub') | `finnhub` 000028 |
| fetched_at | TIMESTAMPTZ | |

UNIQUE `(instrument_code, instrument_type, price_date)` — aynı gün tekrar çekimde üzerine yazılır.

#### `dividends` (000035, 000039)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| investment_id | UUID FK → investments ON DELETE CASCADE | |
| amount | NUMERIC(16,4) CHECK > 0 | Ödemede alınan toplam (hisse başı × adet) |
| per_share | NUMERIC(16,6) NULL | |
| currency | TEXT DEFAULT 'TRY' | |
| payment_date | DATE NOT NULL | |
| ex_date | DATE NULL | |
| source | TEXT CHECK IN ('manual','finnhub') | |
| note | TEXT NULL | |
| transaction_id | UUID NULL FK → transactions ON DELETE SET NULL | Kasaya yansıtılan gelir işlemi |
| created_at | TIMESTAMPTZ | |

Tekillik: `(investment_id, ex_date) WHERE source='finnhub'` (otomatik çekim idempotent), `transaction_id WHERE NOT NULL`.

### 2.7 Piyasa Verisi ve Net Varlık

#### `exchange_rates` (global)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| currency_pair | TEXT DEFAULT 'USDTRY' | |
| rate | NUMERIC(10,4) NOT NULL | |
| effective_date | DATE NOT NULL | |
| source | TEXT DEFAULT 'manual' CHECK IN ('manual','auto') | `auto`: TCMB'den 10 dakikada bir |
| entered_at | TIMESTAMPTZ | |

#### `net_worth_snapshots`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| snapshot_date | DATE NOT NULL | UNIQUE `(user_id, snapshot_date)` — aynı gün üzerine yazılır (000020) |
| total_cash_try / total_investment_try / total_debt_try / net_worth_try | NUMERIC(16,2) | |
| exchange_rate_used | NUMERIC(10,4) NOT NULL | Geçmiş snapshot'lar USD görünümde kendi kuruyla çevrilir |
| source | TEXT DEFAULT 'cron' CHECK IN ('cron','manual') | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ | |

### 2.8 Hedefler, Bildirimler, AI ve Sistem

#### `financial_goals` (000032)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| name | TEXT NOT NULL | |
| target_amount | NUMERIC(16,2) CHECK > 0 | |
| current_amount | NUMERIC(16,2) NULL | Yalnızca `manual` modda |
| tracking_mode | TEXT DEFAULT 'manual' CHECK IN ('manual','net_worth','portfolio','cash') | Otomatik modlarda ilerleme canlı hesaplanır |
| currency | TEXT DEFAULT 'TRY' | |
| target_date | DATE NULL | |
| note | TEXT NULL | |
| is_active | BOOLEAN DEFAULT TRUE | |
| created_at / updated_at | TIMESTAMPTZ | |

#### `notifications`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| type | TEXT CHECK IN ('credit_card_due','recurring_upcoming','custom') | AI yorumu `custom` + `related_entity_type='ai_insight'` |
| title / message | TEXT NOT NULL | |
| related_entity_type / related_entity_id | TEXT / UUID NULL | |
| is_read | BOOLEAN DEFAULT FALSE | |
| created_at | TIMESTAMPTZ | |

#### `price_alerts` (000034)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| instrument_code | TEXT NOT NULL | |
| instrument_type | TEXT CHECK IN ('hisse','fon','doviz','altin') | |
| direction | TEXT CHECK IN ('above','below') | |
| threshold | NUMERIC(18,6) CHECK > 0 | |
| is_active | BOOLEAN DEFAULT TRUE | |
| triggered_at / triggered_price | NULL | Eşik geçilince bir kez dolar (tek seferlik alarm) |
| created_at | TIMESTAMPTZ | |

#### `ai_insights` (000037)
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id | UUID FK → users | |
| provider | TEXT CHECK IN ('claude','gemini') | |
| model | TEXT NOT NULL | |
| period_start / period_end | DATE | Yorumlanan dönem |
| content | TEXT NOT NULL | |
| created_at | TIMESTAMPTZ | İndeks `(user_id, created_at DESC)` |

#### `audit_logs`
| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK | |
| user_id / api_key_id | UUID NULL | |
| actor_type | TEXT CHECK IN ('user','api_key','system') | |
| http_method, endpoint | TEXT NOT NULL | |
| status_code | SMALLINT NOT NULL | |
| ip_address, entity_type | TEXT NULL | |
| entity_id | UUID NULL | |
| action | TEXT NULL CHECK IN ('create','read','update','delete') | |
| created_at | TIMESTAMPTZ | |

### 2.9 Migration Listesi

| Aralık | İçerik |
|---|---|
| 000001–000019 | Uzantı + trigger ve temel tablolar (users … notification_settings) |
| 000020 | `net_worth_snapshots` UNIQUE (kullanıcı, gün) |
| 000021–000025 | Adet bazlı fiyatlama: `symbol_code`, `instrument_market`, `investment_values.source`, `investment_unit_transactions`, `instrument_prices` |
| 000026 | `instrument_prices` türlerine döviz ve altın |
| 000027 | `transfer` işlem/kategori tipi |
| 000028 | `instrument_prices.source` → `finnhub` |
| 000029 | `transactions.transfer_direction` |
| 000030 | `background_jobs` |
| 000031 | `debts` |
| 000032 | `financial_goals` |
| 000033 | Telegram bildirim alanları |
| 000034 | `price_alerts` |
| 000035 | `dividends` |
| 000036 | `llm_api_keys` |
| 000037 | `ai_insights` |
| 000038 | Telegram bot token'ın şifreli saklanması (eski düz metin token'lar silinir) |
| 000039 | `dividends.transaction_id` (temettüyü kasaya yansıtma) |
| 000040 | `credit_cards`, `credit_card_balances`, `debts` → `liabilities` + `liability_balances` (ID'ler korunur; geri alınırsa borçların yalnızca en son bakiyesi kalır) |
| 000041 | `llm_api_keys`, `notification_settings` → `user_integrations` + `users.notify_days_before_due` (geri alınırsa `email_enabled`/`push_enabled` FALSE döner) |
| 000042 | `background_jobs` kaldırıldı (geri alınırsa boş tablo) |
| 000043 | `notifications.channel/scheduled_for/sent_at` ve `accounts.account_type` kaldırıldı (geri alınırsa varsayılan değerlerle döner) |
| 000044 | `investment_types.pricing_class`; mevcut türler eski ad kuralıyla dolduruldu (adında sırayla `hisse`, `fon`, `döviz`/`doviz`, `altın`/`altin` geçen; hiçbiri yoksa NULL) |

---

## 3. Backend (Go)

### 3.1 Klasör Yapısı

```
backend/
├── cmd/
│   ├── api/          # HTTP API (açılışta kur tazeleme + tekrarlayan işlem üretimi bir kez çalışır)
│   ├── worker/       # Zamanlı görevler (§5)
│   ├── migrate/      # Gömülü migration'ları çalıştırır (up / down / goto / version)
│   ├── seed/         # Demo kullanıcısı ve örnek veri (§3.5)
│   ├── errcodes/     # Hata kodu kataloğunu frontend'e TypeScript olarak üretir (§4.3)
│   └── resetdb/      # users ve schema_migrations dışındaki verileri boşaltır (--yes olmadan sadece listeler)
├── internal/
│   ├── apperr/       # Hata kodu kataloğu (kod, HTTP durumu, en/tr metin) ve alan etiketleri
│   ├── http/         # Router (server.go), middleware (auth, audit, request meta), response
│   ├── llm/          # Claude ve Gemini metin istemcileri (AI yorumu ve cümleyle ekleme ortak kullanır)
│   ├── modules/      # Özellik modülleri: handler → service → repository
│   ├── jobs/         # Worker görevleri
│   ├── demo/         # Örnek veri planı ve yükleyicisi (§3.5)
│   ├── asof/         # Geçmiş bir günün tarihini context ile taşır (yalnızca seed kullanır)
│   ├── secrets/      # AES-256-GCM şifreleme
│   ├── models/, config/, dependencies/
├── infrastructure/
│   ├── db/migrations/   # golang-migrate SQL çiftleri (.up / .down)
│   └── externalapi/     # CollectAPI, Fonoloji, Finnhub, TCMB istemcileri
├── scripts/          # check-migrations.sh (migration veri taşıma kontrolü)
├── Dockerfile        # api, worker, migrate ve seed tek imajda
├── docs/             # Swagger (make swagger)
└── Makefile
```

Modüller: `accounts`, `aiinsights`, `analytics`, `apikeys` (uygulama + LLM anahtarları), `auditlogs`, `auth`, `calendar`, `categories`, `creditcards`, `dashboard`, `debts`, `dividends`, `exchangerates`, `goals`, `instrumentprices`, `investments`, `networth`, `notifications`, `pricealerts`, `quickadd` (cümleden işlem taslağı, §8.9), `recurringrules`, `telegram`, `transactions`.

### 3.2 Migration Sistemi
- Araç `golang-migrate`; durum `schema_migrations` tablosunda (`version`, `dirty`).
- Her migration bir `.up.sql` / `.down.sql` çiftidir; 6 haneli sıra numarası (`000040_...`).
- **Mevcut migration'lar düzenlenmez**; şema değişikliği her zaman yeni migration ile yapılır.
- Migration'lar `embed.FS` ile `cmd/migrate` binary'sine gömülüdür; ayrı CLI gerekmez. Direct connection (`DATABASE_URL`) üzerinden çalışır.
- Kod yeni şemayı beklediği halde migration uygulanmazsa ilgili uç noktalar 500 döner; deploy'da önce `make migrate-up` çalıştırılır.

```bash
make migrate-up        # bekleyen migration'ları uygular
make migrate-down      # son migration'ı geri alır
make migrate-version   # mevcut sürüm
go run ./cmd/migrate goto 39   # belirli bir sürüme ileri/geri
```

Veri taşıyan migration'lar (000040+) `make check-migrations` ile doğrulanır: `DATABASE_URL`'deki **yerel** sunucuda geçici bir veritabanı açar, 39. sürüme örnek veri yükler, up → down → up yapıp her tabloyu satır satır karşılaştırır. Yeni bir migration veri taşıyorsa örnek veri ve `scripts/check-migrations/assert_up.sql` da güncellenir.

### 3.3 Kimlik Doğrulama ve Güvenlik
- `POST /auth/register`, `POST /auth/login` → JWT access token (yanıt gövdesi) + refresh token (httpOnly cookie). `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me`.
- Middleware `Authorization: Bearer <token>` başlığını `ft_app_` önekine göre API anahtarı ya da JWT olarak ayırt eder.
- Rate limit: tüm `/api/v1` için IP başına 300 istek/dk; `/auth/login` ve `/auth/register` için 10 istek/dk; `/transactions/parse` için **kullanıcı** başına 20 istek/dk. Limit aşımı da standart JSON hata gövdesiyle döner (`common.rate_limited`).
- `APP_ENV=production` iken API, `COOKIE_SECURE=true` ve `ALLOWED_ORIGINS` tanımlı değilse başlamaz. `TRUST_PROXY_HEADERS=true` yalnızca güvenilir reverse proxy arkasında açılır.
- Frontend access token'ı bellekte tutar; `localStorage` kullanılmaz.

### 3.4 Testler
- Backend: `go test ./...` — net varlık formülü, portföy geçmişi, çapraz kur ve transfer yönü, US değer hesaplama, hedef ilerlemesi, temettü senkronizasyonu, Telegram/LLM istemcileri, cümleden işlem doğrulaması, şifreleme, hata kataloğu ve yanıt sözleşmesi.
- Veritabanı isteyen testler: `TEST_DATABASE_URL=<yerel, migration'ları uygulanmış veritabanı> go test -tags integration -p 1 ./...`. `TEST_DATABASE_URL` boş bir test veritabanı olmalıdır (demo kullanıcısını sıfırlar, örnek fiyat ekler).
- Frontend: `npm test` (Node test runner) — kur çevrimi, API hata çevirisi ve cümle taslağının forma çevrilmesi.
- CI (`.github/workflows/ci.yml`): backend (build, vet, test, `check-migrations`, integration testleri), frontend (tsc, test, build) ve `docker compose` ile açılan demoya karşı duman testi (`e2e/`). Gizli değişken kullanmaz.
- Eval: `EVAL_GEMINI_API_KEY=... go test -tags eval -run TestEval ./internal/modules/quickadd` — cümleyle eklemeyi 30 cümlede gerçek modelle ölçer (ücretli, CI'da çalışmaz; anahtar yoksa atlanır). Sonuç: `docs/evals/quick-add.md`.
- Duman testi: `cd e2e && npm test` (Playwright, çalışan uygulamaya karşı) — her sayfa ve sekme, eski URL yönlendirmeleri, kart ekstresi ve borcun net varlığa etkisi. Sekme/yönlendirme beklentileri `e2e/routes.ts` içindedir; sekmeler değişince aynı commit'te güncellenir.
- Demo kaydı: `cd e2e && npm run record` — Playwright senaryosu + ffmpeg ile `docs/media/` (video, iki GIF, kapak); sınırları kendisi denetler. Gerçek LLM anahtarlı demo ister, CI'da çalışmaz (`e2e/README.md`). `npm run record:tour` aynı altyapıyla Türkçe uygulama turunu (`docs/media/tour-tr.mp4`) üretir; sekme adları değişirse `tour.spec.ts` de güncellenir.

### 3.5 Demo Modu ve Örnek Veri
API anahtarı olmadan dolu bir uygulama görmek içindir: `docker compose up --build` → `http://localhost:8000` → "Demo hesabıyla dene".

- **`DEMO_MODE=true`:** TCMB, CollectAPI, Fonoloji ve Finnhub'a hiç istek atılmaz. Worker bu görevleri kaydetmez (§5), API açılışta kur tazelemez, "Şimdi Hesapla" veritabanındaki son fiyatı kullanır (§8.6), temettü senkronizasyonu reddedilir (§8.7). Hesaplama, tekrarlayan işlem ve snapshot görevleri çalışır. Telegram ve LLM çağrıları yalnızca kullanıcı kendi ayarını girerse yapılır.
- **`cmd/seed`** (`make seed`, `make seed-reset`): `demo@example.com` / `demo12345` kullanıcısını ve içinde bulunulan ay + önceki 6 ayın verisini oluşturur. Tarihler çalıştırıldığı güne görelidir, rastgelelik sabit tohumludur. Kişi, tutar ve fiyatların tümü **örnektir**; kodlar gerçek (THYAO, BIMAS, VOO, MAC) olsa da fiyatlar piyasa verisi değildir.
- Dönem gün gün, uygulamanın kendi servisleriyle işlenir (işlemler → kasa bakiyesi, tekrarlayan üretim, adet × fiyat, net varlık); formül kopyalanmaz. Geçmiş gün `internal/asof` ile context'te taşınır: bakiye satırları o güne yazılır, kur ve fiyat o güne kadarki son kayıttan okunur.
- **Tekrar çalıştırma:** Kullanıcı varsa hiçbir şey değişmez. Seed bitene kadar kullanıcı pasif işaretlidir; yarıda kalan çalıştırma bir sonrakinde baştan yapılır. `--reset` yalnızca demo kullanıcısının satırlarını siler.
- **Global tablolar:** `exchange_rates` ve `instrument_prices`'a yalnızca o gün için kayıt yoksa `source='manual'` satır eklenir; mevcut satır değişmez ve silinmez.
- **Koruma:** `APP_ENV=production` iken ya da veritabanı sunucusu yerel değilse çalışmaz (ikincisi `--allow-remote` ile geçilir).
- `DEMO_CLAUDE_API_KEY` / `DEMO_GEMINI_API_KEY` doluysa demo kullanıcısına şifreli olarak tanımlanır. Yalnızca veri oluşturulurken okunur; sonradan eklemek için `--reset` gerekir.
- **`docker-compose.yml`:** `db` → `migrate` → `seed` → `api` (8080), `worker`, `web` (8000). Portlar yalnızca `127.0.0.1`'e açılır; sır varsayılanları demoya özeldir. Saat dilimi Europe/Istanbul'dur. `NEXT_PUBLIC_*` değerleri web imajına build sırasında gömülür.

---

## 4. API

### 4.1 Standartlar
- `/api/v1/` öneki, çoğul ve tire ile ayrılmış kaynak adları, en fazla bir seviye iç içe yol, filtreler query parametresiyle.
- Tüm ID'ler UUID. Swagger: `http://localhost:8080/docs`.

### 4.2 Yanıt Formatı

```json
{ "success": true, "data": { }, "message": "Dividends fetched" }
```

### 4.3 Hata Sözleşmesi

```json
{
  "success": false,
  "message": "Invalid payment_date, expected YYYY-MM-DD",
  "error": {
    "code": "common.invalid_date",
    "module": "dividends",
    "request_id": "9f2c1a7e04b1",
    "details": { "field": "payment_date" }
  }
}
```

| Alan | Açıklama |
|---|---|
| `message` | İngilizce, geliştirici odaklı (5xx'te her zaman `Internal server error`) |
| `error.code` | `<modül>.<neden>` (ör. `dividends.not_found`) veya `common.<neden>` (ör. `common.required`) |
| `error.module` | Hatanın oluştuğu modül (yoldan türetilir) |
| `error.request_id` | `X-Request-ID` başlığında da döner; 500 logları `[modül] req=<id> code=<kod>` biçimindedir |
| `error.details` | `field`, `min`/`max`, `allowed`, `reason` veya `null` |

- Katalog `internal/apperr`'dedir: ortak kodlar `common.go`, modül kodları her modülde `apperr.Define(kod, status, en, tr)`. Alan etiketleri `apperr/fields.go`.
- `make errcodes` kataloğu `frontend/lib/i18n/error-codes.ts` olarak üretir; frontend hata metnini koda göre seçili dilde gösterir. Üretilmiş dosya eskiyse `cmd/errcodes` testi düşer.

### 4.4 Uç Noktalar

| Kaynak | Uç noktalar |
|---|---|
| Auth | `POST /auth/register`, `POST /auth/login`, `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me` |
| Kategoriler | `GET/POST /categories`, `GET/PUT/DELETE /categories/{id}` |
| Hesaplar | `GET/POST /accounts`, `GET/PUT/DELETE /accounts/{id}`, `GET/POST /accounts/{id}/balances` |
| İşlemler | `GET/POST /transactions`, `GET/PUT/DELETE /transactions/{id}`, `PATCH /transactions/{id}/status`, `POST /transactions/parse` (cümle → taslak, kaydetmez; §8.9) |
| Tekrarlayan kurallar | `GET/POST /recurring-rules`, `GET/PUT/DELETE /recurring-rules/{id}` |
| Kredi kartları | `GET/POST /credit-cards`, `GET/PUT/DELETE /credit-cards/{id}`, `GET/POST /credit-cards/{id}/balances`, `PATCH /credit-cards/{id}/balances/{balanceId}/status` |
| Borçlar | `GET/POST /debts`, `GET/PUT/DELETE /debts/{id}` |
| Hedefler | `GET/POST /financial-goals`, `GET/PUT/DELETE /financial-goals/{id}` |
| Yatırım türleri | `GET/POST /investment-types`, `PUT /investment-types/{id}` |
| Yatırımlar | `GET/POST /investments`, `GET/PUT/DELETE /investments/{id}`, `GET/POST /investments/{id}/values`, `PUT/DELETE /investments/{id}/values/{valueId}`, `GET/POST /investments/{id}/unit-transactions`, `POST /investments/{id}/compute-value`, `POST /investments/compute-all`, `GET /investments/compute-all/{taskID}` |
| Fiyatlar | `GET /instrument-prices/{instrument_type}/{code}` |
| Temettüler | `GET/POST /dividends`, `POST /dividends/sync`, `POST /dividends/{id}/record-cash`, `DELETE /dividends/{id}` |
| Fiyat alarmları | `GET/POST /price-alerts`, `DELETE /price-alerts/{id}` |
| Döviz kuru | `GET/POST /exchange-rates`, `GET /exchange-rates/latest` |
| Net varlık | `GET/POST /net-worth-snapshots`, `GET /net-worth-snapshots/latest` |
| Panel ve raporlar | `GET /dashboard/summary`, `GET /calendar`, `GET /analytics/{monthly-overview, expenses-by-category, income-sources, net-worth-history, portfolio-history}` |
| API anahtarları | `GET/POST /api-keys`, `PUT/DELETE /api-keys/{id}`, `POST /api-keys/{id}/regenerate`, `GET /api-keys/llm`, `PUT/DELETE /api-keys/llm/{provider}` |
| AI yorumları | `GET /ai-insights`, `POST /ai-insights/generate` (10 dk sınırı) |
| Denetim | `GET /audit-logs` |
| Bildirimler | `GET /notifications`, `PATCH /notifications/{id}/read`, `GET/PUT /settings/notifications`, `POST /settings/notifications/telegram/test` |
| Sağlık | `GET /healthz` |

---

## 5. Arka Plan Görevleri (Worker)

`go run ./cmd/worker` ile ayrı süreç olarak çalışır. Saatler sunucu saatine göredir.

| Görev | Zamanlama | Ne yapar |
|---|---|---|
| `fetch_exchange_rate` | Her 10 dk | TCMB'den USDTRY; son otomatik kayıt 10 dk'dan tazeyse istek atmaz. API açılışında da bir kez çalışır |
| `generate_recurring` | Her gün 00:05 | Günü gelmiş kurallardan işlem üretir (bu ay + önceki ay geriye dönük taranır, idempotent). API açılışında da bir kez çalışır |
| `snapshot_net_worth` | Her ayın 1'i 00:15 | Her kullanıcı için net varlık snapshot'ı |
| `check_due_dates` | Her gün 08:00 | Yaklaşan kart son ödeme günleri için uygulama içi bildirim |
| `fetch_stock_prices` | 18:15 | CollectAPI — BIST hisse |
| `fetch_exchange_prices` | 18:16 | CollectAPI — döviz |
| `fetch_fund_prices` | 18:17 | Fonoloji — TEFAS fon |
| `fetch_gold_prices` | 18:18 | CollectAPI — altın |
| `compute_instrument_investment_values` | 18:20 ve 23:55 | Kodlu yatırımlar için adet × fiyat → `investment_values` (`auto`); US için USDTRY ile çevirir, kur yoksa atlar |
| `fetch_us_stock_prices` | 23:45 | Finnhub — ABD hisse/ETF |
| `sync_us_dividends` | 23:50 | Finnhub — ABD temettüleri (ex-date öncesi adet × hisse başı); kasaya yazmaz |
| `telegram_daily_summary` | 21:05 | Telegram'ı açık kullanıcılara net varlık ve günlük değişim |
| `check_price_alerts` | Her 15 dk | Eşiği geçen alarmlar için Telegram mesajı (bir kez) |
| `ai_monthly_insights` | Her ayın 1'i 09:10 | LLM anahtarı olan kullanıcılar için geçen ayın portföy yorumu + bildirim |

`DEMO_MODE=true` iken `fetch_*` ve `sync_us_dividends` görevleri kaydedilmez (§3.5).

`SECRETS_ENCRYPTION_KEY` (veya `JWT_SECRET`) yoksa sır gerektiren görevler (Telegram, AI) kaydedilmez.

---

## 6. Dış Entegrasyonlar

| Servis | Kullanım | Ortam değişkeni |
|---|---|---|
| TCMB | USDTRY kuru | — |
| CollectAPI | BIST hisse (`/economy/hisseSenedi`), döviz (`/economy/exchange`), altın (`/economy/goldPrice`) | `COLLECTAPI_KEY` |
| Fonoloji | TEFAS fon fiyatı (`/v1/funds/{code}`); TEFAS'ın bot korumasını kendi tarafında çözen hosted API | `FONOLOJI_API_KEY` |
| Finnhub | ABD hisse/ETF fiyatı (`/quote`) ve temettü (`/stock/dividend`) | `FINNHUB_API_KEY` |
| Telegram Bot API | Günlük özet ve fiyat alarmı (kullanıcının kendi bot'u) | Kullanıcı ayarı (şifreli) |
| Claude / Gemini | AI portföy yorumu ve cümleyle işlem ekleme (kullanıcının kendi anahtarı); AI yorumunda varsayılan Gemini modeli `gemini-3.5-flash-lite`, Ayarlar'dan değiştirilebilir | Kullanıcı ayarı (şifreli) |

Tüm değişkenler açıklamalarıyla `backend/.env.example` ve `frontend/.env.example` içindedir.

---

## 7. Frontend (Next.js)

### 7.1 Sayfalar
Menü 5 sayfadır; alt bölümler URL'de `?tab=` ile tutulan sekmelerdir (geri tuşu, yenileme ve paylaşım doğru sekmeyi açar). Mobilde alt menü kullanılır.

| Sayfa | Sekmeler / içerik |
|---|---|
| `/dashboard` (Panel) | Tarih aralığı seçici, cümleyle işlem ekleme, AI Portföy Yorumcusu, net varlık / gelir / gider / nakit akışı kartları, net varlık trendi, gider dağılımı, finansal hedefler, yaklaşan ödemeler |
| `/islemler` | Liste (üstte cümleyle işlem ekleme) · Takvim · Tekrarlayan |
| `/varliklarim` | Üstte net varlık özeti ve net varlık trendi; Portföy · Nakit · Kartlar ve Borçlar |
| `/raporlar` | Aylık Özet · Harcamalar |
| `/ayarlar` | Kategoriler (gelir/gider kategorileri + yatırım türleri) · Bağlantılar (Telegram ve son ödeme hatırlatması, LLM anahtarları, API anahtarları ve son kullanımları) |
| `/login`, `/register` | `NEXT_PUBLIC_DEMO_MODE=true` ise girişte "Demo hesabıyla dene" düğmesi (aynı giriş ucunu kullanır) |

Bildirimler üst bardaki çandadır. Eski adresler (`/portfoy`, `/borclar`, `/takvim` vb.) ve kaldırılan sekmeler (`/ayarlar?tab=bildirimler`, `entegrasyonlar`, `hesap-gecmisi`; `/raporlar?tab=net-varlik`) `next.config.mjs`'te yeni yerlerine yönlendirilir.

### 7.2 Portföy Sekmesi
- Üstte özet şeridi: toplam portföy değeri, son 12 ay temettü ("ABD'den çek" ile Finnhub senkronizasyonu), türlere göre dağılım çubuğu.
- Yatırımlar listesi; ekleme ve düzenleme "Yatırım Ekle" diyaloğunda.
- Bir satır açılınca iki sekme görünür:
  - **Adet ve Değer:** Kodlu yatırımlarda alış/satış adet hareketi ve "Şimdi Hesapla" bulunur; alış ya da satış istenirse nakit hesaba transfer olarak yansıtılır. Kodsuz yatırımlarda değer elle girilir.
  - **Temettüler:** Manuel temettü girişi, liste ve kasaya yansıtma.
- Altta portföy geçmişi grafiği ve fiyat alarmları.

### 7.3 Arayüz Davranışları
- **Dil:** TR/EN (`lib/i18n`); tercih tarayıcıda saklanır. API hata mesajları koda göre çevrilir. Kabuk (menü, üst bar, giriş/kayıt), cümleyle ekleme ve işlem formu çevrilmiştir; diğer ekranlar Türkçedir (§10).
- **İşlem formu:** Elle ve cümleyle ekleme aynı diyaloğu kullanır (`transaction-form-dialog.tsx`). Cümleden gelen taslakta emin olunamayan alanlar renk ve metinle işaretlenir; kullanıcı alanı değiştirince işaret kalkar. Transfer seçilince yön, taslak "bekliyor" ise durum alanı görünür.
- **Para birimi görünümü:** Üst barda TRY/USD; USD seçiliyse güncel kurla çevrilir, kur yoksa TRY'ye düşer. Geçmiş snapshot'lar kendi kuruyla çevrilir.
- **Yükleme durumları:** İçerik şeklini taklit eden skeleton bileşenleri (`components/ui/skeletons.tsx`); hareket azaltma tercihine uyar. Oturum doğrulanırken uygulama kabuğu iskeleti gösterilir.
- **PWA:** `manifest.json`, production'da kaydedilen elle yazılmış service worker (statik dosyalar önbellekten, sayfalar ağdan; API asla önbelleğe alınmaz), çevrimdışı sayfası.
- **Tema:** Açık/koyu.

### 7.4 Renkler
| Tür | Renk |
|---|---|
| Gelir | Yeşil `#22C55E` |
| Gider | Kırmızı `#EF4444` |
| Abonelik (tekrarlayan) | Mor `#A855F7` |
| Transfer | `--transfer` CSS değişkeni |
| Kredi kartı borcu | Turuncu `#F97316` |
| Yatırım türleri | Kullanıcının seçtiği `color_hex` |

---

## 8. Temel İş Kuralları

### 8.1 Net Varlık
`net varlık = nakit + yatırım − (kart borçları + genel borçlar)`, TRY cinsinden.
- **Nakit:** Her aktif hesabın en son bakiyesi. USD hesaplar USDTRY ile çevrilir.
- **Yatırım:** Her aktif yatırımın en son değeri. Kodlu yatırımların değeri zaten TRY'dir; kodsuz USD yatırımlar kurla çevrilir.
- **Borç:** Her aktif kart ve borcun en son `liability_balances` satırının toplamı.
- **Geçmiş grafik:** Her güne, o tarihteki son bakiye yansır. 000040 öncesinden taşınan borçların geçmişi olmadığından, ilk bakiye satırından önceki günlere (borcun oluşturulduğu günden itibaren) en eski bakiye yansıtılır.
- **Snapshot:** "Şimdi Hesapla" ya da aylık cron ile oluşur, aynı gün için üzerine yazılır. Kur yoksa hesaplama hata verir.

### 8.2 Tarih Ayrımı
Raporlar ve net varlık "ait olduğu tarih"i (`*_date`) kullanır. Aynı tarih için birden çok kayıt varsa en son `entered_at` geçerlidir.

### 8.3 Transfer İşlemleri
Kasadan yatırıma (veya tersine) giden para gelir ya da gider değildir; `transfer` tipinde kaydedilir.
- `out` kasadan düşer, `in` kasaya ekler.
- Gelir/gider raporları ve panel transferleri saymaz.
- Böylece aynı para hem kasada hem portföyde sayılmaz.

### 8.4 Kasa Bakiyesi ve Çapraz Kur
Ödenen (`paid`) bir işlem, hesabın kasasına yeni bir bakiye satırı olarak yansır. İşlemin para birimi hesabınkinden farklıysa tutar USDTRY ile çevrilir.

### 8.5 Tekrarlayan İşlemler
Bir kuralın işlemi, günü geldiğinde (`transaction_date <= bugün`) `pending` olarak üretilir; ileri tarihli işlem önceden oluşturulmaz. Üretim idempotenttir.

### 8.6 Otomatik Fiyatlama
`symbol_code`'u dolu ve türünün fiyatlama sınıfı seçili yatırımlar otomatik fiyatlanır.
- **Fiyatlama sınıfı yatırım türünde seçilir** (`investment_types.pricing_class`, Yatırım Türleri formundaki "Fiyatlama"). Türün adı fiyatlamayı etkilemez.

  | Sınıf | Formda | Kaynak |
  |---|---|---|
  | `hisse` | Hisse | CollectAPI (TR) / Finnhub (US; ETF dahil) |
  | `fon` | Fon | Fonoloji (TR) / Finnhub (US) |
  | `doviz` | Döviz | CollectAPI |
  | `altin` | Altın | CollectAPI |
  | NULL | Elle | — |

  Sınıfı olmayan bir türde "Şimdi Hesapla" `investments.not_instrument_backed` hatası verir. `PUT /investment-types/{id}` gövdesinde `pricing_class` gönderilmezse mevcut değer korunur, `""` ise temizlenir.
- **Değer:** güncel adet × fiyat. US fiyatları USD'dir ve USDTRY ile TRY'ye çevrilip kaydedilir; kur yoksa değer yazılmaz.
- **"Şimdi Hesapla":** Her zaman canlı fiyat çeker ve fiyatı `instrument_prices`'a da yazar. "Tümünü Hesapla" asenkron çalışır; ilerlemesi sorgulanabilir. Görev durumu API sürecinin belleğindedir: tamamlananlar 30 dk, takılı kalanlar 24 saat sonra temizlenir; birden çok API instance'ı ya da yeniden başlatma durumu paylaşmaz.
- **`DEMO_MODE`:** Canlı fiyat çekilmez, `instrument_prices`'taki son satır kullanılır; satır yoksa `investments.demo_price_not_available` hatası döner.

### 8.7 Temettüler
- ABD hisseleri Finnhub'dan otomatik gelir: ex-date öncesi elde tutulan adet × hisse başı tutar. Aynı yatırım ve ex-date için tek kayıt oluşur.
- `DEMO_MODE`'da senkronizasyon `dividends.sync_disabled` hatası verir.
- TR hisseleri elle girilir.
- **Kasaya yansıtma:** Seçilen hesaba "Temettü" kategorisinde (yoksa açılır) bir gelir işlemi yazılır. Ödeme günü gelmemişse işlem `pending` olur. USD temettü TRY hesaba kurla çevrilir.
- Temettü silinirse bağlı işlem de silinir. İşlem ayrıca silinirse bağ kopar, temettü kaydı kalır.
- Temettü ödemeleri takvimde de görünür.

### 8.8 Finansal Hedefler
`manual` modda ilerleme kullanıcının girdiği tutardır. `net_worth`, `portfolio` ve `cash` modlarında ilerleme güncel verilerden canlı hesaplanır.

### 8.9 Cümleyle İşlem Ekleme
"dün migros 450 tl kartla" gibi bir cümle (1-300 karakter) `POST /transactions/parse` ile işlem taslağına çevrilir. **Uç hiçbir şey kaydetmez;** taslak formu doldurur, kayıt kullanıcı onayıyla `POST /transactions` üzerinden yapılır. Bu yüzden çağrı `audit_logs`'a da yazılmaz.
- Kullanıcının kendi LLM anahtarı kullanılır (yoksa `quickadd.no_llm_key`). Model seçilmemişse Claude'da AI yorumuyla aynı model, Gemini'de hafif model (`gemini-3.1-flash-lite`) çağrılır; en düşük düşünme düzeyi, 20 sn zaman aşımı.
- Modele bugünün tarihi ve haftanın günü (Europe/Istanbul), aktif kategoriler, aktif hesaplar ve cümle JSON verisi olarak gider; isim ve e-posta gitmez.
- Modelin yanıtına güvenilmez, sunucu doğrular: kategori ve hesap kullanıcının aktif kayıtlarından olmalı, kategori tipi işlem tipiyle uyuşmalı, tutar 0'dan büyük ve `NUMERIC(14,2)` sınırında, tarih bugünden en çok bir yıl uzakta olmalı. Uymayan alan `null` döner ve `missing` listesine girer.
- `status` sunucuda hesaplanır: bugün ve geçmiş `paid`, gelecek `pending`. Para birimi cümlede yoksa hesabın birimi, o da yoksa TRY; desteklenmeyen birim (ör. EUR) boş bırakılır.
- Hesap opsiyoneldir: cümlede hesap adı geçmiyorsa ("kartla", "nakit") boş kalır ve eksik sayılmaz.
- Birden çok işlem varsa ilki döner, `missing`'e `multiple_transactions` eklenir. Yanıtta JSON yoksa ya da ne tip ne tutar anlaşılabiliyorsa `quickadd.unparseable` (422). Yalnız tutar eksikse form tutar işaretli açılır.
- Sağlayıcı hatası `quickadd.provider_error` (502) olur; sağlayıcının metni yanıta ve loga yazılmaz.

---

## 9. Fazlar ve Kararlar

### 9.1 Tamamlanan Fazlar
| Faz | Kapsam |
|---|---|
| 1 — Temel | PostgreSQL/Supabase + migration iskeleti, auth, tüm CRUD'lar, gelir/gider, kredi kartı, yatırım, panel, takvim, manuel kur, tekrarlayan işlem ve aylık snapshot cron'ları |
| 2 — Analiz ve otomasyon | Harcama analizi, aylık genel bakış, net varlık trendi, otomatik TCMB kuru, API anahtarları + denetim kaydı, uygulama içi bildirimler, "günü geldiğinde" tekrarlayan işlem |
| 2.5 — Otomatik fiyatlama | Adet bazlı hisse/fon; sonradan döviz, altın, ABD hisseleri (Finnhub), transfer tipi, portföy geçmişi, asenkron "Tümünü Hesapla", çapraz kur düzeltmesi |
| 2.6 — Yol haritası | Async altyapı sağlamlaştırma, deploy güvenliği (CORS, rate limit, prod kontrolleri), PWA, genel borçlar, USD görünümü, finansal hedefler, Telegram, fiyat alarmları, temettü, AI portföy yorumu, veri sıfırlama aracı, birim testler |
| 2.7 — Sadeleştirme | Menü 12 → 5 sayfa (sekmeler), Telegram token şifreleme, temettüyü kasaya yansıtma, hata kodu sözleşmesi, TR/EN, skeleton yükleme, portföy sekmesi sadeleştirme |

### 9.2 Kararlaştırılan Noktalar
- Veritabanı PostgreSQL/Supabase (yalnızca veritabanı); auth Go backend'de (JWT + refresh token).
- Migration `golang-migrate`, sıra numaralı SQL; mevcut migration'lar düzenlenmez.
- Bakiye, ekstre, borç, yatırım değeri ve adet hareketleri ekleme bazlı (yeni satır).
- Kategori silme soft delete.
- Hesaplamalar TRY bazlı, USD çevrimi yalnızca `exchange_rates` üzerinden; kur yoksa tahmin yok.
- Kasa ↔ yatırım para hareketi `transfer` tipi.
- TR fon fiyatı için Fonoloji tercih edildi (TEFAS'a doğrudan erişim bot korumasına takılıyor).
- Kullanıcı sırları AES-256-GCM ile şifreli; uygulama API anahtarları hash'li.
- Hata metinleri backend kataloğundan; frontend koda göre çevirir.

---

## 10. Açık İşler ve Gelecek Fazlar

### 10.1 Bilinen Açık İşler
- **İngilizce çeviri:** Kabuk dışındaki ekran metinleri (yöneticiler, raporlar, bileşen toast'ları; işlem formu hariç) henüz `t()` ile çevrilmedi.

### 10.2 Sonraki Adımlar
- Fiş fotoğrafından işlem ekleme: `POST /transactions/parse` ucuna görüntü desteği; doğrulama ve onay akışı aynı kalır (§8.9).
- Salt okunur MCP sunucusu (mevcut `api_keys` ve `audit_logs` üzerine; bu iki tablo bunun için korunur).

### 10.3 Faz 3 — Bildirim Gönderimi ve Harici Erişim
- E-posta ve push bildirim gönderimi (ayarlarıyla birlikte; eski, hiçbir şey göndermeyen iki düğme 000041'de kaldırıldı).
- API anahtarları için anahtar bazlı rate limiting.
- Harici erişim için webhook vb. ihtiyaçların değerlendirilmesi.

### 10.4 Faz 4 — Mobil Uygulama (React Native / Expo)
- Aynı API ve veritabanı; yalnızca yeni istemci.
- Auth: aynı JWT + refresh akışı, refresh token Expo SecureStore'da.
- Ekranlar: Panel, gelir/gider ekleme ve listeleme, takvim, portföy.
- Push bildirimleri Expo Push Notifications ile Faz 3 altyapısına bağlanır.

---

## 11. Repo Yapısı ve Geliştirme Kuralları

```
financial-tracking-app/
├── frontend/     # Next.js — app/, components/, lib/ (api, i18n), public/
├── backend/      # Go — cmd/, internal/, infrastructure/, docs/
├── e2e/          # Playwright duman testi ve demo kaydı (kendi package.json'u)
├── docs/         # SPEC.md (bu doküman), evals/ (model değerlendirmeleri), media/ (demo videosu ve GIF'ler)
├── docker-compose.yml  # Anahtarsız yerel demo (§3.5)
├── .github/workflows/  # CI (§3.4)
├── README.md     # Tanıtım ve kurulum
└── CLAUDE.md     # Geliştirme kuralları
```

- `frontend/` ve `backend/` bağımsız derlenir ve deploy edilir; geçmiş ve PR'lar ortak repodadır.
- Yeni bir dış entegrasyon eklendiğinde `.env.example` aynı commit'te, açıklama satırıyla güncellenir; gizli değerler örnekte `change-me` kalır.
- Hata kodu eklendiğinde ya da değiştiğinde `make errcodes`; handler annotasyonları değiştiğinde `make swagger` çalıştırılır.
- Kontroller:

```bash
cd backend && go build ./... && go vet ./... && go test ./...
cd frontend && npx tsc --noEmit && npm test && npm run build
```
