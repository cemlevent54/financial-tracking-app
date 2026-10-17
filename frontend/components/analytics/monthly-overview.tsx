"use client";

import { useEffect, useMemo, useState } from "react";
import { ChevronLeft, ChevronRight, ArrowUpRight, ArrowDownRight, Wallet } from "lucide-react";
import { Area, AreaChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from "recharts";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { StatCard } from "@/components/dashboard/stat-card";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  analyticsApi,
  type MonthlyOverview as MonthlyOverviewData,
  type IncomeSourcesResult,
} from "@/lib/api/analytics";
import { formatTRY } from "@/lib/format";
import { useAuth } from "@/lib/auth-context";
import { ChartSkeleton, TableSkeleton } from "@/components/ui/skeletons";

const monthNames = [
  "Ocak",
  "Şubat",
  "Mart",
  "Nisan",
  "Mayıs",
  "Haziran",
  "Temmuz",
  "Ağustos",
  "Eylül",
  "Ekim",
  "Kasım",
  "Aralık",
];

function pad(n: number) {
  return n.toString().padStart(2, "0");
}

export function MonthlyOverviewView() {
  const { accessToken } = useAuth();
  const today = useMemo(() => new Date(), []);
  const [year, setYear] = useState(today.getFullYear());
  const [month, setMonth] = useState(today.getMonth() + 1);
  const [overview, setOverview] = useState<MonthlyOverviewData | null>(null);
  const [incomeSources, setIncomeSources] = useState<IncomeSourcesResult | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, year, month]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const monthStart = `${year}-${pad(month)}-01`;
      const lastDay = new Date(year, month, 0).getDate();
      const monthEnd = `${year}-${pad(month)}-${pad(lastDay)}`;

      const [overviewRes, sourcesRes] = await Promise.all([
        analyticsApi.monthlyOverview(accessToken, year, month),
        analyticsApi.incomeSources(accessToken, { from: monthStart, to: monthEnd }),
      ]);
      setOverview(overviewRes?.data ?? null);
      setIncomeSources(sourcesRes?.data ?? null);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Aylık özet yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  function goPrev() {
    if (month === 1) {
      setMonth(12);
      setYear((y) => y - 1);
    } else {
      setMonth((m) => m - 1);
    }
  }

  function goNext() {
    if (month === 12) {
      setMonth(1);
      setYear((y) => y + 1);
    } else {
      setMonth((m) => m + 1);
    }
  }

  const chartData = (overview?.daily ?? []).map((d) => ({
    date: new Date(d.date).toLocaleDateString("tr-TR", { day: "numeric", month: "short" }),
    Gelir: d.income_try,
    Gider: d.expense_try,
  }));

  const sourceTotal = incomeSources?.total_try ?? 0;

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader className="flex flex-row items-center justify-between space-y-0">
          <CardTitle>
            {monthNames[month - 1]} {year}
          </CardTitle>
          <div className="flex gap-1">
            <Button size="icon" variant="ghost" onClick={goPrev}>
              <ChevronLeft className="h-4 w-4" />
            </Button>
            <Button size="icon" variant="ghost" onClick={goNext}>
              <ChevronRight className="h-4 w-4" />
            </Button>
          </div>
        </CardHeader>
        <CardContent className="space-y-6">
          <div className="grid gap-4 sm:grid-cols-3">
            <StatCard
              loading={loading}
              label="Toplam Gelir"
              value={overview?.total_income_try ?? 0}
              icon={<ArrowUpRight className="h-4 w-4" />}
              accent="text-finance-income"
            />
            <StatCard
              loading={loading}
              label="Toplam Gider"
              value={overview?.total_expense_try ?? 0}
              icon={<ArrowDownRight className="h-4 w-4" />}
              accent="text-finance-expense"
            />
            <StatCard
              loading={loading}
              label="Net Akış"
              value={overview?.net_try ?? 0}
              icon={<Wallet className="h-4 w-4" />}
              accent={(overview?.net_try ?? 0) >= 0 ? "text-finance-income" : "text-finance-expense"}
            />
          </div>

          {loading ? (
            <ChartSkeleton height={260} />
          ) : chartData.length === 0 ? (
            <p className="text-sm text-muted-foreground">Bu ayda kayıt yok.</p>
          ) : (
            <ResponsiveContainer width="100%" height={260}>
              <AreaChart data={chartData} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
                <defs>
                  <linearGradient id="mo-income" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="hsl(var(--income))" stopOpacity={0.35} />
                    <stop offset="100%" stopColor="hsl(var(--income))" stopOpacity={0} />
                  </linearGradient>
                  <linearGradient id="mo-expense" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stopColor="hsl(var(--expense))" stopOpacity={0.35} />
                    <stop offset="100%" stopColor="hsl(var(--expense))" stopOpacity={0} />
                  </linearGradient>
                </defs>
                <XAxis
                  dataKey="date"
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
                  cursor={{ stroke: "hsl(var(--border))" }}
                  contentStyle={{
                    background: "hsl(var(--popover))",
                    border: "1px solid hsl(var(--border))",
                    borderRadius: 12,
                    color: "hsl(var(--popover-foreground))",
                    fontSize: 13,
                  }}
                  formatter={(v: number, n) => [formatTRY(v, true), n as string]}
                />
                <Area
                  type="monotone"
                  dataKey="Gelir"
                  stroke="hsl(var(--income))"
                  strokeWidth={2}
                  fill="url(#mo-income)"
                />
                <Area
                  type="monotone"
                  dataKey="Gider"
                  stroke="hsl(var(--expense))"
                  strokeWidth={2}
                  fill="url(#mo-expense)"
                />
              </AreaChart>
            </ResponsiveContainer>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Gelir Kaynakları</CardTitle>
          <CardDescription>Bu ay kategoriye göre gelir dağılımı</CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <TableSkeleton rows={4} cols={3} />
          ) : !incomeSources || incomeSources.sources.length === 0 ? (
            <p className="text-sm text-muted-foreground">Bu ay gelir kaydı yok.</p>
          ) : (
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="pb-2 font-medium">Kaynak</th>
                  <th className="pb-2 text-right font-medium">Tutar</th>
                  <th className="pb-2 text-right font-medium">Pay</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {incomeSources.sources.map((s) => (
                  <tr key={s.category_id}>
                    <td className="py-2">
                      <span className="inline-flex items-center gap-2">
                        <span
                          className="h-2.5 w-2.5 rounded-full"
                          style={{ background: s.color_hex }}
                        />
                        {s.name}
                      </span>
                    </td>
                    <td className="py-2 text-right font-medium tabular-nums text-finance-income">
                      {formatTRY(s.amount_try, true)}
                    </td>
                    <td className="py-2 text-right tabular-nums text-muted-foreground">
                      {sourceTotal > 0 ? `${((s.amount_try / sourceTotal) * 100).toFixed(1)}%` : "—"}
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
