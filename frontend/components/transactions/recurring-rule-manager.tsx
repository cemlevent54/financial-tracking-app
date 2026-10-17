"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Loader2, Plus, Trash2, Pencil, Check, X, ArrowLeftRight } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  recurringRulesApi,
  type RecurringRule,
  type RecurringRuleInput,
} from "@/lib/api/recurring-rules";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { useConfirm } from "@/hooks/use-confirm";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { ListSkeleton } from "@/components/ui/skeletons";

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

function formatMoney(value: number, currency: Account["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

const frequencyLabels: Record<RecurringRule["frequency"], string> = {
  monthly: "Aylık",
  yearly: "Yıllık",
};

const emptyForm: RecurringRuleInput = {
  type: "expense",
  category_id: "",
  account_id: "",
  amount: 0,
  currency: "TRY",
  frequency: "monthly",
  day_of_month: 1,
  start_date: todayISO(),
  end_date: "",
  note: "",
};

export function RecurringRuleManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [rules, setRules] = useState<RecurringRule[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [dialogOpen, setDialogOpen] = useState(false);

  const [amountInput, setAmountInput] = useState("");
  const [form, setForm] = useState<RecurringRuleInput>(emptyForm);

  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<RecurringRuleInput>(emptyForm);
  const [editAmountInput, setEditAmountInput] = useState("");
  const [savingId, setSavingId] = useState<string | null>(null);

  useEffect(() => {
    if (!accessToken) return;
    loadAll();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function loadAll() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const [ruleRes, catRes, accRes] = await Promise.all([
        recurringRulesApi.list(accessToken),
        categoriesApi.list(accessToken),
        accountsApi.list(accessToken),
      ]);
      setRules(ruleRes?.data ?? []);
      setCategories(catRes?.data ?? []);
      setAccounts(accRes?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Tekrarlayan kurallar yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const amount = parseFloat(amountInput);
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error("Geçerli bir tutar gir");
      return;
    }
    if (!form.category_id) {
      toast.error("Kategori seç");
      return;
    }
    setCreating(true);
    try {
      await recurringRulesApi.create(accessToken, {
        ...form,
        amount,
        account_id: form.account_id || null,
        end_date: form.end_date && form.end_date !== "" ? form.end_date : null,
        note: form.note && form.note.trim() !== "" ? form.note : null,
      });
      toast.success("Tekrarlayan kural eklendi");
      setForm(emptyForm);
      setAmountInput("");
      setDialogOpen(false);
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kural eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  function startEdit(r: RecurringRule) {
    setEditingId(r.id);
    setEditForm({
      type: r.type,
      category_id: r.category_id,
      account_id: r.account_id ?? "",
      amount: r.amount,
      currency: r.currency,
      frequency: r.frequency,
      day_of_month: r.day_of_month,
      start_date: r.start_date.slice(0, 10),
      end_date: r.end_date ? r.end_date.slice(0, 10) : "",
      note: r.note ?? "",
    });
    setEditAmountInput(String(r.amount));
  }

  function cancelEdit() {
    setEditingId(null);
    setEditForm(emptyForm);
    setEditAmountInput("");
  }

  async function onSaveEdit(id: string) {
    if (!accessToken) return;
    const amount = parseFloat(editAmountInput);
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error("Geçerli bir tutar gir");
      return;
    }
    if (!editForm.category_id) {
      toast.error("Kategori seç");
      return;
    }
    setSavingId(id);
    try {
      await recurringRulesApi.update(accessToken, id, {
        ...editForm,
        amount,
        account_id: editForm.account_id || null,
        end_date: editForm.end_date && editForm.end_date !== "" ? editForm.end_date : null,
        note: editForm.note && editForm.note.trim() !== "" ? editForm.note : null,
      });
      toast.success("Kural güncellendi");
      cancelEdit();
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kural güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  async function onDelete(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu tekrarlayan kuralı silmek istediğine emin misin?"))) return;
    setDeletingId(id);
    try {
      await recurringRulesApi.remove(accessToken, id);
      toast.success("Kural silindi");
      await loadAll();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kural silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  function categoryName(id: string) {
    return categories.find((c) => c.id === id)?.name ?? "—";
  }

  const formCategories = categories.filter((c) => c.type === form.type);
  const editFormCategories = categories.filter((c) => c.type === editForm.type);

  return (
    <>
    <Card>
      <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3 space-y-0">
        <div>
          <CardTitle>Tekrarlayan Kurallar</CardTitle>
          <CardDescription>
            Her ay/yıl otomatik tekrarlanan gelir veya gider tanımla — abonelikler bordo/mor renkte
            işlem listesinde görünür.
          </CardDescription>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button asChild variant="outline" size="sm">
            <Link href="/islemler">
              <ArrowLeftRight className="h-4 w-4" />
              İşlemler
            </Link>
          </Button>
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <Button size="sm" onClick={() => setDialogOpen(true)}>
              <Plus className="h-4 w-4" />
              Tekrarlayan Kural Ekle
            </Button>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Yeni Tekrarlayan Kural</DialogTitle>
                <DialogDescription>
                  Her ay/yıl otomatik tekrarlanacak gelir veya gider tanımla.
                </DialogDescription>
              </DialogHeader>
              <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="rr-type">Tip</Label>
                  <select
                    id="rr-type"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.type}
                    onChange={(e) =>
                      setForm((f) => ({
                        ...f,
                        type: e.target.value as RecurringRule["type"],
                        category_id: "",
                      }))
                    }
                  >
                    <option value="expense">Gider</option>
                    <option value="income">Gelir</option>
                    <option value="transfer">Transfer</option>
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-category">Kategori</Label>
                  <select
                    id="rr-category"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.category_id}
                    onChange={(e) => setForm((f) => ({ ...f, category_id: e.target.value }))}
                    required
                  >
                    <option value="" disabled>
                      Seç
                    </option>
                    {formCategories.map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-account">Hesap (opsiyonel)</Label>
                  <select
                    id="rr-account"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.account_id ?? ""}
                    onChange={(e) => setForm((f) => ({ ...f, account_id: e.target.value }))}
                  >
                    <option value="">Yok</option>
                    {accounts.map((a) => (
                      <option key={a.id} value={a.id}>
                        {a.name}
                      </option>
                    ))}
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-amount">Tutar</Label>
                  <Input
                    id="rr-amount"
                    type="number"
                    step="0.01"
                    placeholder="0.00"
                    value={amountInput}
                    onChange={(e) => setAmountInput(e.target.value)}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-frequency">Sıklık</Label>
                  <select
                    id="rr-frequency"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.frequency}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, frequency: e.target.value as RecurringRule["frequency"] }))
                    }
                  >
                    <option value="monthly">Aylık</option>
                    <option value="yearly">Yıllık</option>
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-day">Ayın Günü</Label>
                  <Input
                    id="rr-day"
                    type="number"
                    min={1}
                    max={31}
                    value={form.day_of_month}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, day_of_month: Number(e.target.value) }))
                    }
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-start">Başlangıç</Label>
                  <Input
                    id="rr-start"
                    type="date"
                    value={form.start_date}
                    onChange={(e) => setForm((f) => ({ ...f, start_date: e.target.value }))}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="rr-end">Bitiş (opsiyonel)</Label>
                  <Input
                    id="rr-end"
                    type="date"
                    value={form.end_date ?? ""}
                    onChange={(e) => setForm((f) => ({ ...f, end_date: e.target.value }))}
                  />
                </div>
                <div className="space-y-2 sm:col-span-2">
                  <Label htmlFor="rr-note">Not (opsiyonel)</Label>
                  <Input
                    id="rr-note"
                    value={form.note ?? ""}
                    onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))}
                  />
                </div>
                <Button type="submit" disabled={creating} className="sm:col-span-2">
                  {creating ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <Plus className="h-4 w-4" />
                  )}
                  Kaydet
                </Button>
              </form>
            </DialogContent>
          </Dialog>
        </div>
      </CardHeader>
      <CardContent>
        <div className="overflow-x-auto">
          {loading ? (
            <ListSkeleton rows={3} />
          ) : rules.length === 0 ? (
            <p className="text-sm text-muted-foreground">Henüz tekrarlayan kural eklenmedi.</p>
          ) : (
            <ul className="min-w-[560px] divide-y">
              {rules.map((r) =>
                editingId === r.id ? (
                  <li key={r.id} className="py-3">
                    <div className="grid gap-2 sm:grid-cols-3 lg:grid-cols-7 sm:items-end">
                      <div className="space-y-1">
                        <Label>Tip</Label>
                        <select
                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                          value={editForm.type}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              type: e.target.value as RecurringRule["type"],
                              category_id: "",
                            }))
                          }
                        >
                          <option value="expense">Gider</option>
                          <option value="income">Gelir</option>
                          <option value="transfer">Transfer</option>
                        </select>
                      </div>
                      <div className="space-y-1">
                        <Label>Kategori</Label>
                        <select
                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                          value={editForm.category_id}
                          onChange={(e) => setEditForm((f) => ({ ...f, category_id: e.target.value }))}
                        >
                          <option value="" disabled>
                            Seç
                          </option>
                          {editFormCategories.map((c) => (
                            <option key={c.id} value={c.id}>
                              {c.name}
                            </option>
                          ))}
                        </select>
                      </div>
                      <div className="space-y-1">
                        <Label>Hesap</Label>
                        <select
                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                          value={editForm.account_id ?? ""}
                          onChange={(e) => setEditForm((f) => ({ ...f, account_id: e.target.value }))}
                        >
                          <option value="">Yok</option>
                          {accounts.map((a) => (
                            <option key={a.id} value={a.id}>
                              {a.name}
                            </option>
                          ))}
                        </select>
                      </div>
                      <div className="space-y-1">
                        <Label>Tutar</Label>
                        <Input
                          type="number"
                          step="0.01"
                          value={editAmountInput}
                          onChange={(e) => setEditAmountInput(e.target.value)}
                        />
                      </div>
                      <div className="space-y-1">
                        <Label>Sıklık</Label>
                        <select
                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                          value={editForm.frequency}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              frequency: e.target.value as RecurringRule["frequency"],
                            }))
                          }
                        >
                          <option value="monthly">Aylık</option>
                          <option value="yearly">Yıllık</option>
                        </select>
                      </div>
                      <div className="space-y-1">
                        <Label>Ayın Günü</Label>
                        <Input
                          type="number"
                          min={1}
                          max={31}
                          value={editForm.day_of_month}
                          onChange={(e) =>
                            setEditForm((f) => ({ ...f, day_of_month: Number(e.target.value) }))
                          }
                        />
                      </div>
                      <div className="space-y-1">
                        <Label>Başlangıç</Label>
                        <Input
                          type="date"
                          value={editForm.start_date}
                          onChange={(e) => setEditForm((f) => ({ ...f, start_date: e.target.value }))}
                        />
                      </div>
                      <div className="space-y-1">
                        <Label>Bitiş (opsiyonel)</Label>
                        <Input
                          type="date"
                          value={editForm.end_date ?? ""}
                          onChange={(e) => setEditForm((f) => ({ ...f, end_date: e.target.value }))}
                        />
                      </div>
                      <div className="space-y-1 sm:col-span-2 lg:col-span-3">
                        <Label>Not (opsiyonel)</Label>
                        <Input
                          value={editForm.note ?? ""}
                          onChange={(e) => setEditForm((f) => ({ ...f, note: e.target.value }))}
                        />
                      </div>
                      <div className="flex gap-1">
                        <Button
                          size="icon"
                          variant="ghost"
                          onClick={() => onSaveEdit(r.id)}
                          disabled={savingId === r.id}
                        >
                          {savingId === r.id ? (
                            <Loader2 className="h-4 w-4 animate-spin" />
                          ) : (
                            <Check className="h-4 w-4" />
                          )}
                        </Button>
                        <Button size="icon" variant="ghost" onClick={cancelEdit}>
                          <X className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </li>
                ) : (
                  <li key={r.id} className="flex flex-wrap items-center gap-3 py-3">
                    <span className="h-2.5 w-2.5 shrink-0 rounded-full bg-finance-subscription" />
                    <span className="font-medium">{categoryName(r.category_id)}</span>
                    <Badge variant="secondary">{frequencyLabels[r.frequency]}</Badge>
                    <span className="text-sm text-muted-foreground">
                      her ayın {r.day_of_month}. günü
                    </span>
                    <span className="text-sm text-muted-foreground">
                      {new Date(r.start_date).toLocaleDateString("tr-TR")}
                      {r.end_date ? ` – ${new Date(r.end_date).toLocaleDateString("tr-TR")}` : ""}
                    </span>
                    {r.note && (
                      <span className="truncate text-sm text-muted-foreground">{r.note}</span>
                    )}
                    <span className="ml-auto font-medium tabular-nums text-finance-subscription">
                      {r.type === "income" ? "+" : "-"}
                      {formatMoney(r.amount, r.currency)}
                    </span>
                    <Button size="icon" variant="ghost" onClick={() => startEdit(r)}>
                      <Pencil className="h-4 w-4" />
                    </Button>
                    <Button
                      size="icon"
                      variant="ghost"
                      onClick={() => onDelete(r.id)}
                      disabled={deletingId === r.id}
                    >
                      {deletingId === r.id ? (
                        <Loader2 className="h-4 w-4 animate-spin" />
                      ) : (
                        <Trash2 className="h-4 w-4 text-destructive" />
                      )}
                    </Button>
                  </li>
                )
              )}
            </ul>
          )}
        </div>
      </CardContent>
    </Card>
    {confirmDialog}
    </>
  );
}
