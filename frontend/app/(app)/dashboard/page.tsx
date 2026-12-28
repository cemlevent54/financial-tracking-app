"use client";

import { Suspense, useEffect, useMemo, useState } from "react";
import { useRouter, usePathname, useSearchParams } from "next/navigation";
import { Landmark, ArrowUpRight, ArrowDownRight, Wallet, CreditCard } from "lucide-react";
import { toast } from "sonner";
import { AIInsightCard } from "@/components/ai/ai-insight-card";
import { StatCard } from "@/components/dashboard/stat-card";
import { NetWorthChart } from "@/components/dashboard/net-worth-chart";
import { CategoryDonut } from "@/components/dashboard/category-donut";
import { DashboardRangePicker } from "@/components/dashboard/range-picker";
import { GoalProgress } from "@/components/goals/goal-progress";
import { QuickAdd } from "@/components/transactions/quick-add";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { dashboardApi, type DashboardSummary } from "@/lib/api/dashboard";
import { computeRange, rangeLabel, type RangePreset } from "@/lib/date-range";
import { useAuth } from "@/lib/auth-context";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import { DonutSkeleton, ListSkeleton, PageSkeleton } from "@/components/ui/skeletons";

const DEFAULT_PRESET: RangePreset = "month";

function DashboardPageInner() {
  const { accessToken } = useAuth();
  const { formatTRY, formatNative, currency } = useCurrencyDisplay();
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();

  const urlPreset = (searchParams.get("range") as RangePreset | null) ?? DEFAULT_PRESET;
  const urlFrom = searchParams.get("from") ?? "";
  const urlTo = searchParams.get("to") ?? "";

  const { from, to } =
    urlPreset === "custom" && urlFrom && urlTo
      ? { from: urlFrom, to: urlTo }
      : computeRange(urlPreset);

  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [refreshKey, setRefreshKey] = useState(0);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      setLoading(true);
      try {
        const res = await dashboardApi.summary(accessToken, { from, to });
        setSummary(res?.data ?? null);
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Özet yüklenemedi");
      } finally {
        setLoading(false);
      }
    })();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, from, to, refreshKey]);

  function onRangeChange(preset: RangePreset, customFrom: string, customTo: string) {
    const params = new URLSearchParams();
    params.set("range", preset);
    if (preset === "custom") {
      params.set("from", customFrom);
      params.set("to", customTo);
    }
    router.replace(`${pathname}?${params.toString()}`);
  }

  const label = useMemo(() => rangeLabel(urlPreset, from, to), [urlPreset, from, to]);

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Başlık */}
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h2 className="font-display text-2xl font-semibold tracking-tight">Merhaba 👋</h2>
          <p className="text-sm text-muted-foreground">{label} özeti</p>
        </div>
        <DashboardRangePicker preset={urlPreset} from={from} to={to} onChange={onRangeChange} />
      </div>

      <QuickAdd onCreated={() => setRefreshKey((k) => k + 1)} />

      <AIInsightCard />

      {/* İstatistik kartları */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          loading={loading}
          label="Net Varlık"
          value={summary?.current_net_worth_try ?? 0}
          icon={<Landmark className="h-4 w-4" />}
          accent="text-primary"
        />
        <StatCard
          loading={loading}
          label="Gelir"
          value={summary?.total_income_try ?? 0}
          icon={<ArrowUpRight className="h-4 w-4" />}
          accent="text-finance-income"
          delta={
            summary && summary.pending_income_try > 0
              ? `+${formatTRY(summary.pending_income_try)} bekliyor`
              : undefined
          }
          deltaTone="muted"
        />
        <StatCard
          loading={loading}
          label="Gider"
          value={summary?.total_expense_try ?? 0}
          icon={<ArrowDownRight className="h-4 w-4" />}
          accent="text-finance-expense"
          delta={
            summary && summary.pending_expense_try > 0
              ? `+${formatTRY(summary.pending_expense_try)} bekliyor`
              : undefined
          }
          deltaTone="muted"
        />
        <StatCard
          loading={loading}
          label="Net Nakit Akışı"
          value={summary?.net_cash_flow_try ?? 0}
          icon={<Wallet className="h-4 w-4" />}
          accent={
            (summary?.net_cash_flow_try ?? 0) >= 0 ? "text-finance-income" : "text-finance-expense"
          }
        />
      </div>

      {/* Grafikler */}
      <div className="grid gap-4 lg:grid-cols-3">
        <Card className="lg:col-span-2">
          <CardHeader>
            <CardTitle>Net Varlık Trendi</CardTitle>
            <CardDescription>Son 6 kayıt · {currency}</CardDescription>
          </CardHeader>
          <CardContent className="pl-0">
            <NetWorthChart />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Gider Kırılımı</CardTitle>
            <CardDescription>{label} · kategoriye göre</CardDescription>
          </CardHeader>
          <CardContent>
            {loading ? <DonutSkeleton /> : <CategoryDonut data={summary?.expense_by_category ?? []} />}
          </CardContent>
        </Card>
      </div>

      {/* Finansal hedefler */}
      <GoalProgress />

      {/* Yaklaşan ödemeler */}
      <Card>
        <CardHeader>
          <CardTitle>Yaklaşan Ödemeler</CardTitle>
          <CardDescription>Son ödeme tarihi yaklaşan kredi kartı ekstreleri</CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <ListSkeleton rows={2} />
          ) : !summary || summary.upcoming_payments.length === 0 ? (
            <p className="text-sm text-muted-foreground">Yaklaşan ödeme yok.</p>
          ) : (
            <ul className="divide-y">
              {summary.upcoming_payments.map((p) => (
                <li key={p.credit_card_balance_id} className="flex items-center gap-3 py-3">
                  <span className="grid h-9 w-9 place-items-center rounded-full bg-finance-debt/10 text-finance-debt">
                    <CreditCard className="h-4 w-4" />
                  </span>
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">{p.credit_card_name}</p>
                    <p className="text-xs text-muted-foreground">
                      Son ödeme {new Date(p.due_date).toLocaleDateString("tr-TR")}
                    </p>
                  </div>
                  <span className="ml-auto font-medium tabular-nums text-finance-debt">
                    {formatNative(p.balance, p.currency)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}

export default function DashboardPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={0} />}>
      <DashboardPageInner />
    </Suspense>
  );
}
