"use client";

import { useEffect, useState } from "react";
import {
  Area,
  AreaChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { netWorthApi, type NetWorthSnapshot } from "@/lib/api/net-worth";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import { useAuth } from "@/lib/auth-context";
import { ChartSkeleton } from "@/components/ui/skeletons";

export function NetWorthChart() {
  const { accessToken } = useAuth();
  const { fromTRY, formatDisplay } = useCurrencyDisplay();
  const [snapshots, setSnapshots] = useState<NetWorthSnapshot[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      setLoading(true);
      try {
        const res = await netWorthApi.list(accessToken);
        setSnapshots(res?.data ?? []);
      } catch {
        setSnapshots([]);
      } finally {
        setLoading(false);
      }
    })();
  }, [accessToken]);

  const data = [...snapshots]
    .sort((a, b) => a.snapshot_date.localeCompare(b.snapshot_date))
    .slice(-6)
    .map((s) => ({
      month: new Date(s.snapshot_date).toLocaleDateString("tr-TR", {
        month: "short",
        day: "numeric",
      }),
      // Her snapshot kendi tarihindeki kurla çevrilir (exchange_rate_used).
      value: fromTRY(s.net_worth_try, s.exchange_rate_used),
    }));

  if (loading) {
    return <ChartSkeleton height={260} />;
  }

  if (data.length === 0) {
    return (
      <p className="py-8 text-center text-sm text-muted-foreground">
        Henüz net varlık kaydı yok — Varlıklarım sayfasındaki "Şimdi Hesapla" ile bir kayıt oluştur.
      </p>
    );
  }

  return (
    // Geniş ekranda yandaki gider kırılımı kartıyla aynı yükseklikte.
    <div className="h-[260px] lg:h-[410px]">
      <ResponsiveContainer width="100%" height="100%">
        <AreaChart data={data} margin={{ top: 8, right: 8, left: 8, bottom: 0 }}>
          <defs>
            <linearGradient id="nw" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="hsl(var(--primary))" stopOpacity={0.35} />
              <stop offset="100%" stopColor="hsl(var(--primary))" stopOpacity={0} />
            </linearGradient>
          </defs>
          <XAxis
            dataKey="month"
            tickLine={false}
            axisLine={false}
            tick={{ fontSize: 12, fill: "hsl(var(--muted-foreground))" }}
          />
          <YAxis
            width={54}
            tickLine={false}
            axisLine={false}
            tick={{ fontSize: 12, fill: "hsl(var(--muted-foreground))" }}
            tickFormatter={(v) =>
              Math.abs(v) >= 1000 ? `${Math.round(v / 1000)}k` : `${Math.round(v)}`
            }
          />
          <Tooltip
            cursor={{ stroke: "hsl(var(--border))" }}
            contentStyle={{
              background: "hsl(var(--popover))",
              border: "1px solid hsl(var(--border))",
              borderRadius: 12,
              color: "hsl(var(--popover-foreground))",
              fontSize: 13,
            }}
            formatter={(v: number) => [formatDisplay(v, false), "Net varlık"]}
          />
          <Area
            type="monotone"
            dataKey="value"
            stroke="hsl(var(--primary))"
            strokeWidth={2}
            fill="url(#nw)"
          />
        </AreaChart>
      </ResponsiveContainer>
    </div>
  );
}
