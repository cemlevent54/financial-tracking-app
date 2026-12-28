/**
 * Demo videosu senaryosu (test değil): her `scene_*` bağımsızdır ve `demo/.work/` altına kare yazar.
 * `npm run record -- -g scene_hero` yalnızca o sahneyi yeniden kaydedip montajı yeniler.
 */
import { readFileSync } from "node:fs";
import { expect, test, type Browser, type Page } from "@playwright/test";
import { callApi } from "./api";
import { API_URL, EMAIL, PASSWORD, WEB_URL } from "./env";
import { DESKTOP, MOBILE, SENTENCE, TIMING, VAGUE_SENTENCE, ZOOM } from "./demo/constants";
import { openPage, Scene, settle } from "./demo/recorder";

/** Demo hesabıyla giriş yapar, kaydı `path` sayfası yüklenip durulunca başlatır. */
async function record(
  browser: Browser,
  name: string,
  path: string,
  size: typeof DESKTOP,
  play: (scene: Scene, page: Page) => Promise<void>,
) {
  const { context, page, problems } = await openPage(browser, size);
  await replayParse(page);
  await page.goto("/login");
  await page.getByRole("button", { name: "Demo hesabıyla dene" }).click();
  await page.waitForURL(/\/dashboard$/);
  await page.goto(path);
  await page.waitForLoadState("networkidle");
  await settle(page);

  const scene = new Scene(page, name, size);
  await scene.start();
  await play(scene, page);
  await scene.stop();
  expect(problems, "API hataları").toEqual([]);
  await context.close();
}

/** Yalnızca senaryo geliştirirken: kayıtlı yanıtı oynatır. Montaj bu modda docs/media'ya yazmaz. */
async function replayParse(page: Page) {
  const dir = process.env.DEMO_REPLAY_DIR;
  if (!dir) return;
  await page.route(`${API_URL}/api/v1/transactions/parse`, async (route) => {
    if (route.request().method() !== "POST") return route.continue();
    const vague = route.request().postData()?.includes(VAGUE_SENTENCE);
    await new Promise((done) => setTimeout(done, 900));
    await route.fulfill({
      headers: { "access-control-allow-origin": WEB_URL, "access-control-allow-credentials": "true" },
      contentType: "application/json",
      body: readFileSync(`${dir}/${vague ? "vague" : "sentence"}.json`, "utf8"),
    });
  });
}

/** Önceki kayıtların eklediği işlemleri siler; sahne her seferinde aynı listeyle başlar. */
test.beforeEach(async ({ request }) => {
  const { access_token: token } = await callApi(request, "POST", "/auth/login", undefined, {
    email: EMAIL,
    password: PASSWORD,
  });
  const day = new Intl.DateTimeFormat("en-CA", { timeZone: "Europe/Istanbul" }).format(Date.now() - 86_400_000);
  const rows = await callApi<any>(request, "GET", `/transactions?from=${day}&to=${day}&limit=100`, token);
  for (const row of Array.isArray(rows) ? rows : rows.items) {
    // Seed'deki notlar büyük harfle ve küsuratlı; bu koşul yalnızca kayıtta eklenen satırı bulur.
    if (Number(row.amount) === 450 && /^migros$/i.test(row.note ?? "")) {
      await callApi(request, "DELETE", `/transactions/${row.id}`, token);
    }
  }
});

/** Cümleyi yazıp "Doldur"a basar; dolu diyaloğu döndürür. Uzun model beklemesini keser. */
async function fill(scene: Scene, page: Page, sentence: string, zoom: boolean) {
  const input = page.getByRole("textbox", { name: /cümle/i });
  // Giriş kutusu ve "Doldur" birlikte kadrajda kalsın diye formun tamamına.
  if (zoom) await scene.zoom(page.locator("form").filter({ has: input }), ZOOM);
  await scene.moveAndClick(input);
  await scene.typeHuman(input, sentence);
  await scene.pause(TIMING.afterAction);
  const response = page.waitForResponse(
    (r) => r.url().endsWith("/transactions/parse") && r.request().method() === "POST",
  );
  await scene.moveAndClick(page.getByRole("button", { name: "Doldur" }));
  const sent = scene.now();
  expect((await response).status(), "POST /transactions/parse").toBe(200);
  const dialog = page.getByRole("dialog");
  await expect(dialog).toBeVisible();
  const waited = scene.now() - sent;
  console.log(`model yanıtı: ${(waited / 1000).toFixed(1)} sn`);
  if (waited > TIMING.maxModelWait) scene.cut(sent + TIMING.maxModelWait - 300, scene.now() - 300);
  if (zoom) await scene.unzoom();
  return dialog;
}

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
