import { fetchClient } from "./client";

export interface CategoryAmount {
  category_id: string;
  name: string;
  color_hex: string;
  amount_try: number;
}

export interface ExpenseBucket {
  period: string;
  categories: CategoryAmount[];
  total_try: number;
}

export interface ExpensesByCategoryResult {
  group_by: "week" | "month";
  buckets: ExpenseBucket[];
}

export interface DailyFlow {
  date: string;
  income_try: number;
  expense_try: number;
}

export interface MonthlyOverview {
  year: number;
  month: number;
  total_income_try: number;
  total_expense_try: number;
  net_try: number;
  daily: DailyFlow[];
}

export interface IncomeSourcesResult {
  sources: CategoryAmount[];
  total_try: number;
}

export interface NetWorthPoint {
  snapshot_date: string;
  net_worth_try: number;
  change_pct: number | null;
}

export interface NetWorthHistoryResult {
  points: NetWorthPoint[];
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const analyticsApi = {
  expensesByCategory: async (
    token: string,
    params: { from?: string; to?: string; group_by?: "week" | "month" }
  ) => {
    const qs = new URLSearchParams();
    if (params.from) qs.set("from", params.from);
    if (params.to) qs.set("to", params.to);
    if (params.group_by) qs.set("group_by", params.group_by);
    return fetchClient(`/analytics/expenses-by-category?${qs.toString()}`, {
      headers: authHeaders(token),
    });
  },

  monthlyOverview: async (token: string, year: number, month: number) => {
    return fetchClient(`/analytics/monthly-overview?year=${year}&month=${month}`, {
      headers: authHeaders(token),
    });
  },

  incomeSources: async (token: string, params: { from?: string; to?: string }) => {
    const qs = new URLSearchParams();
    if (params.from) qs.set("from", params.from);
    if (params.to) qs.set("to", params.to);
    return fetchClient(`/analytics/income-sources?${qs.toString()}`, {
      headers: authHeaders(token),
    });
  },

  netWorthHistory: async (token: string, params: { from?: string; to?: string }) => {
    const qs = new URLSearchParams();
    if (params.from) qs.set("from", params.from);
    if (params.to) qs.set("to", params.to);
    return fetchClient(`/analytics/net-worth-history?${qs.toString()}`, {
      headers: authHeaders(token),
    });
  },
};
