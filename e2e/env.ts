/** Ortamdan okunan ayarlar; varsayılanlar yerel geliştirme / demo ortamı içindir. */
export const WEB_URL = process.env.E2E_BASE_URL ?? "http://localhost:8000";
export const API_URL = process.env.E2E_API_URL ?? "http://localhost:8080";
export const EMAIL = process.env.E2E_EMAIL ?? "demo@example.com";
export const PASSWORD = process.env.E2E_PASSWORD ?? "demo12345";

/** Oturum (refresh cookie) dosyası: her test sonunda yenilenir, çünkü token her sayfa açılışında döner. */
export const AUTH_FILE = ".auth/state.json";
