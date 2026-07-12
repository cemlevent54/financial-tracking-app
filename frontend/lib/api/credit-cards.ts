import { fetchClient } from "./client";
import type { Account } from "./accounts";

export interface CreditCard {
  id: string;
  user_id: string;
  name: string;
  bank_name: string | null;
  statement_day: number | null;
  due_day: number | null;
  is_active: boolean;
  created_at: string;
}

export interface CreditCardInput {
  name: string;
  bank_name?: string | null;
  statement_day?: number | null;
  due_day?: number | null;
}

export interface CreditCardBalance {
  id: string;
  credit_card_id: string;
  balance: number;
  currency: Account["currency"];
  snapshot_date: string;
  due_date: string | null;
  status: "pending" | "paid";
  note: string | null;
  entered_at: string;
}

export interface CreditCardBalanceInput {
  balance: number;
  currency: Account["currency"];
  snapshot_date?: string;
  due_date?: string | null;
  status?: CreditCardBalance["status"];
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const creditCardsApi = {
  list: async (token: string) => {
    return fetchClient("/credit-cards", { headers: authHeaders(token) });
  },

  create: async (token: string, data: CreditCardInput) => {
    return fetchClient("/credit-cards", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: CreditCardInput) => {
    return fetchClient(`/credit-cards/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/credit-cards/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },

  listBalances: async (token: string, cardId: string) => {
    return fetchClient(`/credit-cards/${cardId}/balances`, {
      headers: authHeaders(token),
    });
  },

  addBalance: async (token: string, cardId: string, data: CreditCardBalanceInput) => {
    return fetchClient(`/credit-cards/${cardId}/balances`, {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  updateBalanceStatus: async (
    token: string,
    cardId: string,
    balanceId: string,
    status: CreditCardBalance["status"],
  ) => {
    return fetchClient(`/credit-cards/${cardId}/balances/${balanceId}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
      headers: authHeaders(token),
    });
  },
};
