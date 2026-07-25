"use client";

import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Loader2, Search, ArrowUpRight, ArrowDownRight } from "lucide-react";
import { fetchClient } from "@/lib/api/client";
import { useAuth } from "@/lib/auth-context";

export default function FinnhubTestPage() {
  const { accessToken } = useAuth();
  const [symbol, setSymbol] = useState("");
  const [loading, setLoading] = useState(false);
  const [result, setResult] = useState<any>(null);
  const [error, setError] = useState("");

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!symbol) return;
    
    setLoading(true);
    setError("");
    setResult(null);
    
    try {
      const res = await fetchClient(`/investments/test-finnhub?symbol=${symbol.toUpperCase()}`, {
        headers: {
          Authorization: `Bearer ${accessToken}`,
        },
      });
      setResult(res.data);
    } catch (err: any) {
      setError(err.message || "Bir hata oluştu");
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Finnhub API Testi</h1>
        <p className="text-muted-foreground mt-2">
          ABD borsasındaki hisse senedi veya ETF'lerin (örn. AAPL, TSLA, SPY, VOO) canlı fiyatlarını test edin.
        </p>
      </div>

      <Card className="max-w-xl">
        <CardHeader>
          <CardTitle>Sembol Sorgula</CardTitle>
          <CardDescription>
            Borsa kodunu girin (Ticker Symbol). Finnhub API'sinden anlık fiyat USD olarak çekilecektir.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSearch} className="flex gap-3">
            <div className="relative flex-1">
              <Search className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
              <Input
                placeholder="Örn: AAPL, SPY, TSLA"
                value={symbol}
                onChange={(e) => setSymbol(e.target.value)}
                className="pl-9"
              />
            </div>
            <Button type="submit" disabled={loading || !symbol}>
              {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : "Sorgula"}
            </Button>
          </form>

          {error && (
            <div className="mt-6 p-4 rounded-md bg-destructive/10 text-destructive text-sm font-medium">
              Hata: {error}
            </div>
          )}

          {result && (
            <div className="mt-8 space-y-6">
              <div className="flex items-center justify-between p-6 rounded-lg bg-slate-900 border border-slate-800">
                <div>
                  <h3 className="text-sm font-medium text-slate-400">Güncel Fiyat (USD)</h3>
                  <div className="text-4xl font-bold text-white mt-1">
                    ${result.c?.toFixed(2)}
                  </div>
                </div>
                <div className={`flex items-center text-lg font-medium px-4 py-2 rounded-full ${result.d >= 0 ? "text-emerald-400 bg-emerald-400/10" : "text-rose-400 bg-rose-400/10"}`}>
                  {result.d >= 0 ? <ArrowUpRight className="mr-1 h-5 w-5" /> : <ArrowDownRight className="mr-1 h-5 w-5" />}
                  {result.d > 0 ? "+" : ""}{result.d?.toFixed(2)} ({result.dp?.toFixed(2)}%)
                </div>
              </div>

              <div className="grid grid-cols-2 gap-4">
                <div className="p-4 rounded-md border bg-card">
                  <div className="text-sm text-muted-foreground">Önceki Kapanış</div>
                  <div className="text-lg font-semibold mt-1">${result.pc?.toFixed(2)}</div>
                </div>
                <div className="p-4 rounded-md border bg-card">
                  <div className="text-sm text-muted-foreground">Günlük Açılış</div>
                  <div className="text-lg font-semibold mt-1">${result.o?.toFixed(2)}</div>
                </div>
                <div className="p-4 rounded-md border bg-card">
                  <div className="text-sm text-muted-foreground">Günlük En Yüksek</div>
                  <div className="text-lg font-semibold mt-1">${result.h?.toFixed(2)}</div>
                </div>
                <div className="p-4 rounded-md border bg-card">
                  <div className="text-sm text-muted-foreground">Günlük En Düşük</div>
                  <div className="text-lg font-semibold mt-1">${result.l?.toFixed(2)}</div>
                </div>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
