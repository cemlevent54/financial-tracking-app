import { expect, test, type BrowserContext, type Page, type Request } from "@playwright/test";
import { callApi } from "./api";
import { AUTH_FILE } from "./env";
import { pages, redirects } from "./routes";

const CARD_BALANCE = 1234.56;
const DEBT_BALANCE = 2500.5;

let context: BrowserContext;
let page: Page;
/** Sayfanın kullandığı son access token; yalnızca test sonu temizliği için. */
let token: string | undefined;
let problems: string[] = [];
/** Süren `/api/v1` istekleri: sekme değişiminde `networkidle` yeniden beklenmediği için ayrıca sayılır. */
const inFlight = new Set<Request>();
/** Testin eklediği kart/borç adları; test yarıda kalırsa afterEach API ile siler. */
let leftovers: string[] = [];

test.beforeAll(async ({ browser }) => {
  context = await browser.newContext({ storageState: AUTH_FILE });
  page = await context.newPage();
  page.on("console", (m) => {
    if (m.type() === "error") problems.push(`console: ${m.text()}`);
  });
  page.on("pageerror", (e) => problems.push(`pageerror: ${e.message}`));
  page.on("request", (r) => {
    const auth = r.headers()["authorization"];
    if (auth?.startsWith("Bearer ")) token = auth.slice("Bearer ".length);
    if (r.url().includes("/api/v1")) inFlight.add(r);
  });
  page.on("requestfinished", (r) => inFlight.delete(r));
  page.on("requestfailed", (r) => inFlight.delete(r));
  page.on("response", (r) => {
    if (r.url().includes("/api/v1") && r.status() >= 400) {
      problems.push(`${r.status()} ${r.request().method()} ${r.url()}`);
    }
  });
});

test.beforeEach(() => {
  problems = [];
  inFlight.clear();
});

test.afterEach(async ({ request }) => {
  if (leftovers.length > 0 && token) {
    for (const path of ["/credit-cards", "/debts"]) {
      const rows = await callApi<{ id: string; name: string }[]>(request, "GET", path, token);
      for (const row of rows.filter((r) => leftovers.includes(r.name))) {
        await callApi(request, "DELETE", `${path}/${row.id}`, token);
      }
    }
    await callApi(request, "POST", "/net-worth-snapshots", token, {});
    leftovers = [];
  }
  // Refresh token her sayfa açılışında döner; başarısız testten sonra yeni worker güncel olanı kullanır.
  await context.storageState({ path: AUTH_FILE });
});

test.afterAll(async () => {
  await context?.close();
});

/** İçerik yüklendi mi: başlık görünür, iskelet yok, ağ sakin, hata yok. */
async function expectLoaded(heading: string, content: string[] = []) {
  const main = page.locator("main");
  await expect(main.locator("h2").first()).toContainText(heading);
  for (const text of content) {
    await expect(main.getByText(text, { exact: true }).last()).toBeVisible();
  }
  await expect
    .poll(async () => {
      if (inFlight.size > 0) return "istek sürüyor";
      await page.waitForTimeout(150); // ardışık istekler (liste → ayrıntı) başlayabilsin
      return inFlight.size > 0 ? "istek sürüyor" : "sakin";
    })
    .toBe("sakin");
  await expect(page.locator(".skeleton-shimmer")).toHaveCount(0);
  await expect(page.locator('[aria-busy="true"]')).toHaveCount(0);
  expect(problems).toEqual([]);
}

function pageFor(path: string) {
  const spec = pages.find((p) => p.path === path);
  if (!spec) throw new Error(`routes.ts içinde ${path} yok`);
  return spec;
}

for (const spec of pages) {
  test(`sayfa ${spec.path}`, async () => {
    await page.goto(spec.path);
    await expectLoaded(spec.heading, spec.content);
    await expect(page.locator("main").getByRole("tab")).toHaveText(spec.tabs.map((t) => t.label));

    for (const [i, tab] of spec.tabs.entries()) {
      await test.step(`sekme ${tab.key}`, async () => {
        const button = page.getByRole("tab", { name: tab.label, exact: true });
        await button.click();
        await expect(button).toHaveAttribute("aria-selected", "true");
        await expect(page).toHaveURL((url) => url.searchParams.get("tab") === (i === 0 ? null : tab.key));
        await expectLoaded(spec.heading, tab.content);
      });
    }
  });
}

