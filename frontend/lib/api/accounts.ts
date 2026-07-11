import { fetchClient } from "./client";

export interface Account {
  id: string;
  user_id: string;
  name: string;
  account_type: "cash" | "other";
  currency: "TRY" | "USD";
  is_active: boolean;
  created_at: string;
}

export interface AccountInput {
  name: string;
  account_type: Account["account_type"];
  currency: Account["currency"];
}

export interface CashBalance {
  id: string;
  account_id: string;
  balance: number;
  currency: Account["currency"];
  balance_date: string;
  entered_at: string;
  note: string | null;
}

export interface CashBalanceInput {
  balance: number;
  currency: Account["currency"];
  balance_date?: string;
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const accountsApi = {
  list: async (token: string) => {
    return fetchClient("/accounts", { headers: authHeaders(token) });
  },

  create: async (token: string, data: AccountInput) => {
    return fetchClient("/accounts", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: AccountInput) => {
    return fetchClient(`/accounts/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/accounts/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },

  listBalances: async (token: string, accountId: string) => {
    return fetchClient(`/accounts/${accountId}/balances`, {
      headers: authHeaders(token),
    });
  },

  addBalance: async (token: string, accountId: string, data: CashBalanceInput) => {
    return fetchClient(`/accounts/${accountId}/balances`, {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },
};
