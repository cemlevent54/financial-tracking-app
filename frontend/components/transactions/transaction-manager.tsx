"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import {
  Loader2,
  Plus,
  Trash2,
  Repeat,
  ChevronLeft,
  ChevronRight,
} from "lucide-react";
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
  transactionsApi,
  type Transaction,
  type TransactionInput,
  type TransactionFilter,
} from "@/lib/api/transactions";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";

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

const emptyForm: TransactionInput = {
  type: "expense",
  category_id: "",
  account_id: "",
  amount: 0,
  currency: "TRY",
  transaction_date: todayISO(),
  status: "paid",
  note: "",
};

const PAGE_SIZE_OPTIONS = [10, 20, 50];

export function TransactionManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [transactions, setTransactions] = useState<Transaction[]>([]);
  const [categories, setCategories] = useState<Category[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [togglingId, setTogglingId] = useState<string | null>(null);

  const [amountInput, setAmountInput] = useState("");
  const [form, setForm] = useState<TransactionInput>(emptyForm);
  const [filter, setFilter] = useState<TransactionFilter>({});
  const [dialogOpen, setDialogOpen] = useState(false);

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);

  useEffect(() => {
    if (!accessToken) return;
    loadLookups();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  useEffect(() => {
    if (!accessToken) return;
    loadTransactions();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, filter]);

  useEffect(() => {
    setPage(1);
  }, [filter, pageSize]);

  async function loadLookups() {
    if (!accessToken) return;
    try {
      const [catRes, accRes] = await Promise.all([
        categoriesApi.list(accessToken),
        accountsApi.list(accessToken),
      ]);
      setCategories(catRes?.data ?? []);
      setAccounts(accRes?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kategori/hesap listesi yüklenemedi");
    }
  }

  async function loadTransactions() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await transactionsApi.list(accessToken, filter);
      setTransactions(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "İşlemler yüklenemedi");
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
      await transactionsApi.create(accessToken, {
        ...form,
        amount,
        account_id: form.account_id || null,
        note: form.note && form.note.trim() !== "" ? form.note : null,
      });
      toast.success("İşlem eklendi");
      setForm(emptyForm);
      setAmountInput("");
      setDialogOpen(false);
      await loadTransactions();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "İşlem eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  async function onToggleStatus(t: Transaction) {
    if (!accessToken) return;
    const next = t.status === "paid" ? "pending" : "paid";
    setTogglingId(t.id);
    try {
      await transactionsApi.updateStatus(accessToken, t.id, next);
      await loadTransactions();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Durum güncellenemedi");
    } finally {
      setTogglingId(null);
    }
  }

  async function onDelete(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu işlemi silmek istediğine emin misin?"))) return;
    setDeletingId(id);
    try {
      await transactionsApi.remove(accessToken, id);
      toast.success("İşlem silindi");
      await loadTransactions();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "İşlem silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  function categoryName(id: string) {
    return categories.find((c) => c.id === id)?.name ?? "—";
  }

  const formCategories = categories.filter((c) => c.type === form.type);

  const totalPages = Math.max(1, Math.ceil(transactions.length / pageSize));
  const currentPage = Math.min(page, totalPages);
  const pageStart = (currentPage - 1) * pageSize;
  const pageItems = transactions.slice(pageStart, pageStart + pageSize);

  return (
    <>
    <Card>
      <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3 space-y-0">
        <div>
          <CardTitle>İşlemler</CardTitle>
          <CardDescription>Gelir ve gider kayıtları.</CardDescription>
        </div>
        <div className="flex flex-wrap gap-2">
          <Button asChild variant="outline" size="sm">
            <Link href="/islemler/tekrarlayan">
              <Repeat className="h-4 w-4" />
              Tekrarlayan Kurallar
            </Link>
          </Button>
          <Dialog open={dialogOpen} onOpenChange={setDialogOpen}>
            <Button size="sm" onClick={() => setDialogOpen(true)}>
              <Plus className="h-4 w-4" />
              Yeni İşlem Ekle
            </Button>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Yeni İşlem</DialogTitle>
                <DialogDescription>Gelir veya gider kaydı ekle.</DialogDescription>
              </DialogHeader>
              <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="tx-type">Tip</Label>
                  <select
                    id="tx-type"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.type}
                    onChange={(e) =>
                      setForm((f) => ({
                        ...f,
                        type: e.target.value as Transaction["type"],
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
                  <Label htmlFor="tx-category">Kategori</Label>
                  <select
                    id="tx-category"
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
                  <Label htmlFor="tx-account">Hesap (opsiyonel)</Label>
                  <select
                    id="tx-account"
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
                  <Label htmlFor="tx-amount">Tutar</Label>
                  <Input
                    id="tx-amount"
                    type="number"
                    step="0.01"
                    placeholder="0.00"
                    value={amountInput}
                    onChange={(e) => setAmountInput(e.target.value)}
                    required
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="tx-currency">Para Birimi</Label>
                  <select
                    id="tx-currency"
                    className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                    value={form.currency}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, currency: e.target.value as Transaction["currency"] }))
                    }
                  >
                    <option value="TRY">TRY</option>
                    <option value="USD">USD</option>
                  </select>
                </div>
                <div className="space-y-2">
                  <Label htmlFor="tx-date">Tarih</Label>
                  <Input
                    id="tx-date"
                    type="date"
                    value={form.transaction_date}
                    onChange={(e) => setForm((f) => ({ ...f, transaction_date: e.target.value }))}
                    required
                  />
                </div>
                <div className="space-y-2 sm:col-span-2">
                  <Label htmlFor="tx-note">Not (opsiyonel)</Label>
                  <Input
                    id="tx-note"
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
      <CardContent className="space-y-4">
        <div className="grid gap-3 sm:grid-cols-4">
          <select
            className="h-10 rounded-md border border-input bg-background px-2 text-sm"
            value={filter.type ?? ""}
            onChange={(e) =>
              setFilter((f) => ({
                ...f,
                type: (e.target.value || undefined) as Transaction["type"] | undefined,
              }))
            }
          >
            <option value="">Tüm tipler</option>
            <option value="income">Gelir</option>
            <option value="expense">Gider</option>
            <option value="transfer">Transfer</option>
          </select>
          <select
            className="h-10 rounded-md border border-input bg-background px-2 text-sm"
            value={filter.category_id ?? ""}
            onChange={(e) =>
              setFilter((f) => ({ ...f, category_id: e.target.value || undefined }))
            }
          >
            <option value="">Tüm kategoriler</option>
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
          <Input
            type="date"
            value={filter.from ?? ""}
            onChange={(e) => setFilter((f) => ({ ...f, from: e.target.value || undefined }))}
          />
          <Input
            type="date"
            value={filter.to ?? ""}
            onChange={(e) => setFilter((f) => ({ ...f, to: e.target.value || undefined }))}
          />
        </div>

        <div className="overflow-x-auto">
          {loading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
          ) : transactions.length === 0 ? (
            <p className="text-sm text-muted-foreground">Kayıt bulunamadı.</p>
          ) : (
            <ul className="min-w-[560px] divide-y">
              {pageItems.map((t) => {
                const colorClass = t.is_recurring
                  ? "text-finance-subscription"
                  : t.type === "income"
                    ? "text-finance-income"
                    : t.type === "transfer"
                      ? "text-finance-transfer"
                      : "text-finance-expense";
                const dotClass = t.is_recurring
                  ? "bg-finance-subscription"
                  : t.type === "income"
                    ? "bg-finance-income"
                    : t.type === "transfer"
                      ? "bg-finance-transfer"
                      : "bg-finance-expense";
                return (
                  <li key={t.id} className="flex flex-wrap items-center gap-3 py-3">
                    <span className={`h-2.5 w-2.5 shrink-0 rounded-full ${dotClass}`} />
                    <span className="text-sm text-muted-foreground">
                      {new Date(t.transaction_date).toLocaleDateString("tr-TR")}
                    </span>
                    <span className="font-medium">{categoryName(t.category_id)}</span>
                    <button
                      type="button"
                      onClick={() => onToggleStatus(t)}
                      disabled={togglingId === t.id}
                    >
                      <Badge variant={t.status === "paid" ? "default" : "secondary"}>
                        {togglingId === t.id ? (
                          <Loader2 className="h-3 w-3 animate-spin" />
                        ) : t.status === "paid" ? (
                          "Ödendi"
                        ) : (
                          "Bekliyor"
                        )}
                      </Badge>
                    </button>
                    {t.note && (
                      <span className="truncate text-sm text-muted-foreground">{t.note}</span>
                    )}
                    <span className={`ml-auto font-medium tabular-nums ${colorClass}`}>
                      {t.type === "income" || (t.type === "transfer" && t.transfer_direction === "in")
                        ? "+"
                        : "-"}
                      {formatMoney(t.amount, t.currency)}
                    </span>
                    <Button
                      size="icon"
                      variant="ghost"
                      onClick={() => onDelete(t.id)}
                      disabled={deletingId === t.id}
                    >
                      {deletingId === t.id ? (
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
        </div>

        {transactions.length > 0 && (
          <div className="flex flex-wrap items-center justify-between gap-3 border-t pt-4 text-sm">
            <div className="flex items-center gap-2">
              <span className="text-muted-foreground">Sayfa başına:</span>
              <select
                className="h-9 rounded-md border border-input bg-background px-2 text-sm"
                value={pageSize}
                onChange={(e) => setPageSize(Number(e.target.value))}
              >
                {PAGE_SIZE_OPTIONS.map((n) => (
                  <option key={n} value={n}>
                    {n}
                  </option>
                ))}
              </select>
            </div>
            <div className="flex items-center gap-2">
              <span className="text-muted-foreground">
                Sayfa {currentPage} / {totalPages} · {transactions.length} kayıt
              </span>
              <Button
                size="icon"
                variant="outline"
                onClick={() => setPage((p) => Math.max(1, p - 1))}
                disabled={currentPage <= 1}
              >
                <ChevronLeft className="h-4 w-4" />
              </Button>
              <Button
                size="icon"
                variant="outline"
                onClick={() => setPage((p) => Math.min(totalPages, p + 1))}
                disabled={currentPage >= totalPages}
              >
                <ChevronRight className="h-4 w-4" />
              </Button>
            </div>
          </div>
        )}
      </CardContent>
    </Card>
    {confirmDialog}
    </>
  );
}
