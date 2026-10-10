import { CreditCardManager } from "@/components/credit-cards/credit-card-manager";
import { DebtManager } from "@/components/debts/debt-manager";

export default function BorclarPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Borçlar</h2>
        <p className="text-sm text-muted-foreground">
          Kredi kartlarını, ekstre bakiyelerini ve kredi/kişisel borçlarını takip et.
        </p>
      </div>
      <CreditCardManager />
      <DebtManager />
    </div>
  );
}
