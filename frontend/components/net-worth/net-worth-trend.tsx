"use client";

import { useEffect, useState } from "react";
import {
  Area,
  AreaChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { analyticsApi, type NetWorthPoint } from "@/lib/api/analytics";
import { formatTRY, formatPct } from "@/lib/format";
import { useAuth } from "@/lib/auth-context";

export function NetWorthTrend() {
  const { accessToken } = useAuth();
  const [points, setPoints] = useState<NetWorthPoint[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      setLoading(true);
      try {
        const res = await analyticsApi.netWorthHistory(accessToken, {});
        setPoints(res?.data?.points ?? []);
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Net varlık trendi yüklenemedi");
      } finally {
        setLoading(false);
      }
    })();
  }, [accessToken]);

  const chartData = points.map((p) => ({
    date: new Date(p.snapshot_date).toLocaleDateString("tr-TR", { day: "numeric", month: "short" }),
    value: p.net_worth_try,
  }));

  return (
    <Card>
      <CardHeader>
        <CardTitle>Net Varlık Trendi</CardTitle>
        <CardDescription>Ay ay net varlık değişimi</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {loading ? (
          <p className="text-sm text-muted-foreground">Yükleniyor…</p>
        ) : chartData.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Trend göstermek için en az bir net varlık kaydı gerekli.
          </p>
        ) : (
          <>
            <ResponsiveContainer width="100%" height={220}>
              <AreaChart data={chartData} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
                <defs>
                  <linearGradient id="nwt" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="hsl(var(--primary))" stopOpacity={0.35} />
                    <stop offset="100%" stopColor="hsl(var(--primary))" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <XAxis
                  dataKey="date"
                  tickLine={false}
                  axisLine={false}
                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                />
                <YAxis
                  width={54}
                  tickLine={false}
                  axisLine={false}
                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                  tickFormatter={(v) =>
                    Math.abs(v) >= 1000 ? `${Math.round(v / 1000)}k` : `${Math.round(v)}`
                  }
                />
                <Tooltip
                  cursor={{ stroke: "hsl(var(--border))" }}
                  contentStyle={{
                    background: "hsl(var(--popover))",
                    border: "1px solid hsl(var(--border))",
                    borderRadius: 12,
                    color: "hsl(var(--popover-foreground))",
                    fontSize: 13,
                  }}
                  formatter={(v: number) => [formatTRY(v, true), "Net varlık"]}
                />
                <Area
                  type="monotone"
                  dataKey="value"
                  stroke="hsl(var(--primary))"
                  strokeWidth={2}
                  fill="url(#nwt)"
                />
              </AreaChart>
            </ResponsiveContainer>

            <ul className="divide-y text-sm">
              {[...points].reverse().map((p, i) => (
                <li key={`${p.snapshot_date}-${i}`} className="flex items-center gap-3 py-2">
                  <span className="text-muted-foreground">
                    {new Date(p.snapshot_date).toLocaleDateString("tr-TR")}
                  </span>
                  <span className="ml-auto font-medium tabular-nums">
                    {formatTRY(p.net_worth_try, true)}
                  </span>
                  {p.change_pct !== null && (
                    <Badge variant={p.change_pct >= 0 ? "default" : "secondary"}>
                      {formatPct(p.change_pct / 100)}
                    </Badge>
                  )}
                </li>
              ))}
            </ul>
          </>
        )}
      </CardContent>
    </Card>
  );
}
