const tryFmt = new Intl.NumberFormat("tr-TR", {
  style: "currency",
  currency: "TRY",
  maximumFractionDigits: 0,
});

const tryFmtCents = new Intl.NumberFormat("tr-TR", {
  style: "currency",
  currency: "TRY",
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

/** 12500 -> "₺12.500". cents=true ise kuruş gösterir. */
export function formatTRY(value: number, cents = false): string {
  return (cents ? tryFmtCents : tryFmt).format(value);
}

/** 0.128 -> "+%12,8" (işaretli). */
export function formatPct(ratio: number): string {
  const sign = ratio > 0 ? "+" : "";
  return `${sign}${new Intl.NumberFormat("tr-TR", {
    style: "percent",
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(ratio)}`;
}
