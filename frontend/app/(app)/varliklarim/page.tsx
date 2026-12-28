"use client";

import { Suspense, useState } from "react";
import { CreditCard, TrendingUp, Wallet } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { NetWorthSummary } from "@/components/net-worth/net-worth-summary";
import { NetWorthTrend } from "@/components/net-worth/net-worth-trend";
import { InvestmentManager } from "@/components/investments/investment-manager";
import { PriceAlertManager } from "@/components/settings/price-alert-manager";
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
  // "Şimdi Hesapla" yeni kayıt ekler; altındaki trend yeniden yüklensin.
  const [trendVersion, setTrendVersion] = useState(0);
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <PageHeader
        title="Varlıklarım"
        description="Nakit, yatırım ve borçların — net varlığının tamamı tek yerde."
      />
      <NetWorthSummary onComputed={() => setTrendVersion((v) => v + 1)} />
      <NetWorthTrend key={trendVersion} />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "portfoy" && (
        <div className="space-y-6">
          <InvestmentManager />
          <PriceAlertManager />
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
