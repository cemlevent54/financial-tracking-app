import {
  Landmark,
  ArrowUpRight,
  ArrowDownRight,
  CreditCard,
} from "lucide-react";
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
import { Badge } from "@/components/ui/badge";
import { recentTxns, summary } from "@/lib/mock";
import { formatTRY } from "@/lib/format";

export default function DashboardPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      {/* Başlık */}
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <h2 className="font-display text-2xl font-semibold tracking-tight">
            Merhaba 👋
          </h2>
          <p className="text-sm text-muted-foreground">Temmuz 2026 özeti</p>
        </div>
        <Badge variant="secondary" className="font-normal">
          örnek veri
        </Badge>
      </div>

      {/* İstatistik kartları */}
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard
          label="Net Varlık"
          value={summary.netWorth}
          icon={<Landmark className="h-4 w-4" />}
          accent="text-primary"
          delta="+%12,4 bu ay"
          deltaTone="up"
        />
        <StatCard
          label="Bu Ay Gelir"
          value={summary.income}
          icon={<ArrowUpRight className="h-4 w-4" />}
          accent="text-finance-income"
          delta="+%8,1 geçen aya göre"
          deltaTone="up"
        />
        <StatCard
          label="Bu Ay Gider"
          value={summary.expense}
          icon={<ArrowDownRight className="h-4 w-4" />}
          accent="text-finance-expense"
          delta="−%3,4 geçen aya göre"
          deltaTone="down"
        />
        <StatCard
          label="Kredi Kartı Borcu"
          value={summary.cardDebt}
          icon={<CreditCard className="h-4 w-4" />}
          accent="text-finance-debt"
          delta="Son ödeme 12 gün sonra"
          deltaTone="muted"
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
            <CategoryDonut />
          </CardContent>
        </Card>
      </div>

      {/* Son işlemler */}
      <Card>
        <CardHeader>
          <CardTitle>Son İşlemler</CardTitle>
          <CardDescription>En son eklenen 5 kayıt</CardDescription>
        </CardHeader>
        <CardContent>
          <ul className="divide-y">
            {recentTxns.map((t) => (
              <li key={t.id} className="flex items-center gap-3 py-3">
                <span
                  className={
                    t.type === "income"
                      ? "grid h-9 w-9 place-items-center rounded-full bg-finance-income/10 text-finance-income"
                      : "grid h-9 w-9 place-items-center rounded-full bg-finance-expense/10 text-finance-expense"
                  }
                >
                  {t.type === "income" ? (
                    <ArrowUpRight className="h-4 w-4" />
                  ) : (
                    <ArrowDownRight className="h-4 w-4" />
                  )}
                </span>
                <div className="min-w-0">
                  <p className="truncate text-sm font-medium">{t.title}</p>
                  <p className="text-xs text-muted-foreground">
                    {t.category} · {t.date}
                  </p>
                </div>
                <span
                  className={
                    t.type === "income"
                      ? "ml-auto font-medium tabular-nums text-finance-income"
                      : "ml-auto font-medium tabular-nums"
                  }
                >
                  {t.amount > 0 ? "+" : ""}
                  {formatTRY(t.amount)}
                </span>
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>
    </div>
  );
}
