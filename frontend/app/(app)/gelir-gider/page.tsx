import { TransactionManager } from "@/components/transactions/transaction-manager";
import { RecurringRuleManager } from "@/components/transactions/recurring-rule-manager";

export default function GelirGiderPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Gelir & Gider</h2>
        <p className="text-sm text-muted-foreground">
          Tüm gelir ve gider kayıtlarını gör, filtrele, yeni kayıt ekle.
        </p>
      </div>
      <TransactionManager />
      <RecurringRuleManager />
    </div>
  );
}
