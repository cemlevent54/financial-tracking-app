"use client";

import { useEffect, useState } from "react";
import { Loader2, Save, Send } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { notificationsApi, type NotificationSettingsInput } from "@/lib/api/notifications";
import { useAuth } from "@/lib/auth-context";
import { FormSkeleton } from "@/components/ui/skeletons";

const emptyForm: NotificationSettingsInput = {
  notify_days_before_due: 3,
  email_enabled: false,
  push_enabled: false,
  telegram_enabled: false,
  telegram_chat_id: null,
};

export function NotificationSettings() {
  const { accessToken } = useAuth();
  const [form, setForm] = useState<NotificationSettingsInput>(emptyForm);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [tokenSet, setTokenSet] = useState(false);
  // Yeni token girişi; boş bırakılırsa mevcut token korunur.
  const [tokenInput, setTokenInput] = useState("");
  const [testing, setTesting] = useState(false);

  useEffect(() => {
    if (!accessToken) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await notificationsApi.getSettings(accessToken);
      if (res?.data) {
        setForm({
          notify_days_before_due: res.data.notify_days_before_due,
          email_enabled: res.data.email_enabled,
          push_enabled: res.data.push_enabled,
          telegram_enabled: res.data.telegram_enabled,
          telegram_chat_id: res.data.telegram_chat_id,
        });
        setTokenSet(res.data.telegram_bot_token_set);
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Bildirim ayarları yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onSave(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setSaving(true);
    try {
      const res = await notificationsApi.updateSettings(accessToken, {
        ...form,
        ...(tokenInput.trim() !== "" ? { telegram_bot_token: tokenInput.trim() } : {}),
      });
      setTokenSet(Boolean(res?.data?.telegram_bot_token_set));
      setTokenInput("");
      toast.success("Bildirim ayarları kaydedildi");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kaydedilemedi");
    } finally {
      setSaving(false);
    }
  }

  async function onClearToken() {
    if (!accessToken) return;
    setSaving(true);
    try {
      await notificationsApi.updateSettings(accessToken, {
        ...form,
        telegram_enabled: false,
        telegram_bot_token: "",
      });
      setForm((f) => ({ ...f, telegram_enabled: false }));
      setTokenSet(false);
      toast.success("Telegram bot token'ı silindi");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Silinemedi");
    } finally {
      setSaving(false);
    }
  }

  async function onTestTelegram() {
    if (!accessToken) return;
    setTesting(true);
    try {
      await notificationsApi.testTelegram(accessToken);
      toast.success("Test mesajı gönderildi — Telegram'ı kontrol et");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Test mesajı gönderilemedi");
    } finally {
      setTesting(false);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Bildirim Ayarları</CardTitle>
        <CardDescription>
          Kredi kartı son ödeme günü yaklaştığında ne zaman ve nasıl haberdar olmak istediğini belirle.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {loading ? (
          <FormSkeleton fields={3} />
        ) : (
          <form onSubmit={onSave} className="space-y-4">
            <div className="space-y-2 sm:max-w-xs">
              <Label htmlFor="notify-days">Kaç gün önceden hatırlat</Label>
              <Input
                id="notify-days"
                type="number"
                min={0}
                max={30}
                value={form.notify_days_before_due}
                onChange={(e) =>
                  setForm((f) => ({
                    ...f,
                    notify_days_before_due: Number(e.target.value),
                  }))
                }
              />
            </div>

            <div className="space-y-2">
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  className="h-4 w-4 rounded border-input"
                  checked={form.email_enabled}
                  onChange={(e) =>
                    setForm((f) => ({ ...f, email_enabled: e.target.checked }))
                  }
                />
                E-posta ile bildir
              </label>
              <label className="flex items-center gap-2 text-sm">
                <input
                  type="checkbox"
                  className="h-4 w-4 rounded border-input"
                  checked={form.push_enabled}
                  onChange={(e) =>
                    setForm((f) => ({ ...f, push_enabled: e.target.checked }))
                  }
                />
                Push bildirim ile bildir
              </label>
              <p className="text-xs text-muted-foreground">
                E-posta/push gönderimi henüz aktif değil (yakında) — şimdilik yalnızca uygulama içi
                bildirimler (üst bardaki çan) çalışır.
              </p>
            </div>

            <div className="space-y-3 rounded-lg border p-4">
              <label className="flex items-center gap-2 text-sm font-medium">
                <input
                  type="checkbox"
                  className="h-4 w-4 rounded border-input"
                  checked={form.telegram_enabled}
                  onChange={(e) => setForm((f) => ({ ...f, telegram_enabled: e.target.checked }))}
                />
                Telegram ile bildir (günlük özet + fiyat alarmları)
              </label>
              <p className="text-xs text-muted-foreground">
                @BotFather ile bir bot oluştur, token&apos;ı yapıştır; bota bir mesaj attıktan sonra
                chat id&apos;ni (ör. @userinfobot ile) gir. Günlük özet her akşam 21:05&apos;te gönderilir.
              </p>
              <div className="grid gap-3 sm:grid-cols-2">
                <div className="space-y-2">
                  <Label htmlFor="tg-token">Bot token</Label>
                  <Input
                    id="tg-token"
                    type="password"
                    autoComplete="off"
                    placeholder={tokenSet ? "•••••••• (kayıtlı — değiştirmek için yaz)" : "123456:ABC-DEF…"}
                    value={tokenInput}
                    onChange={(e) => setTokenInput(e.target.value)}
                  />
                </div>
                <div className="space-y-2">
                  <Label htmlFor="tg-chat">Chat id</Label>
                  <Input
                    id="tg-chat"
                    placeholder="ör. 123456789"
                    value={form.telegram_chat_id ?? ""}
                    onChange={(e) =>
                      setForm((f) => ({ ...f, telegram_chat_id: e.target.value === "" ? null : e.target.value }))
                    }
                  />
                </div>
              </div>
              <div className="flex flex-wrap gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={onTestTelegram}
                  disabled={testing || !tokenSet || !form.telegram_chat_id}
                >
                  {testing ? <Loader2 className="h-4 w-4 animate-spin" /> : <Send className="h-4 w-4" />}
                  Test mesajı gönder
                </Button>
                {tokenSet && (
                  <Button type="button" variant="ghost" size="sm" onClick={onClearToken} disabled={saving}>
                    Token&apos;ı sil
                  </Button>
                )}
              </div>
              {!tokenSet && (
                <p className="text-xs text-muted-foreground">Test için önce token ve chat id&apos;yi kaydet.</p>
              )}
            </div>

            <Button type="submit" disabled={saving}>
              {saving ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Save className="h-4 w-4" />
              )}
              Kaydet
            </Button>
          </form>
        )}
      </CardContent>
    </Card>
  );
}
