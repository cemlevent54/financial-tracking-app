"use client";

import { useEffect, useState } from "react";
import { Bell, CreditCard, Repeat, Info, Check } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
import { Card, CardContent } from "@/components/ui/card";
import { notificationsApi, type Notification } from "@/lib/api/notifications";
import { useAuth } from "@/lib/auth-context";
import { cn } from "@/lib/utils";

const typeIcons: Record<Notification["type"], typeof Bell> = {
  credit_card_due: CreditCard,
  recurring_upcoming: Repeat,
  custom: Info,
};

function formatDate(value: string) {
  return new Date(value).toLocaleString("tr-TR");
}

export default function BildirimlerPage() {
  const { accessToken } = useAuth();
  const [notifications, setNotifications] = useState<Notification[]>([]);
  const [loading, setLoading] = useState(true);
  const [onlyUnread, setOnlyUnread] = useState(false);
  const [markingId, setMarkingId] = useState<string | null>(null);

  useEffect(() => {
    if (!accessToken) return;
    load(onlyUnread);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken, onlyUnread]);

  async function load(unreadOnly: boolean) {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await notificationsApi.list(accessToken, unreadOnly);
      setNotifications(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Bildirimler yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onMarkRead(id: string) {
    if (!accessToken) return;
    setMarkingId(id);
    try {
      await notificationsApi.markRead(accessToken, id);
      setNotifications((list) =>
        list.map((n) => (n.id === id ? { ...n, is_read: true } : n)),
      );
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Okundu işaretlenemedi");
    } finally {
      setMarkingId(null);
    }
  }

  const unreadCount = notifications.filter((n) => !n.is_read).length;

  return (
    <div className="mx-auto max-w-3xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="font-display text-2xl font-semibold tracking-tight">Bildirimler</h2>
          <p className="text-sm text-muted-foreground">
            Yaklaşan kredi kartı ödemeleri ve diğer uygulama içi bildirimler.
          </p>
        </div>
        <Button
          variant={onlyUnread ? "default" : "outline"}
          size="sm"
          onClick={() => setOnlyUnread((v) => !v)}
        >
          {onlyUnread ? "Sadece okunmamışlar" : "Tümü"}
          {unreadCount > 0 && !onlyUnread ? ` (${unreadCount})` : ""}
        </Button>
      </div>

      <Card>
        <CardContent className="pt-6">
          {loading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
          ) : notifications.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              {onlyUnread ? "Okunmamış bildirim yok." : "Henüz bildirim yok."}
            </p>
          ) : (
            <ul className="divide-y">
              {notifications.map((n) => {
                const Icon = typeIcons[n.type] ?? Bell;
                return (
                  <li
                    key={n.id}
                    className={cn(
                      "flex items-start gap-3 py-3",
                      !n.is_read && "-mx-2 rounded-md bg-primary/5 px-2",
                    )}
                  >
                    <Icon className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                    <div className="min-w-0 flex-1">
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{n.title}</span>
                        {!n.is_read && <Badge>Yeni</Badge>}
                      </div>
                      <p className="text-sm text-muted-foreground">{n.message}</p>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {formatDate(n.created_at)}
                      </p>
                    </div>
                    {!n.is_read && (
                      <Button
                        size="icon"
                        variant="ghost"
                        title="Okundu işaretle"
                        onClick={() => onMarkRead(n.id)}
                        disabled={markingId === n.id}
                      >
                        <Check className="h-4 w-4" />
                      </Button>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
