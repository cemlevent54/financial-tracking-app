import { fetchClient } from "./client";

export interface ApiKey {
  id: string;
  user_id: string;
  name: string;
  key_prefix: string;
  expires_at: string | null;
  is_active: boolean;
  last_used_at: string | null;
  revoked_at: string | null;
  created_at: string;
}

export interface ApiKeyCreateInput {
  name: string;
  expires_at?: string | null;
}

export interface ApiKeyUpdateInput {
  name: string;
  is_active: boolean;
  expires_at?: string | null;
}

export interface ApiKeyCreatedResult {
  api_key: ApiKey;
  raw_key: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const apiKeysApi = {
  list: async (token: string) => {
    return fetchClient("/api-keys", {
      headers: authHeaders(token),
    });
  },

  create: async (token: string, data: ApiKeyCreateInput) => {
    return fetchClient("/api-keys", {
      method: "POST",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  update: async (token: string, id: string, data: ApiKeyUpdateInput) => {
    return fetchClient(`/api-keys/${id}`, {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  regenerate: async (token: string, id: string) => {
    return fetchClient(`/api-keys/${id}/regenerate`, {
      method: "POST",
      headers: authHeaders(token),
    });
  },

  remove: async (token: string, id: string) => {
    return fetchClient(`/api-keys/${id}`, {
      method: "DELETE",
      headers: authHeaders(token),
    });
  },
};
