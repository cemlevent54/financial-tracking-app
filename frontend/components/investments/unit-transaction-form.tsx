"use client";

import { Loader2, Plus } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import type { Account } from "@/lib/api/accounts";
import type { Category } from "@/lib/api/categories";
import type { Investment } from "@/lib/api/investments";
import type { InvestmentPanelState } from "./use-investment-panel";

/** Kodlu yatırımlarda alış/satış adet hareketi; istenirse nakit hesaba transfer yansıtır. */
export function UnitTransactionForm({
  investment: inv,
  accounts,
  categories,
  panel,
}: {
  investment: Investment;
  accounts: Account[];
  categories: Category[];
  panel: InvestmentPanelState;
}) {
  const { unitTxForm, setUnitTxForm, addingUnitTx, onAddUnitTransaction } = panel;

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onAddUnitTransaction(inv);
      }}
      className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4 sm:items-end"
    >
      <div className="space-y-1">
        <Label htmlFor={`qty-type-${inv.id}`}>İşlem Yönü</Label>
        <select
          id={`qty-type-${inv.id}`}
          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
          value={unitTxForm.type}
          onChange={(e) =>
            setUnitTxForm((f) => ({ ...f, type: e.target.value as "buy" | "sell", categoryId: "" }))
          }
        >
          <option value="buy">Alış (+)</option>
          <option value="sell">Satış (-)</option>
        </select>
      </div>
      <div className="space-y-1">
        <Label htmlFor={`qty-${inv.id}`}>Adet</Label>
        <Input
          id={`qty-${inv.id}`}
          type="number"
          step="0.0001"
          min="0.0001"
          placeholder="ör. 40"
          value={unitTxForm.quantity}
          onChange={(e) => {
            const val = e.target.value;
            setUnitTxForm((f) => {
              let newTotal = f.totalAmount;
              if (val && f.unitPrice) {
                newTotal = (parseFloat(val) * parseFloat(f.unitPrice)).toFixed(2);
              }
              return { ...f, quantity: val, totalAmount: newTotal };
            });
          }}
          required
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`qty-price-${inv.id}`}>Birim Fiyat (Ops.)</Label>
        <Input
          id={`qty-price-${inv.id}`}
          type="number"
          step="0.01"
          min="0"
          placeholder="ör. 3.50"
          value={unitTxForm.unitPrice}
          onChange={(e) => {
            const val = e.target.value;
            setUnitTxForm((f) => {
              let newQty = f.quantity;
              let newTotal = f.totalAmount;
              if (val && f.quantity) {
                newTotal = (parseFloat(f.quantity) * parseFloat(val)).toFixed(2);
              } else if (val && f.totalAmount && !f.quantity) {
                newQty = (parseFloat(f.totalAmount) / parseFloat(val)).toFixed(4);
              }
              return { ...f, unitPrice: val, quantity: newQty, totalAmount: newTotal };
            });
          }}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`qty-total-${inv.id}`}>Toplam Tutar (Ops.)</Label>
        <Input
          id={`qty-total-${inv.id}`}
          type="number"
          step="0.01"
          min="0"
          placeholder="ör. 150"
          value={unitTxForm.totalAmount}
          onChange={(e) => {
            const val = e.target.value;
            setUnitTxForm((f) => {
              let newQty = f.quantity;
              if (val && f.unitPrice) {
                newQty = (parseFloat(val) / parseFloat(f.unitPrice)).toFixed(4);
              }
              return { ...f, totalAmount: val, quantity: newQty };
            });
          }}
        />
      </div>
      <div className="space-y-1">
        <Label htmlFor={`qty-date-${inv.id}`}>Tarih</Label>
        <Input
          id={`qty-date-${inv.id}`}
          type="date"
          value={unitTxForm.transaction_date}
          onChange={(e) =>
            setUnitTxForm((f) => ({ ...f, transaction_date: e.target.value }))
          }
          required
        />
      </div>
      <div className="space-y-1 lg:col-span-3">
        <Label htmlFor={`qty-note-${inv.id}`}>Not (opsiyonel)</Label>
        <Input
          id={`qty-note-${inv.id}`}
          value={unitTxForm.note}
          onChange={(e) =>
            setUnitTxForm((f) => ({ ...f, note: e.target.value }))
          }
        />
      </div>

      <div className="space-y-2 lg:col-span-4 rounded-md border p-3">
        <div className="flex items-center gap-2">
          <input
            type="checkbox"
            id={`qty-sync-${inv.id}`}
            className="h-4 w-4 rounded border-gray-300"
            checked={unitTxForm.syncCash}
            onChange={(e) =>
              setUnitTxForm((f) => ({ ...f, syncCash: e.target.checked }))
            }
          />
          <Label htmlFor={`qty-sync-${inv.id}`}>
            Bu işlemi Nakit Cüzdanıma (Transfer olarak) yansıt
          </Label>
        </div>
        {unitTxForm.syncCash && (
          <div className="grid gap-2 sm:grid-cols-2 mt-2">
            <select
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              value={unitTxForm.accountId}
              onChange={(e) =>
                setUnitTxForm((f) => ({ ...f, accountId: e.target.value }))
              }
              required
            >
              <option value="" disabled>Hesap Seçin</option>
              {accounts.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                </option>
              ))}
            </select>
            <select
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              value={unitTxForm.categoryId}
              onChange={(e) =>
                setUnitTxForm((f) => ({ ...f, categoryId: e.target.value }))
              }
              required
            >
              <option value="" disabled>Kategori Seçin</option>
              {categories
                .filter((c) => c.type === "transfer")
                .map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
            </select>
            <p className="sm:col-span-2 text-xs text-muted-foreground mt-1">
              Toplam Tutar:{" "}
              {/* Kaydederken kullanılan tutarla aynı: girilen toplam, yoksa adet × fiyat. */}
              {(parseFloat(unitTxForm.totalAmount) > 0
                ? parseFloat(unitTxForm.totalAmount)
                : unitTxForm.quantity && unitTxForm.unitPrice
                  ? parseFloat(unitTxForm.quantity) * parseFloat(unitTxForm.unitPrice)
                  : 0
              ).toLocaleString("tr-TR", { maximumFractionDigits: 2 })}{" "}
              {accounts.find(a => a.id === unitTxForm.accountId)?.currency || "TRY"}
              {unitTxForm.type === "buy"
                ? " hesabınızdan portföye aktarılacak (Transfer)."
                : " portföyden hesabınıza aktarılacak (Transfer)."}
            </p>
          </div>
        )}
      </div>
      <div className="lg:col-span-4 flex justify-end">
        <Button type="submit" size="sm" disabled={addingUnitTx}>
          {addingUnitTx ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <Plus className="h-4 w-4" />
          )}
          Kaydet
        </Button>
      </div>
    </form>
  );
}
