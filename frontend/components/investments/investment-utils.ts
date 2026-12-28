import type { Account } from "@/lib/api/accounts";

export function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

export function formatMoney(value: number, currency: Account["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}
