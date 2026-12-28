# Backend Makefile (SPEC §3.2)
# DATABASE_URL .env'den okunur; make komutlarına ortamdan geçirilmeli.

.PHONY: run worker migrate-up migrate-down migrate-create seed build swagger reset-data errcodes check-migrations

run:
	go run ./cmd/api

# Swagger UI, API çalışırken /docs üzerinde sunulur. Handler annotasyonları
# değiştikten sonra docs/ altındaki dosyaları yeniden üretmek için çalıştır.
swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

# Hata kodu kataloğunu (internal/apperr + modüllerdeki apperr.Define) frontend'e
# TypeScript olarak aktarır. Kod eklenince/değişince çalıştır; cmd/errcodes testi
# üretilmiş dosya eskiyse düşer.
errcodes:
	go run ./cmd/errcodes

worker:
	go run ./cmd/worker

# Migration'lar embed.FS + golang-migrate ile cmd/migrate binary'sinden çalışır
# (ayrı `migrate` CLI kurulumu gerekmez). DATABASE_URL cmd/migrate tarafından .env'den okunur.
migrate-up:
	go run ./cmd/migrate up

migrate-down:
	go run ./cmd/migrate down

migrate-version:
	go run ./cmd/migrate version

# 000040+ migration'larının veri taşımasını yerel sunucuda geçici bir veritabanıyla
# doğrular (up → down → up). DATABASE_URL localhost olmalı.
check-migrations:
	./scripts/check-migrations.sh

# Yeni migration iskeleti üretmek için golang-migrate CLI gerekir (opsiyonel):
#   migrate create -ext sql -dir infrastructure/db/migrations -seq $(name)
# CLI yoksa .up.sql / .down.sql çiftini elle oluştur.

# users dışındaki tüm tabloların verisini siler (şema ve migration versiyonu kalır).
# Önce kuru çalıştırma için: go run ./cmd/resetdb
reset-data:
	go run ./cmd/resetdb --yes

# Seed (referans veri) — idempotent, manuel tetiklenir (SPEC §3.2).
seed:
	psql "$(DATABASE_URL)" -f infrastructure/db/seeds/0001_default_categories.sql

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	go build -o bin/migrate ./cmd/migrate
