import { fetchClient } from "./client";

export interface UpcomingPayment {
  credit_card_balance_id: string;
  credit_card_name: string;
  balance: number;
  currency: "TRY" | "USD";
  due_date: string;
}

export interface CategoryBreakdown {
  category_id: string;
  name: string;
  color_hex: string;
  amount_try: number;
}

export interface DashboardSummary {
  from: string;
  to: string;
  total_income_try: number;
  total_expense_try: number;
  pending_income_try: number;
  pending_expense_try: number;
  net_cash_flow_try: number;
  current_net_worth_try: number;
  upcoming_payments: UpcomingPayment[];
  expense_by_category: CategoryBreakdown[];
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const dashboardApi = {
  summary: async (token: string, params?: { from?: string; to?: string }) => {
    const qs = new URLSearchParams();
    if (params?.from) qs.set("from", params.from);
    if (params?.to) qs.set("to", params.to);
    const suffix = qs.toString() ? `?${qs.toString()}` : "";
    return fetchClient(`/dashboard/summary${suffix}`, { headers: authHeaders(token) });
  },
};
