# Kişisel Finans Yönetim Uygulaması — Uygulama Spesifikasyonu (v3)

Bu doküman, Obsidian tabanlı sistemin yerini alacak; Next.js frontend + Go backend + **PostgreSQL (Supabase)** veritabanı ile çalışan kişisel finans takip uygulamasının teknik planlamasıdır. Henüz kod yazılmadı — bu bir tasarım/plan dokümanıdır.

**v3 notu**: Veritabanı MySQL'den PostgreSQL/Supabase'e taşındı (UUID birincil anahtarlar, `NUMERIC`, `TEXT + CHECK` ile enum, `TIMESTAMPTZ` + trigger ile `updated_at`). Backend migration sistemi (`golang-migrate`) detaylandırıldı.

---

## 1. Genel Bakış

### 1.1 Amaç
Gelir, gider, kredi kartı borcu ve yatırım portföyünü tek bir yerden yönetip; aylık/haftalık analiz, takvim görünümü ve net varlık takibi yapabilen, login ile korunan çok kullanıcılı bir web (ve ileride mobil) uygulaması.

### 1.2 Teknoloji Yığını

| Katman | Teknoloji |
|---|---|
| Frontend (web) | Next.js (App Router), Magic UI, Tailwind CSS, Recharts/Tremor (grafikler) |
| Frontend (mobil, Faz 4) | React Native (Expo) |
| Backend | Go (net/http + `chi` router), REST API |
| Veritabanı | **PostgreSQL 15+ (Supabase üzerinde barındırılan)** |
| DB sürücüsü (Go) | `jackc/pgx/v5` + `pgxpool` (bağlantı havuzu) |
| Kimlik doğrulama | JWT (access token) + opaque refresh token (httpOnly cookie) — **Go backend kendi auth'unu yönetir** (bkz. §1.4) |
| Zamanlı görevler | Go backend içinde `robfig/cron` ile in-process cron worker |
| Migration | `golang-migrate` (bkz. §3.2 — detaylı) |

### 1.3 Temel Tasarım İlkeleri
- **Çok kullanıcılı, izole veri**: Her kullanıcı sadece kendi verisini görür. Neredeyse tüm tablolarda `user_id` alanı bulunur.
- **Tarih ayrımı**: Her kayıtta hem "işlemin ait olduğu tarih" hem de "sisteme ne zaman girildiği" (`entered_at`) ayrı tutulur.
- **Kredi kartı bakiyesi ve yatırım değeri her zaman yeni satır**: Güncelleme = yeni bir zaman damgalı kayıt eklemedir, var olan satır değiştirilmez.
- **Harici erişim = aynı API, farklı kimlik doğrulama**: API key ile gelen istekler de aynı `/api/v1/...` endpoint'lerini kullanır.
- **Her şey denetlenebilir**: Tüm mutasyon işlemleri `audit_logs` tablosuna yazılır.

### 1.4 Neden Supabase, Nasıl Kullanılıyor?
Supabase burada **yönetilen bir PostgreSQL veritabanı sağlayıcısı** olarak kullanılıyor — Supabase'in kendi Auth/Storage/Realtime/PostgREST katmanları **kullanılmıyor**. Go backend, Supabase'in verdiği Postgres bağlantı dizesine `pgx` ile doğrudan bağlanır ve kendi REST API'sini, kendi auth'unu (JWT) sunar. Bunun nedeni: mimariyi tek katmanda (Go) tutmak, Next.js frontend'in Supabase client SDK'sına değil sadece kendi Go API'mize bağımlı olması.

> Alternatif (bu spec'te seçilmedi ama not düşülüyor): Supabase Auth + Row Level Security (RLS) kullanılabilirdi — bu durumda kullanıcı yönetimi `auth.users` şemasına taşınır, Go backend sadece Supabase JWT'sini doğrular. Basitlik ve mevcut tasarımla tutarlılık için bu spec'te **Seçenek A (Go kendi auth'u)** benimsendi.

Supabase iki farklı bağlantı dizesi sunar — bu ayrım migration'lar için önemlidir (bkz. §3.2):
- **Direct connection** (port 5432): Session-level özellikler (advisory lock, DDL) gerektiren işlemler için — **migration'lar burada çalışır**.
- **Connection pooler / Supavisor** (port 6543, transaction modu): Uygulamanın normal sorgu trafiği için — **API ve worker burada bağlanır**.

