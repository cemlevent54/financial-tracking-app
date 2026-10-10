import { fetchClient } from "./client";

export interface Notification {
  id: string;
  user_id: string;
  type: "credit_card_due" | "recurring_upcoming" | "custom";
  title: string;
  message: string;
  related_entity_type: string | null;
  related_entity_id: string | null;
  channel: "in_app" | "email" | "push";
  is_read: boolean;
  scheduled_for: string | null;
  sent_at: string | null;
  created_at: string;
}

export interface NotificationSettings {
  id: string;
  user_id: string;
  notify_days_before_due: number;
  email_enabled: boolean;
  push_enabled: boolean;
  telegram_enabled: boolean;
  telegram_chat_id: string | null;
  /** Bot token gizlidir; API yalnızca ayarlı olup olmadığını döner. */
  telegram_bot_token_set: boolean;
  updated_at: string;
}

export interface NotificationSettingsInput {
  notify_days_before_due: number;
  email_enabled: boolean;
  push_enabled: boolean;
  telegram_enabled: boolean;
  telegram_chat_id: string | null;
  /** Gönderilmezse (undefined) mevcut token korunur, "" ise silinir. */
  telegram_bot_token?: string;
}

function authHeaders(token: string) {
  return { Authorization: `Bearer ${token}` };
}

export const notificationsApi = {
  list: async (token: string, unreadOnly = false) => {
    const qs = unreadOnly ? "?unread_only=true" : "";
    return fetchClient(`/notifications${qs}`, {
      headers: authHeaders(token),
    });
  },

  markRead: async (token: string, id: string) => {
    return fetchClient(`/notifications/${id}/read`, {
      method: "PATCH",
      headers: authHeaders(token),
    });
  },

  getSettings: async (token: string) => {
    return fetchClient("/settings/notifications", {
      headers: authHeaders(token),
    });
  },

  updateSettings: async (token: string, data: NotificationSettingsInput) => {
    return fetchClient("/settings/notifications", {
      method: "PUT",
      body: JSON.stringify(data),
      headers: authHeaders(token),
    });
  },

  testTelegram: async (token: string) => {
    return fetchClient("/settings/notifications/telegram/test", {
      method: "POST",
      headers: authHeaders(token),
    });
  },
};
