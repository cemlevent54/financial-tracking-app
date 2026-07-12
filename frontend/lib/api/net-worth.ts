import { fetchClient } from "./client";

export interface NetWorthSnapshot {
  id: string;
  user_id: string;
  snapshot_date: string;
  total_cash_try: number;
  total_investment_try: number;
  total_debt_try: number;
  net_worth_try: number;
  exchange_rate_used: number;
  source: "cron" | "manual";
  note: string | null;
  created_at: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const netWorthApi = {
  latest: async (token: string) => {
    return fetchClient("/net-worth-snapshots/latest", { headers: authHeaders(token) });
  },

  list: async (token: string) => {
    return fetchClient("/net-worth-snapshots", { headers: authHeaders(token) });
  },

  createSnapshot: async (token: string, note?: string | null) => {
    return fetchClient("/net-worth-snapshots", {
      method: "POST",
      body: JSON.stringify({ note: note ?? null }),
      headers: authHeaders(token),
    });
  },
};
