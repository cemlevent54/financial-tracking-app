import { fetchClient } from "./client";

export interface InstrumentPrice {
  id: string;
  instrument_code: string;
  instrument_type: "hisse" | "fon";
  market: "TR" | "US";
  price: number;
  currency: "TRY" | "USD";
  price_date: string;
  source: "collectapi" | "fonoloji" | "manual";
  fetched_at: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const instrumentPricesApi = {
  get: async (
    token: string,
    instrumentType: InstrumentPrice["instrument_type"],
    code: string,
    date?: string,
  ) => {
    const qs = date ? `?date=${date}` : "";
    return fetchClient(`/instrument-prices/${instrumentType}/${code}${qs}`, {
      headers: authHeaders(token),
    });
  },
};
