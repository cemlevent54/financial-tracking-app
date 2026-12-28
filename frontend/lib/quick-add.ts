import type { ParsedMissing, ParsedTransaction, TransactionInput } from "./api/transactions";

// Cümleden ayrıştırılan taslağı işlem formuna çevirir. Saf fonksiyonlar — npm test ile test edilir.

/** Formda karşılığı olan (işaretlenebilen) alanlar. */
export type FormField = Exclude<ParsedMissing, "multiple_transactions">;

export interface TransactionFormState {
  form: TransactionInput;
  /** Tutar yazılırken metin olarak tutulur. */
  amountInput: string;
  /** Kullanıcının kontrol etmesi gereken alanlar. */
  missing: FormField[];
  multiple: boolean;
  /** Durum alanı yalnızca taslak "bekliyor" geldiyse gösterilir. */
  showStatus: boolean;
}

export function draftToForm(draft: ParsedTransaction | null, today: string): TransactionFormState {
  const type = draft?.type ?? "expense";
  return {
    form: {
      type,
      transfer_direction: (type === "transfer" && draft?.transfer_direction) || "out",
      category_id: draft?.category_id ?? "",
      account_id: draft?.account_id ?? "",
      amount: draft?.amount ?? 0,
      currency: draft?.currency ?? "TRY",
      transaction_date: draft?.transaction_date ?? today,
      status: draft?.status ?? "paid",
      note: draft?.note ?? "",
    },
    amountInput: draft?.amount != null ? String(draft.amount) : "",
    missing: (draft?.missing ?? []).filter((m): m is FormField => m !== "multiple_transactions"),
    multiple: draft?.missing.includes("multiple_transactions") ?? false,
    showStatus: draft?.status === "pending",
  };
}
