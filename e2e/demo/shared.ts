/** Demo ve tur senaryolarının ortak adımları. */
import { readFileSync } from "node:fs";
import { expect, type APIRequestContext, type Browser, type Page } from "@playwright/test";
import { callApi } from "../api";
import { API_URL, EMAIL, PASSWORD, WEB_URL } from "../env";
import { DESKTOP, TIMING, VAGUE_SENTENCE, ZOOM } from "./constants";
import { openPage, Scene, settle } from "./recorder";

/** Demo hesabıyla giriş yapar, kaydı `path` sayfası yüklenip durulunca başlatır. */
export async function record(
  browser: Browser,
  name: string,
  path: string,
  size: typeof DESKTOP,
  play: (scene: Scene, page: Page) => Promise<void>,
  /** Kayıt başlamadan yapılacak hazırlık ve imlecin başlangıç yeri. */
  setup: { prepare?: (page: Page) => Promise<unknown>; cursor?: { x: number; y: number } } = {},
) {
  const { context, page, problems } = await openPage(browser, size);
  await replayParse(page);
  await page.goto("/login");
  await page.getByRole("button", { name: "Demo hesabıyla dene" }).click();
  await page.waitForURL(/\/dashboard$/);
  await page.goto(path);
  await page.waitForLoadState("networkidle");
  await settle(page);

  await setup.prepare?.(page);
  const scene = new Scene(page, name, size);
  await scene.start(setup.cursor);
  await play(scene, page);
  await scene.stop();
  expect(problems, "API hataları").toEqual([]);
  await context.close();
}

/** Yalnızca senaryo geliştirirken: kayıtlı yanıtı oynatır. Montaj bu modda docs/media'ya yazmaz. */
export async function replayParse(page: Page) {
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
export async function removeRecorded(request: APIRequestContext) {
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
}

/** Cümleyi yazıp "Doldur"a basar; dolu diyaloğu döndürür. Uzun model beklemesini keser. */
export async function fill(scene: Scene, page: Page, sentence: string, zoom: boolean) {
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
