/**
 * Türkçe uygulama turu (test değil): her sayfa ve sekme sırayla gösterilir.
 * `npm run record:tour -- -g tour_panel` yalnızca o sahneyi yeniden kaydeder.
 */
import { expect, test, type Locator, type Page } from "@playwright/test";
import { SENTENCE, TIMING } from "./demo/constants";
import { openPage, Scene, settle } from "./demo/recorder";
import { fill, record, removeRecorded } from "./demo/shared";
import { TOUR_SIZE, UNTIL_NEXT } from "./demo/tour-constants";

test.beforeEach(({ request }) => removeRecorded(request));

const READ = 2000;
const say = (scene: Scene, text: string) => scene.caption(text, UNTIL_NEXT);
const tab = (page: Page, name: string) => page.getByRole("tab", { name });
const text = (page: Page, value: string) => page.getByText(value, { exact: true }).first();

/** İmleci kıpırdatmadan okunacak bir noktaya götürür. */
async function point(scene: Scene, target: Locator, dx = 0.5) {
  const box = (await target.boundingBox())!;
  await scene.moveTo(box.x + box.width * dx, box.y + box.height / 2);
}

/** Kenar çubuğundaki sıradaki sayfaya basar; sahne tıklama halkasıyla biter. */
async function leaveTo(scene: Scene, page: Page, name: string) {
  await point(scene, page.locator("aside").getByRole("link", { name }));
  await page.mouse.down();
  await scene.pause(250);
}

/** Tıklar ve sayaçların ara değerlerini videodan çıkarır. */
async function clickAndSettle(scene: Scene, page: Page, target: Locator) {
  await scene.moveAndClick(target);
  const from = scene.now();
  await scene.pause(150);
  await page.waitForLoadState("networkidle");
  await settle(page);
  scene.cut(from, scene.now());
}

/** İmleç grafiklerin dışında, sağ kenarda başlar. */
const EDGE = { x: TOUR_SIZE.width - 20, y: TOUR_SIZE.height - 90 };
/** Sekme tıklaması görünsün diye kayıt, sayfa sekmelere kaydırılmışken başlar. */
const atTabs = {
  cursor: EDGE,
  prepare: (page: Page) =>
    page.getByRole("tablist").evaluate((el) => window.scrollBy(0, el.getBoundingClientRect().top - 110)),
};

test("tour_login", async ({ browser }) => {
  const { context, page } = await openPage(browser, TOUR_SIZE);
  await page.goto("/login");
  await page.waitForLoadState("networkidle");
  const scene = new Scene(page, "tour-login", TOUR_SIZE);
  await scene.start();
  say(scene, "Kayıt olmadan, örnek verilerle hemen deneyebilirsin");
  await scene.pause(2200);
  await point(scene, page.getByRole("button", { name: "Demo hesabıyla dene" }));
  await scene.pause(TIMING.beforeClick);
  await page.mouse.down();
  await scene.pause(450);
  await scene.stop();
  await context.close();
});

test("tour_panel", async ({ browser }) => {
  await record(browser, "tour-panel", "/dashboard", TOUR_SIZE, async (scene, page) => {
    say(scene, "Panel: paranın genel durumu tek ekranda");
    await scene.pause(READ);
    await clickAndSettle(scene, page, page.getByRole("button", { name: "Bu Yıl", exact: true }));
    say(scene, "Dönemi seç, gelir ve giderin ona göre hesaplansın");
    await scene.pause(READ + 300);
    say(scene, "Yapay zekâ, birikimini kısaca yorumlar");
    await point(scene, page.getByText(/^Örnek yorum/), 0.9);
    await scene.pause(READ);

    await scene.scrollTo(page.getByText("Net Varlık Trendi").first(), 0.12);
    say(scene, "Birikiminin ay ay nasıl değiştiğini gör");
    await point(scene, page.locator("main .recharts-surface").first(), 0.55);
    await scene.pause(900);
    await point(scene, page.locator("main .recharts-surface").first(), 0.82);
    await scene.pause(900);
    say(scene, "Paran en çok nereye gidiyor, bir bakışta");
    await point(scene, page.getByText("Market", { exact: true }).last(), 1.3);
    await scene.pause(READ);

    await scene.scrollTo(text(page, "Finansal Hedefmetre"), 0.12);
    say(scene, "Hedeflerine ne kadar yaklaştığını takip et");
    await point(scene, text(page, "Yaz tatili"));
    await scene.pause(READ);
    say(scene, "Yaklaşan ödemeleri kaçırma");
    await point(scene, text(page, "Bonus Kart"), 1.5);
    await scene.pause(1600);
    await leaveTo(scene, page, "İşlemler");
  });
});

