"use client";

import { useEffect, useState } from "react";
import { Check, Loader2, Pencil, Plus, Target, Trash2, X } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { DatePicker } from "@/components/ui/date-picker";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  goalsApi,
  trackingModeLabels,
  type FinancialGoal,
  type GoalTrackingMode,
} from "@/lib/api/goals";
import { formatCurrency, type DisplayCurrency } from "@/lib/currency";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { cn } from "@/lib/utils";
import { ProgressListSkeleton } from "@/components/ui/skeletons";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

type GoalForm = {
  name: string;
  target_amount: string;
  current_amount: string;
  tracking_mode: GoalTrackingMode;
  currency: DisplayCurrency;
  target_date: string;
};

const emptyForm: GoalForm = {
  name: "",
  target_amount: "",
  current_amount: "",
  tracking_mode: "net_worth",
  currency: "TRY",
  target_date: "",
};

function parseAmount(s: string): number {
  return parseFloat(s.replace(",", "."));
}

/** Kalan gün sayısı ("3 ay kaldı" gibi kısa metin). */
function remainingLabel(targetDate: string | null): string | null {
  if (!targetDate) return null;
  const days = Math.ceil((new Date(targetDate).getTime() - Date.now()) / 86_400_000);
  if (days < 0) return "süresi geçti";
  if (days < 45) return `${days} gün kaldı`;
  return `${Math.round(days / 30)} ay kaldı`;
}

function ProgressBar({ pct }: { pct: number | null }) {
  const value = pct ?? 0;
  return (
    <div
      role="progressbar"
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={pct ?? undefined}
      className="h-2 w-full overflow-hidden rounded-full bg-muted"
    >
      <div
        className={cn(
          "h-full rounded-full transition-[width] duration-700",
          value >= 100 ? "bg-finance-income" : "bg-primary",
        )}
        style={{ width: `${value}%` }}
      />
    </div>
  );
}