---

## 2. Veritabanı Tasarımı (PostgreSQL)

### 2.0 Ortak Konvansiyonlar
- **Birincil anahtar**: `id UUID PRIMARY KEY DEFAULT gen_random_uuid()` (uzantı: `pgcrypto` — Supabase'de genelde varsayılan olarak etkin; değilse ilk migration'da `CREATE EXTENSION IF NOT EXISTS pgcrypto;`).
- **Enum yerine `TEXT + CHECK`**: Postgres native `ENUM` tipi yerine `TEXT` alan + `CHECK (col IN (...))` kısıtı kullanılıyor. Sebep: Postgres enum'larına değer eklemek/çıkarmak `ALTER TYPE` gerektirir ve daha kırılgandır; `CHECK` kısıtı basit bir migration ile güncellenebilir.
- **Zaman alanları**: `TIMESTAMPTZ` (timezone'lu) kullanılıyor, `DATE` tarih-only alanlar için.
- **`updated_at` otomasyonu**: Postgres'te MySQL'deki `ON UPDATE CURRENT_TIMESTAMP` karşılığı yok — bunun yerine tek bir trigger fonksiyonu (`set_updated_at()`) ilk migration'da tanımlanır ve `updated_at` kolonu olan her tabloya `BEFORE UPDATE` trigger'ı olarak eklenir (bkz. §3.2.3).
- **Para tutarları**: `NUMERIC(14,2)` (büyük toplamlar için `NUMERIC(16,2)`).

### 2.1 Tablo Listesi ve İlişki Özeti

```
users                  (1) ── (N) [neredeyse tüm tablolar, user_id ile]
users                  (1) ── (N) refresh_tokens
users                  (1) ── (N) api_keys
api_keys               (1) ── (N) audit_logs
categories             (1) ── (N) transactions
accounts               (1) ── (N) transactions
accounts               (1) ── (N) cash_balances
recurring_rules        (1) ── (N) transactions
credit_cards           (1) ── (N) credit_card_balances
investment_types       (1) ── (N) investments
investments            (1) ── (N) investment_values
exchange_rates         (global, kullanıcıya bağlı değil — paylaşılan piyasa verisi, otomatik TCMB çekimi §2.15)
net_worth_snapshots    (bağımsız, kullanıcı bazlı hesaplanmış zaman serisi)
notifications          (N) ── (1) users
notification_settings  (1) ── (1) users
```

### 2.2 `users`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| email | TEXT UNIQUE NOT NULL | |
| password_hash | TEXT NOT NULL | bcrypt |
| name | TEXT NOT NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| last_login_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ NOT NULL DEFAULT now() | trigger ile otomatik güncellenir |

### 2.3 `refresh_tokens`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| token_hash | TEXT NOT NULL | |
| user_agent | TEXT NULL | |
| ip_address | TEXT NULL | |
| expires_at | TIMESTAMPTZ NOT NULL | |
| revoked_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.4 `categories`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| name | TEXT NOT NULL | |
| type | TEXT NOT NULL CHECK (type IN ('income','expense')) | |
| color_hex | TEXT NOT NULL DEFAULT '#94A3B8' | |
| icon | TEXT NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | **Soft delete** |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.5 `accounts`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| name | TEXT NOT NULL | |
| account_type | TEXT NOT NULL DEFAULT 'cash' CHECK (account_type IN ('cash','other')) | |
| currency | TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')) | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.6 `cash_balances`
Her güncelleme yeni satır.

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| account_id | UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE | |
| balance | NUMERIC(14,2) NOT NULL | |
| currency | TEXT NOT NULL CHECK (currency IN ('TRY','USD')) | |
| balance_date | DATE NOT NULL | |
| entered_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| note | TEXT NULL | |

İndeks: `(account_id, balance_date)`.

### 2.7 `transactions`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| type | TEXT NOT NULL CHECK (type IN ('income','expense')) | |
| category_id | UUID NOT NULL REFERENCES categories(id) | |
| account_id | UUID NULL REFERENCES accounts(id) | |
| amount | NUMERIC(14,2) NOT NULL | |
| currency | TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')) | |
| transaction_date | DATE NOT NULL | |
| status | TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid')) | |
| is_recurring | BOOLEAN NOT NULL DEFAULT FALSE | |
| recurring_rule_id | UUID NULL REFERENCES recurring_rules(id) | |
| note | TEXT NULL | |
| entered_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| updated_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

İndeksler: `(user_id, transaction_date)`, `(user_id, type, category_id)`, `(status)`.

### 2.8 `recurring_rules`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| type | TEXT NOT NULL CHECK (type IN ('income','expense')) | |
| category_id | UUID NOT NULL REFERENCES categories(id) | |
| account_id | UUID NULL REFERENCES accounts(id) | |
| amount | NUMERIC(14,2) NOT NULL | |
| currency | TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')) | |
| frequency | TEXT NOT NULL DEFAULT 'monthly' CHECK (frequency IN ('monthly','yearly')) | |
| day_of_month | SMALLINT NOT NULL CHECK (day_of_month BETWEEN 1 AND 31) | |
| start_date | DATE NOT NULL | |
| end_date | DATE NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.9 `credit_cards`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| name | TEXT NOT NULL | |
| bank_name | TEXT NULL | |
| statement_day | SMALLINT NULL | |
| due_day | SMALLINT NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.10 `credit_card_balances`
**Kural: her ekstre/bakiye girişi her zaman yeni satır, var olan satır güncellenmez.**

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| credit_card_id | UUID NOT NULL REFERENCES credit_cards(id) ON DELETE CASCADE | |
| balance | NUMERIC(14,2) NOT NULL | |
| currency | TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')) | |
| snapshot_date | DATE NOT NULL | |
| due_date | DATE NULL | |
| status | TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid')) | |
| note | TEXT NULL | |
| entered_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

İndeks: `(credit_card_id, snapshot_date)`. "Güncel bakiye" = bir karta ait en son `snapshot_date`'li satır.

### 2.11 `investment_types`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| name | TEXT NOT NULL | |
| color_hex | TEXT NOT NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.12 `investments`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| investment_type_id | UUID NOT NULL REFERENCES investment_types(id) | |
| name | TEXT NOT NULL | |
| custody_name | TEXT NULL | İş Yatırım, Midas, Garanti Yatırım vb. |
| currency | TEXT NOT NULL DEFAULT 'TRY' CHECK (currency IN ('TRY','USD')) | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.13 `investment_values`
**Kural: her zaman yeni satır eklenebilir; `value_date` "hangi tarihe ait" olduğunu, `entered_at` ne zaman girildiğini ayırt eder.** Aynı `value_date` için birden fazla kayıt varsa "güncel değer" = en son `entered_at`.

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| investment_id | UUID NOT NULL REFERENCES investments(id) ON DELETE CASCADE | |
| value | NUMERIC(16,2) NOT NULL | |
| value_date | DATE NOT NULL | |
| entered_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |
| note | TEXT NULL | |

İndeks: `(investment_id, value_date, entered_at)`.

### 2.14 `exchange_rates`
Kullanıcıya bağlı değil — paylaşılan/global veri. `source='auto'` satırları TCMB'den otomatik çekilen USDTRY kurunu tutar (bkz. §3.4); `source='manual'` kullanıcının elle girdiği kurdur.

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| currency_pair | TEXT NOT NULL DEFAULT 'USDTRY' | |
| rate | NUMERIC(10,4) NOT NULL | |
| effective_date | DATE NOT NULL | |
| source | TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','auto')) | |
| entered_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.15 Otomatik Döviz Kuru Çekme (ayrı tablo yok)

~~`exchange_rate_settings` tablosu (kullanıcı bazlı provider/API key/frequency)~~ — kaldırıldı. Sistemde tek bir global otomatik kur kaynağı var (TCMB, USDTRY), kullanıcıya bağlı değil, ayar/provider seçimi yok. Mekanizma:

- `internal/jobs/fetch_exchange_rate.go`, `exchange_rates` tablosundaki en son `source='auto'` satırın `entered_at`'ine bakar; 10 dakikadan taze ise hiçbir şey yapmaz (dış istek atılmaz), aksi halde TCMB'den (`infrastructure/externalapi/exchange_rate_client.go`) yeni kur çeker ve `source='auto'` yeni satır ekler.
- Bu fonksiyon iki yerden çağrılır: `cmd/worker`'da `@every 10m` cron (bkz. §3.4) ve `cmd/api` açılışında bir kerelik boot goroutine.
- TCMB'ye erişilemezse hata sadece loglanır, DB'deki son bilinen değer korunur (hardcoded fallback kur yok) — bir sonraki 10 dk cycle'da tekrar denenir.
- Kullanıcı ayarları / manuel "şimdi çek" endpoint'i yok; kullanıcılar `POST /api/v1/exchange-rates` ile hâlâ elle `source='manual'` kur girebilir.

### 2.16 `net_worth_snapshots`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| snapshot_date | DATE NOT NULL | |
| total_cash_try | NUMERIC(16,2) NOT NULL | |
| total_investment_try | NUMERIC(16,2) NOT NULL | |
| total_debt_try | NUMERIC(16,2) NOT NULL | |
| net_worth_try | NUMERIC(16,2) NOT NULL | |
| exchange_rate_used | NUMERIC(10,4) NOT NULL | |
| source | TEXT NOT NULL DEFAULT 'cron' CHECK (source IN ('cron','manual')) | |
| note | TEXT NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

İndeks: `(user_id, snapshot_date)`. **UNIQUE constraint**: `(user_id, snapshot_date)` — "Şimdi Hesapla" (manuel) ve `snapshot_net_worth` (cron) aynı gün için tekrar çalışırsa yeni satır eklemez, mevcut satırı `ON CONFLICT ... DO UPDATE` ile üzerine yazar (migration 000020).

### 2.17 `api_keys`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| name | TEXT NOT NULL | "Claude Analiz", "Zapier" vb. |
| key_prefix | TEXT NOT NULL | ör. `ft_app_ab12` |
| key_hash | TEXT NOT NULL | SHA-256 hash — ham anahtar DB'de tutulmaz |
| expires_at | DATE NULL | |
| is_active | BOOLEAN NOT NULL DEFAULT TRUE | |
| last_used_at | TIMESTAMPTZ NULL | |
| revoked_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

**Format**: `ft_app_{32+ karakterlik rastgele değer}`. Tam anahtar sadece oluşturma anında bir kez gösterilir.

### 2.18 `audit_logs`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NULL REFERENCES users(id) | |
| api_key_id | UUID NULL REFERENCES api_keys(id) | |
| actor_type | TEXT NOT NULL CHECK (actor_type IN ('user','api_key','system')) | |
| http_method | TEXT NOT NULL | |
| endpoint | TEXT NOT NULL | |
| status_code | SMALLINT NOT NULL | |
| ip_address | TEXT NULL | |
| entity_type | TEXT NULL | |
| entity_id | UUID NULL | |
| action | TEXT NULL CHECK (action IN ('create','read','update','delete')) | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

İndeksler: `(user_id, created_at)`, `(api_key_id, created_at)`, `(endpoint)`.

### 2.19 `notifications`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| type | TEXT NOT NULL CHECK (type IN ('credit_card_due','recurring_upcoming','custom')) | |
| title | TEXT NOT NULL | |
| message | TEXT NOT NULL | |
| related_entity_type | TEXT NULL | |
| related_entity_id | UUID NULL | |
| channel | TEXT NOT NULL DEFAULT 'in_app' CHECK (channel IN ('in_app','email','push')) | |
| is_read | BOOLEAN NOT NULL DEFAULT FALSE | |
| scheduled_for | TIMESTAMPTZ NULL | |
| sent_at | TIMESTAMPTZ NULL | |
| created_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

### 2.20 `notification_settings`

| Alan | Tip | Açıklama |
|---|---|---|
| id | UUID PK DEFAULT gen_random_uuid() | |
| user_id | UUID UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE | |
| notify_days_before_due | SMALLINT NOT NULL DEFAULT 3 | |
| email_enabled | BOOLEAN NOT NULL DEFAULT FALSE | |
| push_enabled | BOOLEAN NOT NULL DEFAULT FALSE | |
| updated_at | TIMESTAMPTZ NOT NULL DEFAULT now() | |

---

## 3. Backend (Go) Tasarımı

### 3.1 Klasör Yapısı

```
finans-app-backend/
├── cmd/
│   ├── api/                     # HTTP API giriş noktası
│   │   └── main.go
│   ├── worker/                  # Cron / arka plan görevleri
│   │   └── main.go
│   └── migrate/                 # Migration çalıştırma binary'si (bkz. §3.2)
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── dependencies/
│   │   └── dependencies.go
│   ├── http/
│   │   ├── server.go
│   │   ├── response/
│   │   │   └── response.go
│   │   └── middleware/
│   │       ├── auth.go
│   │       ├── audit.go
│   │       └── logging.go
│   ├── models/
│   │   └── ...                  # (v2'deki liste değişmedi)
│   ├── modules/
│   │   └── ...                  # (v2'deki liste değişmedi)
│   └── jobs/
│       └── ...                  # (v2'deki liste değişmedi)
├── infrastructure/
│   ├── db/
│   │   ├── migrations/          # golang-migrate SQL dosyaları (bkz. §3.2)
│   │   │   ├── 000001_create_extensions_and_trigger.up.sql
│   │   │   ├── 000001_create_extensions_and_trigger.down.sql
│   │   │   ├── 000002_create_users_table.up.sql
│   │   │   ├── 000002_create_users_table.down.sql
│   │   │   └── ...
│   │   ├── seeds/                # Referans veri (varsayılan kategoriler vb.), migration değil
│   │   │   └── 0001_default_categories.sql
│   │   └── postgres.go          # pgxpool bağlantı kurulumu
│   └── externalapi/
│       └── exchange_rate_client.go
├── go.mod
├── go.sum
├── Makefile
└── .env.example
```

### 3.2 Migration Sistemi (Detaylı)

**Araç**: [`golang-migrate/migrate`](https://github.com/golang-migrate/migrate) — Go ekosisteminde en yaygın kullanılan, PostgreSQL desteği birinci sınıf olan migration kütüphanesi/CLI'si.

#### 3.2.1 Dosya Yapısı ve İsimlendirme
- Her migration bir **çift** dosyadır: `{versiyon}_{açıklama}.up.sql` ve `{versiyon}_{açıklama}.down.sql`.
- Versiyon: 6 haneli artan sıra numarası (`000001`, `000002`, ...) — okunabilirlik için tarih damgası yerine sıra numarası tercih edildi.
- Örnek: `000007_add_exchange_rate_settings.up.sql` / `000007_add_exchange_rate_settings.down.sql`.
- Her `.up.sql` mutlaka bir `.down.sql` ile eşleşir — geri alınamayan migration'a izin verilmez (en azından "no-op down" olarak belgelenir).

#### 3.2.2 golang-migrate Nasıl Çalışır
- Uygulanan migration'ların durumu, migrate'in kendi oluşturduğu `schema_migrations` tablosunda tutulur (`version BIGINT`, `dirty BOOLEAN`).
- Bir migration yarıda hata verirse `dirty=true` olur; bir sonraki çalıştırma bunu tespit edip durur — geliştirici migration'ı elle düzeltip `migrate force {versiyon}` ile durumu temizler.
- Migration'lar **sırayla ve tek yönde** (hep yukarı) uygulanır; production'da `down` migration'ları çalıştırmak sadece acil geri alma senaryosu içindir.

#### 3.2.3 İlk Migration'lar (iskelet)
1. `000001_create_extensions_and_trigger` — `pgcrypto` uzantısını etkinleştirir (`gen_random_uuid()` için) ve tüm tablolarda kullanılacak ortak trigger fonksiyonunu tanımlar:
   ```sql
   CREATE EXTENSION IF NOT EXISTS pgcrypto;

   CREATE OR REPLACE FUNCTION set_updated_at()
   RETURNS TRIGGER AS $$
   BEGIN
     NEW.updated_at = now();
     RETURN NEW;
   END;
   $$ LANGUAGE plpgsql;
   ```
2. `000002_create_users_table` — `users` tablosu + `CREATE TRIGGER trg_users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();`
3. Devamında her tablo için ayrı bir migration (`000003_create_refresh_tokens_table`, `000004_create_categories_table`, ...) — **her tablo kendi migration dosyasında**, tek dev/tek kullanıcı projesi olsa da ileride hangi tablonun ne zaman eklendiğini izlemek ve gerekirse tek tek geri almak için.
4. `updated_at` kolonu olan her tabloda aynı `set_updated_at()` trigger'ı migration içinde tekrar bağlanır.

#### 3.2.4 Ortam Ayrımı ve Bağlantı
- Migration'lar **Supabase'in direct connection string'i** ile çalıştırılır (§1.4), pooler ile değil — çünkü `golang-migrate` DDL + advisory lock kullanır, transaction-modu pooler bunları düzgün desteklemeyebilir.
- Bağlantı dizesi `DATABASE_URL` (migration için) ve `DATABASE_POOL_URL` (uygulama çalışma zamanı için) olarak iki ayrı ortam değişkeninde tutulur.

#### 3.2.5 Çalıştırma Yöntemleri
İki yol da desteklenir:

**a) Makefile üzerinden CLI (yerel geliştirme):**
```makefile
migrate-up:
	migrate -path infrastructure/db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path infrastructure/db/migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	migrate create -ext sql -dir infrastructure/db/migrations -seq $(name)
```

**b) `cmd/migrate/main.go` üzerinden Go binary'si (deployment/CI için):**
- `golang-migrate`'in Go kütüphanesi (CLI değil) kullanılır, migration dosyaları `embed.FS` ile binary'ye gömülür.
- Böylece deploy ortamında ayrıca `migrate` CLI kurulumu gerekmez; `./migrate-bin up` tek komutla çalışır.
- CI/CD pipeline'ında yeni API sürümü deploy edilmeden **önce** bu adım otomatik tetiklenir.

