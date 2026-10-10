import { fetchClient } from "./client";
import type { Account } from "./accounts";

export type DebtType = "loan" | "personal";

export const debtTypeLabels: Record<DebtType, string> = {
  loan: "Kredi",
  personal: "Kişisel Borç",
};

export interface Debt {
  id: string;
  user_id: string;
  name: string;
  debt_type: DebtType;
  balance: number;
  currency: Account["currency"];
  lender: string | null;
  due_date: string | null;
  note: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface DebtInput {
  name: string;
  debt_type: DebtType;
  balance: number;
  currency: Account["currency"];
  lender?: string | null;
  due_date?: string | null;
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const debtsApi = {
  list: async (token: string) => {
    return fetchClient("/debts", { headers: authHeaders(token) });
  },
  create: async (token: string, data: DebtInput) => {
    return fetchClient("/debts", {
      method: "POST",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    });
  },
  update: async (token: string, id: string, data: DebtInput) => {
    return fetchClient(`/debts/${id}`, {
      method: "PUT",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    });
  },
  delete: async (token: string, id: string) => {
    return fetchClient(`/debts/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },
};
