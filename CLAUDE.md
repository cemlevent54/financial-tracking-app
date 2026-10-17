# CLAUDE.md

Kişisel finans uygulaması — Next.js (`frontend/`) + Go (`backend/`) + PostgreSQL. Tasarım ve güncel durum `docs/SPEC.md` (açık işler §10).

## Kurallar

- **Yeni bir dış entegrasyon (API anahtarı, token, URL, servis) eklendiğinde `backend/.env.example` (ve gerekirse `frontend/.env.example`) aynı commit'te güncellenir.** Her değişken için ne işe yaradığını ve nereden alındığını yazan bir yorum satırı eklenir. Gizli değerler örnekte `change-me` olarak kalır.
- `docs/SPEC.md` tek kaynaktır: yeni bir özellik/düzeltme commit'lenirken ilgili bölüm (şema, API, worker, iş kuralı) aynı commit'te güncellenir; tamamlanan açık iş §10'dan çıkarılır, yenisi oraya eklenir.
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