#### 3.2.6 Seed (Referans) Verisi
- Varsayılan kategoriler gibi "migration değil ama başlangıç verisi olması gereken" kayıtlar `infrastructure/db/seeds/` altında ayrı SQL dosyalarında tutulur, migration akışına dahil edilmez.
- Idempotent yazılır (`INSERT ... ON CONFLICT DO NOTHING`), `make seed` ile manuel tetiklenir — her migration çalıştığında otomatik çalışmaz.

#### 3.2.7 Yeni Migration Ekleme Akışı (geliştirici günlük kullanımı)
1. `make migrate-create name=add_notification_settings_table`
2. Oluşan boş `.up.sql` / `.down.sql` dosyaları doldurulur.
3. Yerelde `make migrate-up` ile test edilir, `make migrate-down` ile geri alınabildiği doğrulanır.
4. PR ile birlikte merge edilir; deploy pipeline'ı otomatik uygular.

### 3.3 Kimlik Doğrulama Akışı
(v2 ile aynı — bkz. §3.4 endpoint listesi.) `POST /auth/register`, `POST /auth/login` (JWT access + httpOnly refresh cookie), `POST /auth/refresh`, `POST /auth/logout`, `GET /auth/me`. Middleware `Authorization: Bearer <token>` header'ını `ft_app_` prefix'ine göre API key / JWT olarak ayırt eder.

