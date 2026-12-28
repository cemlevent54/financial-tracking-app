import { fetchClient } from "./client";
import type { Account } from "./accounts";

/** Otomatik fiyatlama kaynağı; null ise değer elle girilir. */
export type PricingClass = "hisse" | "fon" | "doviz" | "altin";

export interface InvestmentType {
  id: string;
  user_id: string;
  name: string;
  color_hex: string;
  pricing_class: PricingClass | null;
  created_at: string;
}

export interface InvestmentTypeInput {
  name: string;
  color_hex: string;
  /** "" = elle. Güncellemede gönderilmezse mevcut değer korunur. */
  pricing_class?: PricingClass | "";
}

export interface ComputeTask {
  id: string;
  status: "running" | "completed" | "failed";
  total: number;
  processed: number;
  success_count: number;
  error_count: number;
  created_at: string;
  updated_at: string;
}

export type InstrumentMarket = "TR" | "US";

export interface Investment {
  id: string;
  user_id: string;
  investment_type_id: string;
  name: string;
  custody_name: string | null;
  currency: Account["currency"];
  symbol_code: string | null;
  instrument_market: InstrumentMarket | null;
  is_active: boolean;
  note: string | null;
  created_at: string;
  // En son girilen değer (yoksa null) — liste endpoint'i dolduruyor.
  latest_value: number | null;
}

export interface InvestmentInput {
  investment_type_id: string;
  name: string;
  custody_name?: string | null;
  currency: Account["currency"];
  symbol_code?: string | null;
  instrument_market?: InstrumentMarket | null;
  note?: string | null;
}

export interface InvestmentValue {
  id: string;
  investment_id: string;
  value: number;
  value_date: string;
  entered_at: string;
  source: "manual" | "auto";
  note: string | null;
}

export interface InvestmentValueInput {
  value: number;
  value_date?: string;
  note?: string | null;
}

// Faz 2.5 — Hisse/Fon adet hareketleri.
export interface InvestmentUnitTransaction {
  id: string;
  investment_id: string;
  quantity_delta: number;
  transaction_date: string;
  entered_at: string;
  note: string | null;
}

export interface InvestmentUnitTransactionInput {
  quantity_delta: number;
  transaction_date?: string;
  note?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const investmentTypesApi = {
  list: async (token: string) => {
    return fetchClient("/investment-types", { headers: authHeaders(token) });
  },

  create: async (token: string, data: InvestmentTypeInput) => {
    return fetchClient("/investment-types", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: InvestmentTypeInput) => {
    return fetchClient(`/investment-types/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },
};

export const investmentsApi = {
  list: async (token: string) => {
    return fetchClient("/investments", { headers: authHeaders(token) });
  },

  create: async (token: string, data: InvestmentInput) => {
    return fetchClient("/investments", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: InvestmentInput) => {
    return fetchClient(`/investments/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/investments/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },

  listValues: async (token: string, investmentId: string) => {
    return fetchClient(`/investments/${investmentId}/values`, {
      headers: authHeaders(token),
    });
  },

  addValue: async (token: string, investmentId: string, data: InvestmentValueInput) => {
    return fetchClient(`/investments/${investmentId}/values`, {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  updateValue: async (
    token: string,
    investmentId: string,
    valueId: string,
    data: InvestmentValueInput
  ) => {
    return fetchClient(`/investments/${investmentId}/values/${valueId}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  removeValue: async (token: string, investmentId: string, valueId: string) => {
    return fetchClient(`/investments/${investmentId}/values/${valueId}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },

  listUnitTransactions: async (token: string, investmentId: string) => {
    return fetchClient(`/investments/${investmentId}/unit-transactions`, {
      headers: authHeaders(token),
    });
  },

  addUnitTransaction: async (
    token: string,
    investmentId: string,
    data: InvestmentUnitTransactionInput,
  ) => {
    return fetchClient(`/investments/${investmentId}/unit-transactions`, {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  computeValue: async (token: string, investmentId: string) => {
    return fetchClient(`/investments/${investmentId}/compute-value`, {
      method: "POST",
      headers: authHeaders(token),
    });
  },

  computeAllAsync: async (token: string) => {
    return fetchClient(`/investments/compute-all`, {
      method: "POST",
      headers: authHeaders(token),
    });
  },

  getComputeAllStatus: async (token: string, taskId: string) => {
    return fetchClient(`/investments/compute-all/${taskId}`, {
      method: "GET",
      headers: authHeaders(token),
    });
  },
};
