"use client";

import { useEffect, useState } from "react";
import { ChevronDown, ChevronUp, Loader2, Pencil, Trash2, X, Check, Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  accountsApi,
  type Account,
  type AccountInput,
  type CashBalance,
} from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { ListSkeleton } from "@/components/ui/skeletons";

const typeLabels: Record<Account["account_type"], string> = {
  cash: "Nakit",
  other: "Diğer",
};

const emptyForm: AccountInput = {
  name: "",
  account_type: "cash",
  currency: "TRY",
};

function formatMoney(value: number, currency: Account["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

export function AccountManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [form, setForm] = useState<AccountInput>(emptyForm);

  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<AccountInput>(emptyForm);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [balancesByAccount, setBalancesByAccount] = useState<Record<string, CashBalance[]>>({});
  const [balancesLoading, setBalancesLoading] = useState(false);
  const [balanceForm, setBalanceForm] = useState({ balance: "", balance_date: todayISO(), note: "" });
  const [addingBalance, setAddingBalance] = useState(false);

  useEffect(() => {
    if (!accessToken) return;
    loadAccounts();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function loadAccounts() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await accountsApi.list(accessToken);
      setAccounts(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hesaplar yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setCreating(true);
    try {
      await accountsApi.create(accessToken, form);
      toast.success("Hesap eklendi");
      setForm(emptyForm);
      await loadAccounts();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hesap eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  function startEdit(a: Account) {
    setEditingId(a.id);
    setEditForm({ name: a.name, account_type: a.account_type, currency: a.currency });
  }

  function cancelEdit() {
    setEditingId(null);
    setEditForm(emptyForm);
  }

  async function onSaveEdit(id: string) {
    if (!accessToken) return;
    setSavingId(id);
    try {
      await accountsApi.update(accessToken, id, editForm);
      toast.success("Hesap güncellendi");
      cancelEdit();
      await loadAccounts();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hesap güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  async function onDelete(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu hesabı silmek istediğine emin misin?"))) return;
    setDeletingId(id);
    try {
      await accountsApi.remove(accessToken, id);
      toast.success("Hesap silindi");
      if (expandedId === id) setExpandedId(null);
      await loadAccounts();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hesap silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  async function toggleExpand(account: Account) {
    if (expandedId === account.id) {
      setExpandedId(null);
      return;
    }
    setExpandedId(account.id);
    setBalanceForm({ balance: "", balance_date: todayISO(), note: "" });
    if (!accessToken || balancesByAccount[account.id]) return;
    setBalancesLoading(true);
    try {
      const res = await accountsApi.listBalances(accessToken, account.id);
      setBalancesByAccount((prev) => ({ ...prev, [account.id]: res?.data ?? [] }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Bakiye geçmişi yüklenemedi");
    } finally {
      setBalancesLoading(false);
    }
  }

  async function onAddBalance(account: Account) {
    if (!accessToken) return;
    const amount = parseFloat(balanceForm.balance);
    if (Number.isNaN(amount)) {
      toast.error("Geçerli bir tutar gir");
      return;
    }
    setAddingBalance(true);
    try {
      await accountsApi.addBalance(accessToken, account.id, {
        balance: amount,
        currency: account.currency,
        balance_date: balanceForm.balance_date,
        note: balanceForm.note.trim() === "" ? null : balanceForm.note,
      });
      toast.success("Bakiye kaydedildi");
      setBalanceForm({ balance: "", balance_date: todayISO(), note: "" });
      const res = await accountsApi.listBalances(accessToken, account.id);
      setBalancesByAccount((prev) => ({ ...prev, [account.id]: res?.data ?? [] }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Bakiye kaydedilemedi");
    } finally {
      setAddingBalance(false);
    }
  }

  return (
    <>
    <Card>
      <CardHeader>
        <CardTitle>Hesaplar</CardTitle>
        <CardDescription>Nakit hesaplarını ve güncel bakiyelerini yönet.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form
          onSubmit={onCreate}
          className="grid gap-3 sm:grid-cols-[1fr_140px_100px_auto] sm:items-end"
        >
          <div className="space-y-2">
            <Label htmlFor="new-acc-name">İsim</Label>
            <Input
              id="new-acc-name"
              placeholder="ör. Ana Kasa"
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-acc-type">Tip</Label>
            <select
              id="new-acc-type"
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              value={form.account_type}
              onChange={(e) =>
                setForm((f) => ({ ...f, account_type: e.target.value as Account["account_type"] }))
              }
            >
              <option value="cash">Nakit</option>
              <option value="other">Diğer</option>
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-acc-currency">Para Birimi</Label>
            <select
              id="new-acc-currency"
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              value={form.currency}
              onChange={(e) =>
                setForm((f) => ({ ...f, currency: e.target.value as Account["currency"] }))
              }
            >
              <option value="TRY">TRY</option>
              <option value="USD">USD</option>
            </select>
          </div>
          <Button type="submit" disabled={creating}>
            {creating ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Plus className="h-4 w-4" />
            )}
            Ekle
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={3} />
        ) : accounts.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz hesap eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {accounts.map((a) => {
              const balances = balancesByAccount[a.id];
              const latest = balances?.[0];
              const expanded = expandedId === a.id;

              return (
                <li key={a.id} className="py-3">
                  <div className="flex flex-wrap items-center gap-3">
                    {editingId === a.id ? (
                      <>
                        <Input
                          className="w-40"
                          value={editForm.name}
                          onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                        />
                        <select
                          className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                          value={editForm.account_type}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              account_type: e.target.value as Account["account_type"],
                            }))
                          }
                        >
                          <option value="cash">Nakit</option>
                          <option value="other">Diğer</option>
                        </select>
                        <select
                          className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                          value={editForm.currency}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              currency: e.target.value as Account["currency"],
                            }))
                          }
                        >
                          <option value="TRY">TRY</option>
                          <option value="USD">USD</option>
                        </select>
                        <div className="ml-auto flex gap-1">
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => onSaveEdit(a.id)}
                            disabled={savingId === a.id}
                          >
                            {savingId === a.id ? (
                              <Loader2 className="h-4 w-4 animate-spin" />
                            ) : (
                              <Check className="h-4 w-4" />
                            )}
                          </Button>
                          <Button size="icon" variant="ghost" onClick={cancelEdit}>
                            <X className="h-4 w-4" />
                          </Button>
                        </div>
                      </>
                    ) : (
                      <>
                        <span className="font-medium">{a.name}</span>
                        <Badge variant="secondary">{typeLabels[a.account_type]}</Badge>
                        <Badge variant="outline">{a.currency}</Badge>
                        {latest && (
                          <span className="text-sm font-medium tabular-nums text-muted-foreground">
                            {formatMoney(latest.balance, latest.currency)}
                          </span>
                        )}
                        <div className="ml-auto flex gap-1">
                          <Button size="sm" variant="ghost" onClick={() => toggleExpand(a)}>
                            Bakiyeler
                            {expanded ? (
                              <ChevronUp className="h-4 w-4" />
                            ) : (
                              <ChevronDown className="h-4 w-4" />
                            )}
                          </Button>
                          <Button size="icon" variant="ghost" onClick={() => startEdit(a)}>
                            <Pencil className="h-4 w-4" />
                          </Button>
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => onDelete(a.id)}
                            disabled={deletingId === a.id}
                          >
                            {deletingId === a.id ? (
                              <Loader2 className="h-4 w-4 animate-spin" />
                            ) : (
                              <Trash2 className="h-4 w-4 text-destructive" />
                            )}
                          </Button>
                        </div>
                      </>
                    )}
                  </div>

                  {expanded && (
                    <div className="mt-3 space-y-3 rounded-md border bg-muted/30 p-3">
                      <form
                        onSubmit={(e) => {
                          e.preventDefault();
                          onAddBalance(a);
                        }}
                        className="grid gap-2 sm:grid-cols-[1fr_1fr_1fr_auto] sm:items-end"
                      >
                        <div className="space-y-1">
                          <Label htmlFor={`bal-amount-${a.id}`}>Bakiye</Label>
                          <Input
                            id={`bal-amount-${a.id}`}
                            type="number"
                            step="0.01"
                            placeholder="0.00"
                            value={balanceForm.balance}
                            onChange={(e) =>
                              setBalanceForm((f) => ({ ...f, balance: e.target.value }))
                            }
                            required
                          />
                        </div>
                        <div className="space-y-1">
                          <Label htmlFor={`bal-date-${a.id}`}>Tarih</Label>
                          <Input
                            id={`bal-date-${a.id}`}
                            type="date"
                            value={balanceForm.balance_date}
                            onChange={(e) =>
                              setBalanceForm((f) => ({ ...f, balance_date: e.target.value }))
                            }
                            required
                          />
                        </div>
                        <div className="space-y-1">
                          <Label htmlFor={`bal-note-${a.id}`}>Not (opsiyonel)</Label>
                          <Input
                            id={`bal-note-${a.id}`}
                            value={balanceForm.note}
                            onChange={(e) =>
                              setBalanceForm((f) => ({ ...f, note: e.target.value }))
                            }
                          />
                        </div>
                        <Button type="submit" size="sm" disabled={addingBalance}>
                          {addingBalance ? (
                            <Loader2 className="h-4 w-4 animate-spin" />
                          ) : (
                            <Plus className="h-4 w-4" />
                          )}
                          Kaydet
                        </Button>
                      </form>

                      {balancesLoading ? (
                        <ListSkeleton rows={2} icon={false} />
                      ) : !balances || balances.length === 0 ? (
                        <p className="text-sm text-muted-foreground">Henüz bakiye girişi yok.</p>
                      ) : (
                        <ul className="divide-y text-sm">
                          {balances.map((b) => (
                            <li key={b.id} className="flex items-center gap-3 py-2">
                              <span className="tabular-nums font-medium">
                                {formatMoney(b.balance, b.currency)}
                              </span>
                              <span className="text-muted-foreground">
                                {new Date(b.balance_date).toLocaleDateString("tr-TR")}
                              </span>
                              {b.note && (
                                <span className="ml-auto truncate text-muted-foreground">
                                  {b.note}
                                </span>
                              )}
                            </li>
                          ))}
                        </ul>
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
    {confirmDialog}
    </>
  );
}