### 3.4 Cron / Worker Görevleri

| Görev | Zamanlama | Ne yapar |
|---|---|---|
| `generate_recurring` | Her ayın 1'i, 00:05 | Aktif `recurring_rules`'dan o ay için `transactions` oluşturur |
| `snapshot_net_worth` | Her ayın 1'i, 00:15 | Her kullanıcı için nakit+yatırım−borç hesaplayıp `net_worth_snapshots`'a ekler |
| `fetch_exchange_rate` | Her 10 dakikada bir (global) | TCMB'den USDTRY kurunu çekip `exchange_rates`'e `source='auto'` satır ekler (son auto kayıt 10 dk'dan taze ise no-op); ayrıca `cmd/api` açılışında bir kez de çalışır |
| `check_due_dates` (Faz 2) | Her gün 08:00 | Yaklaşan son ödeme günleri için `notifications` satırı oluşturur (in-app) |

### 3.5 API Response Formatı
```json
{
  "success": true,
  "data": { },
  "message": "Kayıt başarıyla getirildi."
}
```

### 3.6 Endpoint URL Standartları
- `/api/v1/` öneki, çoğul-küçük harf-tire, fiil yok, en fazla 1 seviye nesting, filtreleme query param ile.
- Tüm ID'ler artık **UUID** (URL'de `{id}` string olarak UUID formatında, ör. `/api/v1/transactions/9b1c2e2e-...`).
- `Authorization: Bearer <token>` — hem JWT hem API key aynı header.

