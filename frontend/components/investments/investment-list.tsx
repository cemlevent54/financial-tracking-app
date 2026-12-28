"use client";

import {
  ChevronDown,
  ChevronUp,
  Loader2,
  Pencil,
  Plus,
  RefreshCw,
  Trash2,
  TrendingUp,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ListSkeleton } from "@/components/ui/skeletons";
import type { Account } from "@/lib/api/accounts";
import type { Category } from "@/lib/api/categories";
import type { Dividend } from "@/lib/api/dividends";
import type { ComputeTask, Investment, InvestmentType } from "@/lib/api/investments";
import { cn } from "@/lib/utils";
import { InvestmentDividends } from "./investment-dividends";
import { formatMoney } from "./investment-utils";
import { InvestmentValuePanel } from "./investment-value-panel";
import type { InvestmentPanelState } from "./use-investment-panel";

// Backend'deki substring classification'ıyla aynı mantık (LIKE '%hisse%' /
// '%fon%') — sadece Hisse/Fon tipleri için piyasa (BIST/ABD) rozeti göster,
// Döviz/Altın'da instrument_market'in bir anlamı yok.
function isHisseOrFonType(typeName: string | undefined) {
  if (!typeName) return false;
  const lower = typeName.toLowerCase();
  return lower.includes("hisse") || lower.includes("fon");
}

