/** Görüntüleme para birimi — tüm tutarlar backend'de TRY olarak hesaplanır. */
export type DisplayCurrency = "TRY" | "USD";

/**
 * Bir tutarı `from` biriminden `to` birimine çevirir (USDTRY kuru ile).
 * Kur yoksa / geçersizse ve çevrim gerekiyorsa null döner — yanlış sayı
 * göstermektense çağıran TRY'ye geri düşsün.
 */
export function convertAmount(
  value: number,
  from: DisplayCurrency,
  to: DisplayCurrency,
  usdTryRate: number | null | undefined,
): number | null {
  if (from === to) return value;
  if (!usdTryRate || usdTryRate <= 0 || !Number.isFinite(usdTryRate)) return null;
  return from === "TRY" ? value / usdTryRate : value * usdTryRate;
}

const formatters = new Map<string, Intl.NumberFormat>();

/** 12500, "USD" -> "$12.500,00" (tr-TR yerel ayarıyla). */
export function formatCurrency(value: number, currency: DisplayCurrency, cents = true): string {
  const key = `${currency}-${cents}`;
  let fmt = formatters.get(key);
  if (!fmt) {
    fmt = new Intl.NumberFormat("tr-TR", {
      style: "currency",
      currency,
      minimumFractionDigits: cents ? 2 : 0,
      maximumFractionDigits: cents ? 2 : 0,
    });
    formatters.set(key, fmt);
  }
  return fmt.format(value);
}

export const currencySymbol: Record<DisplayCurrency, string> = { TRY: "₺", USD: "$" };
