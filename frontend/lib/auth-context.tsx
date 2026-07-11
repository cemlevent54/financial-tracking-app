"use client";

import React, { createContext, useContext, useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { authApi } from "./api/auth";

export interface User {
  id: string;
  email: string;
  name: string;
}

interface AuthContextType {
  accessToken: string | null;
  user: User | null;
  login: (token: string, user?: User) => void;
  logout: () => void;
  isLoading: boolean;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

export function AuthProvider({ children }: { children: React.ReactNode }) {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  useEffect(() => {
    const checkAuth = async () => {
      try {
        const data = await authApi.refresh();
        if (data?.data?.access_token) {
          const token = data.data.access_token;
          setAccessToken(token);
          
          try {
            const meData = await authApi.getMe(token);
            setUser(meData.data);
          } catch (meErr) {
            console.error("Failed to fetch user data", meErr);
          }
        }
      } catch (err) {
        // Ziyaretçinin ilk girişi ise refresh token olmaması normaldir.
        // Hata basmak yerine sessizce veya debug olarak loglayalım.
        console.debug("Kullanıcı oturumu bulunamadı veya süre doldu.");
      } finally {
        setIsLoading(false);
      }
    };
    checkAuth();
  }, []);

  const login = (token: string, userData?: User) => {
    setAccessToken(token);
    if (userData) setUser(userData);
    router.push("/dashboard");
  };

  const logout = async () => {
    try {
      await authApi.logout();
    } catch(err) {
      console.error("Logout error", err);
    }
    setAccessToken(null);
    setUser(null);
    router.push("/login");
  };

  return (
    <AuthContext.Provider value={{ accessToken, user, login, logout, isLoading }}>
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (context === undefined) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
}