### 3.7 Endpoint Listesi

#### Auth
| Metod | Yol |
|---|---|
| POST | `/api/v1/auth/register` |
| POST | `/api/v1/auth/login` |
| POST | `/api/v1/auth/refresh` |
| POST | `/api/v1/auth/logout` |
| GET | `/api/v1/auth/me` |

#### Diğer Kaynaklar
| Metod | Yol |
|---|---|
| GET/POST | `/api/v1/categories` |
| GET/PUT/DELETE | `/api/v1/categories/{id}` |
| GET/POST | `/api/v1/accounts` |
| GET/PUT/DELETE | `/api/v1/accounts/{id}` |
| GET/POST | `/api/v1/accounts/{id}/balances` |
| GET/POST | `/api/v1/transactions` |
| GET/PUT/DELETE | `/api/v1/transactions/{id}` |
| PATCH | `/api/v1/transactions/{id}/status` |
| GET/POST | `/api/v1/recurring-rules` |
| GET/PUT/DELETE | `/api/v1/recurring-rules/{id}` |
| GET/POST | `/api/v1/credit-cards` |
| GET/PUT/DELETE | `/api/v1/credit-cards/{id}` |
| GET/POST | `/api/v1/credit-cards/{id}/balances` |
| GET/POST | `/api/v1/investment-types` |
| PUT | `/api/v1/investment-types/{id}` |
| GET/POST | `/api/v1/investments` |
| GET/PUT/DELETE | `/api/v1/investments/{id}` |
| GET/POST | `/api/v1/investments/{id}/values` |
| GET | `/api/v1/exchange-rates` |
| GET | `/api/v1/exchange-rates/latest` |
| POST | `/api/v1/exchange-rates` |
| GET | `/api/v1/net-worth-snapshots` |
| GET | `/api/v1/net-worth-snapshots/latest` |
| POST | `/api/v1/net-worth-snapshots` |
| GET | `/api/v1/dashboard/summary` |
| GET | `/api/v1/analytics/monthly-overview?year=&month=` |
| GET | `/api/v1/analytics/expenses-by-category?from=&to=&group_by=week\|month` |
| GET | `/api/v1/analytics/income-sources?from=&to=` |
| GET | `/api/v1/analytics/net-worth-history?from=&to=` |
| GET | `/api/v1/calendar?year=&month=` |
| GET | `/api/v1/api-keys` |
| POST | `/api/v1/api-keys` |
| PUT | `/api/v1/api-keys/{id}` |
| POST | `/api/v1/api-keys/{id}/regenerate` |
| DELETE | `/api/v1/api-keys/{id}` |
| GET | `/api/v1/audit-logs?actor_type=&api_key_id=&from=&to=&endpoint=` |
| GET | `/api/v1/notifications` |
| PATCH | `/api/v1/notifications/{id}/read` |
| GET/PUT | `/api/v1/settings/notifications` |
| GET | `/healthz` |

