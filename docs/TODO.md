# TODO

> SPEC.md ile sync — referanslar SPEC.md bölüm numaralarınadır.

## Faz 1 — Temel (MVP)

### 0. Proje İskeleti

[x] Monorepo klasör yapısının oluşturulması (SPEC §8):
- `git-repo/frontend/`, `git-repo/backend/`, kök `README.md` oluşturulacak
- Kök README.md'ye kurulum adımları (env, migration, çalıştırma) eklenecek

[x] Backend Go proje iskeletinin kurulması (SPEC §3.1):
- `go.mod` oluşturulacak
- `cmd/api/main.go`, `cmd/worker/main.go`, `cmd/migrate/main.go` boş giriş noktaları
- `internal/config`, `internal/dependencies`, `internal/http`, `internal/models`, `internal/modules`, `internal/jobs` klasörleri
- `infrastructure/db/migrations`, `infrastructure/db/seeds`, `infrastructure/externalapi` klasörleri
- `Makefile` ve `.env.example` dosyaları

[x] Frontend Next.js proje iskeletinin kurulması:
- Next.js (App Router) projesi oluşturulacak
- Tailwind CSS kurulacak
- Magic UI bileşenlerinin kurulumu
- Recharts veya Tremor kurulacak (grafikler için)
- `.env.example` (`NEXT_PUBLIC_API_URL` vb.)

[x] Supabase projesinin oluşturulması:
- Supabase'de yeni proje açılacak
- Direct connection (5432) ve pooler/Supavisor (6543) bağlantı dizeleri alınacak (SPEC §1.4)
- `DATABASE_URL` (migration) ve `DATABASE_POOL_URL` (uygulama) env değişkenleri tanımlanacak

[x] golang-migrate kurulumu ve Makefile komutlarının eklenmesi (SPEC §3.2.5):
- `migrate-up`, `migrate-down`, `migrate-create` hedefleri Makefile'a eklenecek

### 1. Migration Altyapısı Temeli

[x] Veritabanına extension + trigger migration'ının eklenmesi (SPEC §3.2.3, migration 000001):
- `pgcrypto` extension etkinleştirilecek
- Ortak `set_updated_at()` trigger fonksiyonu tanımlanacak

[x] Veritabanına `users` tablosunun eklenmesi (SPEC §2.2, migration 000002):
- Alanlar: id, email, password_hash, name, is_active, last_login_at, created_at, updated_at
- `trg_users_updated_at` trigger'ı bağlanacak

### 2. Auth Modülü

[x] Veritabanına `refresh_tokens` tablosunun eklenmesi (SPEC §2.3):
- Alanlar: id, user_id (FK users), token_hash, user_agent, ip_address, expires_at, revoked_at, created_at

[x] Auth API endpoint'lerinin yazılması (SPEC §3.3, §3.7):
- `POST /api/v1/auth/register` — email, password, name alır; kullanıcı oluşturur
- `POST /api/v1/auth/login` — JWT access token + httpOnly refresh cookie döner
- `POST /api/v1/auth/refresh` — refresh cookie ile yeni access token üretir
- `POST /api/v1/auth/logout` — refresh token'ı revoke eder
- `GET /api/v1/auth/me` — mevcut kullanıcı bilgisini döner
- Standart response formatı (§3.5) tüm endpoint'lerde kullanılacak