/** Dashboard "Finansal Hedefmetre" kartı: hedefler + ilerleme çubukları. */
export function GoalProgress() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [goals, setGoals] = useState<FinancialGoal[]>([]);
  const [loading, setLoading] = useState(true);
  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState<GoalForm>(emptyForm);
  const [saving, setSaving] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editCurrent, setEditCurrent] = useState("");
  const [busyId, setBusyId] = useState<string | null>(null);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await goalsApi.list(accessToken);
      setGoals(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hedefler yüklenemedi");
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
    const target = parseAmount(form.target_amount);
    if (Number.isNaN(target) || target <= 0) {
      toast.error("Hedef tutar 0'dan büyük olmalı");
      return;
    }
    let current: number | null = null;
    if (form.tracking_mode === "manual") {
      current = parseAmount(form.current_amount || "0");
      if (Number.isNaN(current) || current < 0) {
        toast.error("Mevcut tutar geçersiz");
        return;
      }
    }
    setSaving(true);
    try {
      await goalsApi.create(accessToken, {
        name: form.name.trim(),
        target_amount: target,
        current_amount: current,
        tracking_mode: form.tracking_mode,
        currency: form.currency,
        target_date: form.target_date || null,
      });
      toast.success("Hedef eklendi");
      setForm(emptyForm);
      setShowForm(false);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hedef eklenemedi");
    } finally {
      setSaving(false);
    }
  }

  async function onSaveCurrent(g: FinancialGoal) {
    if (!accessToken) return;
    const current = parseAmount(editCurrent);
    if (Number.isNaN(current) || current < 0) {
      toast.error("Mevcut tutar geçersiz");
      return;
    }
    setBusyId(g.id);
    try {
      await goalsApi.update(accessToken, g.id, {
        name: g.name,
        target_amount: g.target_amount,
        current_amount: current,
        tracking_mode: g.tracking_mode,
        currency: g.currency,
        target_date: g.target_date ? g.target_date.slice(0, 10) : null,
        note: g.note,
      });
      setEditingId(null);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hedef güncellenemedi");
    } finally {
      setBusyId(null);
    }
  }

  async function onDelete(g: FinancialGoal) {
    if (!accessToken) return;
    if (!(await confirm(`"${g.name}" hedefini silmek istediğine emin misin?`))) return;
    setBusyId(g.id);
    try {
      await goalsApi.delete(accessToken, g.id);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hedef silinemedi");
    } finally {
      setBusyId(null);
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-start justify-between gap-3 space-y-0">
        <div className="space-y-1.5">
          <CardTitle>Finansal Hedefmetre</CardTitle>
          <CardDescription>
            Hedeflerine ne kadar yaklaştın? Otomatik hedefler güncel bakiyelerden hesaplanır.
          </CardDescription>
        </div>
        <Button size="sm" variant="outline" onClick={() => setShowForm((v) => !v)}>
          {showForm ? <X className="h-4 w-4" /> : <Plus className="h-4 w-4" />}
          {showForm ? "Vazgeç" : "Hedef ekle"}
        </Button>
      </CardHeader>
      <CardContent className="space-y-5">
        {showForm && (
          <form
            onSubmit={onCreate}
            className="grid gap-3 rounded-lg border p-3 sm:grid-cols-2 lg:grid-cols-6 sm:items-end"
          >
            <div className="space-y-2 lg:col-span-2">
              <Label htmlFor="goal-name">Hedef</Label>
              <Input
                id="goal-name"
                placeholder="ör. Ev peşinatı"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="goal-mode">Takip</Label>
              <select
                id="goal-mode"
                className={selectClass}
                value={form.tracking_mode}
                onChange={(e) =>
                  setForm((f) => ({ ...f, tracking_mode: e.target.value as GoalTrackingMode }))
                }
              >
                {(Object.keys(trackingModeLabels) as GoalTrackingMode[]).map((m) => (
                  <option key={m} value={m}>
                    {trackingModeLabels[m]}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="goal-target">Hedef Tutar</Label>
              <Input
                id="goal-target"
                inputMode="decimal"
                value={form.target_amount}
                onChange={(e) => setForm((f) => ({ ...f, target_amount: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="goal-currency">Birim</Label>
              <select
                id="goal-currency"
                className={selectClass}
                value={form.currency}
                onChange={(e) => setForm((f) => ({ ...f, currency: e.target.value as DisplayCurrency }))}
              >
                <option value="TRY">TRY</option>
                <option value="USD">USD</option>
              </select>
            </div>
            {form.tracking_mode === "manual" ? (
              <div className="space-y-2">
                <Label htmlFor="goal-current">Mevcut</Label>
                <Input
                  id="goal-current"
                  inputMode="decimal"
                  placeholder="0"
                  value={form.current_amount}
                  onChange={(e) => setForm((f) => ({ ...f, current_amount: e.target.value }))}
                />
              </div>
            ) : (
              <div className="hidden lg:block" />
            )}
            <div className="space-y-2 lg:col-span-2">
              <Label htmlFor="goal-date">Hedef Tarih (opsiyonel)</Label>
              <DatePicker
                id="goal-date"
                value={form.target_date}
                onChange={(v) => setForm((f) => ({ ...f, target_date: v }))}
              />
            </div>
            <Button type="submit" disabled={saving} className="lg:col-start-6">
              {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}
              Kaydet
            </Button>
          </form>
        )}

        {loading ? (
          <ProgressListSkeleton rows={2} />
        ) : goals.length === 0 ? (
          <div className="flex flex-col items-center gap-2 py-6 text-center text-sm text-muted-foreground">
            <Target className="h-6 w-6" />
            Henüz hedef yok. Bir birikim veya net varlık hedefi ekle.
          </div>
        ) : (
          <ul className="space-y-4">
            {goals.map((g) => {
              const remaining = remainingLabel(g.target_date);
              return (
                <li key={g.id} className="space-y-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="font-medium">{g.name}</span>
                    <span className="rounded-full border px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                      {trackingModeLabels[g.tracking_mode]}
                    </span>
                    {remaining && <span className="text-xs text-muted-foreground">{remaining}</span>}
                    <span className="ml-auto text-sm tabular-nums">
                      {g.progress_amount != null ? formatCurrency(g.progress_amount, g.currency, false) : "—"}
                      <span className="text-muted-foreground">
                        {" / "}
                        {formatCurrency(g.target_amount, g.currency, false)}
                      </span>
                    </span>
                    <span className="w-12 text-right text-sm font-semibold tabular-nums">
                      {g.progress_pct != null ? `%${g.progress_pct.toLocaleString("tr-TR")}` : "—"}
                    </span>
                    {g.tracking_mode === "manual" && editingId !== g.id && (
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-8 w-8"
                        aria-label="Mevcut tutarı güncelle"
                        onClick={() => {
                          setEditingId(g.id);
                          setEditCurrent(String(g.current_amount ?? 0));
                        }}
                      >
                        <Pencil className="h-3.5 w-3.5" />
                      </Button>
                    )}
                    <Button
                      size="icon"
                      variant="ghost"
                      className="h-8 w-8"
                      aria-label="Hedefi sil"
                      onClick={() => onDelete(g)}
                      disabled={busyId === g.id}
                    >
                      <Trash2 className="h-3.5 w-3.5 text-destructive" />
                    </Button>
                  </div>
                  {editingId === g.id && (
                    <div className="flex items-center gap-2">
                      <Input
                        aria-label="Mevcut tutar"
                        inputMode="decimal"
                        className="h-8 max-w-40"
                        value={editCurrent}
                        onChange={(e) => setEditCurrent(e.target.value)}
                      />
                      <Button size="sm" onClick={() => onSaveCurrent(g)} disabled={busyId === g.id}>
                        {busyId === g.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}
                      </Button>
                      <Button size="sm" variant="ghost" onClick={() => setEditingId(null)}>
                        <X className="h-4 w-4" />
                      </Button>
                    </div>
                  )}
                  <ProgressBar pct={g.progress_pct} />
                  {g.progress_pct == null && (
                    <p className="text-xs text-muted-foreground">
                      İlerleme hesaplanamadı — USDTRY kuru girilmemiş olabilir.
                    </p>
                  )}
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
