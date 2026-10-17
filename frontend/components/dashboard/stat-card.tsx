"use client";

import type { ReactNode } from "react";
import { NumberTicker } from "@/components/magicui/number-ticker";
import { Skeleton } from "@/components/ui/skeleton";
import { cn } from "@/lib/utils";
import { useCurrencyDisplay } from "@/lib/currency-display-context";

export function StatCard({
  label,
  value,
  icon,
  accent = "text-primary",
  delta,
  deltaTone = "muted",
  loading = false,
}: {
  label: string;
  /** TRY cinsinden tutar. */
  value: number;
  icon: ReactNode;
  accent?: string;
  delta?: string;
  deltaTone?: "up" | "down" | "muted";
  /** Veri gelene kadar tutar yerine iskelet gösterir (yanlış "0" görünmesin). */
  loading?: boolean;
}) {
  // value her zaman TRY'dir; seçili görüntüleme birimine çevrilir.
  const { fromTRY, symbol } = useCurrencyDisplay();
  return (
    <div className="rounded-xl border bg-card p-5">
      <div className="flex items-center justify-between">
        <p className="text-sm text-muted-foreground">{label}</p>
        <span className={cn("grid h-8 w-8 place-items-center rounded-lg bg-muted", accent)}>
          {icon}
        </span>
      </div>
      {loading ? (
        <div className="mt-3 space-y-2" role="status" aria-busy="true">
          <Skeleton className="h-8 w-32" />
        </div>
      ) : (
        <p className="mt-3 font-display text-2xl font-semibold tabular-nums">
          {symbol}
          <NumberTicker value={fromTRY(value)} />
        </p>
      )}
      {!loading && delta && (
        <p
          className={cn(
            "mt-1 text-xs font-medium",
            deltaTone === "up" && "text-finance-income",
            deltaTone === "down" && "text-finance-expense",
            deltaTone === "muted" && "text-muted-foreground",
          )}
        >
          {delta}
        </p>
      )}
    </div>
  );
}
