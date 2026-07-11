"use client";

import { Cell, Pie, PieChart, ResponsiveContainer, Tooltip } from "recharts";
import { categoryBreakdown } from "@/lib/mock";
import { formatTRY } from "@/lib/format";

export function CategoryDonut() {
  const total = categoryBreakdown.reduce((s, d) => s + d.value, 0);

  return (
    <div className="flex flex-col items-center gap-6 sm:flex-row">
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
              formatter={(v: number, n) => [formatTRY(v), n as string]}
            />
            <Pie
              data={categoryBreakdown}
              dataKey="value"
              nameKey="name"
              innerRadius={58}
              outerRadius={82}
              paddingAngle={2}
              strokeWidth={0}
            >
              {categoryBreakdown.map((d) => (
                <Cell key={d.name} fill={d.color} />
              ))}
            </Pie>
          </PieChart>
        </ResponsiveContainer>
        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
          <span className="text-xs text-muted-foreground">Toplam</span>
          <span className="font-display text-lg font-semibold tabular-nums">
            {formatTRY(total)}
          </span>
        </div>
      </div>
      <ul className="w-full space-y-2">
        {categoryBreakdown.map((d) => (
          <li key={d.name} className="flex items-center gap-2 text-sm">
            <span className="h-2.5 w-2.5 rounded-full" style={{ background: d.color }} />
            <span className="text-muted-foreground">{d.name}</span>
            <span className="ml-auto font-medium tabular-nums">{formatTRY(d.value)}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