---

## 4. Frontend (Next.js) Tasarımı

(v2 ile aynı — değişiklik yok, bkz. sayfalar: `/login`, `/register`, `/dashboard`, `/gelir-gider`, `/takvim`, `/harcamalar`, `/portfoy`, `/borclar`, `/net-varlik`, `/aylik-genel-bakis`, `/bildirimler`, `/audit-loglar`, `/ayarlar`.)

### 4.1 Renk Şeması
| Tip / Tür | Renk |
|---|---|
| Gelir | Yeşil (`#22C55E`) |
| Gider (genel) | Kırmızı (`#EF4444`) |
| Abonelik | Mor (`#A855F7`) |
| Kredi Kartı Borcu | Turuncu (`#F97316`) |
| Yatırım — BES | Mavi (`#3B82F6`) |
| Yatırım — Fon | İndigo (`#6366F1`) |
| Yatırım — Hisse | Turkuaz (`#14B8A6`) |
| Yatırım — Döviz | Sarı-Yeşil (`#84CC16`) |
| Yatırım — Kıymetli Maden | Altın/Amber (`#F59E0B`) |

### 4.2 UI/UX Notları
- Magic UI: Bento Grid (dashboard), `Number Ticker`, `Animated List`.
- Access token bellekte tutulur (state), refresh token httpOnly cookie'de — `localStorage`'da saklanmaz.

