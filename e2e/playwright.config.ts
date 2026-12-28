import { defineConfig, devices } from "@playwright/test";
import { WEB_URL } from "./env";

export default defineConfig({
  testDir: ".",
  // Tek oturum paylaşılır (refresh token her kullanımda döner), bu yüzden sıralı çalışır.
  workers: 1,
  fullyParallel: false,
  retries: 0,
  timeout: 60_000,
  expect: { timeout: 15_000 },
  reporter: [["list"]],
  use: {
    ...devices["Desktop Chrome"],
    baseURL: WEB_URL,
    locale: "tr-TR",
    // Service worker istekleri test dinleyicilerinden gizleyebilir.
    serviceWorkers: "block",
    screenshot: "only-on-failure",
    trace: "off",
    actionTimeout: 15_000,
    navigationTimeout: 30_000,
    launchOptions: { executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH || undefined },
  },
  projects: [
    { name: "setup", testMatch: "auth.setup.ts" },
    { name: "smoke", testMatch: "smoke.spec.ts", dependencies: ["setup"] },
  ],
});
