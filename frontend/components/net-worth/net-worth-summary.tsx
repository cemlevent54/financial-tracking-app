"use client";

import { useEffect, useState } from "react";
import { Landmark, Wallet, TrendingUp, CreditCard, Loader2, RefreshCw, Check } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { StatCard } from "@/components/dashboard/stat-card";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { netWorthApi, type NetWorthSnapshot } from "@/lib/api/net-worth";
import { exchangeRatesApi, type ExchangeRate } from "@/lib/api/exchange-rates";
import { ApiError } from "@/lib/api/client";
import { useAuth } from "@/lib/auth-context";
import { StatGridSkeleton } from "@/components/ui/skeletons";
import { Skeleton } from "@/components/ui/skeleton";

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

export function NetWorthSummary({ onComputed }: { onComputed?: () => void }) {
  const { accessToken } = useAuth();
  const [snapshot, setSnapshot] = useState<NetWorthSnapshot | null>(null);
  const [loading, setLoading] = useState(true);
  const [computing, setComputing] = useState(false);
  const [notFound, setNotFound] = useState(false);

  const [latestRate, setLatestRate] = useState<ExchangeRate | null>(null);
  const [rateLoading, setRateLoading] = useState(true);
  const [rateForm, setRateForm] = useState({ rate: "", effective_date: todayISO() });
  const [savingRate, setSavingRate] = useState(false);
  const [showRateForm, setShowRateForm] = useState(false);

  useEffect(() => {
    if (!accessToken) return;
    load();
    loadRate();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    setNotFound(false);
    try {
      const res = await netWorthApi.latest(accessToken);
      setSnapshot(res?.data ?? null);
    } catch (err) {
      // Henüz kayıt yok: hata değil, boş durum.
      if (err instanceof ApiError && err.code === "networth.snapshot_not_found") {
        setNotFound(true);
      } else {
        toast.error(err instanceof Error ? err.message : "Net varlık yüklenemedi");
      }
    } finally {
      setLoading(false);
    }
  }

  async function loadRate() {
    if (!accessToken) return;
    try {
      const res = await exchangeRatesApi.latest(accessToken);
      setLatestRate(res?.data ?? null);
    } catch {
      setLatestRate(null);
    } finally {
      setRateLoading(false);
    }
  }

  async function onCompute() {
    if (!accessToken) return;
    setComputing(true);
    try {
      await netWorthApi.createSnapshot(accessToken);
      toast.success("Net varlık hesaplandı");
      onComputed?.();
      await load();
    } catch (err) {
      const message = err instanceof Error ? err.message : "Hesaplanamadı";
      if (err instanceof ApiError && err.code === "networth.usd_rate_required") {
        setShowRateForm(true);
        toast.error("Önce USDTRY kuru gir");
      } else {
        toast.error(message);
      }
    } finally {
      setComputing(false);
    }
  }

  async function onSaveRate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    const rate = parseFloat(rateForm.rate);
    if (Number.isNaN(rate) || rate <= 0) {
      toast.error("Geçerli bir kur gir");
      return;
    }
    setSavingRate(true);
    try {
      await exchangeRatesApi.create(accessToken, {
        currency_pair: "USDTRY",
        rate,
        effective_date: rateForm.effective_date,
      });
      toast.success("USDTRY kuru kaydedildi");
      setShowRateForm(false);
      setRateForm({ rate: "", effective_date: todayISO() });
      await loadRate();
      await onCompute();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kur kaydedilemedi");
    } finally {
      setSavingRate(false);
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between space-y-0">
        <div>
          <CardTitle>Net Varlık</CardTitle>
          <CardDescription>
            {snapshot
              ? `${new Date(snapshot.snapshot_date).toLocaleDateString("tr-TR")} itibarıyla`
              : "Nakit + yatırım − borç"}
          </CardDescription>
        </div>
        <Button size="sm" variant="outline" onClick={onCompute} disabled={computing}>
          {computing ? (
            <Loader2 className="h-4 w-4 animate-spin" />
          ) : (
            <RefreshCw className="h-4 w-4" />
          )}
          Şimdi Hesapla
        </Button>
      </CardHeader>
      <CardContent className="space-y-4">
        <div className="flex flex-wrap items-center gap-2 rounded-md border bg-muted/30 p-3 text-sm">
          <span className="text-muted-foreground">USDTRY kuru:</span>
          {rateLoading ? (
            <Skeleton className="h-4 w-28" />
          ) : latestRate ? (
            <span className="font-medium tabular-nums">
              {latestRate.rate.toLocaleString("tr-TR", { minimumFractionDigits: 2 })}
              <span className="ml-1 text-xs text-muted-foreground">
                ({new Date(latestRate.effective_date).toLocaleDateString("tr-TR")})
              </span>
            </span>
          ) : (
            <span className="text-muted-foreground">girilmedi</span>
          )}
          <Button
            size="sm"
            variant="ghost"
            className="ml-auto"
            disabled={rateLoading}
            onClick={() => setShowRateForm((v) => !v)}
          >
            {latestRate ? "Kuru Güncelle" : "Kur Gir"}
          </Button>
        </div>

        {showRateForm && (
          <form
            onSubmit={onSaveRate}
            className="grid gap-2 sm:grid-cols-[1fr_1fr_auto] sm:items-end rounded-md border p-3"
          >
            <div className="space-y-1">
              <Label htmlFor="nw-rate">USDTRY Kuru</Label>
              <Input
                id="nw-rate"
                type="number"
                step="0.0001"
                placeholder="ör. 34.25"
                value={rateForm.rate}
                onChange={(e) => setRateForm((f) => ({ ...f, rate: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-1">
              <Label htmlFor="nw-rate-date">Tarih</Label>
              <Input
                id="nw-rate-date"
                type="date"
                value={rateForm.effective_date}
                onChange={(e) => setRateForm((f) => ({ ...f, effective_date: e.target.value }))}
                required
              />
            </div>
            <Button type="submit" size="sm" disabled={savingRate}>
              {savingRate ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Check className="h-4 w-4" />
              )}
              Kaydet
            </Button>
          </form>
        )}

        {loading ? (
          <StatGridSkeleton count={4} />
        ) : notFound || !snapshot ? (
          <p className="text-sm text-muted-foreground">
            Henüz net varlık hesaplanmadı. Önce bir USDTRY döviz kuru gir, sonra &quot;Şimdi
            Hesapla&quot; butonuna bas.
          </p>
        ) : (
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            <StatCard
              label="Net Varlık"
              value={snapshot.net_worth_try}
              icon={<Landmark className="h-4 w-4" />}
              accent="text-primary"
            />
            <StatCard
              label="Nakit"
              value={snapshot.total_cash_try}
              icon={<Wallet className="h-4 w-4" />}
              accent="text-finance-income"
            />
            <StatCard
              label="Yatırım"
              value={snapshot.total_investment_try}
              icon={<TrendingUp className="h-4 w-4" />}
              accent="text-finance-stock"
            />
            <StatCard
              label="Borç"
              value={snapshot.total_debt_try}
              icon={<CreditCard className="h-4 w-4" />}
              accent="text-finance-debt"
            />
          </div>
        )}
      </CardContent>
    </Card>
  );
}
