import { fetchClient } from "./client";
import type { Account } from "./accounts";

export interface RecurringRule {
  id: string;
  user_id: string;
  type: "income" | "expense" | "transfer";
  category_id: string;
  account_id: string | null;
  amount: number;
  currency: Account["currency"];
  frequency: "monthly" | "yearly";
  day_of_month: number;
  start_date: string;
  end_date: string | null;
  is_active: boolean;
  note: string | null;
  created_at: string;
}

export interface RecurringRuleInput {
  type: RecurringRule["type"];
  category_id: string;
  account_id?: string | null;
  amount: number;
  currency: RecurringRule["currency"];
  frequency: RecurringRule["frequency"];
  day_of_month: number;
  start_date: string;
  end_date?: string | null;
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const recurringRulesApi = {
  list: async (token: string) => {
    return fetchClient("/recurring-rules", { headers: authHeaders(token) });
  },

  create: async (token: string, data: RecurringRuleInput) => {
    return fetchClient("/recurring-rules", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: RecurringRuleInput) => {
    return fetchClient(`/recurring-rules/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/recurring-rules/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },
};
