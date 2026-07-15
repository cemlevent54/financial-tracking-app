import { MonthlyOverviewView } from "@/components/analytics/monthly-overview";

export default function AylikGenelBakisPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Aylık Genel Bakış</h2>
        <p className="text-sm text-muted-foreground">
          Seçtiğin ay için gelir/gider akışı ve gelir kaynak dağılımı.
        </p>
      </div>
      <MonthlyOverviewView />
    </div>
  );
}