/** Yatırımlar kartı: satırlar, toplu hesaplama ve satır altında açılan panel. */
export function InvestmentList({
  investments,
  types,
  dividends,
  accounts,
  categories,
  loading,
  panel,
  computingAll,
  computeTask,
  deletingId,
  onComputeAll,
  onCreate,
  onEdit,
  onDelete,
  onDividendsChanged,
}: {
  investments: Investment[];
  types: InvestmentType[];
  dividends: Dividend[];
  accounts: Account[];
  categories: Category[];
  loading: boolean;
  panel: InvestmentPanelState;
  computingAll: boolean;
  computeTask: ComputeTask | null;
  deletingId: string | null;
  onComputeAll: () => void;
  onCreate: () => void;
  onEdit: (inv: Investment) => void;
  onDelete: (id: string) => void;
  onDividendsChanged: () => Promise<void>;
}) {
  const { expandedId, toggleExpand, panelTab, setPanelTab, valuesByInvestment } = panel;
  const activeAccounts = accounts.filter((a) => a.is_active);

  return (
    <Card>
      <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3 space-y-0 pb-4">
        <div>
          <CardTitle>Yatırımlar</CardTitle>
          <CardDescription className="mt-1">
            Değer, adet ve temettü girişleri için yatırımın satırını aç.
          </CardDescription>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={onComputeAll}
            disabled={computingAll || loading}
          >
            {computingAll ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <RefreshCw className="h-4 w-4" />
            )}
            {computeTask && computeTask.total > 0
              ? `Hesaplanıyor (${computeTask.processed}/${computeTask.total})`
              : "Tümünü Hesapla"}
          </Button>
          <Button size="sm" onClick={onCreate}>
            <Plus className="h-4 w-4" />
            Yatırım Ekle
          </Button>
        </div>
      </CardHeader>
      <CardContent>
        {loading ? (
          <ListSkeleton rows={4} />
        ) : investments.length === 0 ? (
          <div className="flex flex-col items-center gap-3 py-8 text-center">
            <span className="grid h-10 w-10 place-items-center rounded-full bg-muted text-muted-foreground">
              <TrendingUp className="h-5 w-5" />
            </span>
            <div className="space-y-1">
              <p className="font-medium">Henüz yatırım yok</p>
              <p className="text-sm text-muted-foreground">
                Hisse, fon, BES, döviz veya altın varlıklarını ekleyerek portföyünü takip etmeye başla.
              </p>
            </div>
            <Button size="sm" onClick={onCreate}>
              <Plus className="h-4 w-4" />
              İlk yatırımını ekle
            </Button>
          </div>
        ) : (
          <ul className="divide-y">
            {investments.map((inv) => {
              const type = types.find((t) => t.id === inv.investment_type_id);
              const values = valuesByInvestment[inv.id];
              // "Değerler" paneli açılıp taze veri çekildiyse onu, yoksa
              // liste endpoint'inin döndürdüğü latest_value'yu kullan —
              // panel hiç açılmasa bile satırda güncel değer görünsün.
              const latestValue = values?.[0]?.value ?? inv.latest_value ?? null;
              // symbol_code'lu yatırımların (otomatik fiyatlanan Hisse/Fon/
              // Döviz/Altın) değeri her zaman TRY olarak hesaplanır — bu
              // yatırımın kendi para birimi (ör. Döviz için USD) sadece adet
              // takibi içindir, hesaplanan değer için geçerli değildir.
              const valueCurrency: Account["currency"] = inv.symbol_code ? "TRY" : inv.currency;
              const expanded = expandedId === inv.id;
              const invDividends = dividends.filter((d) => d.investment_id === inv.id);

              return (
                <li key={inv.id} className="py-3">
                  <div className="flex flex-wrap items-center gap-3">
                    <button
                      type="button"
                      onClick={() => toggleExpand(inv)}
                      aria-expanded={expanded}
                      className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1 text-left"
                    >
                      <span
                        className="h-3 w-3 shrink-0 rounded-full"
                        style={{ backgroundColor: type?.color_hex ?? "#94A3B8" }}
                      />
                      <span className="font-medium">{inv.name}</span>
                      {type && <span className="text-sm text-muted-foreground">{type.name}</span>}
                      {inv.custody_name && (
                        <span className="text-xs text-muted-foreground">{inv.custody_name}</span>
                      )}
                      {inv.symbol_code && (
                        <span className="rounded-full border px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
                          {inv.symbol_code}
                        </span>
                      )}
                      {isHisseOrFonType(type?.name) && inv.instrument_market && (
                        <span className="rounded-full border px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                          {inv.instrument_market === "US" ? "ABD" : "BIST"}
                        </span>
                      )}
                    </button>
                    {latestValue != null && (
                      <span className="text-sm font-semibold tabular-nums">
                        {formatMoney(latestValue, valueCurrency)}
                      </span>
                    )}
                    <div className="flex gap-1">
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label={expanded ? "Detayı kapat" : "Detayı aç"}
                        onClick={() => toggleExpand(inv)}
                      >
                        {expanded ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />}
                      </Button>
                      <Button size="icon" variant="ghost" aria-label="Düzenle" onClick={() => onEdit(inv)}>
                        <Pencil className="h-4 w-4" />
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label="Sil"
                        onClick={() => onDelete(inv.id)}
                        disabled={deletingId === inv.id}
                      >
                        {deletingId === inv.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4 text-destructive" />
                        )}
                      </Button>
                    </div>
                  </div>

                  {expanded && (
                    <div className="mt-3 space-y-3 rounded-md border bg-muted/30 p-3">
                      <div role="tablist" className="flex gap-1 rounded-lg bg-muted/60 p-0.5 text-sm sm:w-fit">
                        {(
                          [
                            ["values", inv.symbol_code ? "Adet ve Değer" : "Değer"],
                            ["dividends", `Temettüler${invDividends.length ? ` (${invDividends.length})` : ""}`],
                          ] as const
                        ).map(([key, label]) => (
                          <button
                            key={key}
                            type="button"
                            role="tab"
                            aria-selected={panelTab === key}
                            onClick={() => setPanelTab(key)}
                            className={cn(
                              "flex-1 rounded-md px-3 py-1.5 font-medium transition-colors sm:flex-none",
                              panelTab === key
                                ? "bg-background text-foreground shadow-sm"
                                : "text-muted-foreground hover:text-foreground",
                            )}
                          >
                            {label}
                          </button>
                        ))}
                      </div>

                      {panelTab === "dividends" ? (
                        <InvestmentDividends
                          investment={inv}
                          dividends={invDividends}
                          accounts={activeAccounts}
                          onChanged={onDividendsChanged}
                        />
                      ) : (
                        <InvestmentValuePanel
                          investment={inv}
                          valueCurrency={valueCurrency}
                          accounts={accounts}
                          categories={categories}
                          panel={panel}
                        />
                      )}
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
