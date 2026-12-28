import { defineConfig } from "@playwright/test";

/** Demo kaydı (`npm run record`). Varsayılan `playwright test` bunu çalıştırmaz. */
export default defineConfig({
  testDir: ".",
  testMatch: "demo.spec.ts",
  outputDir: "demo/.results",
  workers: 1,
  // Model yanıtı 20 sn'de zaman aşımına uğrarsa sahne bir kez yeniden kaydedilir.
  retries: 1,
  timeout: 120_000,
  expect: { timeout: 30_000 },
  reporter: [["list"]],
  use: {
    trace: "off",
    actionTimeout: 30_000,
    launchOptions: {
      executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH || undefined,
      // Tarih alanları gg.aa.yyyy görünsün; ekran kareleri gerçekten 2x gelsin.
      args: ["--lang=tr-TR", "--hide-scrollbars", "--force-device-scale-factor=2"],
      env: { ...(process.env as Record<string, string>), LANG: "tr_TR.UTF-8", LANGUAGE: "tr" },
    },
  },
});
