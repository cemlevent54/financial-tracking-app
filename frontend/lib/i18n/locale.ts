export type Locale = "tr" | "en";

export const locales: readonly Locale[] = ["tr", "en"];
export const defaultLocale: Locale = "tr";
export const LOCALE_STORAGE_KEY = "finans.locale";

export function isLocale(value: unknown): value is Locale {
  return value === "tr" || value === "en";
}

// React dışındaki kod (fetchClient) hata mesajını bu değere göre çevirir;
// I18nProvider dil değiştikçe günceller.
let currentLocale: Locale = defaultLocale;

export function getCurrentLocale(): Locale {
  return currentLocale;
}

export function setCurrentLocale(locale: Locale) {
  currentLocale = locale;
}

/** Kayıtlı tercih yoksa tarayıcı dilinden seçer: Türkçe değilse İngilizce. */
export function detectLocale(): Locale {
  try {
    const saved = window.localStorage.getItem(LOCALE_STORAGE_KEY);
    if (isLocale(saved)) return saved;
  } catch {
    // localStorage erişilemezse tarayıcı diline bakılır.
  }
  if (typeof navigator === "undefined") return defaultLocale;
  return navigator.language?.toLowerCase().startsWith("tr") ? "tr" : "en";
}