---

## 5. Veri Girişi Zaman Damgası Mantığı
(Değişmedi.) "Ait olduğu tarih" ile `entered_at` ayrı tutulur; net varlık hesaplaması "ait olduğu tarih"i kullanır.

---

## 6. Fazlar / Yol Haritası

### Faz 1 — Temel (MVP)
- PostgreSQL/Supabase kurulumu, `golang-migrate` iskeleti (§3.2), kullanıcı kayıt/login
- Tüm CRUD endpoint'leri, multi-tenant izolasyon
- Gelir/Gider, Kredi Kartı, Yatırım tabloları ("her zaman yeni satır" kuralı)
- Dashboard, Gelir/Gider, Takvim, Portföy, Borçlar, temel Ayarlar
- Manuel döviz kuru girişi, `generate_recurring` + `snapshot_net_worth` cron'ları

### Faz 2 — Analiz Derinleştirme + Otomasyon Altyapısı
- Harcamalar, Aylık Genel Bakış, Net Varlık trend sayfası
- Otomatik döviz kuru çekme, API Anahtarları + Audit Logs, Bildirim altyapısı (in-app)

### Faz 3 — Bildirim Gönderimi ve Gelişmiş Harici Erişim
- E-posta/push gönderimi, harici API için rate limiting/webhook gibi ek ihtiyaçlar

