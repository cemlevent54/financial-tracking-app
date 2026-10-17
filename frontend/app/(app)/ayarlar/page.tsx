"use client";

import { Suspense } from "react";
import { Bell, History, Plug, Tags } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { CategoryManager } from "@/components/settings/category-manager";
import { InvestmentTypeManager } from "@/components/investments/investment-type-manager";
import { NotificationSettings } from "@/components/settings/notification-settings";
import { PriceAlertManager } from "@/components/settings/price-alert-manager";
import { ApiKeyManager } from "@/components/settings/api-key-manager";
import { LLMKeyManager } from "@/components/settings/llm-key-manager";
import { AuditLogView } from "@/components/settings/audit-log-view";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "kategoriler", label: "Kategoriler", icon: Tags },
  { key: "bildirimler", label: "Bildirimler", icon: Bell },
  { key: "entegrasyonlar", label: "Entegrasyonlar", icon: Plug },
  { key: "hesap-gecmisi", label: "Hesap Geçmişi", icon: History },
] as const satisfies readonly TabDef[];

function AyarlarInner() {
  const [tab, setTab] = useUrlTab(tabs, "kategoriler");
  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <PageHeader title="Ayarlar" description="Gelir/gider kategorileri ve yatırım türleri, bildirimler, entegrasyonlar ve hesap geçmişi." />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "kategoriler" && (
        <div className="space-y-6">
          <CategoryManager />
          <InvestmentTypeManager />
        </div>
      )}
      {tab === "bildirimler" && (
        <div className="space-y-6">
          <NotificationSettings />
          <PriceAlertManager />
        </div>
      )}
      {tab === "entegrasyonlar" && (
        <div className="space-y-6">
          <LLMKeyManager />
          <ApiKeyManager />
        </div>
      )}
      {tab === "hesap-gecmisi" && <AuditLogView />}
    </div>
  );
}

export default function AyarlarPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={4} />}>
      <AyarlarInner />
    </Suspense>
  );
}
