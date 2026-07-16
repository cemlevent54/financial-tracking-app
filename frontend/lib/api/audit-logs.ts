import { fetchClient } from "./client";

export interface AuditLog {
  id: string;
  user_id: string | null;
  api_key_id: string | null;
  actor_type: "user" | "api_key" | "system";
  http_method: string;
  endpoint: string;
  status_code: number;
  ip_address: string | null;
  entity_type: string | null;
  entity_id: string | null;
  action: "create" | "update" | "delete" | "read" | null;
  created_at: string;
}

export interface AuditLogFilter {
  actor_type?: string;
  api_key_id?: string;
  from?: string;
  to?: string;
  endpoint?: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const auditLogsApi = {
  list: async (token: string, filter: AuditLogFilter = {}) => {
    const params = new URLSearchParams();
    Object.entries(filter).forEach(([key, value]) => {
      if (value) params.set(key, value);
    });
    const qs = params.toString();
    return fetchClient(`/audit-logs${qs ? `?${qs}` : ""}`, {
      headers: authHeaders(token),
    });
  },
};
