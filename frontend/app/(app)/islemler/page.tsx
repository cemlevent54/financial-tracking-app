import { TransactionManager } from "@/components/transactions/transaction-manager";

export default function IslemlerPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">İşlemler</h2>
        <p className="text-sm text-muted-foreground">
          Tüm gelir ve gider kayıtlarını gör, filtrele, yeni kayıt ekle.
        </p>
      </div>
      <TransactionManager />
    </div>
  );
}
