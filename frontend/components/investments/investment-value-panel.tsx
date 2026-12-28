"use client";

import { Check, Loader2, Pencil, Plus, RefreshCw, Trash2, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { ListSkeleton } from "@/components/ui/skeletons";
import type { Account } from "@/lib/api/accounts";
import type { Category } from "@/lib/api/categories";
import type { Investment } from "@/lib/api/investments";
import { formatMoney } from "./investment-utils";
import { UnitTransactionForm } from "./unit-transaction-form";
import type { InvestmentPanelState } from "./use-investment-panel";

/** Açılan satırın "Adet ve Değer" / "Değer" sekmesi: giriş formu ve değer geçmişi. */
export function InvestmentValuePanel({
  investment: inv,
  valueCurrency,
  accounts,
  categories,
  panel,
}: {
  investment: Investment;
  valueCurrency: Account["currency"];
  accounts: Account[];
  categories: Category[];
  panel: InvestmentPanelState;
}) {
  const {
    valuesByInvestment,
    valuesLoading,
    valueForm,
    setValueForm,
    addingValue,
    onAddValue,
    editingValueId,
    editValueForm,
    setEditValueForm,
    savingValueId,
    startEditValue,
    cancelEditValue,
    onSaveEditValue,
    deletingValueId,
    onDeleteValue,
    currentQuantity,
    computingValueId,
    onComputeValue,
  } = panel;
  const values = valuesByInvestment[inv.id];

  return (
    <div className="space-y-3">
      {inv.symbol_code ? (
        <div className="space-y-3">
          <div className="flex flex-wrap items-center gap-2">
            <p className="text-xs text-muted-foreground">
              {inv.symbol_code} · Güncel adet:{" "}
              <span className="font-medium tabular-nums text-foreground">
                {currentQuantity(inv.id) ?? "…"}
              </span>{" "}
              — değer her gün 18:20'de otomatik hesaplanır, veya
              &quot;Şimdi Hesapla&quot;ya basarak anında CollectAPI/Fonoloji'den
              güncel fiyatı çekip hesaplayabilirsin.
            </p>
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="ml-auto"
              onClick={() => onComputeValue(inv)}
              disabled={computingValueId === inv.id}
            >
              {computingValueId === inv.id ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <RefreshCw className="h-4 w-4" />
              )}
              Şimdi Hesapla
            </Button>
          </div>
          <UnitTransactionForm
            investment={inv}
            accounts={accounts}
            categories={categories}
            panel={panel}
          />
        </div>
      ) : (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            onAddValue(inv);
          }}
          className="grid gap-2 sm:grid-cols-[1fr_1fr_1fr_auto] sm:items-end"
        >
          <div className="space-y-1">
            <Label htmlFor={`val-amount-${inv.id}`}>Değer</Label>
            <Input
              id={`val-amount-${inv.id}`}
              type="number"
              step="0.01"
              placeholder="0.00"
              value={valueForm.value}
              onChange={(e) =>
                setValueForm((f) => ({ ...f, value: e.target.value }))
              }
              required
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor={`val-date-${inv.id}`}>Tarih</Label>
            <Input
              id={`val-date-${inv.id}`}
              type="date"
              value={valueForm.value_date}
              onChange={(e) =>
                setValueForm((f) => ({ ...f, value_date: e.target.value }))
              }
              required
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor={`val-note-${inv.id}`}>Not (opsiyonel)</Label>
            <Input
              id={`val-note-${inv.id}`}
              value={valueForm.note}
              onChange={(e) =>
                setValueForm((f) => ({ ...f, note: e.target.value }))
              }
            />
          </div>
          <Button type="submit" size="sm" disabled={addingValue}>
            {addingValue ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Plus className="h-4 w-4" />
            )}
            Kaydet
          </Button>
        </form>
      )}

      {valuesLoading ? (
        <ListSkeleton rows={2} icon={false} />
      ) : !values || values.length === 0 ? (
        <p className="text-sm text-muted-foreground">Henüz değer girişi yok.</p>
      ) : (
        <ul className="divide-y text-sm">
          {values.map((v) =>
            editingValueId === v.id ? (
              <li key={v.id} className="flex flex-wrap items-center gap-2 py-2">
                <Input
                  className="w-28"
                  type="number"
                  step="0.01"
                  value={editValueForm.value}
                  onChange={(e) =>
                    setEditValueForm((f) => ({ ...f, value: e.target.value }))
                  }
                />
                <Input
                  className="w-36"
                  type="date"
                  value={editValueForm.value_date}
                  onChange={(e) =>
                    setEditValueForm((f) => ({ ...f, value_date: e.target.value }))
                  }
                />
                <Input
                  className="w-40"
                  placeholder="Not (opsiyonel)"
                  value={editValueForm.note}
                  onChange={(e) =>
                    setEditValueForm((f) => ({ ...f, note: e.target.value }))
                  }
                />
                <div className="ml-auto flex gap-1">
                  <Button
                    size="icon"
                    variant="ghost"
                    onClick={() => onSaveEditValue(inv, v.id)}
                    disabled={savingValueId === v.id}
                  >
                    {savingValueId === v.id ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <Check className="h-4 w-4" />
                    )}
                  </Button>
                  <Button size="icon" variant="ghost" onClick={cancelEditValue}>
                    <X className="h-4 w-4" />
                  </Button>
                </div>
              </li>
            ) : (
              <li key={v.id} className="flex items-center gap-3 py-2">
                <span className="tabular-nums font-medium">
                  {formatMoney(v.value, valueCurrency)}
                </span>
                <span className="text-muted-foreground">
                  {new Date(v.value_date).toLocaleDateString("tr-TR")}
                </span>
                {v.source === "auto" && (
                  <span className="text-xs text-muted-foreground">(otomatik)</span>
                )}
                {v.note && (
                  <span className="truncate text-muted-foreground">{v.note}</span>
                )}
                <div className="ml-auto flex gap-1">
                  <Button
                    size="icon"
                    variant="ghost"
                    onClick={() => startEditValue(v)}
                  >
                    <Pencil className="h-4 w-4" />
                  </Button>
                  <Button
                    size="icon"
                    variant="ghost"
                    onClick={() => onDeleteValue(inv, v.id)}
                    disabled={deletingValueId === v.id}
                  >
                    {deletingValueId === v.id ? (
                      <Loader2 className="h-4 w-4 animate-spin" />
                    ) : (
                      <Trash2 className="h-4 w-4 text-destructive" />
                    )}
                  </Button>
                </div>
              </li>
            )
          )}
        </ul>
      )}
    </div>
  );
}
