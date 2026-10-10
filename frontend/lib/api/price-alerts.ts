import { fetchClient } from "./client";

export type PriceAlertInstrumentType = "hisse" | "fon" | "doviz" | "altin";

export interface PriceAlert {
  id: string;
  user_id: string;
  instrument_code: string;
  instrument_type: PriceAlertInstrumentType;
  direction: "above" | "below";
  threshold: number;
  is_active: boolean;
  triggered_at: string | null;
  triggered_price: number | null;
  created_at: string;
}

export interface PriceAlertInput {
  instrument_code: string;
  instrument_type: PriceAlertInstrumentType;
  direction: PriceAlert["direction"];
  threshold: number;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const priceAlertsApi = {
  list: async (token: string) => fetchClient("/price-alerts", { headers: authHeaders(token) }),
  create: async (token: string, data: PriceAlertInput) =>
    fetchClient("/price-alerts", {
      method: "POST",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    }),
  delete: async (token: string, id: string) =>
    fetchClient(`/price-alerts/${id}`, { method: "DELETE", headers: authHeaders(token) }),
};
