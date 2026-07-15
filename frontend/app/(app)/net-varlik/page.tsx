import { NetWorthSummary } from "@/components/net-worth/net-worth-summary";
import { NetWorthTrend } from "@/components/net-worth/net-worth-trend";

export default function NetVarlikPage() {
  return (
    <div className="mx-auto max-w-6xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Net Varlık</h2>
        <p className="text-sm text-muted-foreground">
          Nakit, yatırım ve borçlarının güncel kırılımı.
        </p>
      </div>
      <NetWorthSummary />
      <NetWorthTrend />
    </div>
  );
}
