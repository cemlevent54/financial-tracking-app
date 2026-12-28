import { defineConfig } from "@playwright/test";
import demo from "./demo.config";

/** Türkçe uygulama turu (`npm run record:tour`); demo kaydıyla aynı ayarlar. */
export default defineConfig(demo, { testMatch: "tour.spec.ts" });
