"use client";

import { useEffect, useMemo, useState } from "react";
import { Bar, BarChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  analyticsApi,
  type ExpensesByCategoryResult,
  type CategoryAmount,
} from "@/lib/api/analytics";
import { formatTRY } from "@/lib/format";
import { useAuth } from "@/lib/auth-context";
import { ChartSkeleton, TableSkeleton } from "@/components/ui/skeletons";

export function ExpensesAnalysis() {
  const { accessToken } = useAuth();
  const [groupBy, setGroupBy] = useState<"week" | "month">("month");
  const [result, setResult] = useState<ExpensesByCategoryResult | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, groupBy]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await analyticsApi.expensesByCategory(accessToken, { group_by: groupBy });
      setResult(res?.data ?? null);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Harcama analizi yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  const chartData = useMemo(
    () =>
      (result?.buckets ?? []).map((b) => ({
        period:
          groupBy === "month"
            ? new Date(b.period).toLocaleDateString("tr-TR", { month: "short", year: "2-digit" })
            : new Date(b.period).toLocaleDateString("tr-TR", { day: "numeric", month: "short" }),
        total: b.total_try,
      })),
    [result, groupBy]
  );

  const categoryTotals = useMemo(() => {
    const map = new Map<string, CategoryAmount>();
    for (const bucket of result?.buckets ?? []) {
      for (const c of bucket.categories) {
        const existing = map.get(c.category_id);
        if (existing) {
          existing.amount_try += c.amount_try;
        } else {
          map.set(c.category_id, { ...c });
        }
      }
    }
    return [...map.values()].sort((a, b) => b.amount_try - a.amount_try);
  }, [result]);

  const grandTotal = categoryTotals.reduce((s, c) => s + c.amount_try, 0);

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0">
          <div>
            <CardTitle>Harcama Trendi</CardTitle>
            <CardDescription>
              Son 6 ay · {groupBy === "week" ? "haftalık" : "aylık"} toplam gider
            </CardDescription>
          </div>
          <div className="flex gap-1 rounded-md border p-1">
            <Button
              size="sm"
              variant={groupBy === "week" ? "default" : "ghost"}
              onClick={() => setGroupBy("week")}
            >
              Haftalık
            </Button>
            <Button
              size="sm"
              variant={groupBy === "month" ? "default" : "ghost"}
              onClick={() => setGroupBy("month")}
            >
              Aylık
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {loading ? (
            <ChartSkeleton height={280} variant="bar" />
          ) : chartData.length === 0 ? (
            <p className="text-sm text-muted-foreground">Bu aralıkta gider kaydı yok.</p>
          ) : (
            <ResponsiveContainer width="100%" height={280}>
              <BarChart data={chartData} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
                <XAxis
                  dataKey="period"
                  tickLine={false}
                  axisLine={false}
                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                />
                <YAxis
                  width={56}
                  tickLine={false}
                  axisLine={false}
                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                  tickFormatter={(v) => `${Math.round(v / 1000)}k`}
                />
                <Tooltip
                  cursor={{ fill: "hsl(var(--muted))" }}
                  contentStyle={{
                    background: "hsl(var(--popover))",
                    border: "1px solid hsl(var(--border))",
                    borderRadius: 12,
                    color: "hsl(var(--popover-foreground))",
                    fontSize: 13,
                  }}
                  formatter={(v: number) => [formatTRY(v, true), "Gider"]}
                />
                <Bar dataKey="total" fill="hsl(var(--expense))" radius={[6, 6, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Kategori Kırılımı</CardTitle>
          <CardDescription>Seçili aralıkta kategoriye göre toplam gider</CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <TableSkeleton rows={5} cols={3} />
          ) : categoryTotals.length === 0 ? (
            <p className="text-sm text-muted-foreground">Kayıt yok.</p>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="pb-2 font-medium">Kategori</th>
                  <th className="pb-2 text-right font-medium">Tutar</th>
                  <th className="pb-2 text-right font-medium">Pay</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {categoryTotals.map((c) => (
                  <tr key={c.category_id}>
                    <td className="py-2">
                      <span className="inline-flex items-center gap-2">
                        <span
                          className="h-2.5 w-2.5 rounded-full"
                          style={{ background: c.color_hex }}
                        />
                        {c.name}
                      </span>
                    </td>
                    <td className="py-2 text-right font-medium tabular-nums">
                      {formatTRY(c.amount_try, true)}
                    </td>
                    <td className="py-2 text-right tabular-nums text-muted-foreground">
                      {grandTotal > 0 ? `${((c.amount_try / grandTotal) * 100).toFixed(1)}%` : "—"}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
