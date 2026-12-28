"use client";

import { useState } from "react";
import Link from "next/link";
import { Loader2 } from "lucide-react";
import { toast } from "sonner";
import { AuthShell } from "@/components/auth/auth-shell";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { authApi } from "@/lib/api/auth";
import { useAuth } from "@/lib/auth-context";
import { useI18n } from "@/lib/i18n/i18n-context";

// Demo kurulumunda (docker compose) seed'in açtığı hesap; herkese açık bilgidir.
const DEMO_MODE = process.env.NEXT_PUBLIC_DEMO_MODE === "true";
const DEMO_ACCOUNT = { email: "demo@example.com", password: "demo12345" };

export default function LoginPage() {
  const { login } = useAuth();
  const { t } = useI18n();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [loading, setLoading] = useState(false);

  async function signIn(credentials: { email: string; password: string }) {
    if (loading) return;
    setLoading(true);
    try {
      const res = await authApi.login(credentials);
      const token = res?.data?.access_token as string | undefined;
      if (!token) throw new Error(t("login.noToken"));

      let user;
      try {
        const me = await authApi.getMe(token);
        user = me?.data;
      } catch {
        // /me başarısız olsa da girişe devam et
      }
      toast.success(t("login.success"));
      // Yönlendirme tamamlanıp sayfa değişene kadar buton kilitli kalır.
      login(token, user);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : t("login.failed"));
      setLoading(false);
    }
  }

  function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    void signIn({ email, password });
  }

  function onDemo() {
    setEmail(DEMO_ACCOUNT.email);
    setPassword(DEMO_ACCOUNT.password);
    void signIn(DEMO_ACCOUNT);
  }

  return (
    <AuthShell title={t("login.title")} subtitle={t("login.subtitle")}>
      <form onSubmit={onSubmit} className="space-y-4">
        <div className="space-y-2">
          <Label htmlFor="email">{t("auth.email")}</Label>
          <Input
            id="email"
            type="email"
            autoComplete="email"
            placeholder={t("auth.emailPlaceholder")}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </div>
        <div className="space-y-2">
          <Label htmlFor="password">{t("auth.password")}</Label>
          <Input
            id="password"
            type="password"
            autoComplete="current-password"
            placeholder="••••••••"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </div>
        <Button type="submit" className="w-full" disabled={loading}>
          {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
          {t("login.submit")}
        </Button>
      </form>
      {DEMO_MODE && (
        <div className="mt-3 space-y-2">
          <Button type="button" variant="outline" className="w-full" onClick={onDemo} disabled={loading}>
            {t("login.demo")}
          </Button>
          <p className="text-center text-xs text-muted-foreground">{t("login.demoHint")}</p>
        </div>
      )}
      <p className="mt-6 text-center text-sm text-muted-foreground">
        {t("login.noAccount")}{" "}
        <Link href="/register" className="font-medium text-primary hover:underline">
          {t("login.toRegister")}
        </Link>
      </p>
    </AuthShell>
  );
}
