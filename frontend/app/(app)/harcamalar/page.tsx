import { ExpensesAnalysis } from "@/components/analytics/expenses-analysis";

export default function HarcamalarPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Harcamalar</h2>
        <p className="text-sm text-muted-foreground">
          Giderlerini haftalık veya aylık bazda kategoriye göre incele.
        </p>
      </div>
      <ExpensesAnalysis />
    </div>
  );
}
