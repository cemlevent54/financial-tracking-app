"use client";

import { Suspense } from "react";
import { BarChart3, PieChart } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { MonthlyOverviewView } from "@/components/analytics/monthly-overview";
import { ExpensesAnalysis } from "@/components/analytics/expenses-analysis";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "aylik", label: "Aylık Özet", icon: BarChart3 },
  { key: "harcamalar", label: "Harcamalar", icon: PieChart },
] as const satisfies readonly TabDef[];

function RaporlarInner() {
  const [tab, setTab] = useUrlTab(tabs, "aylik");
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <PageHeader title="Raporlar" description="Gelir-gider akışı ve harcama kırılımı." />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "aylik" && <MonthlyOverviewView />}
      {tab === "harcamalar" && <ExpensesAnalysis />}
    </div>
  );
}

export default function RaporlarPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={2} />}>
      <RaporlarInner />
    </Suspense>
  );
}