test("tour_list", async ({ browser }) => {
  await record(browser, "tour-list", "/islemler", TOUR_SIZE, async (scene, page) => {
    say(scene, "Harcamanı cümleyle yaz, form kendiliğinden dolsun");
    await scene.pause(900);
    const dialog = await fill(scene, page, SENTENCE, true);
    await expect(dialog.getByLabel("Tutar")).toHaveValue("450");
    await expect(dialog.getByLabel("Kategori").locator("option:checked")).toHaveText("Market");
    say(scene, "Kontrol edip onayla; sen kaydetmeden eklenmez");
    await scene.pause(2600);
    await scene.moveAndClick(dialog.getByRole("button", { name: "Kaydet" }));
    await expect(dialog).toBeHidden();
    await scene.pause(1200);

    say(scene, "Listeyi türe, kategoriye ya da tarihe göre süz");
    const category = page.locator("select").filter({ has: page.locator("option", { hasText: "Tüm kategoriler" }) });
    await point(scene, category);
    await scene.pause(TIMING.beforeClick);
    await category.selectOption({ label: "Market" });
    await page.waitForLoadState("networkidle");
    await scene.pause(700);
    await scene.scrollTo(category, 0.15);
    await scene.moveTo(TOUR_SIZE.width - 30, TOUR_SIZE.height - 80);
    await scene.pause(READ);
  });
});

test("tour_calendar", async ({ browser }) => {
  await record(browser, "tour-calendar", "/islemler", TOUR_SIZE, async (scene, page) => {
    say(scene, "Takvimde hangi gün ne harcadığını gör");
    await scene.moveAndClick(tab(page, "Takvim"));
    await page.waitForLoadState("networkidle");
    await scene.pause(1300);
    await scene.moveAndClick(page.locator("main button").filter({ hasText: /^6$/ }));
    await page.waitForLoadState("networkidle");
    await scene.pause(300);
    await scene.scrollTo(text(page, "Aralık 2026"), 0.12);
    await scene.pause(READ);

    await scene.scrollTo("top");
    await scene.moveAndClick(tab(page, "Tekrarlayan"));
    await page.waitForLoadState("networkidle");
    say(scene, "Maaş, kira, abonelik: bir kez tanımla, kendisi eklensin");
    await point(scene, text(page, "Kira"), 3);
    await scene.pause(2400);
    await scene.moveAndClick(page.getByRole("button", { name: "Tekrarlayan Kural Ekle" }));
    const dialog = page.getByRole("dialog");
    await expect(dialog).toBeVisible();
    say(scene, "Yeni bir düzenli ödeme eklemek birkaç saniye");
    await scene.pause(READ);
    await page.keyboard.press("Escape");
    await expect(dialog).toBeHidden();
    await leaveTo(scene, page, "Varlıklarım");
  });
});

