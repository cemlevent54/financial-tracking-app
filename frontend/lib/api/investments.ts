import { fetchClient } from "./client";
import type { Account } from "./accounts";

export interface InvestmentType {
  id: string;
  user_id: string;
  name: string;
  color_hex: string;
  created_at: string;
}

export interface InvestmentTypeInput {
  name: string;
  color_hex: string;
}

export interface Investment {
  id: string;
  user_id: string;
  investment_type_id: string;
  name: string;
  custody_name: string | null;
  currency: Account["currency"];
  is_active: boolean;
  note: string | null;
  created_at: string;
}

export interface InvestmentInput {
  investment_type_id: string;
  name: string;
  custody_name?: string | null;
  currency: Account["currency"];
  note?: string | null;
}

export interface InvestmentValue {
  id: string;
  investment_id: string;
  value: number;
  value_date: string;
  entered_at: string;
  note: string | null;
}

export interface InvestmentValueInput {
  value: number;
  value_date?: string;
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
};