[x] Auth middleware'inin yazılması (`internal/http/middleware/auth.go`):
- `Authorization: Bearer <token>` header'ı `ft_app_` prefix'ine göre API key / JWT olarak ayırt edilecek (API key doğrulaması Faz 2'de `api_keys` tablosu geldiğinde tamamlanacak, şimdilik JWT yolu tam çalışır halde olacak)
- Request context'ine `user_id` enjekte edilecek

[x] Frontend: `/login` ve `/register` sayfalarının oluşturulması:
- Login formu → `POST /auth/login`, access token'ı bellekte (state) tutma
- Register formu → `POST /auth/register`
- Başarılı girişte `/dashboard`'a yönlendirme

### 3. Ortak Backend Altyapısı

[x] Standart response formatının yazılması (`internal/http/response/response.go`, SPEC §3.5):
- `{ "success", "data", "message" }` şeklinde yardımcı fonksiyonlar (`response.OK`, `response.Error` vb.)

[x] Logging middleware'inin yazılması (`internal/http/middleware/logging.go`):
- Her isteğin method, path, status, süre bilgisini loglama (Not: `go-chi/chi/middleware/Logger` ile sağlandı)

[x] `GET /healthz` endpoint'inin yazılması:
- DB bağlantısını kontrol edip basit sağlık durumu döner

### 4. Kategoriler Modülü

[x] Veritabanına `categories` tablosunun eklenmesi (SPEC §2.4):
- Alanlar: id, user_id, name, type (income/expense), color_hex, icon, is_active (soft delete), created_at, updated_at

[x] Kategoriler API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/categories`
- `GET/PUT/DELETE /api/v1/categories/{id}` — DELETE soft delete olarak (`is_active=false`) uygulanacak

[x] Frontend: `/ayarlar` sayfası — kategori yönetimi bölümünün oluşturulması:
- Kategori listesi (tip + renk gösterimi), yeni kategori ekleme formu, düzenleme/soft-delete aksiyonu

### 5. Hesaplar (Nakit) Modülü

[x] Veritabanına `accounts` tablosunun eklenmesi (SPEC §2.5):
- Alanlar: id, user_id, name, account_type, currency (TRY/USD), is_active, created_at

[x] Veritabanına `cash_balances` tablosunun eklenmesi (SPEC §2.6):
- Alanlar: id, account_id, balance, currency, balance_date, entered_at, note — her güncelleme yeni satır
- İndeks: (account_id, balance_date)

[x] Hesaplar API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/accounts`, `GET/PUT/DELETE /api/v1/accounts/{id}`
- `GET/POST /api/v1/accounts/{id}/balances`

[x] Frontend: `/ayarlar` sayfası — hesap yönetimi bölümünün oluşturulması:
- Hesap listesi, yeni hesap ekleme, güncel bakiye girişi formu (yeni satır ekler)

### 6. İşlemler (Gelir/Gider) Modülü

[x] Veritabanına `transactions` tablosunun eklenmesi (SPEC §2.7):
- Alanlar: id, user_id, type (income/expense), category_id, account_id, amount, currency, transaction_date, status (pending/paid), is_recurring, recurring_rule_id, note, entered_at, updated_at
- İndeksler: (user_id, transaction_date), (user_id, type, category_id), (status)
- Not: `recurring_rule_id` FK kısıtı `recurring_rules` tablosu henüz olmadığı için migration 000007'de eklenmedi; §7'de recurring_rules oluşturulunca ALTER TABLE ile bağlanacak.

[x] İşlemler API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/transactions`
- `GET/PUT/DELETE /api/v1/transactions/{id}`
- `PATCH /api/v1/transactions/{id}/status` — pending/paid değişimi

[x] Frontend: `/gelir-gider` sayfasının oluşturulması:
- İşlem listesi (tarih, kategori, tutar, durum), filtreleme (tip/kategori/tarih aralığı)
- Yeni gelir/gider ekleme formu (kategori, hesap, tutar, para birimi, tarih seçimi)
- Renk kodlama: gelir yeşil, gider kırmızı, abonelik mor (SPEC §4.1)

### 7. Tekrarlayan Kurallar Modülü

[x] Veritabanına `recurring_rules` tablosunun eklenmesi (SPEC §2.8):
- Alanlar: id, user_id, type, category_id, account_id, amount, currency, frequency (monthly/yearly), day_of_month, start_date, end_date, is_active, note, created_at
- Migration 000008'de ayrıca `transactions.recurring_rule_id` FK'si ALTER TABLE ile bağlandı (§6'daki not)

[x] Tekrarlayan kurallar API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/recurring-rules`
- `GET/PUT/DELETE /api/v1/recurring-rules/{id}`

[x] `generate_recurring` cron job'ının yazılması (worker, SPEC §3.4):
- Her ayın 1'i 00:05'te çalışır, aktif kurallardan o ay için `transactions` satırları üretir
- `robfig/cron/v3` eklendi, `cmd/worker/main.go` + `internal/jobs/generate_recurring.go`, aynı ay için tekrar çalıştırılırsa idempotent (var olan kaydı atlar)

[x] Frontend: `/gelir-gider` sayfasına tekrarlayan kural yönetiminin eklenmesi:
- Tekrarlayan kural listesi, yeni kural ekleme formu (sıklık, gün, başlangıç/bitiş tarihi)

### 8. Kredi Kartları Modülü

[x] Veritabanına `credit_cards` tablosunun eklenmesi (SPEC §2.9):
- Alanlar: id, user_id, name, bank_name, statement_day, due_day, is_active, created_at

[x] Veritabanına `credit_card_balances` tablosunun eklenmesi (SPEC §2.10):
- Alanlar: id, credit_card_id, balance, currency, snapshot_date, due_date, status (pending/paid), note, entered_at — her ekstre girişi her zaman yeni satır
- İndeks: (credit_card_id, snapshot_date)

[x] Kredi kartları API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/credit-cards`, `GET/PUT/DELETE /api/v1/credit-cards/{id}`
- `GET/POST /api/v1/credit-cards/{id}/balances`
- Ek: `PATCH /api/v1/credit-cards/{id}/balances/{balanceId}/status` — SPEC §3.7 listesinde yok ama frontend'in "ödeme durumu güncelleme" ihtiyacı için eklendi (transactions'daki PATCH .../status ile aynı desen)

[x] Frontend: `/borclar` sayfasının oluşturulması:
- Kart listesi ve güncel bakiyeler (en son snapshot_date'e göre)
- Bakiye geçmişi grafiği (borç azalma trendi)
- Yeni ekstre/bakiye girişi formu, ödeme durumu (pending/paid) güncelleme

### 9. Yatırımlar Modülü

[x] Veritabanına `investment_types` tablosunun eklenmesi (SPEC §2.11):
- Alanlar: id, user_id, name, color_hex, created_at
- Migration 000011 DB'ye uygulandı

[x] Veritabanına `investments` tablosunun eklenmesi (SPEC §2.12):
- Alanlar: id, user_id, investment_type_id, name, custody_name, currency, is_active, note, created_at
- Migration 000012 DB'ye uygulandı

[x] Veritabanına `investment_values` tablosunun eklenmesi (SPEC §2.13):
- Alanlar: id, investment_id, value, value_date, entered_at, note — her zaman yeni satır eklenebilir
- İndeks: (investment_id, value_date, entered_at); güncel değer = en son entered_at
- Migration 000013 DB'ye uygulandı

[x] Yatırımlar API endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/investment-types`, `PUT /api/v1/investment-types/{id}`
- `GET/POST /api/v1/investments`, `GET/PUT/DELETE /api/v1/investments/{id}`
- `GET/POST /api/v1/investments/{id}/values`

[x] Frontend: `/portfoy` sayfasının oluşturulması:
- Varlık türüne göre renkli kırılım — türler kullanıcı tanımlı `color_hex` ile (categories modülüyle aynı desen), SPEC §4.1 varsayılan renkleri kullanıcı tür oluştururken renk seçici ile girebilir
- Varlık listesi + güncel değer, değer güncelleme formu (value_date ile)

### 10. Döviz Kuru (Manuel) ve Net Varlık Modülü

[x] Veritabanına `exchange_rates` tablosunun eklenmesi (SPEC §2.14):
- Alanlar: id, currency_pair (varsayılan USDTRY), rate, effective_date, source (manual/auto), entered_at
- Migration 000014 DB'ye uygulandı

[x] Döviz kuru API endpoint'lerinin yazılması (SPEC §3.7):
- `GET /api/v1/exchange-rates`, `GET /api/v1/exchange-rates/latest`, `POST /api/v1/exchange-rates` (manuel giriş)

[x] Veritabanına `net_worth_snapshots` tablosunun eklenmesi (SPEC §2.16):
- Alanlar: id, user_id, snapshot_date, total_cash_try, total_investment_try, total_debt_try, net_worth_try, exchange_rate_used, source (cron/manual), note, created_at
- İndeks: (user_id, snapshot_date)
- Migration 000015 DB'ye uygulandı

[x] `snapshot_net_worth` cron job'ının yazılması (worker, SPEC §3.4):
- Her ayın 1'i 00:15'te her kullanıcı için nakit+yatırım−borç hesaplayıp yeni snapshot ekler
- Aktif hesap/yatırım/kredi kartlarının en güncel bakiyeleri kullanılır, USD tutarlar en son USDTRY kuruyla TRY'ye çevrilir; kur hiç girilmemişse çalıştırma o an atlanır

[x] Net varlık API endpoint'lerinin yazılması (SPEC §3.7):
- `GET /api/v1/net-worth-snapshots`, `GET /api/v1/net-worth-snapshots/latest`, `POST /api/v1/net-worth-snapshots` (manuel anlık görüntü — cron ile aynı hesaplamayı `source=manual` olarak tetikler)

[x] Frontend: `/net-varlik` sayfasının temel görünümünün oluşturulması:
- Güncel net varlık kartı (nakit/yatırım/borç kırılımı + toplam)

### 11. Dashboard ve Takvim

[x] `GET /api/v1/dashboard/summary` endpoint'inin yazılması (SPEC §3.7):
- Güncel ay özet verisi: toplam gelir/gider, net nakit akışı, güncel net varlık, yaklaşan ödemeler
- Gelir/gider USD işlemler en son USDTRY kuruyla TRY'ye çevrilir (kur yoksa 1 varsayılır, endpoint hata vermez); net varlık henüz snapshot yoksa 0 döner

[x] `GET /api/v1/calendar?year=&month=` endpoint'inin yazılması (SPEC §3.7):
- İlgili ay için tüm işlem/borç kayıtlarının tarihe göre gruplanmış listesi

[x] Frontend: `/dashboard` sayfasının oluşturulması:
- Mock veri yerine gerçek `/dashboard/summary` verisine bağlandı (StatCard + Number Ticker mevcut düzen korundu), "Son İşlemler" yerine SPEC'teki "yaklaşan ödemeler" listesi eklendi
- Net Varlık Trendi / Gider Kırılımı grafikleri Faz 2 analytics endpoint'leri gelene kadar mock veride kalıyor (kapsam dışı)

[x] Frontend: `/takvim` sayfasının oluşturulması:
- Aylık takvim görünümü, gün hücrelerinde renk kodlu işaretler (gelir yeşil/gider kırmızı/abonelik mor/kredi kartı borcu turuncu — yatırım işlemleri `/calendar` endpoint kapsamında değil, SPEC §3.7 sadece işlem/borç kayıtlarını belirtiyor)

---

## Faz 1 Revizyon Taskları

> Faz 1 tamamlandıktan sonra gerçek kullanım sırasında tespit edilen düzeltme/iyileştirme talepleri. Tek tek işlenecek.

### R1. Kredi Kartları — bekleyen toplamların sayfa yüklendiğinde görünmesi

[x] `/borclar` sayfası: her kartın "bekliyor" durumundaki ekstre toplamı, "Ekstreler" paneli açılmadan (sayfa yüklenir yüklenmez) kart satırında görünmeli
- Şu an bakiye sadece panel açılınca (lazy fetch) görünüyor
- Sayfa yüklenirken tüm kartların güncel bakiyesi eager fetch edilecek (veya backend kart listesiyle birlikte özet alan dönecek)

### R2. Kredi Kartları — karta özel düzenleme

[x] `/borclar` sayfası: kart bilgilerinin (isim, banka, ekstre günü, son ödeme günü) düzenlenebilmesi
- Backend `PUT /api/v1/credit-cards/{id}` zaten var, frontend'de düzenleme aksiyonu eksik — CategoryManager/AccountManager'daki inline-edit deseni uygulanacak

### R3. Yatırımlar — değer düzeltme ve silme

[x] `/portfoy` sayfası: yatırım değer geçmişindeki bir kaydın düzeltilebilmesi (update) ve silinebilmesi (delete)
- Yanlış yatırıma girilen değerin düzeltilebilmesi ihtiyacından doğdu
- Backend: `PUT /api/v1/investments/{id}/values/{valueId}`, `DELETE /api/v1/investments/{id}/values/{valueId}` eklenecek (SPEC'in "her zaman yeni satır" ilkesinden bilinçli sapma — kullanıcı hatası düzeltme ihtiyacı)
- Frontend: değer geçmişi listesinde düzenle/sil aksiyonları

### R4. Tekrarlayan Kurallar — düzenleme

[x] `/gelir-gider` sayfası: tekrarlayan kuralın düzenlenebilmesi (update)
- Backend `PUT /api/v1/recurring-rules/{id}` zaten var, frontend'de düzenleme aksiyonu eksik

### R5. Tekrarlayan Kurallar — not gösterimi

[x] `/gelir-gider` sayfası: tekrarlayan kural listesinde `note` alanı gösterilecek

### R6. İşlemler — not gösterimi ve ödeme durumu (manuel + tekrarlayan kaynaklı)

[x] `/gelir-gider` sayfası: işlem listesinde `note` alanı gösterilecek
[x] Hem manuel eklenen hem tekrarlayan kuraldan üretilen işlemlerin ödenme durumunun (pending/paid) kayıt bazında görünür ve düzenlenebilir olduğu doğrulanacak/tamamlanacak — zaten çalışıyordu (aynı transactions tablosu, onToggleStatus tüm kayıtlarda), sadece not eksikti

### R7. Takvim — abonelikler

[x] `/takvim` sayfası: abonelikler (tekrarlayan kurallar) görünür olmalı
- Henüz `transactions`'a düşmemiş (generate_recurring cron'u o ay için çalışmamış) gelecek aylardaki abonelik günleri için `recurring_rules`'tan projeksiyon gösterilecek
- Backend `/calendar` endpoint'i güncellenecek
- `Entry.Projected` alanı eklendi, frontend'de "Planlanan" badge'i gösteriliyor

### R8. Dashboard — çalışmıyor

[x] `/dashboard` sayfası çalışmıyor — hata tespit edilip gerçek veriyle çalışır hale getirilecek
- Kök neden: `NetWorthChart` ve `CategoryDonut` bileşenleri `lib/mock.ts`'ten sahte veri gösteriyordu
- `NetWorthChart` artık gerçek `/net-worth-snapshots` listesine bağlı (son 6 kayıt)
- `CategoryDonut` için backend `dashboard/summary` yanıtına `expense_by_category` alanı eklendi (bu ay, kategori bazlı TRY toplamı)
- Ek düzeltme: "Bu Ay Gelir/Gider" toplamları artık sadece `status='paid'` işlemlerden hesaplanıyor (önceden pending de dahildi, pending→paid değişince rakam görünür şekilde değişmiyordu). Pending tutar `total_income_try`/`total_expense_try` kartlarında "bekliyor" delta'sı olarak ayrı gösteriliyor (`pending_income_try`, `pending_expense_try`)

### R9. Net Varlık — döviz kuru hatası

[x] `/net-varlik` sayfası: "no exchange rate available; add a USDTRY rate first" hatası kullanıcı dostu şekilde çözülecek
- Sayfadan direkt USDTRY kuru girilebilecek bir akış eklenecek (çıplak hata mesajı yerine)
- Kök neden: frontend'de hiç döviz kuru giriş arayüzü yoktu (backend `/exchange-rates` zaten vardı) — `lib/api/exchange-rates.ts` eklendi, `/net-varlik` sayfasına güncel kur gösterimi + kur giriş formu eklendi, kaydettikten sonra otomatik "Şimdi Hesapla" tetikleniyor

### R10. İşlemler ve Tekrarlayan Kurallar — sayfa ayrımı + modal + sayfalama

[x] `/gelir-gider` kaldırıldı, yerine iki sayfa: `/islemler` (işlemler) ve `/islemler/tekrarlayan` (tekrarlayan kurallar)
[x] Sidebar: "Gelir & Gider" kaldırılıp yerine "İşlemler" ve "Tekrarlayan Kurallar" iki ayrı nav-item eklendi
[x] `/islemler`: sağ üstte `[Tekrarlayan Kurallar]` (git) + `[Yeni İşlem Ekle]` (modal) butonları; altta filtreler + liste
- Yeni işlem ekleme formu Dialog içinde açılıyor, her zaman açık inline form kaldırıldı
- Mevcut satır bazlı düzenleme (status toggle, silme) listede kaldı
[x] `/islemler`: client-side sayfalama — sayfa başına 10/20/50 seçici + ileri/geri, mobilde `overflow-x-auto`
- Backend'de limit/offset yok, tüm liste çekilip frontend'de dilimleniyor
[x] `/islemler/tekrarlayan`: sağ üstte `[İşlemler]` (git) + `[Tekrarlayan Kural Ekle]` (modal) butonları; altta liste
- Yeni kural ekleme formu Dialog içinde açılıyor, mevcut satır bazlı inline-edit (R4) korundu
[x] `components/ui/dialog.tsx` — Radix Dialog wrapper (zaten `@radix-ui/react-dialog` yüklüydü), blur'lu overlay

### R11. Dashboard — tarih aralığı seçici

[x] `/dashboard`: Bugün / Bu Ay / Bu Yıl / Yıl Başından İtibaren / Tarih Aralığı (custom) seçenekleri
[x] Seçim URL'e senkron (`?range=month` veya `?range=custom&from=&to=`), sayfa yenilenince/paylaşılınca korunuyor
[x] Backend `GET /api/v1/dashboard/summary` artık `from`/`to` query param alıyor (varsayılan: bu ayın 1'i → bugün, önceki davranışla birebir aynı)
- `Summary.Month` alanı kaldırıldı, yerine `From`/`To` (uygulanan aralığın ISO tarihleri) eklendi
- Gelir/Gider/Net Nakit Akışı ve kategori kırılımı seçili aralığa göre hesaplanıyor; Net Varlık (güncel), Net Varlık Trendi (son 6 snapshot) ve Yaklaşan Ödemeler aralıktan bağımsız kaldı (kavramsal olarak "an" / "gelecek" bazlı, aralık filtresi anlamlı değil)

### R12. Net Varlık — "Şimdi Hesapla" aynı gün için üzerine yazmalı

[x] Kök neden: `net_worth_snapshots`'ta `(user_id, snapshot_date)` üzerinde UNIQUE constraint yoktu, her "Şimdi Hesapla" tıklaması yeni satır ekliyordu — aynı gün 2+ kez basılırsa `/net-varlik` trend listesinde aynı tarih için birden fazla satır (ve React'te duplicate key uyarısı) görünüyordu
[x] Migration 000020: mevcut aynı-gün kopyaları (en güncel `created_at` hariç) temizlenip `UNIQUE (user_id, snapshot_date)` eklendi
[x] `networth` repository: `CreateSnapshot` → `UpsertSnapshot`, `ON CONFLICT (user_id, snapshot_date) DO UPDATE` — aynı gün için var olan kayıt güncellenir, yoksa yeni satır açılır
[x] `internal/jobs/snapshot_net_worth.go` (aylık cron) da aynı `ON CONFLICT` deseniyle güncellendi — manuel hesaplamayla aynı güne denk gelirse çakışma yerine üzerine yazma olur
[x] `components/net-worth/net-worth-trend.tsx`: liste key'i `snapshot_date` yerine `` `${snapshot_date}-${index}` `` — eski kopyalar temizlense de ileride aynı tarih tekrar görülürse render güvenliği için

---

## Faz 2 — Analiz Derinleştirme + Otomasyon Altyapısı

### 12. Harcama Analizi

[x] `GET /api/v1/analytics/expenses-by-category?from=&to=&group_by=week|month` endpoint'inin yazılması (SPEC §3.7)
- Yeni `backend/internal/modules/analytics` modülü (repository/service/handler)

[x] Frontend: `/harcamalar` sayfasının oluşturulması:
- Haftalık/aylık seçici, kategori kırılım tablosu + grafik (Recharts/Tremor)
- `components/analytics/expenses-analysis.tsx` — bar chart + kategori kırılım tablosu, nav'da "yakında" kaldırıldı

### 13. Aylık Genel Bakış

[x] `GET /api/v1/analytics/monthly-overview?year=&month=` endpoint'inin yazılması (SPEC §3.7)

[x] `GET /api/v1/analytics/income-sources?from=&to=` endpoint'inin yazılması (SPEC §3.7)

[x] Frontend: `/aylik-genel-bakis` sayfasının oluşturulması:
- Yıl/ay seçici, gelir kaynak dağılımı, gider/gelir/net akış özeti (tablo + grafik)
- `components/analytics/monthly-overview.tsx`, nav'a eklendi

### 14. Net Varlık Trend Analizi

[x] `GET /api/v1/analytics/net-worth-history?from=&to=` endpoint'inin yazılması (SPEC §3.7)
- Mevcut `net_worth_snapshots` verisi üzerinden hesaplanıyor, ay-ay % değişim backend'de hesaplanıyor

[x] Frontend: `/net-varlik` sayfasının trend görünümüyle genişletilmesi:
- Ay ay net varlık değişim grafiği, önceki aya göre % değişim gösterimi
- `components/net-worth/net-worth-trend.tsx` eklendi

### 14.5. Tekrarlayan İşlemler — "Günü Geldiğinde" Ekleme

> Önceki davranış: `generate_recurring` her ayın 1'inde çalışıp o ayın tüm kurallarını (gelecek tarihli günler dahil) tek seferde `pending` ekliyordu — ör. ayın 20'sindeki maaş 1'inden itibaren "Bekliyor" görünüyordu.

[x] `internal/jobs/generate_recurring.go`: sadece `transaction_date <= asOf` olan (günü gelmiş/geçmiş) kurallar eklenecek, idempotent kontrol korunacak
[x] Backfill penceresi: `asOf`'un ayı + bir önceki ay taranacak — uygulama ay geçişinde kapalı kalsa bile kaçırılan günler yakalanır
[x] Yearly frequency bug fix: `frequency='yearly'` kurallar artık sadece `start_date`'in ayında üretiliyor (önceden her ay üretiyordu)
[x] `cmd/worker/main.go`: cron `5 0 1 * *` → `5 0 * * *` (her gün 00:05)
[x] `cmd/api/main.go`: API açılışında bir kez `GenerateRecurring` goroutine içinde tetikleniyor (açılışı geciktirmeden)
[x] Status yine `pending` olarak eklenir (mevcut convention korundu)

### 15. Otomatik Döviz Kuru Çekme

Plan sadeleştirildi (SPEC §2.15) — kullanıcı bazlı `exchange_rate_settings` tablosu/provider seçimi/ayarlar ekranı kaldırıldı. Tek global kaynak: TCMB, USDTRY, DB üzerinden throttle (10 dk). Yeni tablo veya endpoint yok, mevcut `exchange_rates` tablosu ve `/exchange-rates*` endpoint'leri yeterli.

[x] `infrastructure/externalapi/exchange_rate_client.go`: TCMB `today.xml`'den USD `ForexSelling` değerini çeken `FetchUSDTRY` istemcisi yazıldı (10s timeout, encoding/xml parse)

[x] `internal/jobs/fetch_exchange_rate.go`: `exchange_rates` tablosunda en son `currency_pair='USDTRY', source='auto'` satırın `entered_at`'i 10 dk'dan taze değilse TCMB'den çekip yeni `auto` satır ekler, taze ise no-op (dış istek atılmaz); TCMB hatasında sadece loglanır, DB'deki son değer korunur (hardcoded fallback kur yok)

[x] `cmd/worker/main.go`: `@every 10m` cron ile `FetchExchangeRate` çağrılıyor

[x] `cmd/api/main.go`: açılışta bir kez boot goroutine içinde `FetchExchangeRate` tetikleniyor (mevcut `generate_recurring` boot-backfill deseniyle aynı)

### 16. API Anahtarları ve Audit Logs

[x] Veritabanına `api_keys` tablosunun eklenmesi (SPEC §2.17):
- Alanlar: id, user_id, name, key_prefix, key_hash (SHA-256), expires_at, is_active, last_used_at, revoked_at, created_at
- Format: `ft_app_{32+ karakter}` (24 rastgele byte, hex), ham anahtar sadece oluşturma/regenerate anında bir kez döner
- Migration: 000016

[x] Auth middleware'ine API key doğrulamasının tamamlanması:
- `internal/http/middleware/auth.go`: `ft_app_` prefix'li Bearer token artık `api_keys` tablosuna karşı hash ile doğrulanıyor, `last_used_at` güncelleniyor, is_active/revoked_at/expires_at kontrol ediliyor
- Middleware artık `NewAuth(pool)` constructor'ı — `server.go`/`main.go` DB pool'unu geçiyor

[x] API anahtarları endpoint'lerinin yazılması (SPEC §3.7):
- `GET/POST /api/v1/api-keys`
- `PUT /api/v1/api-keys/{id}`
- `POST /api/v1/api-keys/{id}/regenerate` — eskisini geçersiz kılar, yenisini üretir
- `DELETE /api/v1/api-keys/{id}` — soft revoke (`revoked_at`, `is_active=false`)

[x] Veritabanına `audit_logs` tablosunun eklenmesi (SPEC §2.18):
- Alanlar: id, user_id, api_key_id, actor_type (user/api_key/system), http_method, endpoint, status_code, ip_address, entity_type, entity_id, action (create/read/update/delete), created_at
- İndeksler: (user_id, created_at), (api_key_id, created_at), (endpoint)
- Migration: 000017

[x] Audit middleware'inin yazılması (`internal/http/middleware/audit.go`):
- Her mutasyon isteğinde (POST/PUT/PATCH/DELETE) `audit_logs` tablosuna satır yazılıyor; entity_type/entity_id chi route pattern + `{id}` param'dan türetiliyor, action HTTP metodundan çıkarılıyor

[x] `GET /api/v1/audit-logs?actor_type=&api_key_id=&from=&to=&endpoint=` endpoint'inin yazılması (SPEC §3.7) — her zaman istek atan kullanıcının kendi loglarıyla sınırlı

[x] Frontend: `/ayarlar` sayfasına API Anahtarları yönetimi bölümünün eklenmesi (`components/settings/api-key-manager.tsx`):
- Anahtar listesi (isim, oluşturulma/son kullanım/geçerlilik tarihi), yeni anahtar oluşturma (tam değer bir dialog'da bir kez gösterilir), aktif/pasif toggle, yenile/iptal aksiyonları

[x] Frontend: `/audit-loglar` sayfasının oluşturulması (`app/(app)/audit-loglar/page.tsx`):
- Filtrelenebilir log tablosu (actor_type, tarih aralığı, endpoint), nav-items.tsx'e eklendi

Not: Swagger dokümanları (`backend/docs/swagger.json` / `.yaml`) bu değişiklik için yeniden üretilmedi — `swag init` çalıştırılmadı (bu oturumda komut çalıştırma kısıtlıydı). Yeni endpoint'ler kodda ve router'da mevcut, sadece swagger UI güncel değil; ileride `make swag` (veya proje script'i) ile yeniden üretilmeli.

### 17. Bildirim Altyapısı (in-app)

[x] Veritabanına `notifications` tablosunun eklenmesi (SPEC §2.19):
- Alanlar: id, user_id, type (credit_card_due/recurring_upcoming/custom), title, message, related_entity_type, related_entity_id, channel (in_app/email/push), is_read, scheduled_for, sent_at, created_at
- Migration: 000018

[x] Veritabanına `notification_settings` tablosunun eklenmesi (SPEC §2.20):
- Alanlar: id, user_id (unique), notify_days_before_due, email_enabled, push_enabled, updated_at
- Migration: 000019

[x] `check_due_dates` cron job'ının yazılması (worker, SPEC §3.4, `internal/jobs/check_due_dates.go`):
- Her gün 08:00'de çalışır; `credit_card_balances.status='pending'` ve `due_date`, kullanıcının `notify_days_before_due` (varsayılan 3) penceresi içindeyse `notifications` (in-app, type=credit_card_due) satırı oluşturur; aynı bakiye için günde en fazla 1 kez

[x] Bildirim API endpoint'lerinin yazılması (SPEC §3.7):
- `GET /api/v1/notifications` (`?unread_only=`)
- `PATCH /api/v1/notifications/{id}/read`
- `GET/PUT /api/v1/settings/notifications`

[x] Frontend: `/bildirimler` sayfasının oluşturulması (`app/(app)/bildirimler/page.tsx`):
- Bildirim listesi (tümü/sadece okunmamış filtresi), okundu işaretleme; nav-items.tsx'teki "yakında" durumu kaldırıldı

[x] Frontend: `/ayarlar` sayfasına bildirim ayarları bölümünün eklenmesi (`components/settings/notification-settings.tsx`):
- Kaç gün önceden hatırlatılacağı, e-posta/push aç-kapa seçenekleri (gönderim Faz 3'te — şimdilik sadece tercih kaydediliyor, UI'da bu açıkça belirtiliyor)

Not: e-posta/push gerçek gönderimi Faz 3 kapsamında (bkz. aşağıdaki Faz 3 bölümü) — bu maddede sadece in-app bildirim + tercih saklama tamamlandı.

---

## Faz 2.5 — Hisse Senedi ve Yatırım Fonu Otomatik Fiyatlama (SPEC §Faz 2.5)

> **Kapsam notu**: Bu faz **hisse senedi (BIST) ve yatırım fonu (TEFAS)** yatırımlarını kapsar — TR hisse için CollectAPI, TR fon için Fonoloji REST API üzerinden. İkisi de aynı adet-bazlı ledger (`investment_unit_transactions`) ve aynı birleşik fiyat önbelleği (`instrument_prices`) üzerinden çalışır. `instrument_market` alanı ile TR/US ayrımı şemaya eklendi, ancak **ABD hissesi fiyat kaynağı bu fazda bağlanmıyor** — sadece şema hazırlığı yapılıyor, ileride ayrı bir faz olarak ele alınacak.

### 18. Veritabanı Şeması

[x] `investments` tablosuna `symbol_code TEXT NULL` alanının eklenmesi (SPEC §2.12) — Hisse **veya** Fon tipi yatırımlarda doldurulur (ör. Hisse: `ATATP`, `ESCOM`; Fon: `PHE`, `TP2`)
- Migration: 000021

[x] `investments` tablosuna `instrument_market TEXT NULL CHECK (instrument_market IN ('TR','US'))` alanının eklenmesi (SPEC §2.12) — `symbol_code` dolu olduğunda hangi piyasaya ait olduğunu belirtir
- Migration: 000022
- Bu fazda sadece `TR` üretiliyor; `US` şemaya hazırlık amaçlı ekleniyor, fiyat kaynağı bağlanmıyor
- Servis katmanında validasyon: `symbol_code` doluysa `instrument_market` zorunlu (TR/US), boşsa `instrument_market` de boş olmalı

[x] `investment_values` tablosuna `source TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual','auto'))` alanının eklenmesi (SPEC §2.13)
- Migration: 000023

[x] Yeni `investment_unit_transactions` tablosunun eklenmesi (SPEC §2.21):
- Alanlar: id, investment_id, quantity_delta (NUMERIC, +/- olabilir), transaction_date, entered_at, note — (SPEC §2.21 tablosunda `created_at` yok, sadece `entered_at`; migration buna göre yazıldı)
- Append-only ledger — güncel adet, bu tablodaki delta'ların toplamı olarak hesaplanır; Hisse ve Fon tipi yatırımlar için ortak/tek tablo
- Migration: 000024

[x] Yeni `instrument_prices` tablosunun eklenmesi (SPEC §2.22) — hisse+fon ortak birleşik fiyat önbelleği:
- Alanlar: id, instrument_code, instrument_type (CHECK hisse/fon), market (CHECK TR/US, default TR), price (NUMERIC), currency (CHECK TRY/USD, default TRY), price_date, source (CHECK collectapi/fonoloji/manual), fetched_at
- Global/kullanıcıdan bağımsız tablo — `(instrument_code, instrument_type, price_date)` üzerinde unique constraint
- Migration: 000025

### 19. CollectAPI + Fonoloji Entegrasyonu ve Cron İşleri

[x] `infrastructure/externalapi/stock_price_client.go` yazıldı:
- CollectAPI `/hisseSenedi` endpoint'ini `Authorization: apikey {COLLECTAPI_KEY}` header'ı ile tek seferde çağırır, tüm BIST hisselerini döner (`code`, `lastprice`, `text` alanları parse ediliyor)
- Ortam değişkeni: `COLLECTAPI_KEY` `.env.example`'a eklendi

[x] `infrastructure/externalapi/fund_price_client.go` yazıldı:
- Fonoloji `GET /v1/funds/{code}`'u `X-API-Key: {FONOLOJI_API_KEY}` header'ı ile kod başına çağırır; `current_price`/`current_date` okunur
- 429/503'te `Retry-After` header'ına göre bir kez bekleyip tekrar dener
- Ortam değişkeni: `FONOLOJI_API_KEY` `.env.example`'a eklendi

[x] `internal/jobs/fetch_stock_prices.go` yazıldı:
- `investment_types.name = 'hisse'` (case-insensitive) olan, aktif, `symbol_code` + `instrument_market='TR'` dolu yatırımların kodlarını toplar, CollectAPI'nin tek seferlik tam listesinden eşleşenleri filtreleyip `instrument_prices`'a upsert eder

[x] `internal/jobs/fetch_fund_prices.go` yazıldı:
- Aynı mantık `investment_types.name = 'fon'` için — her kod için Fonoloji'ye ayrı istek atar, upsert eder

[x] `internal/jobs/compute_instrument_investment_values.go` yazıldı:
- `symbol_code` dolu her yatırım için güncel adet (`investment_unit_transactions` toplamı) × o günkü `instrument_prices` fiyatı, `investment_values`'a `source='auto'` satırı olarak ekleniyor; adet 0 veya fiyat yoksa atlanır (tahmin yazılmıyor)

[x] `cmd/worker/main.go`: `fetch_stock_prices` (`15 18 * * *`), `fetch_fund_prices` (`17 18 * * *`), `compute_instrument_investment_values` (`20 18 * * *`) cron kayıtları eklendi

**Önemli varsayım**: Hisse/Fon ayrımı için ayrı bir alan yok — `investment_types` kullanıcı tanımlı serbest metin olduğundan, job'lar ve `ComputeValue` `investment_types.name`'in içinde (büyük/küçük harf duyarsız, substring) `"hisse"` veya `"fon"` geçip geçmediğine bakıyor (`LIKE '%hisse%'` / `'%fon%'`) — yani "Hisse Senedi", "BIST Hisse", "Yatırım Fonu" gibi adlar da tanınır. Adında ne "hisse" ne "fon" geçen bir tür (ör. sadece "BIST") eşleşmez.

**Doğrulanmadı**: CollectAPI/Fonoloji response şemaları SPEC'te belgelenen alan adlarına göre yazıldı ama gerçek API anahtarlarıyla test edilmedi (bu oturumda internet/komut erişimi yoktu) — gerçek anahtarlarla ilk çalıştırmada response şeklinin uyup uymadığı doğrulanmalı.

### 20. API Endpoint'leri

[x] `GET/POST /api/v1/investments/{id}/unit-transactions` endpoint'i yazıldı (SPEC §3.7):
- POST: yeni bir adet deltası (+40/-30) kaydeder; sadece `symbol_code` dolu yatırımlar için izinli (`ErrSymbolCodeRequired`)
- GET: yatırımın adet transaction geçmişini listeler

[x] `GET /api/v1/instrument-prices/{instrument_type}/{code}` endpoint'i yazıldı (SPEC §3.7):
- `instrument_type=hisse|fon` path parametresi + opsiyonel `?date=`, verilmezse en güncel kayıt

### 21. Frontend — `/portfoy` Değişikliği (SPEC §4.3)

[x] Yatırım oluşturma formuna "Hisse/Fon Kodu" (`symbol_code`) + Piyasa seçici (`instrument_market`: TR seçilebilir/varsayılan, US "yakında" disabled) alanları eklendi (`components/investments/investment-manager.tsx`) — kod girilince piyasa seçici görünür
- Not: Bu formda zaten TL tutar alanı yoktu (değer girişi ayrı "Değerler" panelinden yapılıyor), o yüzden "TL tutar alanı gizlenir" ifadesi yerine değer paneli aşağıdaki gibi değişti

[x] Var olan Hisse/Fon tipi yatırım kartlarına (`symbol_code` doluysa) ortak "Adet Güncelle" formu eklendi:
- "Değerler" paneli açılınca, symbol_code'lu yatırımlarda manuel TL girişi yerine adet deltası formu (+40/-30) gösteriliyor → `POST /investments/{id}/unit-transactions`
- Güncel adet ve "değer cron ile otomatik hesaplanır" notu gösteriliyor; değer geçmişi listesinde `source='auto'` satırlar "(otomatik)" etiketiyle işaretleniyor

[x] `symbol_code` boş bırakılan yatırımların davranışı değişmedi — panel açılınca eskisi gibi manuel TL değer formu gösteriliyor

### 21.5. Faz 2.5 genişletme — Döviz ve Altın (orijinal SPEC'te yoktu, sohbet sırasında eklendi)

[x] "Şimdi Hesapla" artık `instrument_prices` cache'ine değil, her zaman canlı isteğe dayanıyor (worker cron'u beklemeye gerek yok):
- Hisse: CollectAPI `/economy/hisseSenedi` (tek çağrı, tüm liste, kod eşleşmesi)
- Fon: Fonoloji `/v1/funds/{code}` (kod başına istek; yanıt `fund.{current_price,current_date}` altında iç içe)
- Döviz: CollectAPI `/economy/exchange?base={kod}&to=TRY&int=1` (`infrastructure/externalapi/exchange_client.go`) — `symbol_code` para birimi kodu (ör. `EUR`, `USD`)
- Altın: CollectAPI `/economy/goldPrice` (tek çağrı, tüm tipler; `infrastructure/externalapi/gold_client.go`) — `symbol_code` gold tipinin adı (ör. `Gram Altın`, `Çeyrek Altın`), isim bazlı (case-insensitive) eşleşme, `buy` fiyatı kullanılıyor
- Canlı çekilen fiyat aynı zamanda `instrument_prices`'a da upsert ediliyor (cache/`/instrument-prices` endpoint'i güncel kalsın diye)

[x] Migration 000026 — `instrument_prices.instrument_type` CHECK'i `'doviz'` ve `'altin'` değerlerini de kapsayacak şekilde genişletildi

[x] Tür eşleştirmesi (`investments.GetInstrumentType`, `compute_instrument_investment_values.go`) `%döviz%`/`%doviz%` ve `%altın%`/`%altin%` substring'lerini de tanıyor (Türkçe karakter varyantları dahil)

[x] `cmd/worker/main.go`: `fetch_exchange_prices` (18:16) ve `fetch_gold_prices` (18:18) cron'ları eklendi — günlük otomatik hesaplama (18:20) öncesi

Not: Bu 4 tip için de aynı "tür adı içinde geçmeli" kısıtı geçerli (bkz. §19'daki Önemli Varsayım notu) — döviz için tür adında "döviz"/"doviz", altın için "altın"/"altin" geçmeli.

### 21.6. "Transfer" işlem tipi (orijinal SPEC'te yoktu, sohbet sırasında eklendi)

Net varlık hesabı (`cash + portfolio - debt`, snapshot bazlı) doğru ama kullanıcı kasadan yatırıma aktardığı parayı gider olarak kaydetmezse aynı miktar hem kasada hem portföyde sayılıp net varlık şişiyordu (double count). Çözüm: gelir/gider'den ayrı, üçüncü bir işlem tipi.

[x] Migration 000027 — `categories`, `transactions`, `recurring_rules` tablolarının `type` CHECK kısıtlarına `'transfer'` eklendi
[x] `categories`/`transactions`/`recurringrules` service'lerinde `validateType` üçüncü değeri kabul ediyor
[x] `transactions.signedAmount`: `transfer` de `expense` gibi kasadan düşüyor (işaret negatif) — ama analytics/dashboard sorguları `type='income'`/`type='expense'` filtreli olduğundan gelir/gider raporlarına hiç girmiyor
[x] Frontend: kategori/işlem/tekrarlayan kural formlarına "Transfer" seçeneği, `finance-transfer` rengi (`--transfer` CSS değişkeni), takvim görünümü güncellendi
[x] Kullanım: yatırıma ayrılan tutarı "Transfer" tipinde bir işlem olarak gir (ör. kategori: "Yatırım") — kasa düşer, portföye ayrıca değeri ekle, net varlık sabit kalır
[x] Migration 000029 — `transactions.transfer_direction` (`out` varsayılan / `in`): satıştan kasaya dönen para da transfer olarak kaydedilebiliyor (bkz. §22.1)

### 21.7. Portföy Geçmişi (yatırım bazlı + toplam + net varlık, tarihsel) (orijinal SPEC'te yoktu, sohbet sırasında eklendi)

Kullanıcı geriye dönük "xx.yy.zzzz tarihinde hangi yatırımım ne kadardı, toplam portföyüm ve net varlığım neydi" sorusuna cevap isteyebilmek istiyor. `net_worth_snapshots` sadece aylık cron + manuel tetiklemeyle dolduğu için (günlük değil, geriye dönük de değil) yeni tablo/cron eklemek yerine mevcut append-only ledger'lardan (`investment_values`, `cash_balances`, `credit_card_balances`, `exchange_rates`) anlık forward-fill sorgusu ile hesaplandı.

[x] `GET /api/v1/analytics/portfolio-history?from=&to=` endpoint'i eklendi (`analytics` modülüne, `net-worth-history` ile aynı dosya/routing kalıbı)
- Tek CTE sorgusu: `generate_series` ile gün listesi × aktif yatırım/hesap/kart, her biri için `LEFT JOIN LATERAL` ile "o güne kadarki en son satır"
- symbol_code'lu yatırımların değeri zaten TRY (bkz. `networth/repository.go`'daki aynı düzeltme), manuel USD yatırım/kasa/borç o günkü USDTRY kuruyla (`exchange_rates` tarihsel) çevriliyor
- Yatırım o gün henüz yoksa veya o tarihten önce kur kaydı yoksa `null`/`missing_usd_rate` ile işaretleniyor (hataya düşmüyor)

[x] Frontend: `frontend/components/investments/portfolio-history-chart.tsx` eklendi, `/portfoy` sayfasında "Toplam Portföy Değeri" + "Yatırım Türleri Dağılımı" kartlarının altına mount edildi
- Tarih aralığı seçimi için mevcut `DashboardRangePicker`/`lib/date-range.ts` (Bugün/Bu Ay/Bu Yıl/Yılbaşından İtibaren/Özel) aynen yeniden kullanıldı
- recharts `LineChart`: yatırım başına bir çizgi (tip rengiyle, `connectNulls={false}` — yatırım yokken kopukluk, sıfıra düşüş değil) + kalın "Toplam Portföy" + kesikli "Net Varlık" çizgisi

### 21.8. ABD hisseleri (Finnhub), asenkron hesaplama ve çapraz kur (orijinal SPEC'te yoktu, sohbet sırasında eklendi)

Bu bölüm daha önce TODO'ya yazılmadan commit'lenen işleri kayda geçirir (tek kaynak disiplini).

[x] Finnhub entegrasyonu (`82e85e6`): `infrastructure/externalapi/finnhub.go` (`/quote`), `instrument_market='US'` yatırımlar için `fetch_us_stock_prices` cron'u (23:45), Migration 000028 (`instrument_prices.source` → `finnhub`)
[x] Çapraz kur bakiye düzeltmesi (`8fe8b68`, `c7ec515`): ödenen işlemin para birimi hesabın biriminden farklıysa `exchange_rates` USDTRY ile çevrilip kasa bakiyesine yansıtılıyor (`transactions.adjustBalanceWithCrossCurrency`)
[x] "Tümünü Hesapla" asenkron (`7340c4c`): `POST /investments/compute-all` → task id, `GET /investments/compute-all/{taskID}` ile ilerleme sorgusu

---

## Faz 2.6 — Notion Yol Haritası (Financial Tracking App Çalışma Alanı)

Notion'daki 11 aşamalı yol haritası; her aşama ayrı bir commit olarak geliştirildi.

### 22.1. Kritik Bug Düzeltmeleri
[x] `ComputeValue` (US): USDTRY yoksa ham USD fiyatı TRY gibi kaydetme — `ErrExchangeRateUnavailable` (503), `UpsertAutoValue` çağrılmaz; kur kontrolü fiyat API'sinden önce yapılır
[x] US kur kaynağı CollectAPI yerine `exchangerates.Service.Latest` (TCMB) — Net Varlık / Portföy Geçmişi ile aynı kaynak
[x] `compute_instrument_investment_values` cron'u US yatırımları da kapsıyor (USDTRY ile çevirir, kur yoksa atlar); 23:55'te ek çalıştırma
[x] Nakit Senkronizasyonu `transfer` tipi kaydediyor (alış `out`, satış `in`) — gelir/gider raporları kirlenmiyor
[x] `/test-finnhub` sayfası, nav öğesi ve backend endpoint'i kaldırıldı

### 22.2. Async Altyapı Sağlamlaştırma
[x] `ComputeTask.UserID`; durum sorgusu sadece sahibine döner (diğerlerine 404)
[x] `TaskStore` arayüzü: mutex korumalı in-memory store (`Get` kopya döner) — data race yok (`go test -race`)
[x] TTL temizliği: tamamlanan task'lar 30 dk, takılı kalan running task'lar 24 saat sonra silinir
[x] (Opsiyonel) Migration 000030 `background_jobs` + Postgres store — `TASK_STORE=postgres` ile çoklu instance

### 22.3. Deploy Hazırlığı — Güvenlik
[x] CORS `ALLOWED_ORIGINS` env'den (virgülle ayrılmış)
[x] `go-chi/httprate`: genel 300/dk/IP, `/auth/login` + `/auth/register` 10/dk/IP; `TRUST_PROXY_HEADERS`
[x] `APP_ENV=production` iken `COOKIE_SECURE=true` ve `ALLOWED_ORIGINS` zorunlu (API başlamaz); README'de prod kontrol listesi
[x] `.env.example`: `FINNHUB_API_KEY` ve yeni değişkenler dokümante edildi

### 22.4. Deploy Hazırlığı — PWA
[x] `public/manifest.json` (standalone, tr, tema renkleri)
[x] Elle yazılmış `public/sw.js` (statik cache-first, sayfa network-first + `offline.html`; API asla önbelleğe alınmaz), sadece production'da kaydedilir
[x] 192/512, maskable ve apple-touch ikonları

### 22.5. Net Varlık — Genel Borç Yönetimi
[x] Migration 000031 `debts` (name, debt_type loan/personal, balance, currency, lender, due_date)
[x] `debts` modülü + `/api/v1/debts` CRUD; `networth.SumDebtTRY`, snapshot job'ı ve Portföy Geçmişi genel borçları içeriyor
[x] `/borclar` sayfasına "Genel Borçlar" kartı

### 22.6. Dolar Bazlı Görünüm
[x] `CurrencyDisplayProvider` (TRY/USD, localStorage, güncel USDTRY ile ters çevrim; kur yoksa TRY'ye düşer)
[x] Dashboard, Portföy, Net Varlık bileşenleri context'e bağlı; geçmiş snapshot'lar kendi `exchange_rate_used` kuruyla çevriliyor
[x] Header'da `[TRY / USD]` toggle

### 22.7. Finansal Hedefmetre
[x] Migration 000032 `financial_goals` (tracking_mode: manual / net_worth / portfolio / cash)
[x] `goals` modülü + `/api/v1/financial-goals` CRUD, otomatik modlarda canlı ilerleme
[x] Dashboard'da "Finansal Hedefmetre" kartı (progress bar)

### 22.8. Telegram Bot Entegrasyonu
[x] Migration 000033: `notification_settings.telegram_{enabled,bot_token,chat_id}` (token API'de asla dönmez)
[x] `telegram` modülü (Bot API `sendMessage` wrapper'ı) + `POST /settings/notifications/telegram/test`
[x] Worker: 21:05 günlük özet (net varlık + günün değişimi)
[x] Fiyat-eşik alarmları: Migration 000034 `price_alerts`, `/api/v1/price-alerts`, 15 dk'da bir polling job'ı

### 22.9. Pasif Gelir (Temettü) Takipçisi
[x] Migration 000035 `dividends` (finnhub kayıtları investment+ex_date bazında tekil)
[x] ABD: Finnhub `/stock/dividend` ile otomatik (worker 23:50 + `POST /dividends/sync`); tutar = hisse başı × ex-date öncesi adet
[x] TR: Portföy sayfasında manuel giriş formu
[x] Takvimde temettü ödemeleri

### 22.10. Yapay Zeka Portföy Yorumcusu
[x] Migration 000036 `llm_api_keys` (claude/gemini, AES-256-GCM şifreli, `SECRETS_ENCRYPTION_KEY`) + `/api/v1/api-keys/llm`
[x] `aiinsights` modülü: tür dağılımı + Portföy Geçmişi özeti prompt'a beslenir; Claude (resmi Go SDK, `claude-opus-5-5`) veya Gemini
[x] Migration 000037 `ai_insights` + uygulama içi bildirim; worker her ayın 1'i 09:10, `POST /ai-insights/generate` (10 dk throttle)
[x] Portföy sayfasında "AI Portföy Yorumcusu" kartı, Ayarlar'da LLM anahtarları

### 22.11. Kod Kalitesi ve Süreç
[x] Unit testler: net varlık formülü, portföy geçmişi gruplama, çapraz kur + transfer yönü, US değer hesaplama regresyonu, hedef ilerlemesi, temettü senkronizasyonu, Telegram/LLM istemcileri, şifreleme (`cd backend && go test ./...`); frontend kur çevrimi (`cd frontend && npm test`)
[x] Bu dosya Finnhub/async/çapraz kur commit'leriyle güncellendi (§21.8)
[x] `CLAUDE.md`: yeni entegrasyonda `.env.example` güncelleme kuralı
[x] Swagger dokümanı (`make swagger`) yeniden üretildi

### 22.12. Veri sıfırlama aracı
[x] `cmd/resetdb` (`make reset-data`): `users` ve `schema_migrations` dışındaki tüm public tabloları tek `TRUNCATE` ile boşaltır; `--yes` olmadan sadece listeler

## Faz 2.7 — Sadeleştirme ve Eksik Kapatma

### 23.0. Menü / UX sadeleştirme (12 → 5 sayfa)
[x] Menü: Panel, İşlemler, Varlıklarım, Raporlar, Ayarlar; mobilde alt menü
[x] İşlemler: Liste / Takvim / Tekrarlayan sekmeleri
[x] Varlıklarım: Net varlık özeti + Portföy / Nakit (hesaplar Ayarlar'dan taşındı) / Kartlar ve Borçlar sekmeleri
[x] Raporlar: Aylık Özet / Harcamalar / Net Varlık sekmeleri
[x] Ayarlar: Kategoriler / Bildirimler / Entegrasyonlar / Hesap Geçmişi (audit log) sekmeleri
[x] Bildirimler sayfası yerine üst barda çan (okunmamış sayısı, açılır liste, tümünü okundu say)
[x] Sekmeler URL'de (`?tab=`); eski adresler `next.config.mjs`'te yeni sekmelere yönlendiriliyor
[x] Düzeltme: henüz snapshot yokken Net Varlık kartının "No net worth snapshot found" hatası göstermesi

### 23.1. Telegram bot token şifreleme
[x] Migration 000038: `telegram_bot_token` → `telegram_bot_token_encrypted`; eski düz metin token'lar silinip Telegram kapatıldı (yeniden girilmeli)
[x] Token `internal/secrets` (AES-256-GCM) ile şifrelenip saklanıyor; test mesajı ve worker job'ları (günlük özet, fiyat alarmı) çözerek kullanıyor; anahtar yoksa worker bu job'ları kaydetmiyor

### 23.2. Temettüyü kasaya yansıtma
[x] Migration 000039: `dividends.transaction_id` (gelir işlemine bağ, işlem silinirse `SET NULL`)
[x] `POST /dividends/{id}/record-cash` ve manuel girişte opsiyonel `account_id`: "Temettü" gelir kategorisi (yoksa açılır) ile nakit hesaba işlem yazılır; ödeme günü gelmemişse `pending`; USD temettü TRY hesaba kurla çevrilir (işlem servisi); hesap sahipliği doğrulanır
[x] Temettü silinince bağlı gelir işlemi de silinir (bakiye geri döner)
[x] Portföy'deki temettü kartı: formda "Kasaya yansıt" seçimi, satırda "Kasada" rozeti veya "Kasaya yansıt" aksiyonu

### 23.3. Hata düzeltmeleri ve TR/EN dil desteği
[x] Giriş/kayıt: başarılı istekten sonra buton yönlendirme bitene kadar loading durumunda kilitli kalır (çift gönderim engellenir)
[x] `/varliklarim` ve `/ayarlar` 500 hatası: DB'de 000038/000039 migration'ları uygulanmamıştı (`/dividends`, `/settings/notifications`); `make migrate-up` ile giderildi
[x] Frontend i18n altyapısı (`lib/i18n`): tr/en sözlük, `I18nProvider`, dil tercihi localStorage'da (yoksa tarayıcı dili); topbar, kullanıcı menüsü ve giriş ekranında TR/EN anahtarı
[x] API hata mesajları seçili dilde: `fetchClient` backend'in İngilizce mesajlarını `localizeApiError` ile çevirir (5xx ayrıntısı gizlenir, ağ hatası ve JSON olmayan 429 yanıtı ele alınır); `ApiError` `status` ve `rawMessage` taşır
[x] Menü, topbar, kullanıcı menüsü, giriş/kayıt ekranları çevrildi
[ ] Kalan sayfa/bileşen metinlerinin (yöneticiler, raporlar, toast'lar) `t()` ile çevrilmesi

### 23.4. Hata kodları (backend kaynaklı katalog)
[x] `internal/apperr`: `<modül>.<neden>` / `common.<neden>` kodları, status + en/tr metin; modül sentinel'leri `apperr.Define` / `apperr.Required.Field(...)` vb.
[x] Hata yanıtı `error: { code, module, request_id, details }` (SPEC §3.5); `RequestMeta` middleware'i `X-Request-ID` ve modül atar; 500 logları `[modül] req=<id> code=<kod>`
[x] Handler'lar kodlu hata döner; `response.Fail` kodun katalog status'unu kullanır (kayıtta mevcut e-posta artık 500 değil 409 `auth.email_exists`); rate limit 429 da JSON
[x] `make errcodes` → `frontend/lib/i18n/error-codes.ts`; frontend çeviriyi koda göre yapar, `ApiError` `code/module/requestId/details` taşır, konsola `[api:<modül>]` log düşer; 5xx mesajına `(Ref: <request_id>)` eklenir
[x] `cmd/errcodes` testleri: üretilmiş TS dosyası güncel mi, kod biçimi, tr/en yer tutucu eşliği, `.Field()` alanlarının etiketi var mı

### 23.5. Skeleton yükleme durumları
[x] `components/ui/skeletons.tsx`: içerik şeklini taklit eden iskeletler (liste, tablo, grafik, donut, stat kartı, form, takvim, metin, ilerleme listesi, sayfa, uygulama kabuğu); shimmer efekti `prefers-reduced-motion`'a uyar; `role="status"` ile tek "Yükleniyor" duyurusu
[x] Tüm "Yükleniyor…" metinleri ve sekmeli sayfaların Suspense yedekleri iskeletle değişti; oturum doğrulanırken boş ekran yerine uygulama kabuğu iskeleti
[x] `StatCard` `loading` prop'u: Panel ve Aylık Özet kartları yüklenirken yanlış "₺0" göstermiyor; USDTRY kuru yüklenirken "girilmedi" yazmıyor

### 23.6. Portföy sekmesi sadeleştirme
[x] Üstte tek özet şeridi: toplam portföy değeri, son 12 ay temettü (ABD temettülerini çek), türlere göre dağılım çubuğu
[x] Yatırımlar listesi öne alındı; ekleme/düzenleme "Yatırım Ekle" diyaloğunda (satır içi sabit form ve sıkışık düzenleme kalktı); boş durum ilk yatırımı eklemeye yönlendirir
[x] Temettüler ayrı karttan yatırımın açılır paneline taşındı ("Adet ve Değer" / "Temettüler" sekmeleri)
[x] Yatırım Türleri, Ayarlar > Kategoriler'e taşındı; AI Portföy Yorumcusu en alta indi

---

## Faz 3 — Bildirim Gönderimi ve Gelişmiş Harici Erişim

[ ] E-posta bildirim gönderiminin geliştirilmesi:
- `notifications.channel='email'` olan kayıtlar için e-posta servisi entegrasyonu (ör. SMTP/SendGrid), `sent_at` güncellenmesi

[ ] Push bildirim gönderiminin geliştirilmesi:
- `notifications.channel='push'` olan kayıtlar için push servisi entegrasyonu, `sent_at` güncellenmesi

[ ] API anahtarları için rate limiting eklenmesi:
- `api_keys` ile gelen isteklere istek sınırlama middleware'i eklenmesi
- Not: IP bazlı genel limit §22.3'te eklendi; anahtar bazlı limit hâlâ açık

[ ] Harici erişim için ek ihtiyaçların değerlendirilmesi (webhook vb.):
- İhtiyaç netleştikçe ayrı task olarak detaylandırılacak

---

## Faz 4 — Mobil Uygulama (React Native)

[ ] React Native (Expo) proje iskeletinin kurulması:
- Aynı backend/API, aynı Supabase Postgres kullanılacak — sadece yeni istemci (SPEC §6)

[ ] Mobil auth akışının kurulması:
- Aynı JWT + refresh token akışı, refresh token Expo SecureStore'da saklanacak

[ ] Mobil Dashboard ekranının oluşturulması:
- `GET /api/v1/dashboard/summary` üzerinden özet gösterim

[ ] Mobil Gelir/Gider Ekle-Listele ekranının oluşturulması:
- `transactions` endpoint'leri üzerinden liste + yeni kayıt formu

[ ] Mobil Takvim ekranının oluşturulması:
- `GET /api/v1/calendar` üzerinden aylık görünüm

[ ] Mobil Portföy ekranının oluşturulması:
- `investments`/`investment-values` endpoint'leri üzerinden varlık listesi

[ ] Push bildirimlerinin Expo Push Notifications ile Faz 3 altyapısına bağlanması
