import { fetchClient } from "./client";

export interface Category {
  id: string;
  user_id: string;
  name: string;
  type: "income" | "expense" | "transfer";
  color_hex: string;
  icon: string | null;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface CategoryInput {
  name: string;
  type: Category["type"];
  color_hex?: string;
  icon?: string | null;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

function sanitize(input: CategoryInput): CategoryInput {
  return {
    ...input,
    icon: input.icon && input.icon.trim() !== "" ? input.icon : null,
  };
}

export const categoriesApi = {
  list: async (token: string, type?: Category["type"]) => {
    const qs = type ? `?type=${type}` : "";
    return fetchClient(`/categories${qs}`, {
      headers: authHeaders(token),
    });
  },

  create: async (token: string, data: CategoryInput) => {
    return fetchClient("/categories", {
      method: "POST",
      body: JSON.stringify(sanitize(data)),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: CategoryInput) => {
    return fetchClient(`/categories/${id}`, {
      method: "PUT",
      body: JSON.stringify(sanitize(data)),
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/categories/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },
};
