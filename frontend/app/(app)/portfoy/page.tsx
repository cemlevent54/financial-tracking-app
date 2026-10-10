import { InvestmentManager } from "@/components/investments/investment-manager";
import { DividendManager } from "@/components/dividends/dividend-manager";

export default function PortfoyPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Portföy</h2>
        <p className="text-sm text-muted-foreground">
          Yatırımlarını türüne göre takip et, güncel değerlerini gir.
        </p>
      </div>
      <InvestmentManager />
      <DividendManager />
    </div>
  );
}
