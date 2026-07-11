# Backend Makefile (SPEC §3.2.5)
# DATABASE_URL .env'den okunur; make komutlarına ortamdan geçirilmeli.

.PHONY: run worker migrate-up migrate-down migrate-create seed build

run:
	go run ./cmd/api

worker:
	go run ./cmd/worker

# Migration'lar direct connection (DATABASE_URL) ile çalışır — pooler ile değil.
migrate-up:
	migrate -path infrastructure/db/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path infrastructure/db/migrations -database "$(DATABASE_URL)" down 1

migrate-create:
	migrate create -ext sql -dir infrastructure/db/migrations -seq $(name)

# Seed (referans veri) — idempotent, manuel tetiklenir (SPEC §3.2.6).
seed:
	psql "$(DATABASE_URL)" -f infrastructure/db/seeds/0001_default_categories.sql

build:
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	go build -o bin/migrate ./cmd/migrate