test("tour_cash", async ({ browser }) => {
  await record(browser, "tour-cash", "/varliklarim", TOUR_SIZE, async (scene, page) => {
    say(scene, "Nakit, yatırım ve borç: gerçekte neyin var, hepsi burada");
    await point(scene, page.locator("main .recharts-surface").first(), 0.7);
    await scene.pause(2200);
    await scene.scrollTo(page.getByRole("tablist"), 0.15);
    await scene.moveAndClick(tab(page, "Nakit"));
    await page.waitForLoadState("networkidle");
    say(scene, "Banka hesaplarını ve bakiyelerini güncel tut");
    await scene.scrollTo(text(page, "Hesaplar"), 0.14);
    await scene.moveAndClick(page.getByRole("button", { name: "Bakiyeler" }).last());
    await page.waitForLoadState("networkidle");
    await scene.pause(400);
    await scene.scrollTo(text(page, "Vadesiz Hesap"), 0.3);
    await scene.pause(READ);
  });
});

test("tour_portfolio", async ({ browser }) => {
  await record(browser, "tour-portfolio", "/varliklarim?tab=nakit", TOUR_SIZE, async (scene, page) => {
    say(scene, "Yatırımlarının toplam değeri ve dağılımı");
    await scene.moveAndClick(tab(page, "Portföy"));
    await page.waitForLoadState("networkidle");
    await scene.scrollTo(text(page, "Toplam Portföy Değeri"), 0.12);
    await scene.pause(1800);
    say(scene, "Dolar karşılığını tek tıkla gör");
    await scene.moveAndClick(page.getByRole("radio", { name: "USD" }));
    await scene.pause(1800);
    await scene.moveAndClick(page.getByRole("radio", { name: "TRY" }));
    await scene.pause(500);

    const holding = page.getByText("Vanguard S&P 500 ETF").first();
    await scene.moveAndClick(holding);
    await page.waitForLoadState("networkidle");
    await scene.scrollTo(holding, 0.14);
    say(scene, "Her yatırımın adedini, değerini ve geçmişini izle");
    await scene.moveTo(TOUR_SIZE.width - 30, TOUR_SIZE.height - 80);
    await scene.pause(READ);
    await scene.moveAndClick(page.getByRole("tab", { name: /^Temettüler/ }));
    say(scene, "Aldığın temettüleri de kaydet");
    await scene.pause(READ);

    await scene.scrollTo(text(page, "Portföy Geçmişi"), 0.12);
    say(scene, "Yatırımların zaman içinde nasıl gitmiş, gör");
    await point(scene, page.locator("main .recharts-surface").last(), 0.6);
    await scene.pause(READ);
    await scene.scrollTo(text(page, "Fiyat Alarmları"), 0.25);
    say(scene, "Fiyat alarmı kur, istediğin seviyeyi kaçırma");
    await point(scene, page.getByText("THYAO", { exact: true }).last(), 3);
    await scene.pause(1600);
  }, atTabs);
});

test("tour_debts", async ({ browser }) => {
  await record(browser, "tour-debts", "/varliklarim?tab=portfoy", TOUR_SIZE, async (scene, page) => {
    say(scene, "Kredi kartı ekstrelerin ve ödeme durumları bir arada");
    await scene.moveAndClick(tab(page, "Kartlar ve Borçlar"));
    await page.waitForLoadState("networkidle");
    await scene.scrollTo(text(page, "Kredi Kartları"), 0.14);
    await scene.moveAndClick(page.getByRole("button", { name: "Ekstreler" }).first());
    await page.waitForLoadState("networkidle");
    await scene.pause(400);
    await scene.scrollTo(text(page, "Axess Kart"), 0.14);
    await scene.moveTo(TOUR_SIZE.width - 30, TOUR_SIZE.height - 80);
    await scene.pause(2400);
    await scene.scrollTo(text(page, "Genel Borçlar"), 0.14);
    say(scene, "Kredilerini ve kişisel borçlarını da takip et");
    await point(scene, text(page, "İhtiyaç Kredisi"), 2);
    await scene.pause(READ);
    await leaveTo(scene, page, "Raporlar");
  }, atTabs);
});

