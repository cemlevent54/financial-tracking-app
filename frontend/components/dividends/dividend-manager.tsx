"use client";

import { useEffect, useMemo, useState } from "react";
import { Coins, Loader2, Plus, RefreshCw, Trash2, Wallet } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { dividendsApi, type Dividend } from "@/lib/api/dividends";
import { investmentsApi, type Investment } from "@/lib/api/investments";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { formatCurrency } from "@/lib/currency";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { ListSkeleton } from "@/components/ui/skeletons";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

function isoDate(d: Date) {
  return d.toISOString().slice(0, 10);
}

/** Pasif gelir (temettü) takibi: son 12 ay + yaklaşan ödemeler. */
export function DividendManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const { formatTRY, usdRate } = useCurrencyDisplay();
  const [dividends, setDividends] = useState<Dividend[]>([]);
  const [investments, setInvestments] = useState<Investment[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  // Satır bazında "kasaya yansıt" için seçilen hesap.
  const [recordAccount, setRecordAccount] = useState<Record<string, string>>({});
  const [recordingId, setRecordingId] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [syncing, setSyncing] = useState(false);
  const [creating, setCreating] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [form, setForm] = useState({
    investment_id: "",
    amount: "",
    per_share: "",
    payment_date: isoDate(new Date()),
    note: "",
    account_id: "",
  });

  const range = useMemo(() => {
    const from = new Date();
    from.setFullYear(from.getFullYear() - 1);
    const to = new Date();
    to.setMonth(to.getMonth() + 3);
    return { from: isoDate(from), to: isoDate(to) };
  }, []);

  async function load() {
    if (!accessToken) return;
    try {
      const [divRes, invRes, accRes] = await Promise.all([
        dividendsApi.list(accessToken, range),
        investmentsApi.list(accessToken),
        accountsApi.list(accessToken),
      ]);
      setDividends(divRes?.data ?? []);
      setInvestments((invRes?.data ?? []).filter((i: Investment) => i.is_active));
      setAccounts((accRes?.data ?? []).filter((a: Account) => a.is_active));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Temettüler yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  const today = isoDate(new Date());
  const received = dividends.filter((d) => d.payment_date.slice(0, 10) <= today);
  // Son 12 ayda alınan toplam (TRY'ye çevrilmiş; USD için güncel kur, kur yoksa hariç).
  const totalTRY = received.reduce((sum, d) => {
    if (d.currency === "TRY") return sum + d.amount;
    return usdRate ? sum + d.amount * usdRate : sum;
  }, 0);
  const missingRate = !usdRate && received.some((d) => d.currency === "USD");

  async function onSync() {
    if (!accessToken) return;
    setSyncing(true);
    try {
      const res = await dividendsApi.syncUS(accessToken);
      const n = res?.data?.inserted ?? 0;
      toast.success(n > 0 ? `${n} yeni temettü eklendi` : "Yeni temettü bulunamadı");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Senkronizasyon başarısız");
    } finally {
      setSyncing(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const amount = parseFloat(form.amount.replace(",", "."));
    if (!form.investment_id || Number.isNaN(amount) || amount <= 0) {
      toast.error("Yatırım seç ve 0'dan büyük bir tutar gir");
      return;
    }
    const perShare = form.per_share ? parseFloat(form.per_share.replace(",", ".")) : null;
    setCreating(true);
    try {
      await dividendsApi.create(accessToken, {
        investment_id: form.investment_id,
        amount,
        per_share: perShare && perShare > 0 ? perShare : null,
        payment_date: form.payment_date,
        note: form.note.trim() === "" ? null : form.note.trim(),
        account_id: form.account_id || null,
      });
      toast.success(form.account_id ? "Temettü kaydedildi ve kasaya yansıtıldı" : "Temettü kaydedildi");
      setForm((f) => ({ ...f, amount: "", per_share: "", note: "" }));
      await load();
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
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kasaya yansıtılamadı");
    } finally {
      setRecordingId(null);
    }
  }

  async function onDelete(d: Dividend) {
    if (!accessToken) return;
    const msg = d.transaction_id
      ? `${d.investment_name} temettü kaydı ve kasadaki bağlı gelir işlemi silinecek. Emin misin?`
      : `${d.investment_name} temettü kaydını silmek istediğine emin misin?`;
    if (!(await confirm(msg))) return;
    setDeletingId(d.id);
    try {
      await dividendsApi.delete(accessToken, d.id);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 space-y-0 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-1.5">
          <CardTitle>Pasif Gelir (Temettü)</CardTitle>
          <CardDescription>
            ABD hisseleri Finnhub&apos;dan otomatik, BIST hisseleri manuel girilir. Ödemeler takvimde de görünür.
          </CardDescription>
        </div>
        <Button variant="outline" size="sm" onClick={onSync} disabled={syncing}>
          {syncing ? <Loader2 className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
          ABD temettülerini çek
        </Button>
      </CardHeader>
      <CardContent className="space-y-5">
        <div className="rounded-lg border bg-muted/30 p-4">
          <p className="text-sm text-muted-foreground">Son 12 ayda alınan</p>
          <p className="font-display text-2xl font-semibold tabular-nums">{formatTRY(totalTRY)}</p>
          {missingRate && (
            <p className="text-xs text-muted-foreground">USDTRY kuru olmadığı için USD temettüler dahil edilmedi.</p>
          )}
        </div>

        <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-7 sm:items-end">
          <div className="space-y-2 lg:col-span-2">
            <Label htmlFor="div-inv">Yatırım</Label>
            <select
              id="div-inv"
              className={selectClass}
              value={form.investment_id}
              onChange={(e) => setForm((f) => ({ ...f, investment_id: e.target.value }))}
              required
            >
              <option value="" disabled>
                Seç
              </option>
              {investments.map((i) => (
                <option key={i.id} value={i.id}>
                  {i.name}
                  {i.symbol_code ? ` (${i.symbol_code})` : ""}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="div-amount">Toplam tutar</Label>
            <Input
              id="div-amount"
              inputMode="decimal"
              value={form.amount}
              onChange={(e) => setForm((f) => ({ ...f, amount: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="div-ps">Hisse başı (ops.)</Label>
            <Input
              id="div-ps"
              inputMode="decimal"
              value={form.per_share}
              onChange={(e) => setForm((f) => ({ ...f, per_share: e.target.value }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="div-date">Ödeme tarihi</Label>
            <DatePicker
              id="div-date"
              value={form.payment_date}
              onChange={(v) => setForm((f) => ({ ...f, payment_date: v }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="div-account">Kasaya yansıt</Label>
            <select
              id="div-account"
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
          <Button type="submit" disabled={creating}>
            {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            Ekle
          </Button>
        </form>
        <p className="-mt-2 text-xs text-muted-foreground">
          Kasaya yansıtılan temettü, seçilen hesaba &quot;Temettü&quot; kategorisinde gelir olarak yazılır
          (ödeme günü gelmemişse &quot;bekliyor&quot;). Temettü silinirse bağlı işlem de silinir.
        </p>

        {loading ? (
          <ListSkeleton rows={3} />
        ) : dividends.length === 0 ? (
          <div className="flex flex-col items-center gap-2 py-6 text-center text-sm text-muted-foreground">
            <Coins className="h-6 w-6" />
            Henüz temettü kaydı yok.
          </div>
        ) : (
          <ul className="divide-y">
            {dividends.map((d) => {
              const upcoming = d.payment_date.slice(0, 10) > today;
              return (
                <li key={d.id} className="flex flex-wrap items-center gap-3 py-3 text-sm">
                  <span className="text-muted-foreground tabular-nums">
                    {new Date(d.payment_date).toLocaleDateString("tr-TR")}
                  </span>
                  <span className="font-medium">{d.investment_name}</span>
                  {d.symbol_code && <span className="text-xs text-muted-foreground">{d.symbol_code}</span>}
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
                          {recordingId === d.id ? <Loader2 className="h-3 w-3 animate-spin" /> : <Wallet className="h-3 w-3" />}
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
      </CardContent>
      {confirmDialog}
    </Card>
  );
}
