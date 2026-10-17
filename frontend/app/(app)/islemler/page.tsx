"use client";

import { Suspense } from "react";
import { CalendarDays, List, Repeat } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { TransactionManager } from "@/components/transactions/transaction-manager";
import { CalendarView } from "@/components/calendar/calendar-view";
import { RecurringRuleManager } from "@/components/transactions/recurring-rule-manager";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "liste", label: "Liste", icon: List },
  { key: "takvim", label: "Takvim", icon: CalendarDays },
  { key: "tekrarlayan", label: "Tekrarlayan", icon: Repeat },
] as const satisfies readonly TabDef[];

function IslemlerInner() {
  const [tab, setTab] = useUrlTab(tabs, "liste");
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <PageHeader
        title="İşlemler"
        description="Gelir, gider ve transferlerin; liste ya da takvim olarak. Otomatik tekrarlananlar ayrı sekmede."
      />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "liste" && <TransactionManager />}
      {tab === "takvim" && <CalendarView />}
      {tab === "tekrarlayan" && <RecurringRuleManager />}
    </div>
  );
}

export default function IslemlerPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={3} />}>
      <IslemlerInner />
    </Suspense>
  );
}
