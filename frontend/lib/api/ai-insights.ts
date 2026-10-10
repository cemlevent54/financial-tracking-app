import { fetchClient } from "./client";

export type LLMProvider = "claude" | "gemini";

export const llmProviderLabels: Record<LLMProvider, string> = {
  claude: "Claude (Anthropic)",
  gemini: "Gemini (Google)",
};

export interface LLMKey {
  id: string;
  provider: LLMProvider;
  /** Anahtarın yalnızca son 4 karakteri ("…abcd"). */
  key_hint: string;
  model: string | null;
  created_at: string;
  updated_at: string;
}

export interface AIInsight {
  id: string;
  provider: LLMProvider;
  model: string;
  period_start: string;
  period_end: string;
  content: string;
  created_at: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const llmKeysApi = {
  list: async (token: string) => fetchClient("/api-keys/llm", { headers: authHeaders(token) }),
  set: async (token: string, provider: LLMProvider, data: { api_key: string; model?: string | null }) =>
    fetchClient(`/api-keys/llm/${provider}`, {
      method: "PUT",
      headers: authHeaders(token),
      body: JSON.stringify(data),
    }),
  delete: async (token: string, provider: LLMProvider) =>
    fetchClient(`/api-keys/llm/${provider}`, { method: "DELETE", headers: authHeaders(token) }),
};

export const aiInsightsApi = {
  list: async (token: string) => fetchClient("/ai-insights", { headers: authHeaders(token) }),
  generate: async (token: string) =>
    fetchClient("/ai-insights/generate", { method: "POST", headers: authHeaders(token) }),
};