for (const redirect of redirects) {
  test(`yönlendirme ${redirect.from}`, async () => {
    const spec = pageFor(redirect.path);
    const index = spec.tabs.findIndex((t) => t.key === redirect.tab);
    if (redirect.tab && index < 0) throw new Error(`routes.ts: ${redirect.path} sayfasında ${redirect.tab} sekmesi yok`);

    await page.goto(redirect.from);
    await expect(page).toHaveURL((url) => url.pathname === redirect.path);
    if (index > 0) await expect(page).toHaveURL((url) => url.searchParams.get("tab") === redirect.tab);
    if (index >= 0) {
      await expect(page.getByRole("tab", { name: spec.tabs[index].label, exact: true })).toHaveAttribute(
        "aria-selected",
        "true",
      );
    }
    await expectLoaded(spec.heading, spec.tabs[index]?.content ?? spec.content);
  });
}

interface Snapshot {
  net_worth_try: number;
  total_debt_try: number;
}

/** "Şimdi Hesapla"ya basar ve API yanıtını döndürür. */
async function computeNetWorth(): Promise<Snapshot> {
  const [response] = await Promise.all([
    page.waitForResponse((r) => r.url().endsWith("/net-worth-snapshots") && r.request().method() === "POST"),
    page.locator("main").getByRole("button", { name: "Şimdi Hesapla" }).first().click(),
  ]);
  return (await response.json()).data;
}

/** Listedeki satırı arayüzden siler (sil düğmesi satırın son düğmesidir). */
async function removeRow(name: string) {
  const row = page.getByRole("listitem").filter({ hasText: name });
  await row.getByRole("button").last().click();
  await page.getByRole("dialog").getByRole("button", { name: "Sil", exact: true }).click();
  await expect(row).toHaveCount(0);
}

test("kart ekstresi ve borç net varlığı düşürür", async () => {
  const suffix = Date.now();
  const cardName = `E2E Kart ${suffix}`;
  const debtName = `E2E Borç ${suffix}`;

  await page.goto("/varliklarim?tab=borclar");
  await expectLoaded("Varlıklarım", ["Kredi Kartları", "Genel Borçlar"]);

  leftovers = [cardName, debtName];
  const before = await computeNetWorth();

  await page.locator("#cc-name").fill(cardName);
  await page.locator("form").filter({ has: page.locator("#cc-name") }).getByRole("button", { name: "Ekle" }).click();
  const card = page.getByRole("listitem").filter({ hasText: cardName });
  await card.getByRole("button", { name: "Ekstreler" }).click();
  await card.getByLabel("Bakiye").fill(String(CARD_BALANCE));
  await card.getByRole("button", { name: "Kaydet" }).click();
  await expect(card.getByText("₺1.234,56").first()).toBeVisible();

  const withCard = await computeNetWorth();
  expect(withCard.total_debt_try - before.total_debt_try).toBeCloseTo(CARD_BALANCE, 2);
  expect(before.net_worth_try - withCard.net_worth_try).toBeCloseTo(CARD_BALANCE, 2);

  await page.locator("#debt-name").fill(debtName);
  await page.locator("#debt-balance").fill(String(DEBT_BALANCE).replace(".", ","));
  await page.locator("form").filter({ has: page.locator("#debt-name") }).getByRole("button", { name: "Ekle" }).click();
  await expect(page.getByRole("listitem").filter({ hasText: debtName })).toContainText("₺2.500,50");

  const withDebt = await computeNetWorth();
  expect(withDebt.total_debt_try - withCard.total_debt_try).toBeCloseTo(DEBT_BALANCE, 2);
  expect(withCard.net_worth_try - withDebt.net_worth_try).toBeCloseTo(DEBT_BALANCE, 2);

  // Karttaki sayaç animasyonla ilerler; son değere varması birkaç saniye sürer.
  const shown = Number(withDebt.net_worth_try.toFixed(0)).toLocaleString("en-US");
  await expect(page.locator("main").getByText(shown, { exact: true }).first()).toBeVisible();

  await card.getByRole("button", { name: "Ekstreler" }).click(); // paneli kapat
  await removeRow(cardName);
  await removeRow(debtName);
  const after = await computeNetWorth();
  expect(after.net_worth_try).toBeCloseTo(before.net_worth_try, 2);
  leftovers = [];
  expect(problems).toEqual([]);
});
