"use client";

import type { ReactNode } from "react";
import { NumberTicker } from "@/components/magicui/number-ticker";
import { cn } from "@/lib/utils";

export function StatCard({
  label,
  value,
  icon,
  accent = "text-primary",
  delta,
  deltaTone = "muted",
}: {
  label: string;
  value: number;
  icon: ReactNode;
  accent?: string;
  delta?: string;
  deltaTone?: "up" | "down" | "muted";
}) {
  return (
    <div className="rounded-xl border bg-card p-5">
      <div className="flex items-center justify-between">
        <p className="text-sm text-muted-foreground">{label}</p>
        <span className={cn("grid h-8 w-8 place-items-center rounded-lg bg-muted", accent)}>
          {icon}
        </span>
      </div>
      <p className="mt-3 font-display text-2xl font-semibold tabular-nums">
        ₺<NumberTicker value={value} />
      </p>
      {delta && (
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
