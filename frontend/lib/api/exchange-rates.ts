import { fetchClient } from "./client";

export interface ExchangeRate {
  id: string;
  currency_pair: string;
  rate: number;
  effective_date: string;
  source: "manual" | "cron";
  entered_at: string;
}

export interface ExchangeRateInput {
  currency_pair?: string;
  rate: number;
  effective_date: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const exchangeRatesApi = {
  latest: async (token: string, currencyPair = "USDTRY") => {
    return fetchClient(`/exchange-rates/latest?currency_pair=${currencyPair}`, {
      headers: authHeaders(token),
    });
  },

  list: async (token: string, currencyPair = "USDTRY") => {
    return fetchClient(`/exchange-rates?currency_pair=${currencyPair}`, {
      headers: authHeaders(token),
    });
  },

  create: async (token: string, data: ExchangeRateInput) => {
    return fetchClient("/exchange-rates", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },
};
