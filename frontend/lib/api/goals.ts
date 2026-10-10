import { fetchClient } from "./client";
import type { DisplayCurrency } from "@/lib/currency";

export type GoalTrackingMode = "manual" | "net_worth" | "portfolio" | "cash";

export const trackingModeLabels: Record<GoalTrackingMode, string> = {
  manual: "Manuel",
  net_worth: "Net varlık",
  portfolio: "Portföy",
  cash: "Nakit",
};

export interface FinancialGoal {
  id: string;
  user_id: string;
  name: string;
  target_amount: number;
  current_amount: number | null;
  tracking_mode: GoalTrackingMode;
  currency: DisplayCurrency;
  target_date: string | null;
  note: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
  /** Hedefin para biriminde güncel ilerleme (otomatik modlarda canlı hesaplanır). */
  progress_amount: number | null;
  /** 0–100 arası ilerleme yüzdesi; hesaplanamadıysa null (ör. kur yok). */
  progress_pct: number | null;
}

export interface FinancialGoalInput {
  name: string;
  target_amount: number;
  current_amount?: number | null;
  tracking_mode: GoalTrackingMode;
  currency: DisplayCurrency;
  target_date?: string | null;
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const goalsApi = {
  list: async (token: string) => fetchClient("/financial-goals", { headers: authHeaders(token) }),
  create: async (token: string, data: FinancialGoalInput) =>
    fetchClient("/financial-goals", {
      method: "POST",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    }),
  update: async (token: string, id: string, data: FinancialGoalInput) =>
    fetchClient(`/financial-goals/${id}`, {
      method: "PUT",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    }),
  delete: async (token: string, id: string) =>
    fetchClient(`/financial-goals/${id}`, { method: "DELETE", headers: authHeaders(token) }),
};
