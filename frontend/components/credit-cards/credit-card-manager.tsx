"use client";

import { useEffect, useState } from "react";
import { ChevronDown, ChevronUp, Loader2, Trash2, Plus, Pencil, Check, X } from "lucide-react";
import { toast } from "sonner";
import {
  Area,
  AreaChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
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
import {
  creditCardsApi,
  type CreditCard,
  type CreditCardInput,
  type CreditCardBalance,
} from "@/lib/api/credit-cards";
import type { Account } from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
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

const emptyCardForm: CreditCardInput = {
  name: "",
  bank_name: "",
  statement_day: null,
  due_day: null,
};

export function CreditCardManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [cards, setCards] = useState<CreditCard[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);
  const [cardForm, setCardForm] = useState<CreditCardInput>(emptyCardForm);

  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<CreditCardInput>(emptyCardForm);
  const [savingId, setSavingId] = useState<string | null>(null);

  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [balancesByCard, setBalancesByCard] = useState<Record<string, CreditCardBalance[]>>({});
  const [balancesLoading, setBalancesLoading] = useState(false);
  const [balanceForm, setBalanceForm] = useState({
    balance: "",
    snapshot_date: todayISO(),
    due_date: "",
    status: "pending" as CreditCardBalance["status"],
    note: "",
  });
  const [addingBalance, setAddingBalance] = useState(false);
  const [togglingId, setTogglingId] = useState<string | null>(null);

  useEffect(() => {
    if (!accessToken) return;
    loadCards();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function loadCards() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await creditCardsApi.list(accessToken);
      const list: CreditCard[] = res?.data ?? [];
      setCards(list);
      const entries = await Promise.all(
        list.map(async (card) => {
          try {
            const balRes = await creditCardsApi.listBalances(accessToken, card.id);
            return [card.id, balRes?.data ?? []] as const;
          } catch {
            return [card.id, []] as const;
          }
        })
      );
      setBalancesByCard((prev) => ({ ...prev, ...Object.fromEntries(entries) }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kartlar yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreateCard(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setCreating(true);
    try {
      await creditCardsApi.create(accessToken, {
        ...cardForm,
        bank_name: cardForm.bank_name && cardForm.bank_name.trim() !== "" ? cardForm.bank_name : null,
      });
      toast.success("Kart eklendi");
      setCardForm(emptyCardForm);
      await loadCards();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kart eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  function startEdit(card: CreditCard) {
    setEditingId(card.id);
    setEditForm({
      name: card.name,
      bank_name: card.bank_name,
      statement_day: card.statement_day,
      due_day: card.due_day,
    });
  }

  function cancelEdit() {
    setEditingId(null);
    setEditForm(emptyCardForm);
  }

  async function onSaveEdit(id: string) {
    if (!accessToken) return;
    setSavingId(id);
    try {
      await creditCardsApi.update(accessToken, id, {
        ...editForm,
        bank_name: editForm.bank_name && editForm.bank_name.trim() !== "" ? editForm.bank_name : null,
      });
      toast.success("Kart güncellendi");
      cancelEdit();
      await loadCards();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kart güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  async function onDeleteCard(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu kartı silmek istediğine emin misin?"))) return;
    setDeletingId(id);
    try {
      await creditCardsApi.remove(accessToken, id);
      toast.success("Kart silindi");
      if (expandedId === id) setExpandedId(null);
      await loadCards();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kart silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  async function toggleExpand(card: CreditCard) {
    if (expandedId === card.id) {
      setExpandedId(null);
      return;
    }
    setExpandedId(card.id);
    setBalanceForm({ balance: "", snapshot_date: todayISO(), due_date: "", status: "pending", note: "" });
    if (!accessToken || balancesByCard[card.id]) return;
    setBalancesLoading(true);
    try {
      const res = await creditCardsApi.listBalances(accessToken, card.id);
      setBalancesByCard((prev) => ({ ...prev, [card.id]: res?.data ?? [] }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Ekstre geçmişi yüklenemedi");
    } finally {
      setBalancesLoading(false);
    }
  }

  async function refreshBalances(cardId: string) {
    if (!accessToken) return;
    const res = await creditCardsApi.listBalances(accessToken, cardId);
    setBalancesByCard((prev) => ({ ...prev, [cardId]: res?.data ?? [] }));
  }

  async function onAddBalance(card: CreditCard) {
    if (!accessToken) return;
    const amount = parseFloat(balanceForm.balance);
    if (Number.isNaN(amount)) {
      toast.error("Geçerli bir tutar gir");
      return;
    }
    setAddingBalance(true);
    try {
      await creditCardsApi.addBalance(accessToken, card.id, {
        balance: amount,
        currency: "TRY",
        snapshot_date: balanceForm.snapshot_date,
        due_date: balanceForm.due_date !== "" ? balanceForm.due_date : null,
        status: balanceForm.status,
        note: balanceForm.note.trim() === "" ? null : balanceForm.note,
      });
      toast.success("Ekstre kaydedildi");
      setBalanceForm({ balance: "", snapshot_date: todayISO(), due_date: "", status: "pending", note: "" });
      await refreshBalances(card.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Ekstre kaydedilemedi");
    } finally {
      setAddingBalance(false);
    }
  }

  async function onToggleStatus(card: CreditCard, balance: CreditCardBalance) {
    if (!accessToken) return;
    const next = balance.status === "paid" ? "pending" : "paid";
    setTogglingId(balance.id);
    try {
      await creditCardsApi.updateBalanceStatus(accessToken, card.id, balance.id, next);
      await refreshBalances(card.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Durum güncellenemedi");
    } finally {
      setTogglingId(null);
    }
  }

  return (
    <>
    <Card>
      <CardHeader>
        <CardTitle>Kredi Kartları</CardTitle>
        <CardDescription>Kartlarını, ekstre bakiyelerini ve ödeme durumunu yönet.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form
          onSubmit={onCreateCard}
          className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5 sm:items-end"
        >
          <div className="space-y-2">
            <Label htmlFor="cc-name">İsim</Label>
            <Input
              id="cc-name"
              placeholder="ör. Bonus Card"
              value={cardForm.name}
              onChange={(e) => setCardForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="cc-bank">Banka (opsiyonel)</Label>
            <Input
              id="cc-bank"
              placeholder="ör. Garanti BBVA"
              value={cardForm.bank_name ?? ""}
              onChange={(e) => setCardForm((f) => ({ ...f, bank_name: e.target.value }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="cc-statement-day">Ekstre Günü</Label>
            <Input
              id="cc-statement-day"
              type="number"
              min={1}
              max={31}
              value={cardForm.statement_day ?? ""}
              onChange={(e) =>
                setCardForm((f) => ({
                  ...f,
                  statement_day: e.target.value === "" ? null : Number(e.target.value),
                }))
              }
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="cc-due-day">Son Ödeme Günü</Label>
            <Input
              id="cc-due-day"
              type="number"
              min={1}
              max={31}
              value={cardForm.due_day ?? ""}
              onChange={(e) =>
                setCardForm((f) => ({
                  ...f,
                  due_day: e.target.value === "" ? null : Number(e.target.value),
                }))
              }
            />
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
        ) : cards.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz kart eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {cards.map((card) => {
              const balances = balancesByCard[card.id];
              const latest = balances?.[0];
              const expanded = expandedId === card.id;
              const chartData = balances
                ? [...balances]
                    .sort((a, b) => a.snapshot_date.localeCompare(b.snapshot_date))
                    .map((b) => ({
                      date: new Date(b.snapshot_date).toLocaleDateString("tr-TR", {
                        month: "short",
                        day: "numeric",
                      }),
                      balance: b.balance,
                    }))
                : [];

              return (
                <li key={card.id} className="py-3">
                  <div className="flex flex-wrap items-center gap-3">
                    {editingId === card.id ? (
                      <>
                        <Input
                          className="w-36"
                          placeholder="İsim"
                          value={editForm.name}
                          onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                        />
                        <Input
                          className="w-36"
                          placeholder="Banka"
                          value={editForm.bank_name ?? ""}
                          onChange={(e) => setEditForm((f) => ({ ...f, bank_name: e.target.value }))}
                        />
                        <Input
                          className="w-24"
                          type="number"
                          min={1}
                          max={31}
                          placeholder="Ekstre günü"
                          value={editForm.statement_day ?? ""}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              statement_day: e.target.value === "" ? null : Number(e.target.value),
                            }))
                          }
                        />
                        <Input
                          className="w-24"
                          type="number"
                          min={1}
                          max={31}
                          placeholder="Son ödeme günü"
                          value={editForm.due_day ?? ""}
                          onChange={(e) =>
                            setEditForm((f) => ({
                              ...f,
                              due_day: e.target.value === "" ? null : Number(e.target.value),
                            }))
                          }
                        />
                        <div className="ml-auto flex gap-1">
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => onSaveEdit(card.id)}
                            disabled={savingId === card.id}
                          >
                            {savingId === card.id ? (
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
                        <span className="font-medium">{card.name}</span>
                        {card.bank_name && (
                          <span className="text-sm text-muted-foreground">{card.bank_name}</span>
                        )}
                        {latest && (
                          <>
                            <span className="text-sm font-medium tabular-nums text-finance-debt">
                              {formatMoney(latest.balance, latest.currency)}
                            </span>
                            <Badge variant={latest.status === "paid" ? "default" : "secondary"}>
                              {latest.status === "paid" ? "Ödendi" : "Bekliyor"}
                            </Badge>
                          </>
                        )}
                        <div className="ml-auto flex gap-1">
                          <Button size="sm" variant="ghost" onClick={() => toggleExpand(card)}>
                            Ekstreler
                            {expanded ? (
                              <ChevronUp className="h-4 w-4" />
                            ) : (
                              <ChevronDown className="h-4 w-4" />
                            )}
                          </Button>
                          <Button size="icon" variant="ghost" onClick={() => startEdit(card)}>
                            <Pencil className="h-4 w-4" />
                          </Button>
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => onDeleteCard(card.id)}
                            disabled={deletingId === card.id}
                          >
                            {deletingId === card.id ? (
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
                          onAddBalance(card);
                        }}
                        className="grid gap-2 sm:grid-cols-2 lg:grid-cols-5 sm:items-end"
                      >
                        <div className="space-y-1">
                          <Label htmlFor={`ccb-amount-${card.id}`}>Bakiye</Label>
                          <Input
                            id={`ccb-amount-${card.id}`}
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
                          <Label htmlFor={`ccb-date-${card.id}`}>Ekstre Tarihi</Label>
                          <DatePicker
                            id={`ccb-date-${card.id}`}
                            value={balanceForm.snapshot_date}
                            onChange={(date) =>
                              setBalanceForm((f) => ({ ...f, snapshot_date: date }))
                            }
                          />
                        </div>
                        <div className="space-y-1">
                          <Label htmlFor={`ccb-due-${card.id}`}>Son Ödeme (opsiyonel)</Label>
                          <DatePicker
                            id={`ccb-due-${card.id}`}
                            value={balanceForm.due_date}
                            onChange={(date) => setBalanceForm((f) => ({ ...f, due_date: date }))}
                            placeholder="Yok"
                          />
                        </div>
                        <div className="space-y-1">
                          <Label htmlFor={`ccb-status-${card.id}`}>Durum</Label>
                          <select
                            id={`ccb-status-${card.id}`}
                            className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                            value={balanceForm.status}
                            onChange={(e) =>
                              setBalanceForm((f) => ({
                                ...f,
                                status: e.target.value as CreditCardBalance["status"],
                              }))
                            }
                          >
                            <option value="pending">Bekliyor</option>
                            <option value="paid">Ödendi</option>
                          </select>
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
                        <p className="text-sm text-muted-foreground">Henüz ekstre girişi yok.</p>
                      ) : (
                        <>
                          {chartData.length >= 2 && (
                            <ResponsiveContainer width="100%" height={180}>
                              <AreaChart data={chartData} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
                                <defs>
                                  <linearGradient id={`debt-${card.id}`} x1="0" y1="0" x2="0" y2="1">
                                    <stop offset="0%" stopColor="hsl(var(--debt))" stopOpacity={0.35} />
                                    <stop offset="100%" stopColor="hsl(var(--debt))" stopOpacity={0} />
                                  </linearGradient>
                                </defs>
                                <XAxis
                                  dataKey="date"
                                  tickLine={false}
                                  axisLine={false}
                                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                                />
                                <YAxis
                                  width={48}
                                  tickLine={false}
                                  axisLine={false}
                                  tick={{ fontSize: 11, fill: "hsl(var(--muted-foreground))" }}
                                  tickFormatter={(v) => `${Math.round(v / 1000)}k`}
                                />
                                <Tooltip
                                  cursor={{ stroke: "hsl(var(--border))" }}
                                  contentStyle={{
                                    background: "hsl(var(--popover))",
                                    border: "1px solid hsl(var(--border))",
                                    borderRadius: 12,
                                    color: "hsl(var(--popover-foreground))",
                                    fontSize: 13,
                                  }}
                                  formatter={(v: number) => [formatMoney(v, "TRY"), "Bakiye"]}
                                />
                                <Area
                                  type="monotone"
                                  dataKey="balance"
                                  stroke="hsl(var(--debt))"
                                  strokeWidth={2}
                                  fill={`url(#debt-${card.id})`}
                                />
                              </AreaChart>
                            </ResponsiveContainer>
                          )}

                          <ul className="divide-y text-sm">
                            {balances.map((b) => (
                              <li key={b.id} className="flex items-center gap-3 py-2">
                                <span className="tabular-nums font-medium">
                                  {formatMoney(b.balance, b.currency)}
                                </span>
                                <span className="text-muted-foreground">
                                  {new Date(b.snapshot_date).toLocaleDateString("tr-TR")}
                                </span>
                                {b.due_date && (
                                  <span className="text-xs text-muted-foreground">
                                    son ödeme {new Date(b.due_date).toLocaleDateString("tr-TR")}
                                  </span>
                                )}
                                <button
                                  type="button"
                                  className="ml-auto"
                                  onClick={() => onToggleStatus(card, b)}
                                  disabled={togglingId === b.id}
                                >
                                  <Badge variant={b.status === "paid" ? "default" : "secondary"}>
                                    {togglingId === b.id ? (
                                      <Loader2 className="h-3 w-3 animate-spin" />
                                    ) : b.status === "paid" ? (
                                      "Ödendi"
                                    ) : (
                                      "Bekliyor"
                                    )}
                                  </Badge>
                                </button>
                              </li>
                            ))}
                          </ul>
                        </>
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
