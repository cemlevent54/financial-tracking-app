"use client";

import { Loader2, RefreshCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Skeleton } from "@/components/ui/skeleton";
import { LoadingRegion } from "@/components/ui/skeletons";
import { useCurrencyDisplay } from "@/lib/currency-display-context";

export interface AllocationSlice {
  id: string;
  name: string;
  color_hex: string;
  /** TRY cinsinden değer. */
  value: number;
}

function Tile({ label, children, action }: { label: string; children: React.ReactNode; action?: React.ReactNode }) {
  return (
    <div className="rounded-xl border bg-card p-5">
      <div className="flex items-center justify-between gap-2">
        <p className="text-sm text-muted-foreground">{label}</p>
        {action}
      </div>
      <div className="mt-3">{children}</div>
    </div>
  );
}

/** Portföyün tek bakışta özeti: toplam değer, son 12 ay temettü, türlere göre dağılım. */
export function PortfolioSummary({
  loading,
  totalTRY,
  missingUsdRate,
  dividends12mTRY,
  missingDividendRate,
  allocation,
  onSyncDividends,
  syncingDividends,
}: {
  loading: boolean;
  totalTRY: number;
  missingUsdRate: boolean;
  dividends12mTRY: number;
  missingDividendRate: boolean;
  allocation: AllocationSlice[];
  onSyncDividends: () => void;
  syncingDividends: boolean;
}) {
  const { formatTRY } = useCurrencyDisplay();
  const allocTotal = allocation.reduce((s, a) => s + a.value, 0);
  const sorted = [...allocation].sort((a, b) => b.value - a.value);

  if (loading) {
    return (
      <LoadingRegion className="grid gap-4 md:grid-cols-[1fr_1fr_1.5fr]">
        {[0, 1, 2].map((i) => (
          <div key={i} className="rounded-xl border bg-card p-5">
            <Skeleton className="h-4 w-28" />
            <Skeleton className="mt-4 h-7 w-36" />
            {i === 2 && <Skeleton className="mt-3 h-2 w-full rounded-full" />}
          </div>
        ))}
      </LoadingRegion>
    );
  }

  return (
    <div className="grid gap-4 md:grid-cols-[1fr_1fr_1.5fr]">
      <Tile label="Toplam Portföy Değeri">
        <p className="font-display text-2xl font-semibold tabular-nums">{formatTRY(totalTRY)}</p>
        {missingUsdRate && (
          <p className="mt-1 text-xs text-muted-foreground">USDTRY kuru yok; USD yatırımlar dahil edilmedi.</p>
        )}
      </Tile>

      <Tile
        label="Temettü (12 ay)"
        action={
          <Button
            size="sm"
            variant="ghost"
            className="h-7 px-2 text-xs"
            onClick={onSyncDividends}
            disabled={syncingDividends}
            title="ABD hisselerinin temettülerini Finnhub'dan çek"
          >
            {syncingDividends ? <Loader2 className="h-3 w-3 animate-spin" /> : <RefreshCw className="h-3 w-3" />}
            ABD&apos;den çek
          </Button>
        }
      >
        <p className="font-display text-2xl font-semibold tabular-nums text-finance-income">
          {formatTRY(dividends12mTRY)}
        </p>
        {missingDividendRate && (
          <p className="mt-1 text-xs text-muted-foreground">USDTRY kuru yok; USD temettüler dahil edilmedi.</p>
        )}
      </Tile>

      <Tile label="Dağılım">
        {sorted.length === 0 ? (
          <p className="text-sm text-muted-foreground">Değeri girilmiş yatırım yok.</p>
        ) : (
          <div className="space-y-3">
            <div className="flex h-2.5 w-full overflow-hidden rounded-full bg-muted" role="img" aria-label="Türlere göre dağılım">
              {sorted.map((a) => (
                <div
                  key={a.id}
                  style={{ width: `${(a.value / allocTotal) * 100}%`, backgroundColor: a.color_hex }}
                />
              ))}
            </div>
            <ul className="flex flex-wrap gap-x-4 gap-y-1 text-xs">
              {sorted.map((a) => (
                <li key={a.id} className="flex items-center gap-1.5">
                  <span className="h-2 w-2 rounded-full" style={{ backgroundColor: a.color_hex }} />
                  <span className="text-muted-foreground">{a.name}</span>
                  <span className="font-medium tabular-nums">%{Math.round((a.value / allocTotal) * 100)}</span>
                </li>
              ))}
            </ul>
          </div>
        )}
      </Tile>
    </div>
  );
}
