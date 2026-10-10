import { fetchClient } from "./client";

export interface CalendarEntry {
  type: "income" | "expense" | "transfer" | "credit_card_due" | "dividend";
  /** Sadece transfer kayıtlarında: "in" kasaya giriş, "out" kasadan çıkış. */
  transfer_direction?: "in" | "out";
  id: string;
  title: string;
  amount: number;
  currency: "TRY" | "USD";
  is_recurring: boolean;
  projected: boolean;
}

export type CalendarDays = Record<string, CalendarEntry[]>;

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const calendarApi = {
  get: async (token: string, year: number, month: number) => {
    return fetchClient(`/calendar?year=${year}&month=${month}`, {
      headers: authHeaders(token),
    });
  },
};
