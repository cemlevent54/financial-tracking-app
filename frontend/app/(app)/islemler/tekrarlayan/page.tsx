import { RecurringRuleManager } from "@/components/transactions/recurring-rule-manager";

export default function TekrarlayanKurallarPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">
          Tekrarlayan Kurallar
        </h2>
        <p className="text-sm text-muted-foreground">
          Her ay/yıl otomatik tekrarlanan gelir ve gider kurallarını yönet.
        </p>
      </div>
      <RecurringRuleManager />
    </div>
  );
}
