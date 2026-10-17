"use client";

import { Suspense } from "react";
import { BarChart3, Landmark, PieChart } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { MonthlyOverviewView } from "@/components/analytics/monthly-overview";
import { ExpensesAnalysis } from "@/components/analytics/expenses-analysis";
import { NetWorthTrend } from "@/components/net-worth/net-worth-trend";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "aylik", label: "Aylık Özet", icon: BarChart3 },
  { key: "harcamalar", label: "Harcamalar", icon: PieChart },
  { key: "net-varlik", label: "Net Varlık", icon: Landmark },
] as const satisfies readonly TabDef[];

function RaporlarInner() {
  const [tab, setTab] = useUrlTab(tabs, "aylik");
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <PageHeader title="Raporlar" description="Gelir-gider akışı, harcama kırılımı ve net varlık geçmişi." />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "aylik" && <MonthlyOverviewView />}
      {tab === "harcamalar" && <ExpensesAnalysis />}
      {tab === "net-varlik" && <NetWorthTrend />}
    </div>
  );
}

export default function RaporlarPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={3} />}>
      <RaporlarInner />
    </Suspense>
  );
}
