"use client";

import { useCallback, useEffect, useState } from "react";
import { Bell, Check, CheckCheck, CreditCard, Info, Loader2, Repeat } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { notificationsApi, type Notification } from "@/lib/api/notifications";
import { useAuth } from "@/lib/auth-context";
import { cn } from "@/lib/utils";
import { ListSkeleton } from "@/components/ui/skeletons";

const typeIcons: Record<Notification["type"], typeof Bell> = {
  credit_card_due: CreditCard,
  recurring_upcoming: Repeat,
  custom: Info,
};

const POLL_MS = 60_000;
const MAX_ITEMS = 30;

function relativeTime(value: string) {
  const diff = Date.now() - new Date(value).getTime();
  const min = Math.round(diff / 60_000);
  if (min < 1) return "şimdi";
  if (min < 60) return `${min} dk önce`;
  const h = Math.round(min / 60);
  if (h < 24) return `${h} sa önce`;
  return new Date(value).toLocaleDateString("tr-TR");
}

/** Üst bardaki bildirim çanı: okunmamış sayısı + açılır liste. */
export function NotificationBell() {
  const { accessToken } = useAuth();
  const [items, setItems] = useState<Notification[]>([]);
  const [open, setOpen] = useState(false);
  const [loading, setLoading] = useState(false);
  const [busy, setBusy] = useState<string | null>(null);

  const load = useCallback(async () => {
    if (!accessToken) return;
    try {
      const res = await notificationsApi.list(accessToken);
      setItems((res?.data ?? []).slice(0, MAX_ITEMS));
    } catch {
      // Çan sessizce başarısız olur; sayfa akışını bozmasın.
    } finally {
      setLoading(false);
    }
  }, [accessToken]);

  useEffect(() => {
    load();
    const id = setInterval(load, POLL_MS);
    return () => clearInterval(id);
  }, [load]);

  useEffect(() => {
    if (open) {
      setLoading(items.length === 0);
      load();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open]);

  const unread = items.filter((n) => !n.is_read);

  async function markRead(ids: string[]) {
    if (!accessToken || ids.length === 0) return;
    setBusy(ids.length === 1 ? ids[0] : "all");
    try {
      await Promise.all(ids.map((id) => notificationsApi.markRead(accessToken, id)));
      setItems((list) => list.map((n) => (ids.includes(n.id) ? { ...n, is_read: true } : n)));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Okundu işaretlenemedi");
    } finally {
      setBusy(null);
    }
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger asChild>
        <Button
          variant="ghost"
          size="icon"
          className="relative"
          aria-label={unread.length > 0 ? `Bildirimler (${unread.length} okunmamış)` : "Bildirimler"}
        >
          <Bell className="h-5 w-5" />
          {unread.length > 0 && (
            <span className="absolute right-1 top-1 grid h-4 min-w-4 place-items-center rounded-full bg-primary px-1 text-[10px] font-semibold text-primary-foreground">
              {unread.length > 9 ? "9+" : unread.length}
            </span>
          )}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-[min(92vw,380px)] p-0">
        <div className="flex items-center justify-between border-b px-4 py-3">
          <p className="text-sm font-semibold">Bildirimler</p>
          {unread.length > 0 && (
            <Button
              variant="ghost"
              size="sm"
              className="h-7 gap-1 px-2 text-xs"
              onClick={() => markRead(unread.map((n) => n.id))}
              disabled={busy === "all"}
            >
              {busy === "all" ? <Loader2 className="h-3 w-3 animate-spin" /> : <CheckCheck className="h-3 w-3" />}
              Tümünü okundu say
            </Button>
          )}
        </div>
        <div className="max-h-[60vh] overflow-y-auto">
          {loading ? (
            <ListSkeleton rows={3} trailing={false} className="px-4" />
          ) : items.length === 0 ? (
            <p className="px-4 py-6 text-center text-sm text-muted-foreground">Henüz bildirim yok.</p>
          ) : (
            <ul className="divide-y">
              {items.map((n) => {
                const Icon = typeIcons[n.type] ?? Bell;
                return (
                  <li key={n.id} className={cn("flex items-start gap-3 px-4 py-3", !n.is_read && "bg-primary/5")}>
                    <Icon className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
                    <div className="min-w-0 flex-1">
                      <p className="text-sm font-medium">{n.title}</p>
                      <p className="text-xs text-muted-foreground">{n.message}</p>
                      <p className="mt-1 text-[11px] text-muted-foreground">{relativeTime(n.created_at)}</p>
                    </div>
                    {!n.is_read && (
                      <Button
                        size="icon"
                        variant="ghost"
                        className="h-7 w-7"
                        aria-label="Okundu işaretle"
                        onClick={() => markRead([n.id])}
                        disabled={busy === n.id}
                      >
                        <Check className="h-3.5 w-3.5" />
                      </Button>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </div>
      </PopoverContent>
    </Popover>
  );
}
