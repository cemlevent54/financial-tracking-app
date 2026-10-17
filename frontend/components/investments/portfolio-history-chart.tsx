"use client";

import { useEffect, useMemo, useState } from "react";
import { Line, LineChart, Legend, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { toast } from "sonner";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { DashboardRangePicker } from "@/components/dashboard/range-picker";
import { computeRange, type RangePreset } from "@/lib/date-range";
import { analyticsApi, type PortfolioHistoryPoint } from "@/lib/api/analytics";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import { useAuth } from "@/lib/auth-context";
import { ChartSkeleton } from "@/components/ui/skeletons";

const TOTAL_KEY = "__total__";
const NET_WORTH_KEY = "__net_worth__";

export function PortfolioHistoryChart() {
  const { accessToken } = useAuth();
  const { fromTRY, formatDisplay } = useCurrencyDisplay();
  const [preset, setPreset] = useState<RangePreset>("month");
  const [customFrom, setCustomFrom] = useState("");
  const [customTo, setCustomTo] = useState("");
  const [points, setPoints] = useState<PortfolioHistoryPoint[]>([]);
  const [loading, setLoading] = useState(true);

  const { from, to } = computeRange(preset, customFrom, customTo);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      setLoading(true);
      try {
        const res = await analyticsApi.portfolioHistory(accessToken, { from, to });
        setPoints(res?.data?.points ?? []);
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Portföy geçmişi yüklenemedi");
      } finally {
        setLoading(false);
      }
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, from, to]);

  function onRangeChange(nextPreset: RangePreset, nextFrom: string, nextTo: string) {
    setPreset(nextPreset);
    if (nextPreset === "custom") {
      setCustomFrom(nextFrom);
      setCustomTo(nextTo);
    }
  }

  // Aktif yatırımların id/isim/renk metadatası her günde aynı (sadece
  // value_try değişir) — ilk noktadan sabit olarak çıkarılabilir.
  const investmentMeta = useMemo(() => {
    return points[0]?.investments ?? [];
  }, [points]);

  const chartData = useMemo(() => {
    return points.map((p) => {
      const row: Record<string, string | number | null> = {
        date: new Date(p.date).toLocaleDateString("tr-TR", { day: "numeric", month: "short" }),
        [TOTAL_KEY]: fromTRY(p.total_portfolio_try),
        [NET_WORTH_KEY]: fromTRY(p.net_worth_try),
      };
      for (const inv of p.investments) {
        if (inv.investment_id) row[inv.investment_id] = inv.value_try == null ? null : fromTRY(inv.value_try);
      }
      return row;
    });
  }, [points, fromTRY]);

  const missingUsdRate = points.some((p) => p.missing_usd_rate);

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>Portföy Geçmişi</CardTitle>
          <CardDescription>
            Yatırım bazlı, toplam portföy ve net varlık değerinin zaman içindeki seyri.
          </CardDescription>
        </div>
        <DashboardRangePicker preset={preset} from={from} to={to} onChange={onRangeChange} />
      </CardHeader>
      <CardContent className="space-y-3">
        {loading ? (
          <ChartSkeleton height={320} />
        ) : chartData.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Bu aralıkta gösterilecek veri yok.
          </p>
        ) : (
          <ResponsiveContainer width="100%" height={320}>
            <LineChart data={chartData} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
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
                formatter={(v: number, name: string) => [formatDisplay(v), name]}
              />
              <Legend wrapperStyle={{ fontSize: 12 }} />
              {investmentMeta.map(
                (inv) =>
                  inv.investment_id && (
                    <Line
                      key={inv.investment_id}
                      type="monotone"
                      dataKey={inv.investment_id}
                      name={inv.name ?? ""}
                      stroke={inv.color_hex ?? "#94A3B8"}
                      strokeWidth={1.5}
                      dot={false}
                      connectNulls={false}
                    />
                  )
              )}
              <Line
                type="monotone"
                dataKey={TOTAL_KEY}
                name="Toplam Portföy"
                stroke="#EF4444"
                strokeWidth={3}
                dot={false}
                connectNulls={false}
              />
              <Line
                type="monotone"
                dataKey={NET_WORTH_KEY}
                name="Net Varlık"
                stroke="hsl(var(--foreground))"
                strokeWidth={2}
                strokeDasharray="4 4"
                dot={false}
                connectNulls={false}
              />
            </LineChart>
          </ResponsiveContainer>
        )}
        {missingUsdRate && (
          <p className="text-xs text-muted-foreground">
            Bazı günlerde USDTRY kuru bulunamadığından USD yatırımlar/kasa o günler için toplama
            dahil edilmedi.
          </p>
        )}
      </CardContent>
    </Card>
  );
}