### Faz 4 — Mobil Uygulama (React Native)
- Aynı backend/API, aynı Supabase Postgres veritabanı — sadece yeni istemci
- Auth: aynı JWT+refresh akışı, refresh token Expo SecureStore'da
- Kapsam: Dashboard, Gelir/Gider Ekle-Listele, Takvim, Portföy
- Push bildirimleri Faz 3 altyapısına Expo Push Notifications ile bağlanır

---

## 7. Kararlaştırılan Noktalar
- Veritabanı: **PostgreSQL / Supabase** (hosted Postgres olarak; Supabase Auth kullanılmıyor).
- Migration: **golang-migrate**, versiyonlu sıra numaralı SQL dosyaları, direct connection üzerinden çalıştırılır.
- Kredi kartı bakiye girişi: her zaman yeni satır.
- Yatırım değer girişi: her zaman yeni satır, `value_date` ile ayırt edilir.
- Kategori silme: soft delete (`is_active=false`).
- Çoklu kullanıcı: JWT + refresh token, Go backend kendi auth'unu yönetir.

---

## 8. Git Repo Yapısı (Monorepo)

Frontend ve backend **aynı repo** içinde, birbirinden bağımsız iki üst klasör olarak yer alır — ayrı repo yok.

```
git-repo/
├── frontend/                    # Next.js uygulaması
│   ├── app/                     # App Router sayfaları (/dashboard, /gelir-gider, /takvim ...)
│   ├── components/              # Paylaşılan UI bileşenleri (Magic UI tabanlı)
│   ├── lib/                     # API client, auth helper, tip tanımları
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   └── .env.example             # NEXT_PUBLIC_API_URL vb.
│
├── backend/                     # Go uygulaması (bkz. §3.1 için iç detay)
│   ├── cmd/
│   │   ├── api/
│   │   ├── worker/
│   │   └── migrate/
│   ├── internal/
│   ├── infrastructure/
│   ├── go.mod
│   ├── go.sum
│   ├── Makefile
│   └── .env.example              # DATABASE_URL, DATABASE_POOL_URL vb.
│
└── README.md                     # Proje tanıtımı, kurulum adımları (frontend + backend), ortam değişkenleri, migration çalıştırma talimatı
```

- `frontend/` ve `backend/` birbirinden tamamen bağımsız derlenir/deploy edilir (ayrı `package.json` / `go.mod`), ama sürüm geçmişi ve PR'lar ortak repoda birlikte yönetilir.
- Kök `README.md`, her iki tarafı da kurup çalıştırmak için tek başvuru noktasıdır: gereksinimler, `.env` kurulumu, `make migrate-up` ile şemanın oluşturulması, `npm run dev` / `go run ./cmd/api` ile ayağa kaldırma adımları.
- CI/CD tarafında `frontend/**` ve `backend/**` yollarına göre ayrı pipeline tetikleyicileri kurulabilir (birinde değişiklik diğerini gereksiz yere yeniden derlemesin diye) — bu monorepo yapısının doğal bir avantajı.
