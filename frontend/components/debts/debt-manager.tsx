"use client";

import { useEffect, useState } from "react";
import { Check, Loader2, Pencil, Plus, Trash2, X } from "lucide-react";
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
import { debtsApi, debtTypeLabels, type Debt, type DebtInput } from "@/lib/api/debts";
import type { Account } from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { ListSkeleton } from "@/components/ui/skeletons";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

function formatMoney(value: number, currency: Account["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

type DebtForm = {
  name: string;
  debt_type: Debt["debt_type"];
  balance: string;
  currency: Account["currency"];
  lender: string;
  due_date: string;
  note: string;
};

const emptyForm: DebtForm = {
  name: "",
  debt_type: "loan",
  balance: "",
  currency: "TRY",
  lender: "",
  due_date: "",
  note: "",
};

function toInput(f: DebtForm): DebtInput | null {
  const balance = parseFloat(f.balance.replace(",", "."));
  if (Number.isNaN(balance) || balance < 0) return null;
  return {
    name: f.name.trim(),
    debt_type: f.debt_type,
    balance,
    currency: f.currency,
    lender: f.lender.trim() === "" ? null : f.lender.trim(),
    due_date: f.due_date === "" ? null : f.due_date,
    note: f.note.trim() === "" ? null : f.note.trim(),
  };
}

function fromDebt(d: Debt): DebtForm {
  return {
    name: d.name,
    debt_type: d.debt_type,
    balance: String(d.balance),
    currency: d.currency,
    lender: d.lender ?? "",
    due_date: d.due_date ? d.due_date.slice(0, 10) : "",
    note: d.note ?? "",
  };
}

/** Kredi kartı dışı borçlar (banka kredisi, kişisel borç) — net varlıktan düşülür. */
export function DebtManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [debts, setDebts] = useState<Debt[]>([]);
  const [loading, setLoading] = useState(true);
  const [form, setForm] = useState<DebtForm>(emptyForm);
  const [creating, setCreating] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<DebtForm>(emptyForm);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await debtsApi.list(accessToken);
      setDebts(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Borçlar yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const input = toInput(form);
    if (!input) {
      toast.error("Geçerli bir bakiye gir (0 veya daha büyük)");
      return;
    }
    setCreating(true);
    try {
      await debtsApi.create(accessToken, input);
      toast.success("Borç eklendi");
      setForm(emptyForm);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Borç eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  async function onSave(id: string) {
    if (!accessToken) return;
    const input = toInput(editForm);
    if (!input) {
      toast.error("Geçerli bir bakiye gir (0 veya daha büyük)");
      return;
    }
    setSavingId(id);
    try {
      await debtsApi.update(accessToken, id, input);
      toast.success("Borç güncellendi");
      setEditingId(null);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Borç güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  async function onDelete(d: Debt) {
    if (!accessToken) return;
    if (!(await confirm(`"${d.name}" borcunu silmek istediğine emin misin?`))) return;
    setDeletingId(d.id);
    try {
      await debtsApi.delete(accessToken, d.id);
      toast.success("Borç silindi");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Borç silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Genel Borçlar</CardTitle>
        <CardDescription>
          Banka kredisi ve kişisel borçlar. Kalan bakiye net varlıktan düşülür.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-6 sm:items-end">
          <div className="space-y-2 lg:col-span-2">
            <Label htmlFor="debt-name">İsim</Label>
            <Input
              id="debt-name"
              placeholder="ör. Konut kredisi"
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="debt-type">Tür</Label>
            <select
              id="debt-type"
              className={selectClass}
              value={form.debt_type}
              onChange={(e) => setForm((f) => ({ ...f, debt_type: e.target.value as Debt["debt_type"] }))}
            >
              <option value="loan">{debtTypeLabels.loan}</option>
              <option value="personal">{debtTypeLabels.personal}</option>
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="debt-balance">Kalan Bakiye</Label>
            <Input
              id="debt-balance"
              inputMode="decimal"
              placeholder="0,00"
              value={form.balance}
              onChange={(e) => setForm((f) => ({ ...f, balance: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="debt-currency">Para Birimi</Label>
            <select
              id="debt-currency"
              className={selectClass}
              value={form.currency}
              onChange={(e) => setForm((f) => ({ ...f, currency: e.target.value as Account["currency"] }))}
            >
              <option value="TRY">TRY</option>
              <option value="USD">USD</option>
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="debt-lender">Alacaklı (opsiyonel)</Label>
            <Input
              id="debt-lender"
              placeholder="ör. Ziraat Bankası"
              value={form.lender}
              onChange={(e) => setForm((f) => ({ ...f, lender: e.target.value }))}
            />
          </div>
          <div className="space-y-2 lg:col-span-2">
            <Label htmlFor="debt-due">Vade (opsiyonel)</Label>
            <DatePicker
              id="debt-due"
              value={form.due_date}
              onChange={(v) => setForm((f) => ({ ...f, due_date: v }))}
              placeholder="Tarih seç"
            />
          </div>
          <div className="space-y-2 lg:col-span-3">
            <Label htmlFor="debt-note">Not (opsiyonel)</Label>
            <Input
              id="debt-note"
              value={form.note}
              onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))}
            />
          </div>
          <Button type="submit" disabled={creating}>
            {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            Ekle
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={3} />
        ) : debts.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz genel borç eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {debts.map((d) =>
              editingId === d.id ? (
                <li key={d.id} className="grid gap-2 py-3 sm:grid-cols-2 lg:grid-cols-6 sm:items-end">
                  <Input
                    aria-label="İsim"
                    className="lg:col-span-2"
                    value={editForm.name}
                    onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                  />
                  <select
                    aria-label="Tür"
                    className={selectClass}
                    value={editForm.debt_type}
                    onChange={(e) =>
                      setEditForm((f) => ({ ...f, debt_type: e.target.value as Debt["debt_type"] }))
                    }
                  >
                    <option value="loan">{debtTypeLabels.loan}</option>
                    <option value="personal">{debtTypeLabels.personal}</option>
                  </select>
                  <Input
                    aria-label="Kalan bakiye"
                    inputMode="decimal"
                    value={editForm.balance}
                    onChange={(e) => setEditForm((f) => ({ ...f, balance: e.target.value }))}
                  />
                  <select
                    aria-label="Para birimi"
                    className={selectClass}
                    value={editForm.currency}
                    onChange={(e) =>
                      setEditForm((f) => ({ ...f, currency: e.target.value as Account["currency"] }))
                    }
                  >
                    <option value="TRY">TRY</option>
                    <option value="USD">USD</option>
                  </select>
                  <div className="flex gap-2">
                    <Button size="icon" onClick={() => onSave(d.id)} disabled={savingId === d.id} aria-label="Kaydet">
                      {savingId === d.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}
                    </Button>
                    <Button size="icon" variant="ghost" onClick={() => setEditingId(null)} aria-label="Vazgeç">
                      <X className="h-4 w-4" />
                    </Button>
                  </div>
                </li>
              ) : (
                <li key={d.id} className="flex flex-wrap items-center gap-3 py-3">
                  <span className="font-medium">{d.name}</span>
                  <Badge variant="secondary">{debtTypeLabels[d.debt_type]}</Badge>
                  {d.lender && <span className="text-sm text-muted-foreground">{d.lender}</span>}
                  {d.due_date && (
                    <span className="text-sm text-muted-foreground">
                      Vade: {new Date(d.due_date).toLocaleDateString("tr-TR")}
                    </span>
                  )}
                  <span className="ml-auto font-medium tabular-nums text-finance-expense">
                    {formatMoney(d.balance, d.currency)}
                  </span>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label="Düzenle"
                    onClick={() => {
                      setEditingId(d.id);
                      setEditForm(fromDebt(d));
                    }}
                  >
                    <Pencil className="h-4 w-4" />
                  </Button>
                  <Button
                    size="icon"
                    variant="ghost"
                    aria-label="Sil"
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
              ),
            )}
          </ul>
        )}
      </CardContent>
      {confirmDialog}
    </Card>
  );
}
