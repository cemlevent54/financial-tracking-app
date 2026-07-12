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
