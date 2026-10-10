import { fetchClient } from "./client";
import type { Account } from "./accounts";

export interface Transaction {
  id: string;
  user_id: string;
  type: "income" | "expense" | "transfer";
  /** Sadece transfer için anlamlı: "out" kasadan çıkış, "in" kasaya giriş. */
  transfer_direction: "in" | "out";
  category_id: string;
  account_id: string | null;
  amount: number;
  currency: Account["currency"];
  transaction_date: string;
  status: "pending" | "paid";
  is_recurring: boolean;
  recurring_rule_id: string | null;
  note: string | null;
  entered_at: string;
  updated_at: string;
}

export interface TransactionInput {
  type: Transaction["type"];
  transfer_direction?: Transaction["transfer_direction"];
  category_id: string;
  account_id?: string | null;
  amount: number;
  currency: Transaction["currency"];
  transaction_date: string;
  status?: Transaction["status"];
  note?: string | null;
}

export interface TransactionFilter {
  type?: Transaction["type"];
  category_id?: string;
  status?: Transaction["status"];
  from?: string;
  to?: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

function buildQuery(filter: TransactionFilter): string {
  const params = new URLSearchParams();
  if (filter.type) params.set("type", filter.type);
  if (filter.category_id) params.set("category_id", filter.category_id);
  if (filter.status) params.set("status", filter.status);
  if (filter.from) params.set("from", filter.from);
  if (filter.to) params.set("to", filter.to);
  const qs = params.toString();
  return qs ? `?${qs}` : "";
}

export const transactionsApi = {
  list: async (token: string, filter: TransactionFilter = {}) => {
    return fetchClient(`/transactions${buildQuery(filter)}`, {
      headers: authHeaders(token),
    });
  },

  create: async (token: string, data: TransactionInput) => {
    return fetchClient("/transactions", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  updateStatus: async (token: string, id: string, status: Transaction["status"]) => {
    return fetchClient(`/transactions/${id}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/transactions/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },
};
