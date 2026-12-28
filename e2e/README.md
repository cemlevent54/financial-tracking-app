# Duman testi

Çalışan uygulamaya karşı Playwright testi: 5 sayfanın her sekmesi (konsol hatası, 4xx/5xx, başlık, iskelet), eski URL yönlendirmeleri ve kart ekstresi + borç eklenince net varlığın düşmesi.

```bash
cd e2e
npm ci
npx playwright install chromium   # tarayıcı yoksa
npm test
```

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E2E_BASE_URL` | `http://localhost:8000` | Web adresi |
| `E2E_API_URL` | `http://localhost:8080` | API adresi (frontend'in `NEXT_PUBLIC_API_URL` değeriyle aynı olmalı) |
| `E2E_EMAIL` / `E2E_PASSWORD` | `demo@example.com` / `demo12345` | Test kullanıcısı |
| `PLAYWRIGHT_CHROMIUM_PATH` | — | Kurulu bir Chromium kullanmak için yolu |

- Kullanıcı yoksa kaydedilir ve temel veri girilir (`api.ts`); varsa verisine dokunulmaz. Hazırlık yarıda kalırsa kullanıcıyı silip yeniden çalıştır.
- Testin eklediği kart ve borç sonunda silinir; bugünün net varlık kaydı yeniden hesaplanır. Gerçek veritabanına karşı çalıştırma.
- Sekme ve yönlendirme beklentileri yalnızca `routes.ts` içindedir.
- Giriş bir kez yapılır (`/auth/login` IP başına 10 istek/dk ile sınırlı), oturum `.auth/` altında saklanır. Genel sınır 300 istek/dk olduğundan testi üst üste çalıştırma 429 verebilir.
