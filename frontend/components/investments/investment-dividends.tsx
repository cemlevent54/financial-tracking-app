"use client";

import { useState } from "react";
import { Coins, Loader2, Plus, Trash2, Wallet } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { DatePicker } from "@/components/ui/date-picker";
import { dividendsApi, type Dividend } from "@/lib/api/dividends";
import type { Investment } from "@/lib/api/investments";
import type { Account } from "@/lib/api/accounts";
import { formatCurrency } from "@/lib/currency";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";

const selectClass = "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

function isoDate(d: Date) {
  return d.toISOString().slice(0, 10);
}

/**
 * Bir yatırımın temettüleri: manuel giriş (BIST vb.), liste ve kasaya yansıtma.
 * ABD hisselerinin temettüleri Finnhub'dan otomatik gelir (portföy özetindeki "Güncelle").
 */
export function InvestmentDividends({
  investment,
  dividends,
  accounts,
  onChanged,
}: {
  investment: Investment;
  dividends: Dividend[];
  /** Aktif nakit hesaplar. */
  accounts: Account[];
  onChanged: () => void | Promise<void>;
}) {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [form, setForm] = useState({
    amount: "",
    per_share: "",
    payment_date: isoDate(new Date()),
    account_id: "",
  });
  const [creating, setCreating] = useState(false);
  // Satır bazında "kasaya yansıt" için seçilen hesap.
  const [recordAccount, setRecordAccount] = useState<Record<string, string>>({});
  const [recordingId, setRecordingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const today = isoDate(new Date());

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const amount = parseFloat(form.amount.replace(",", "."));
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error("0'dan büyük bir tutar gir");
      return;
    }
    const perShare = form.per_share ? parseFloat(form.per_share.replace(",", ".")) : null;
    setCreating(true);
    try {
      await dividendsApi.create(accessToken, {
        investment_id: investment.id,
        amount,
        per_share: perShare && perShare > 0 ? perShare : null,
        payment_date: form.payment_date,
        note: null,
        account_id: form.account_id || null,
      });
      toast.success(form.account_id ? "Temettü kaydedildi ve kasaya yansıtıldı" : "Temettü kaydedildi");
      setForm((f) => ({ ...f, amount: "", per_share: "" }));
      await onChanged();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Temettü kaydedilemedi");
    } finally {
      setCreating(false);
    }
  }

  async function onRecordCash(d: Dividend) {
    if (!accessToken) return;
    const accountId = recordAccount[d.id];
    if (!accountId) {
      toast.error("Önce bir hesap seç");
      return;
    }
    setRecordingId(d.id);
    try {
      await dividendsApi.recordCash(accessToken, d.id, accountId);
      toast.success("Temettü kasaya gelir olarak yansıtıldı");
      await onChanged();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kasaya yansıtılamadı");
    } finally {
      setRecordingId(null);
    }
  }

  async function onDelete(d: Dividend) {
    if (!accessToken) return;
    const msg = d.transaction_id
      ? "Temettü kaydı ve kasadaki bağlı gelir işlemi silinecek. Emin misin?"
      : "Bu temettü kaydını silmek istediğine emin misin?";
    if (!(await confirm(msg))) return;
    setDeletingId(d.id);
    try {
      await dividendsApi.delete(accessToken, d.id);
      await onChanged();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <div className="space-y-3">
      <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5 sm:items-end">
        <div className="space-y-1">
          <Label htmlFor={`div-amount-${investment.id}`}>Toplam tutar ({investment.currency})</Label>
          <Input
            id={`div-amount-${investment.id}`}
            inputMode="decimal"
            placeholder="0,00"
            value={form.amount}
            onChange={(e) => setForm((f) => ({ ...f, amount: e.target.value }))}
            required
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor={`div-ps-${investment.id}`}>Hisse başı (ops.)</Label>
          <Input
            id={`div-ps-${investment.id}`}
            inputMode="decimal"
            value={form.per_share}
            onChange={(e) => setForm((f) => ({ ...f, per_share: e.target.value }))}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor={`div-date-${investment.id}`}>Ödeme tarihi</Label>
          <DatePicker
            id={`div-date-${investment.id}`}
            value={form.payment_date}
            onChange={(v) => setForm((f) => ({ ...f, payment_date: v }))}
          />
        </div>
        <div className="space-y-1">
          <Label htmlFor={`div-account-${investment.id}`}>Kasaya yansıt</Label>
          <select
            id={`div-account-${investment.id}`}
            className={selectClass}
            value={form.account_id}
            onChange={(e) => setForm((f) => ({ ...f, account_id: e.target.value }))}
          >
            <option value="">Yansıtma</option>
            {accounts.map((a) => (
              <option key={a.id} value={a.id}>
                {a.name} ({a.currency})
              </option>
            ))}
          </select>
        </div>
        <Button type="submit" size="sm" className="h-10" disabled={creating}>
          {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
          Temettü Ekle
        </Button>
      </form>
      <p className="text-xs text-muted-foreground">
        Kasaya yansıtılan temettü seçilen hesaba &quot;Temettü&quot; kategorisinde gelir olarak yazılır
        (ödeme günü gelmemişse &quot;bekliyor&quot;). Temettü silinirse bağlı işlem de silinir.
      </p>

      {dividends.length === 0 ? (
        <div className="flex items-center gap-2 py-2 text-sm text-muted-foreground">
          <Coins className="h-4 w-4" />
          Bu yatırım için temettü kaydı yok.
        </div>
      ) : (
        <ul className="divide-y text-sm">
          {dividends.map((d) => {
            const upcoming = d.payment_date.slice(0, 10) > today;
            return (
              <li key={d.id} className="flex flex-wrap items-center gap-2 py-2">
                <span className="tabular-nums text-muted-foreground">
                  {new Date(d.payment_date).toLocaleDateString("tr-TR")}
                </span>
                <Badge variant="secondary">{d.source === "finnhub" ? "Otomatik" : "Manuel"}</Badge>
                {upcoming && <Badge>Yaklaşan</Badge>}
                {d.transaction_id ? (
                  <Badge variant="secondary" className="gap-1">
                    <Wallet className="h-3 w-3" />
                    Kasada
                  </Badge>
                ) : (
                  accounts.length > 0 && (
                    <span className="flex items-center gap-1">
                      <select
                        aria-label="Yansıtılacak hesap"
                        className="h-8 rounded-md border border-input bg-background px-2 text-xs"
                        value={recordAccount[d.id] ?? ""}
                        onChange={(e) => setRecordAccount((r) => ({ ...r, [d.id]: e.target.value }))}
                      >
                        <option value="">Hesap seç</option>
                        {accounts.map((a) => (
                          <option key={a.id} value={a.id}>
                            {a.name}
                          </option>
                        ))}
                      </select>
                      <Button
                        size="sm"
                        variant="outline"
                        className="h-8"
                        onClick={() => onRecordCash(d)}
                        disabled={recordingId === d.id || !recordAccount[d.id]}
                      >
                        {recordingId === d.id ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : (
                          <Wallet className="h-3 w-3" />
                        )}
                        Kasaya yansıt
                      </Button>
                    </span>
                  )
                )}
                <span className="ml-auto font-medium tabular-nums text-finance-income">
                  +{formatCurrency(d.amount, d.currency)}
                </span>
                <Button
                  size="icon"
                  variant="ghost"
                  aria-label="Temettüyü sil"
                  onClick={() => onDelete(d)}
                  disabled={deletingId === d.id}
                >
                  {deletingId === d.id ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <Trash2 className="h-4 w-4 text-destructive" />
                  )}
                </Button>
              </li>
            );
          })}
        </ul>
      )}
      {confirmDialog}
    </div>
  );
}
