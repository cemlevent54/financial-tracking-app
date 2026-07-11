import { fetchClient } from "./client";
import type { User } from "../auth-context";

export interface RegisterData {
  name: string;
  email: string;
  password: string;
}

export interface LoginData {
  email: string;
  password: string;
}

export const authApi = {
  register: async (data: RegisterData) => {
    return fetchClient("/auth/register", {
      method: "POST",
      body: JSON.stringify(data),
    });
  },

  login: async (data: LoginData) => {
    return fetchClient("/auth/login", {
      method: "POST",
      body: JSON.stringify(data),
      credentials: "include", // needed to receive HttpOnly refresh token
    });
  },

  refresh: async () => {
    return fetchClient("/auth/refresh", {
      method: "POST",
      credentials: "include",
    });
  },

  logout: async () => {
    return fetchClient("/auth/logout", {
      method: "POST",
      credentials: "include",
    });
  },

  getMe: async (token: string) => {
    return fetchClient("/auth/me", {
      method: "GET",
      headers: {
        Authorization: `Bearer ${token}`,
      },
    });
  },
};
