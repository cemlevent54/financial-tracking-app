# Uçtan uca testler ve demo kaydı

## Duman testi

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

## Demo kaydı

`docs/media/` altındaki `demo.mp4`, `quick-add.gif`, `dashboard.gif` ve `poster.png` tek komutla üretilir. Gereken: ffmpeg, `npx playwright install chromium` ve gerçek bir LLM anahtarıyla açılmış demo.

```bash
# depo kökünde: verisi sıfırlanmış demo (anahtar yalnızca seed sırasında okunur; --reset bunun için)
export DEMO_GEMINI_API_KEY=...      # ya da DEMO_CLAUDE_API_KEY
docker compose up -d --build --wait
docker compose run --rm seed --reset

cd e2e && npm ci && npm run record
```

- `npm run record -- -g scene_hero` yalnızca o sahneyi yeniden kaydeder ve montajı yeniler (diğer sahnelerin kareleri `demo/.work/` altında durmalı). Sahneler: `scene_hero`, `scene_unsure`, `scene_panel`, `scene_portfolio`, `scene_gif_dashboard`, `scene_gif_quick_add`.
- Senaryo `demo.spec.ts`, süre/boyut/metin sabitleri `demo/constants.ts`, ffmpeg montajı `demo/build.mts`. Varsayılan `npm test` kaydı çalıştırmaz.
- Adres ve tarayıcı için üstteki `E2E_*` ve `PLAYWRIGHT_CHROMIUM_PATH` değişkenleri geçerlidir.
- Bir tam kayıt modele 3 istek atar. İstek 20 sn'de zaman aşımına uğrarsa sahne bir kez kendiliğinden yeniden kaydedilir. Kaydın eklediği "migros 450" işlemi her sahneden önce silinir.
- Montaj süre (60-90 sn), codec ve boyut sınırlarını (MP4 < 10 MB, GIF < 4 MB, toplam < 15 MB) denetler; aşılırsa hata verir.
- **Videoda kesilenler:** Model yanıtı 3 sn'yi aşarsa fazlası kesilir ve konsola yazılır (depodaki kayıtta yanıtlar 3 sn'nin altındaydı, kesilmedi). GIF'lerde ayrıca iki bekleme kesilir: Panel sayaçlarının son küsurat animasyonu (`dashboard.gif`) ve "İşlem eklendi" bildiriminin kapanması (`quick-add.gif`).
- Senaryo geliştirirken model yerine kayıtlı yanıt oynatılabilir: `DEMO_REPLAY_DIR=<sentence.json ve vague.json içeren dizin>`. Bu modda çıktılar `demo/.work/draft/` altına yazılır; depodaki medya gerçek model yanıtıyla kaydedilmelidir.

## Türkçe uygulama turu

`docs/media/tour-tr.mp4` ve `tour-tr-poster.png`: son kullanıcı için her sayfa ve sekmeyi sırayla gösteren, Türkçe açıklamalı tur. Kurulum demo kaydıyla aynıdır.

```bash
npm run record:tour                  # tamamı (modele 1 istek)
npm run record:tour -- -g tour_panel # tek sahne
```

- Senaryo `tour.spec.ts`, metinler ve süre sınırı `demo/tour-constants.ts` + `tour.spec.ts`, montaj `demo/tour-build.mts` (90-150 sn, MP4 < 10 MB, `docs/media` toplamı < 15 MB).
- Uygulama 1280x736 kaydedilir; açıklamalar alttaki 64 px şeritte durur, arayüzü kapatmaz.
- Sayaçların ara değerleri videodan kesilir (dönem, sekme ya da ay değiştirilince). Model yanıtı 3 sn'yi aşarsa fazlası kesilir.
- Bağlantılar sekmesinde yalnızca bildirim ayarları gösterilir; anahtar listesi kadraja girmez (senaryo bunu denetler). Boş olan bildirim listesi ve API anahtarı / son kullanım bölümleri gösterilmez.
