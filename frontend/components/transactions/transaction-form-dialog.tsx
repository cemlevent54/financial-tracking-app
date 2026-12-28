"use client";

import { useState } from "react";
import { Loader2, Plus, TriangleAlert } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  transactionsApi,
  type ParsedTransaction,
  type Transaction,
  type TransactionInput,
} from "@/lib/api/transactions";
import type { Account } from "@/lib/api/accounts";
import type { Category } from "@/lib/api/categories";
import { useAuth } from "@/lib/auth-context";
import { useI18n } from "@/lib/i18n/i18n-context";
import { draftToForm, type FormField } from "@/lib/quick-add";
import { cn } from "@/lib/utils";

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2";
const flaggedClass = "border-amber-500 bg-amber-500/10";

interface Props {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  categories: Category[];
  accounts: Account[];
  /** Cümleden gelen taslak. Yalnızca ilk render'da okunur; yeni taslak için `key` değiştir. */
  draft?: ParsedTransaction | null;
  onCreated: () => void | Promise<void>;
}

/** İşlem ekleme formu: elle ekleme ve cümleyle ekleme aynı diyaloğu kullanır. */
export function TransactionFormDialog({
  open,
  onOpenChange,
  categories,
  accounts,
  draft = null,
  onCreated,
}: Props) {
  const { accessToken } = useAuth();
  const { t } = useI18n();
  const [state, setState] = useState(() => draftToForm(draft, todayISO()));
  const [creating, setCreating] = useState(false);
  const { form, amountInput, missing, multiple, showStatus } = state;

  /** Alanı değiştirir ve kullanıcı dokunduğu için işaretini kaldırır. */
  function change(field: FormField | null, patch: Partial<TransactionInput>) {
    setState((s) => ({
      ...s,
      form: { ...s.form, ...patch },
      missing: s.missing.filter((m) => m !== field),
    }));
  }

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const amount = parseFloat(amountInput);
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error(t("txForm.invalidAmount"));
      return;
    }
    if (!form.category_id) {
      toast.error(t("txForm.categoryRequired"));
      return;
    }
    setCreating(true);
    try {
      await transactionsApi.create(accessToken, {
        ...form,
        transfer_direction: form.type === "transfer" ? form.transfer_direction : undefined,
        amount,
        account_id: form.account_id || null,
        note: form.note && form.note.trim() !== "" ? form.note : null,
      });
      toast.success(t("txForm.created"));
      setState(draftToForm(null, todayISO()));
      onOpenChange(false);
      await onCreated();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("txForm.createFailed"));
    } finally {
      setCreating(false);
    }
  }

  const flagged = (field: FormField) => missing.includes(field);
  const flagProps = (field: FormField, id: string, base?: string) => ({
    id,
    className: cn(base, flagged(field) && flaggedClass),
    "aria-invalid": flagged(field) || undefined,
    "aria-describedby": flagged(field) ? `${id}-hint` : undefined,
  });
  const hint = (field: FormField, id: string) =>
    flagged(field) && (
      <p id={`${id}-hint`} className="flex items-center gap-1 text-xs text-amber-700 dark:text-amber-400">
        <TriangleAlert className="h-3 w-3 shrink-0" aria-hidden />
        {t("txForm.checkField")}
      </p>
    );

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{t("txForm.title")}</DialogTitle>
          <DialogDescription>
            {t(draft ? "txForm.draftDescription" : "txForm.description")}
          </DialogDescription>
        </DialogHeader>
        {(missing.length > 0 || multiple) && (
          <div
            role="status"
            className="space-y-1 rounded-md border border-amber-500/50 bg-amber-500/10 px-3 py-2 text-sm"
          >
            {missing.length > 0 && <p>{t("txForm.missingSummary")}</p>}
            {multiple && <p>{t("txForm.multiple")}</p>}
          </div>
        )}
        <form onSubmit={onSubmit} className="grid gap-3 sm:grid-cols-2">
          <div className="space-y-2">
            <Label htmlFor="tx-type">{t("txForm.type")}</Label>
            <select
              {...flagProps("type", "tx-type", selectClass)}
              value={form.type}
              onChange={(e) =>
                change("type", { type: e.target.value as Transaction["type"], category_id: "" })
              }
            >
              <option value="expense">{t("txForm.expense")}</option>
              <option value="income">{t("txForm.income")}</option>
              <option value="transfer">{t("txForm.transfer")}</option>
            </select>
            {hint("type", "tx-type")}
          </div>
          {form.type === "transfer" && (
            <div className="space-y-2">
              <Label htmlFor="tx-direction">{t("txForm.direction")}</Label>
              <select
                {...flagProps("transfer_direction", "tx-direction", selectClass)}
                value={form.transfer_direction}
                onChange={(e) =>
                  change("transfer_direction", {
                    transfer_direction: e.target.value as Transaction["transfer_direction"],
                  })
                }
              >
                <option value="out">{t("txForm.directionOut")}</option>
                <option value="in">{t("txForm.directionIn")}</option>
              </select>
              {hint("transfer_direction", "tx-direction")}
            </div>
          )}
          <div className="space-y-2">
            <Label htmlFor="tx-category">{t("txForm.category")}</Label>
            <select
              {...flagProps("category_id", "tx-category", selectClass)}
              value={form.category_id}
              onChange={(e) => change("category_id", { category_id: e.target.value })}
              required
            >
              <option value="" disabled>
                {t("txForm.select")}
              </option>
              {categories
                .filter((c) => c.type === form.type)
                .map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
            </select>
            {hint("category_id", "tx-category")}
          </div>
          <div className="space-y-2">
            <Label htmlFor="tx-account">{t("txForm.account")}</Label>
            <select
              {...flagProps("account_id", "tx-account", selectClass)}
              value={form.account_id ?? ""}
              onChange={(e) => change("account_id", { account_id: e.target.value })}
            >
              <option value="">{t("txForm.noAccount")}</option>
              {accounts.map((a) => (
                <option key={a.id} value={a.id}>
                  {a.name}
                </option>
              ))}
            </select>
            {hint("account_id", "tx-account")}
          </div>
          <div className="space-y-2">
            <Label htmlFor="tx-amount">{t("txForm.amount")}</Label>
            <Input
              {...flagProps("amount", "tx-amount")}
              type="number"
              step="0.01"
              placeholder="0.00"
              value={amountInput}
              onChange={(e) => {
                const value = e.target.value;
                change("amount", {});
                setState((s) => ({ ...s, amountInput: value }));
              }}
              required
            />
            {hint("amount", "tx-amount")}
          </div>
          <div className="space-y-2">
            <Label htmlFor="tx-currency">{t("txForm.currency")}</Label>
            <select
              {...flagProps("currency", "tx-currency", selectClass)}
              value={form.currency}
              onChange={(e) =>
                change("currency", { currency: e.target.value as Transaction["currency"] })
              }
            >
              <option value="TRY">TRY</option>
              <option value="USD">USD</option>
            </select>
            {hint("currency", "tx-currency")}
          </div>
          <div className="space-y-2">
            <Label htmlFor="tx-date">{t("txForm.date")}</Label>
            <Input
              {...flagProps("transaction_date", "tx-date")}
              type="date"
              value={form.transaction_date}
              onChange={(e) => change("transaction_date", { transaction_date: e.target.value })}
              required
            />
            {hint("transaction_date", "tx-date")}
          </div>
          {showStatus && (
            <div className="space-y-2">
              <Label htmlFor="tx-status">{t("txForm.status")}</Label>
              <select
                id="tx-status"
                className={selectClass}
                value={form.status}
                onChange={(e) => change(null, { status: e.target.value as Transaction["status"] })}
              >
                <option value="pending">{t("txForm.pending")}</option>
                <option value="paid">{t("txForm.paid")}</option>
              </select>
            </div>
          )}
          <div className="space-y-2 sm:col-span-2">
            <Label htmlFor="tx-note">{t("txForm.note")}</Label>
            <Input
              id="tx-note"
              value={form.note ?? ""}
              onChange={(e) => change(null, { note: e.target.value })}
            />
          </div>
          <Button type="submit" disabled={creating} className="sm:col-span-2">
            {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            {t("txForm.save")}
          </Button>
        </form>
      </DialogContent>
    </Dialog>
  );
}
