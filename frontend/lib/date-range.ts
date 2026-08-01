export type RangePreset = "today" | "month" | "year" | "ytd" | "custom";

export const RANGE_PRESETS: { value: RangePreset; label: string }[] = [
  { value: "today", label: "Bugün" },
  { value: "month", label: "Bu Ay" },
  { value: "year", label: "Bu Yıl" },
  { value: "ytd", label: "Yıl Başından İtibaren" },
  { value: "custom", label: "Tarih Aralığı" },
];

function pad(n: number) {
  return n.toString().padStart(2, "0");
}

function toISO(d: Date) {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

export function todayISO() {
  return toISO(new Date());
}

/** Preset'e göre {from, to} (ikisi de dahil, YYYY-MM-DD) hesaplar. custom için customFrom/customTo döner. */
export function computeRange(
  preset: RangePreset,
  customFrom?: string,
  customTo?: string
): { from: string; to: string } {
  const now = new Date();
  const year = now.getFullYear();

  switch (preset) {
    case "today":
      return { from: todayISO(), to: todayISO() };
    case "month": {
      const fromDate = new Date(year, now.getMonth(), 1);
      if (toISO(fromDate) === todayISO()) {
        fromDate.setDate(0); // Ayın 1'i ise grafiğin çizilebilmesi için önceki ayın son gününü başlangıç yap
      }
      return { from: toISO(fromDate), to: todayISO() };
    }
    case "year":
      return { from: `${year}-01-01`, to: `${year}-12-31` };
    case "ytd": {
      const fromDate = new Date(year, 0, 1);
      if (toISO(fromDate) === todayISO()) {
        fromDate.setDate(0); // 1 Ocak ise 31 Aralık'ı başlangıç yap
      }
      return { from: toISO(fromDate), to: todayISO() };
    }
    case "custom":
      return { from: customFrom || todayISO(), to: customTo || todayISO() };
  }
}

export function rangeLabel(preset: RangePreset, from: string, to: string): string {
  if (preset !== "custom") {
    return RANGE_PRESETS.find((p) => p.value === preset)?.label ?? "";
  }
  const f = new Date(from).toLocaleDateString("tr-TR", { day: "numeric", month: "short" });
  const t = new Date(to).toLocaleDateString("tr-TR", { day: "numeric", month: "short" });
  return `${f} – ${t}`;
}
