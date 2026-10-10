import { fetchClient } from "./client";
import type { Account } from "./accounts";

export interface Dividend {
  id: string;
  investment_id: string;
  amount: number;
  per_share: number | null;
  currency: Account["currency"];
  payment_date: string;
  ex_date: string | null;
  source: "manual" | "finnhub";
  note: string | null;
  /** Kasaya yansıtıldıysa bağlı gelir işleminin id'si. */
  transaction_id: string | null;
  created_at: string;
  investment_name: string;
  symbol_code: string | null;
}

export interface DividendInput {
  investment_id: string;
  amount: number;
  per_share?: number | null;
  currency?: Account["currency"];
  payment_date: string;
  ex_date?: string | null;
  note?: string | null;
  /** Verilirse ödeme bu nakit hesaba "Temettü" geliri olarak da yazılır. */
  account_id?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const dividendsApi = {
  list: async (token: string, range: { from?: string; to?: string } = {}) => {
    const params = new URLSearchParams();
    if (range.from) params.set("from", range.from);
    if (range.to) params.set("to", range.to);
    const qs = params.toString();
    return fetchClient(`/dividends${qs ? `?${qs}` : ""}`, { headers: authHeaders(token) });
  },
  create: async (token: string, data: DividendInput) =>
    fetchClient("/dividends", {
      method: "POST",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    }),
  delete: async (token: string, id: string) =>
    fetchClient(`/dividends/${id}`, { method: "DELETE", headers: authHeaders(token) }),
  recordCash: async (token: string, id: string, accountId: string) =>
    fetchClient(`/dividends/${id}/record-cash`, {
      method: "POST",
      headers: authHeaders(token),
      body: JSON.stringify({ account_id: accountId }),
    }),
  syncUS: async (token: string) =>
    fetchClient("/dividends/sync", { method: "POST", headers: authHeaders(token) }),
};
