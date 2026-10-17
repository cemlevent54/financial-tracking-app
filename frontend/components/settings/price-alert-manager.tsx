"use client";

import { useEffect, useState } from "react";
import { BellRing, Loader2, Plus, Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  priceAlertsApi,
  type PriceAlert,
  type PriceAlertInstrumentType,
} from "@/lib/api/price-alerts";
import { useAuth } from "@/lib/auth-context";
import { ListSkeleton } from "@/components/ui/skeletons";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

const typeLabels: Record<PriceAlertInstrumentType, string> = {
  hisse: "Hisse",
  fon: "Fon",
  doviz: "Döviz",
  altin: "Altın",
};

/** Fiyat-eşik alarmları — eşik geçilince Telegram'a bir kez bildirilir. */
export function PriceAlertManager() {
  const { accessToken } = useAuth();
  const [alerts, setAlerts] = useState<PriceAlert[]>([]);
  const [loading, setLoading] = useState(true);
  const [form, setForm] = useState({
    instrument_code: "",
    instrument_type: "hisse" as PriceAlertInstrumentType,
    direction: "above" as PriceAlert["direction"],
    threshold: "",
  });
  const [creating, setCreating] = useState(false);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await priceAlertsApi.list(accessToken);
      setAlerts(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Alarmlar yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const threshold = parseFloat(form.threshold.replace(",", "."));
    if (Number.isNaN(threshold) || threshold <= 0) {
      toast.error("Eşik 0'dan büyük olmalı");
      return;
    }
    setCreating(true);
    try {
      await priceAlertsApi.create(accessToken, {
        instrument_code: form.instrument_code,
        instrument_type: form.instrument_type,
        direction: form.direction,
        threshold,
      });
      toast.success("Alarm eklendi");
      setForm((f) => ({ ...f, instrument_code: "", threshold: "" }));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Alarm eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  async function onDelete(id: string) {
    if (!accessToken) return;
    setDeletingId(id);
    try {
      await priceAlertsApi.delete(accessToken, id);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Alarm silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Fiyat Alarmları</CardTitle>
        <CardDescription>
          Takip edilen bir enstrümanın son fiyatı eşiği geçince Telegram&apos;a bildirim gelir
          (Telegram bildirimleri açık olmalı). Fiyatlar günlük fiyat çekme job&apos;larından okunur.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-5">
        <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5 sm:items-end">
          <div className="space-y-2">
            <Label htmlFor="pa-code">Kod</Label>
            <Input
              id="pa-code"
              placeholder="ör. THYAO, AAPL, USD"
              value={form.instrument_code}
              onChange={(e) => setForm((f) => ({ ...f, instrument_code: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="pa-type">Tür</Label>
            <select
              id="pa-type"
              className={selectClass}
              value={form.instrument_type}
              onChange={(e) =>
                setForm((f) => ({ ...f, instrument_type: e.target.value as PriceAlertInstrumentType }))
              }
            >
              {(Object.keys(typeLabels) as PriceAlertInstrumentType[]).map((t) => (
                <option key={t} value={t}>
                  {typeLabels[t]}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="pa-dir">Koşul</Label>
            <select
              id="pa-dir"
              className={selectClass}
              value={form.direction}
              onChange={(e) => setForm((f) => ({ ...f, direction: e.target.value as PriceAlert["direction"] }))}
            >
              <option value="above">Üstüne çıkarsa</option>
              <option value="below">Altına inerse</option>
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="pa-threshold">Eşik</Label>
            <Input
              id="pa-threshold"
              inputMode="decimal"
              value={form.threshold}
              onChange={(e) => setForm((f) => ({ ...f, threshold: e.target.value }))}
              required
            />
          </div>
          <Button type="submit" disabled={creating}>
            {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            Ekle
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={2} />
        ) : alerts.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz alarm yok.</p>
        ) : (
          <ul className="divide-y">
            {alerts.map((a) => (
              <li key={a.id} className="flex flex-wrap items-center gap-3 py-3 text-sm">
                <BellRing className="h-4 w-4 text-muted-foreground" />
                <span className="font-medium">{a.instrument_code}</span>
                <span className="text-muted-foreground">{typeLabels[a.instrument_type]}</span>
                <span>
                  {a.direction === "above" ? "≥" : "≤"} {a.threshold.toLocaleString("tr-TR")}
                </span>
                {a.triggered_at ? (
                  <Badge variant="secondary">
                    Tetiklendi · {a.triggered_price?.toLocaleString("tr-TR")} ·{" "}
                    {new Date(a.triggered_at).toLocaleDateString("tr-TR")}
                  </Badge>
                ) : (
                  <Badge>Bekliyor</Badge>
                )}
                <Button
                  size="icon"
                  variant="ghost"
                  className="ml-auto"
                  aria-label="Alarmı sil"
                  onClick={() => onDelete(a.id)}
                  disabled={deletingId === a.id}
                >
                  {deletingId === a.id ? (
                    <Loader2 className="h-4 w-4 animate-spin" />
                  ) : (
                    <Trash2 className="h-4 w-4 text-destructive" />
                  )}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
