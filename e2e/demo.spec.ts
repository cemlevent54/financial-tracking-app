/**
 * Demo videosu senaryosu (test değil): her `scene_*` bağımsızdır ve `demo/.work/` altına kare yazar.
 * `npm run record -- -g scene_hero` yalnızca o sahneyi yeniden kaydedip montajı yeniler.
 */
import { expect, test } from "@playwright/test";
import { DESKTOP, MOBILE, SENTENCE, TIMING, VAGUE_SENTENCE, ZOOM } from "./demo/constants";
import { settle } from "./demo/recorder";
import { fill, record, removeRecorded } from "./demo/shared";

test.beforeEach(({ request }) => removeRecorded(request));

test("scene_hero", async ({ browser }) => {
  await record(browser, "hero", "/islemler", DESKTOP, async (scene, page) => {
    scene.caption("Just type it, in Turkish");
    await scene.pause(TIMING.afterAction);
    const dialog = await fill(scene, page, SENTENCE, true);
    await expect(dialog.getByLabel("Tutar")).toHaveValue("450");
    await expect(dialog.getByLabel("Kategori").locator("option:checked")).toHaveText("Market");
    await scene.pause(500);
    scene.mark("filled");
    scene.caption("Amount, date, category: done", 2500);
    await scene.pause(3400);

    const save = dialog.getByRole("button", { name: "Kaydet" });
    scene.caption("Nothing saves until you confirm", 2400);
    await scene.moveAndClick(save);
    await expect(dialog).toBeHidden();
    const row = page.getByText("migros", { exact: true }).locator("xpath=ancestor::*[.//button][1]");
    await expect(row).toBeVisible();
    await scene.pause(500);
    await scene.scrollTo(row, 0.5);
    await scene.highlight(row);
    await scene.moveTo(DESKTOP.width - 40, DESKTOP.height - 120);
    scene.caption("Saved to your history", 2300);
    await scene.pause(2600);
  });
});

test("scene_unsure", async ({ browser }) => {
  await record(browser, "unsure", "/islemler", DESKTOP, async (scene, page) => {
    scene.caption("And when it's vague?", 2200);
    await scene.pause(500);
    const dialog = await fill(scene, page, VAGUE_SENTENCE, false);
    await expect(dialog.getByLabel("Tutar")).toHaveValue("");
    await scene.moveTo(DESKTOP.width - 250, DESKTOP.height / 2);
    await scene.pause(500);
    // Diyaloğun ortasına: sol alttaki ekran yazısı formun üstüne gelmez.
    await scene.zoom(dialog, ZOOM, -60);
    scene.caption("It asks instead of guessing", 2800);
    await scene.pause(3400);
    await scene.unzoom();
    await scene.pause(300);
  });
});

test("scene_panel", async ({ browser }) => {
  await record(browser, "panel", "/dashboard", DESKTOP, async (scene, page) => {
    scene.caption("Net worth at a glance");
    await scene.pause(2500);
    const trend = page.getByText("Net Varlık Trendi").first();
    await scene.scrollTo(trend, 0.12);
    scene.caption("See where money goes");
    await scene.pause(500);
    const chart = (await page.locator("main .recharts-surface").first().boundingBox())!;
    await scene.moveTo(chart.x + chart.width * 0.45, chart.y + chart.height * 0.5);
    await scene.pause(700);
    await scene.moveTo(chart.x + chart.width * 0.8, chart.y + chart.height * 0.5);
    await scene.pause(900);
    const slice = page.getByText("Market", { exact: true }).last();
    const box = (await slice.boundingBox())!;
    await scene.moveTo(box.x + box.width + 10, box.y + box.height / 2);
    await scene.pause(1300);
    await scene.scrollTo(page.getByText("Finansal Hedefmetre"), 0.12);
    scene.caption("Goals track themselves");
    await scene.moveTo(DESKTOP.width - 30, DESKTOP.height - 100);
    await scene.pause(2900);
  });
});

test("scene_portfolio", async ({ browser }) => {
  await record(browser, "portfolio", "/varliklarim", DESKTOP, async (scene, page) => {
    scene.caption("Cash, investments, debts: together");
    await scene.pause(2300);
    // Kur, portföy bölümünde değiştirilir: üstteki sayaçlar USD'ye geçerken ara değerler gösteriyor.
    await scene.scrollTo(page.getByText("Toplam Portföy Değeri"), 0.12);
    await scene.moveAndClick(page.getByRole("radio", { name: "USD" }));
    scene.caption("Currency exposure in one click");
    await scene.pause(2400);
    await scene.moveAndClick(page.getByText("Vanguard S&P 500 ETF").first());
    await page.waitForLoadState("networkidle");
    await scene.pause(400);
    await scene.scrollTo(page.getByText("Vanguard S&P 500 ETF").first(), 0.15);
    scene.caption("Every holding, with history");
    await scene.moveTo(DESKTOP.width - 30, DESKTOP.height - 100);
    await scene.pause(3200);
  });
});

/** README GIF'i: Panel → Varlıklarım (TRY/USD) → Panel; başladığı karede biter. */
test("scene_gif_dashboard", async ({ browser }) => {
  await record(browser, "gif-dashboard", "/dashboard", DESKTOP, async (scene, page) => {
    const nav = (name: string) => page.locator("aside").getByRole("link", { name });
    await scene.pause(200);
    await scene.moveAndClick(nav("Varlıklarım"));
    const total = page.getByText("Toplam Portföy Değeri");
    await expect(total).toBeVisible();
    await scene.pause(600);
    await scene.scrollTo(total, 0.12);
    await scene.moveAndClick(page.getByRole("radio", { name: "USD" }));
    await scene.pause(1200);
    await scene.moveAndClick(page.getByRole("radio", { name: "TRY" }));
    await scene.pause(400);
    await scene.moveAndClick(nav("Panel"));
    await scene.moveTo(DESKTOP.width * 0.82, DESKTOP.height * 0.7);
    await scene.pause(1200);
    // Sayaçların yaklaşık 8 sn süren son küsurat animasyonu GIF'e girmez.
    const counting = scene.now();
    await settle(page);
    scene.cut(counting, scene.now());
    await scene.pause(600);
  });
});

/** README GIF'i (mobil): cümle → dolu form → Kaydet → boş giriş kutusu. */
test("scene_gif_quick_add", async ({ browser }) => {
  await record(browser, "gif-quick-add", "/dashboard", MOBILE, async (scene, page) => {
    const dialog = await fill(scene, page, SENTENCE, false);
    await expect(dialog.getByLabel("Tutar")).toHaveValue("450");
    await scene.pause(900);
    await scene.moveAndClick(dialog.getByRole("button", { name: "Kaydet" }));
    await expect(dialog).toBeHidden();
    // İmleç başladığı yere döner; bildirim kapanana kadarki bekleme kesilir, döngü boş ekranla biter.
    await scene.moveTo(MOBILE.width * 0.82, MOBILE.height * 0.7);
    await scene.pause(900);
    const toast = scene.now();
    await expect(page.getByText("İşlem eklendi")).toBeHidden();
    scene.cut(toast, scene.now());
    await scene.pause(500);
  });
});
