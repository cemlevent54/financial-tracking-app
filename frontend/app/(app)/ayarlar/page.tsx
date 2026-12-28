"use client";

import { Suspense } from "react";
import { Plug, Tags } from "lucide-react";
import { PageHeader, TabBar, useUrlTab, type TabDef } from "@/components/layout/url-tabs";
import { CategoryManager } from "@/components/settings/category-manager";
import { InvestmentTypeManager } from "@/components/investments/investment-type-manager";
import { NotificationSettings } from "@/components/settings/notification-settings";
import { ApiKeyManager } from "@/components/settings/api-key-manager";
import { LLMKeyManager } from "@/components/settings/llm-key-manager";
import { PageSkeleton } from "@/components/ui/skeletons";

const tabs = [
  { key: "kategoriler", label: "Kategoriler", icon: Tags },
  { key: "baglantilar", label: "Bağlantılar", icon: Plug },
] as const satisfies readonly TabDef[];

function AyarlarInner() {
  const [tab, setTab] = useUrlTab(tabs, "kategoriler");
  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <PageHeader title="Ayarlar" description="Gelir/gider kategorileri ve yatırım türleri; Telegram, yapay zeka ve API bağlantıları." />
      <TabBar tabs={tabs} active={tab} onChange={setTab} />
      {tab === "kategoriler" && (
        <div className="space-y-6">
          <CategoryManager />
          <InvestmentTypeManager />
        </div>
      )}
      {tab === "baglantilar" && (
        <div className="space-y-6">
          <NotificationSettings />
          <LLMKeyManager />
          <ApiKeyManager />
        </div>
      )}
    </div>
  );
}

export default function AyarlarPage() {
  return (
    <Suspense fallback={<PageSkeleton tabs={2} />}>
      <AyarlarInner />
    </Suspense>
  );
}
