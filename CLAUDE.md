# CLAUDE.md

Kişisel finans uygulaması — Next.js (`frontend/`) + Go (`backend/`) + PostgreSQL. Tasarım `docs/SPEC.md`, görev listesi `docs/TODO.md`.

## Kurallar

- **Yeni bir dış entegrasyon (API anahtarı, token, URL, servis) eklendiğinde `backend/.env.example` (ve gerekirse `frontend/.env.example`) aynı commit'te güncellenir.** Her değişken için ne işe yaradığını ve nereden alındığını yazan bir yorum satırı eklenir. Gizli değerler örnekte `change-me` olarak kalır.
- `docs/TODO.md` tek kaynaktır: yeni bir özellik/düzeltme commit'lenirken ilgili madde eklenir veya `[x]` ile işaretlenir.
- Şema değişikliği yalnızca yeni migration ile (`backend/infrastructure/db/migrations/0000NN_*.{up,down}.sql`); mevcut migration'lar düzenlenmez.
- Kullanıcıya ait üçüncü taraf sırlar (bot token, LLM anahtarı) API yanıtlarında asla dönmez; geri çağrılması gerekenler `internal/secrets` ile şifreli saklanır.
- Para birimleri: hesaplamalar TRY bazlıdır; USD çevrimleri her yerde `exchange_rates` (USDTRY) üzerinden yapılır. Kur yoksa tahmin yazılmaz (hata ya da `missing_usd_rate`).
- Commit mesajları ve branch adları `git-conventions` yeteneğine uyar (kısa İngilizce, scope'suz, task kodsuz). Geçmişteki `feat(scope): Türkçe` biçimi artık kullanılmaz; geçmiş desenine bakılmaz.

## Komutlar

```bash
cd backend && go build ./... && go vet ./... && go test ./...   # backend kontrolleri
cd backend && make migrate-up                                   # migration (DATABASE_URL)
cd backend && make swagger                                      # handler annotasyonları değişince
cd frontend && npx tsc --noEmit && npm test && npm run build    # frontend kontrolleri
```
