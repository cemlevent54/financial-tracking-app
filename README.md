# financial-tracking-app

Kişisel finans yönetim uygulaması — Next.js frontend + Go backend + PostgreSQL (Supabase).
Tasarım: [docs/SPEC.md](docs/SPEC.md), görev listesi: [docs/TODO.md](docs/TODO.md).

Monorepo: `frontend/` ve `backend/` bağımsız derlenir/deploy edilir, ortak repoda yönetilir (SPEC §8).

## Gereksinimler
- Go 1.22+
- Node.js 20+ / npm
- (Faz 1 DB) Supabase Postgres + [golang-migrate](https://github.com/golang-migrate/migrate) CLI

## Backend (port 8080)
```bash
cd backend
cp .env.example .env      # DATABASE_URL, DATABASE_POOL_URL, JWT_SECRET doldur
go run ./cmd/api          # veya: make run
```
Sağlık kontrolü: http://localhost:8080/healthz

### Migration (DB kurulunca)
```bash
cd backend
make migrate-up            # direct connection (DATABASE_URL) ile çalışır
go run ./cmd/migrate up    # make'siz eşdeğeri
make migrate-create name=create_users_table
make seed                 # referans veri (idempotent)
```

### Prod deploy kontrol listesi (güvenlik)
- `APP_ENV=production` — API açılışta aşağıdakileri doğrular, eksikse başlamaz.
- `COOKIE_SECURE=true` — refresh token cookie'si yalnızca https üzerinden gönderilir.
- `ALLOWED_ORIGINS=https://<frontend-domain>` — CORS izinli origin'ler (virgülle ayrılmış).
- `TRUST_PROXY_HEADERS=true` — yalnızca API güvenilir bir reverse proxy arkasındaysa (rate limit gerçek istemci IP'sini kullanır).
- Rate limit: tüm `/api/v1` için IP başına 300 istek/dk, `/auth/login` ve `/auth/register` için 10 istek/dk.
- Tüm dış API anahtarları (`COLLECTAPI_KEY`, `FONOLOJI_API_KEY`, `FINNHUB_API_KEY`) `.env.example`'da dokümante edilmiştir.

## Frontend (port 8000)
```bash
cd frontend
cp .env.example .env.local # NEXT_PUBLIC_API_URL
npm install
npm run dev
```
Arayüz: http://localhost:8000

## Klasör yapısı
```
frontend/   Next.js (App Router) + Tailwind + Recharts
backend/    Go — cmd/{api,worker,migrate}, internal/, infrastructure/
docs/       SPEC.md, TODO.md
```
