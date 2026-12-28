"use client";

import { useState } from "react";
import Link from "next/link";
import { Loader2, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { TransactionFormDialog } from "@/components/transactions/transaction-form-dialog";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { ApiError } from "@/lib/api/client";
import { transactionsApi, type ParsedTransaction } from "@/lib/api/transactions";
import { useAuth } from "@/lib/auth-context";
import { useI18n } from "@/lib/i18n/i18n-context";

interface Draft {
  id: number;
  parsed: ParsedTransaction;
  categories: Category[];
  accounts: Account[];
}

/** Tek cümleden işlem formunu doldurur; kayıt ancak kullanıcı formu onaylayınca yapılır. */
export function QuickAdd({ onCreated }: { onCreated: () => void | Promise<void> }) {
  const { accessToken } = useAuth();
  const { t } = useI18n();
  const [text, setText] = useState("");
  const [parsing, setParsing] = useState(false);
  const [error, setError] = useState<{ message: string; noKey: boolean } | null>(null);
  const [draft, setDraft] = useState<Draft | null>(null);
  const [open, setOpen] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken || parsing || !text.trim()) return;
    setParsing(true);
    setError(null);
    try {
      const [parsed, categories, accounts] = await Promise.all([
        transactionsApi.parse(accessToken, text.trim()),
        categoriesApi.list(accessToken),
        accountsApi.list(accessToken),
      ]);
      setDraft((d) => ({
        id: (d?.id ?? 0) + 1,
        parsed: parsed.data,
        categories: categories?.data ?? [],
        accounts: accounts?.data ?? [],
      }));
      setOpen(true);
    } catch (err) {
      setError({
        noKey: err instanceof ApiError && err.code === "quickadd.no_llm_key",
        message: err instanceof Error ? err.message : t("quickAdd.failed"),
      });
    } finally {
      setParsing(false);
    }
  }

  return (
    <div className="space-y-2">
      <form onSubmit={onSubmit} className="flex gap-2">
        <div className="relative min-w-0 flex-1">
          <Sparkles
            className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-primary"
            aria-hidden
          />
          <Input
            className="pl-9"
            value={text}
            onChange={(e) => setText(e.target.value)}
            placeholder={t("quickAdd.placeholder")}
            aria-label={t("quickAdd.label")}
            aria-describedby={error ? "quick-add-error" : undefined}
            maxLength={300}
            autoComplete="off"
            enterKeyHint="go"
          />
        </div>
        <Button type="submit" disabled={parsing || !text.trim()} aria-busy={parsing}>
          {parsing && <Loader2 className="h-4 w-4 animate-spin" />}
          {t(parsing ? "quickAdd.loading" : "quickAdd.submit")}
        </Button>
      </form>
      {error && (
        <p id="quick-add-error" role="alert" className="text-sm text-destructive">
          {error.message}{" "}
          {error.noKey && (
            <Link
              href="/ayarlar?tab=baglantilar"
              className="font-medium text-primary underline underline-offset-4"
            >
              {t("quickAdd.noKeyLink")}
            </Link>
          )}
        </p>
      )}
      {draft && (
        <TransactionFormDialog
          key={draft.id}
          open={open}
          onOpenChange={setOpen}
          categories={draft.categories}
          accounts={draft.accounts}
          draft={draft.parsed}
          onCreated={() => {
            setText("");
            return onCreated();
          }}
        />
      )}
    </div>
  );
}
