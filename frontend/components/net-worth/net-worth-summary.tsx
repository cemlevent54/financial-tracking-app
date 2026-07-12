"use client";

import { useEffect, useState } from "react";
import { Landmark, Wallet, TrendingUp, CreditCard, Loader2, RefreshCw } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { StatCard } from "@/components/dashboard/stat-card";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { netWorthApi, type NetWorthSnapshot } from "@/lib/api/net-worth";
import { useAuth } from "@/lib/auth-context";

export function NetWorthSummary() {
  const { accessToken } = useAuth();
  const [snapshot, setSnapshot] = useState<NetWorthSnapshot | null>(null);
  const [loading, setLoading] = useState(true);
  const [computing, setComputing] = useState(false);
  const [notFound, setNotFound] = useState(false);

  useEffect(() => {
    if (!accessToken) return;
    load();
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
      if (err instanceof Error && err.message.toLowerCase().includes("not found")) {
        setNotFound(true);
      } else {
        toast.error(err instanceof Error ? err.message : "Net varlık yüklenemedi");
      }
    } finally {
      setLoading(false);
    }
  }

  async function onCompute() {
    if (!accessToken) return;
    setComputing(true);
    try {
      await netWorthApi.createSnapshot(accessToken);
      toast.success("Net varlık hesaplandı");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Hesaplanamadı");
    } finally {
      setComputing(false);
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
      <CardContent>
        {loading ? (
          <p className="text-sm text-muted-foreground">Yükleniyor…</p>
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