test("tour_expenses", async ({ browser }) => {
  await record(browser, "tour-expenses", "/raporlar", TOUR_SIZE, async (scene, page) => {
    say(scene, "Harcamanı ay ay ya da hafta hafta karşılaştır");
    await scene.moveAndClick(tab(page, "Harcamalar"));
    await page.waitForLoadState("networkidle");
    await scene.pause(1500);
    await scene.moveAndClick(page.getByRole("button", { name: "Haftalık" }));
    await page.waitForLoadState("networkidle");
    await scene.pause(600);
    await point(scene, page.locator("main .recharts-surface").first(), 0.7);
    await scene.pause(1300);
    await scene.scrollTo(text(page, "Kategori Kırılımı"), 0.14);
    say(scene, "Hangi kategoriye ne kadar gitmiş, tek tabloda");
    await point(scene, text(page, "Market"), 4);
    await scene.pause(READ);
  }, { cursor: EDGE });
});

test("tour_monthly", async ({ browser }) => {
  await record(browser, "tour-monthly", "/raporlar?tab=harcamalar", TOUR_SIZE, async (scene, page) => {
    say(scene, "Her ayın geliri, gideri ve elinde kalanı");
    await clickAndSettle(scene, page, tab(page, "Aylık Özet"));
    await point(scene, page.locator("main .recharts-surface").last(), 0.75);
    await scene.pause(READ);
    say(scene, "Geçmiş aylara dönüp karşılaştırabilirsin");
    await clickAndSettle(scene, page, page.locator("main button").filter({ has: page.locator(".lucide-chevron-left") }));
    await scene.pause(READ);
    await scene.scrollTo(text(page, "Gelir Kaynakları"), 0.4);
    await scene.pause(1500);
    await leaveTo(scene, page, "Ayarlar");
  }, { cursor: EDGE });
});

test("tour_settings", async ({ browser }) => {
  await record(browser, "tour-settings", "/ayarlar", TOUR_SIZE, async (scene, page) => {
    say(scene, "Gelir ve gider kategorilerini kendine göre düzenle");
    await point(scene, text(page, "Faturalar"), 3);
    await scene.pause(READ);
    await scene.scrollTo(text(page, "Yatırım Türleri"), 0.14);
    say(scene, "Yatırım türlerini de sen belirlersin");
    await scene.pause(READ);
    await scene.scrollTo("top");
    await scene.moveAndClick(tab(page, "Bağlantılar"));
    await page.waitForLoadState("networkidle");
    say(scene, "Ödeme hatırlatmalarını ve bildirimleri buradan ayarla");
    await point(scene, page.getByText("Kaç gün önceden hatırlat"), 1.2);
    await scene.pause(2600);
    // Anahtar listesi (son 4 karakter) kadraja girmez: yalnızca hatırlatma bölümü gösterilir.
    await expect(page.getByRole("listitem").getByText("Gemini (Google)")).not.toBeInViewport();
  });
});

test("tour_topbar", async ({ browser }) => {
  await record(browser, "tour-topbar", "/ayarlar", TOUR_SIZE, async (scene, page) => {
    const header = page.locator("header");
    const bell = header.getByRole("button", { name: "Bildirimler" });
    // Yakınlaştırma yok (sol kenarda yazılar kesiliyordu): anlatılan düğmenin çevresine kutu çizilir.
    say(scene, "Hatırlatmaların üstteki zilde toplanır");
    await point(scene, bell);
    await scene.highlight(bell);
    await scene.pause(READ);
    say(scene, "Dil, para birimi ve görünüm de hep elinin altında");
    const controls = [
      header.getByRole("radiogroup").first(),
      header.getByRole("radio", { name: "USD" }).locator(".."),
      header.locator("button:has(.lucide-moon)"),
    ];
    for (const control of controls) {
      await point(scene, control);
      await scene.highlight(control);
      await scene.pause(800);
    }
    await scene.pause(900);
  });
});
