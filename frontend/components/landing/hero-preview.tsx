"use client";

import { NumberTicker } from "@/components/magicui/number-ticker";
import { netWorthSeries, recentTxns } from "@/lib/mock";
import { formatTRY } from "@/lib/format";
import { ArrowDownRight, ArrowUpRight } from "lucide-react";

const W = 300;
const H = 72;

function sparkPath() {
  const vals = netWorthSeries.map((d) => d.value);
  const min = Math.min(...vals);
  const max = Math.max(...vals);
  const span = max - min || 1;
  const pts = vals.map((v, i) => {
    const x = (i / (vals.length - 1)) * W;
    const y = H - ((v - min) / span) * (H - 8) - 4;
    return [x, y] as const;
  });
  const line = pts.map(([x, y], i) => `${i ? "L" : "M"}${x.toFixed(1)} ${y.toFixed(1)}`).join(" ");
  const area = `${line} L${W} ${H} L0 ${H} Z`;
  return { line, area };
}

export function HeroPreview() {
  const { line, area } = sparkPath();

  return (
    <div className="animate-fade-up rounded-2xl border bg-card/80 p-5 shadow-2xl shadow-black/20 backdrop-blur-xl">
      <div className="flex items-start justify-between">
        <div>
          <p className="text-xs font-medium uppercase tracking-wider text-muted-foreground">
            Net Varlık
          </p>
          <p className="mt-1 font-display text-3xl font-semibold tabular-nums">
            ₺<NumberTicker value={512400} className="text-foreground" />
          </p>
        </div>
        <span className="inline-flex items-center gap-1 rounded-full bg-finance-income/10 px-2.5 py-1 text-xs font-semibold text-finance-income">
          <ArrowUpRight className="h-3.5 w-3.5" />
          %12,4
        </span>
      </div>

      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="mt-4 h-16 w-full"
        preserveAspectRatio="none"
        aria-hidden
      >
        <defs>
          <linearGradient id="spark" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="hsl(var(--primary))" stopOpacity="0.35" />
            <stop offset="100%" stopColor="hsl(var(--primary))" stopOpacity="0" />
          </linearGradient>
        </defs>
        <path d={area} fill="url(#spark)" />
        <path d={line} fill="none" stroke="hsl(var(--primary))" strokeWidth="2" strokeLinecap="round" />
      </svg>

      <div className="mt-2 space-y-1 border-t pt-3">
        {recentTxns.slice(0, 3).map((t) => (
          <div key={t.id} className="flex items-center justify-between py-1 text-sm">
            <span className="flex items-center gap-2 text-muted-foreground">
              {t.type === "income" ? (
                <ArrowUpRight className="h-4 w-4 text-finance-income" />
              ) : (
                <ArrowDownRight className="h-4 w-4 text-finance-expense" />
              )}
              {t.title}
            </span>
            <span
              className={
                t.type === "income"
                  ? "font-medium tabular-nums text-finance-income"
                  : "font-medium tabular-nums text-foreground"
              }
            >
              {t.amount > 0 ? "+" : ""}
              {formatTRY(t.amount)}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}
