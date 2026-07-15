"use client";

import { useEffect, useState } from "react";
import { Landmark, ArrowUpRight, ArrowDownRight, Wallet, CreditCard } from "lucide-react";
import { toast } from "sonner";
import { StatCard } from "@/components/dashboard/stat-card";
import { NetWorthChart } from "@/components/dashboard/net-worth-chart";
import { CategoryDonut } from "@/components/dashboard/category-donut";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { dashboardApi, type DashboardSummary } from "@/lib/api/dashboard";
import { useAuth } from "@/lib/auth-context";

function formatMoney(value: number, currency: "TRY" | "USD" = "TRY") {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

export default function DashboardPage() {
  const { accessToken } = useAuth();
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      setLoading(true);
      try {
        const res = await dashboardApi.summary(accessToken);
        setSummary(res?.data ?? null);
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Özet yüklenemedi");
      } finally {
        setLoading(false);
      }
    })();
  }, [accessToken]);

  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Başlık */}
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Merhaba 👋</h2>
        <p className="text-sm text-muted-foreground">
          {summary ? `${summary.month} özeti` : "Bu ay özeti"}
        </p>
      </div>

      {/* İstatistik kartları */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Net Varlık"
          value={summary?.current_net_worth_try ?? 0}
          icon={<Landmark className="h-4 w-4" />}
          accent="text-primary"
        />
        <StatCard
          label="Bu Ay Gelir"
          value={summary?.total_income_try ?? 0}
          icon={<ArrowUpRight className="h-4 w-4" />}
          accent="text-finance-income"
          delta={
            summary && summary.pending_income_try > 0
              ? `+${formatMoney(summary.pending_income_try)} bekliyor`
              : undefined
          }
          deltaTone="muted"
        />
        <StatCard
          label="Bu Ay Gider"
          value={summary?.total_expense_try ?? 0}
          icon={<ArrowDownRight className="h-4 w-4" />}
          accent="text-finance-expense"
          delta={
            summary && summary.pending_expense_try > 0
              ? `+${formatMoney(summary.pending_expense_try)} bekliyor`
              : undefined
          }
          deltaTone="muted"
        />
        <StatCard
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
            <CardDescription>Son 6 ay · TRY</CardDescription>
          </CardHeader>
          <CardContent className="pl-0">
            <NetWorthChart />
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Gider Kırılımı</CardTitle>
            <CardDescription>Bu ay · kategoriye göre</CardDescription>
          </CardHeader>
          <CardContent>
            <CategoryDonut data={summary?.expense_by_category ?? []} />
          </CardContent>
        </Card>
      </div>

      {/* Yaklaşan ödemeler */}
      <Card>
        <CardHeader>
          <CardTitle>Yaklaşan Ödemeler</CardTitle>
          <CardDescription>Son ödeme tarihi yaklaşan kredi kartı ekstreleri</CardDescription>
        </CardHeader>
        <CardContent>
          {loading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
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
                    {formatMoney(p.balance, p.currency)}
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
