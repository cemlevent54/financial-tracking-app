"use client";

import { Suspense } from "react";
import { CreditCard, TrendingUp, Wallet } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { NetWorthSummary } from "@/components/net-worth/net-worth-summary";
import { AIInsightCard } from "@/components/ai/ai-insight-card";
import { InvestmentManager } from "@/components/investments/investment-manager";
import { DividendManager } from "@/components/dividends/dividend-manager";
import { AccountManager } from "@/components/settings/account-manager";
import { CreditCardManager } from "@/components/credit-cards/credit-card-manager";
import { DebtManager } from "@/components/debts/debt-manager";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "portfoy", label: "Portföy", icon: TrendingUp },
  { key: "nakit", label: "Nakit", icon: Wallet },
  { key: "borclar", label: "Kartlar ve Borçlar", icon: CreditCard },
] as const satisfies readonly TabDef[];

function VarliklarimInner() {
  const [tab, setTab] = useUrlTab(tabs, "portfoy");
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <PageHeader
        title="Varlıklarım"
        description="Nakit, yatırım ve borçların — net varlığının tamamı tek yerde."
      />
      <NetWorthSummary />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "portfoy" && (
        <div className="space-y-6">
          <AIInsightCard />
          <InvestmentManager />
          <DividendManager />
        </div>
      )}
      {tab === "nakit" && <AccountManager />}
      {tab === "borclar" && (
        <div className="space-y-6">
          <CreditCardManager />
          <DebtManager />
        </div>
      )}
    </div>
  );
}

export default function VarliklarimPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={3} />}>
      <VarliklarimInner />
    </Suspense>
  );
}
