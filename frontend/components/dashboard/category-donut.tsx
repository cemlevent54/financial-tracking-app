"use client";

import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from "recharts";
import type { CategoryBreakdown } from "@/lib/api/dashboard";
import { useCurrencyDisplay } from "@/lib/currency-display-context";

export function CategoryDonut({ data }: { data: CategoryBreakdown[] }) {
  const { formatTRY } = useCurrencyDisplay();
  const total = data.reduce((s, d) => s + d.amount_try, 0);

  if (data.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Bu ay için gider kaydı yok.
      </p>
    );
  }

  return (
    <div className="flex flex-col items-center gap-6 sm:flex-row lg:flex-col">
      <div className="relative h-[180px] w-[180px] shrink-0">
        <ResponsiveContainer width="100%" height="100%">
          <PieChart>
            <Tooltip
              contentStyle={{
                background: "hsl(var(--popover))",
                border: "1px solid hsl(var(--border))",
                borderRadius: 12,
                color: "hsl(var(--popover-foreground))",
                fontSize: 13,
              }}
              formatter={(v: number, n) => [formatTRY(v, false), n as string]}
            />
            <Pie
              data={data}
              dataKey="amount_try"
              nameKey="name"
              innerRadius={58}
              outerRadius={82}
              paddingAngle={2}
              strokeWidth={0}
            >
              {data.map((d) => (
                <Cell key={d.category_id} fill={d.color_hex} />
              ))}
            </Pie>
          </PieChart>
        </ResponsiveContainer>
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
          <span className="text-xs text-muted-foreground">Toplam</span>
          <span className="font-display text-lg font-semibold tabular-nums">
            {formatTRY(total, false)}
          </span>
        </div>
      </div>
      <ul className="w-full space-y-2">
        {data.map((d) => (
          <li key={d.category_id} className="flex items-center gap-2 text-sm">
            <span className="h-2.5 w-2.5 rounded-full" style={{ background: d.color_hex }} />
            <span className="text-muted-foreground">{d.name}</span>
            <span className="ml-auto font-medium tabular-nums">{formatTRY(d.amount_try, false)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
