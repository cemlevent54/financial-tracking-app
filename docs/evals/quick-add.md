# Cümleyle işlem ekleme: eval

30 Türkçe cümle (`backend/internal/modules/quickadd/testdata/eval.jsonl`) gerçek modelle, üretimdeki prompt ve sunucu doğrulamasıyla çalıştırıldı. "Bugün" 18 Mart 2026 Çarşamba'ya sabittir. Bir alan, beklenen değerle birebir aynıysa doğru sayılır; `missing` listesi de birebir karşılaştırılır. Not alanı puanlanmaz.

| | Önce | Sonra |
|---|---|---|
| Tüm alanları doğru cümle | 29/30 | 30/30 |
| Cümle başına çıktı token'ı | 122 | 90 |
| 1.000 cümle maliyeti (tahmini) | 0,49 USD | 0,45 USD |

## Prompt'ta ne değişti
İlk turdaki tek hata, yönü belirsiz bir transferdi: "yatırım hesabı transferi 5000 tl" cümlesinde model yönü `out` varsaydı. İki değişiklik yapıldı:

- Transfer yönü fiile bağlandı (almak/göndermek `out`, satmak/çekmek `in`); yönü gösteren bir fiil yoksa `null` ve `missing` isteniyor.
- JSON tek satırda isteniyor; çıktı token'ı azaldı.

## Sonucu okurken
- Set küçük ve prompt'la aynı elden çıktı; 1 cümlelik fark istatistiksel bir iyileşme kanıtı değildir. İyileştirme, hatayı gösteren cümlenin kendisinde ölçüldü.
- Kategori ve hesaplar demo verisine benzer ama aynı değildir: evalde USD hesabının adı "Dolar Hesabı", tek transfer kategorisi "Yatırım"dır. Demodaki ek transfer kategorileri ölçülmedi.
- Sağlayıcı her turda bazı çağrılara 20 sn içinde yanıt vermedi (4 ve 7 kez). Bunlar model hatası sayılmadı ve yinelendi; uygulamada kullanıcı bu durumda `quickadd.provider_error` görür.
- İkinci tur, art arda zaman aşımları yüzünden 18. cümleden sonra durdu ve aynı prompt'la kaldığı yerden tamamlandı.
- Claude ile çalıştırılmadı.

## Yeniden çalıştırma
`backend/` içinde (ücretli; seçenekler `eval_test.go` başındadır):

```bash
EVAL_GEMINI_API_KEY=... EVAL_REPORT=../../../../docs/evals/quick-add.md \
  go test -tags eval -run TestEval -v -count=1 -timeout 30m ./internal/modules/quickadd
```

## Sonuçlar

<!-- eval:Önce -->
### Önce

Model `gemini-3.1-flash-lite` · 2026-12-28 · 30 cümle

| Alan | Doğru | Oran |
|---|---|---|
| `unparseable` | 30/30 | %100 |
| `type` | 28/28 | %100 |
| `transfer_direction` | 27/28 | %96 |
| `amount` | 28/28 | %100 |
| `currency` | 28/28 | %100 |
| `transaction_date` | 28/28 | %100 |
| `category` | 28/28 | %100 |
| `account` | 28/28 | %100 |
| `status` | 28/28 | %100 |
| `missing` | 27/28 | %96 |
| **Tüm alanları doğru cümle** | **29/30** | **%97** |

- Gecikme: ortalama 2722 ms, ortanca 963 ms, en yüksek 10986 ms
- Zaman aşımı ya da kota nedeniyle yinelenen çağrı: 4 (gecikmeye dahil değil)
- Token: 36370 girdi + 3665 çıktı (cümle başına 1212 + 122)
- Tahmini maliyet: 0.01459 USD (1.000 cümle için 0.49 USD)

Yanlışlar:

- "yatırım hesabı transferi 5000 tl" → transfer_direction: beklenen `null`, gelen `"out"`; missing: beklenen `["transfer_direction"]`, gelen `[]`
<!-- /eval:Önce -->

<!-- eval:Sonra -->
### Sonra

Model `gemini-3.1-flash-lite` · 2026-12-28 · 30 cümle

| Alan | Doğru | Oran |
|---|---|---|
| `unparseable` | 30/30 | %100 |
| `type` | 28/28 | %100 |
| `transfer_direction` | 28/28 | %100 |
| `amount` | 28/28 | %100 |
| `currency` | 28/28 | %100 |
| `transaction_date` | 28/28 | %100 |
| `category` | 28/28 | %100 |
| `account` | 28/28 | %100 |
| `status` | 28/28 | %100 |
| `missing` | 28/28 | %100 |
| **Tüm alanları doğru cümle** | **30/30** | **%100** |

- Gecikme: ortalama 1477 ms, ortanca 743 ms, en yüksek 16725 ms
- Zaman aşımı ya da kota nedeniyle yinelenen çağrı: 7 (gecikmeye dahil değil)
- Token: 37480 girdi + 2712 çıktı (cümle başına 1249 + 90)
- Tahmini maliyet: 0.01344 USD (1.000 cümle için 0.45 USD)
<!-- /eval:Sonra -->
