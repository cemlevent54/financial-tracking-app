import { expect, test as setup, type Page } from "@playwright/test";
import { createUserWithData } from "./api";
import { AUTH_FILE, EMAIL, PASSWORD } from "./env";

async function login(page: Page) {
  await page.goto("/login");
  await page.locator("#email").fill(EMAIL);
  await page.locator("#password").fill(PASSWORD);
  const [response] = await Promise.all([
    page.waitForResponse((r) => r.url().endsWith("/api/v1/auth/login") && r.request().method() === "POST"),
    page.locator('form button[type="submit"]').click(),
  ]);
  return response.status();
}

/** Bir kez arayüzden giriş yapar (giriş ucu IP başına 10 istek/dk ile sınırlı) ve oturumu saklar. */
setup("giriş", async ({ page, request }) => {
  let status = await login(page);
  if (status === 401) {
    await createUserWithData(request);
    status = await login(page);
  }
  expect(status, "POST /auth/login").toBe(200);
  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.locator("main h2").first()).toBeVisible();
  await page.waitForLoadState("networkidle");
  await page.context().storageState({ path: AUTH_FILE });
});
