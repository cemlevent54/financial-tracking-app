"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Loader2, Sparkles } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { aiInsightsApi, llmProviderLabels, type AIInsight } from "@/lib/api/ai-insights";
import { useAuth } from "@/lib/auth-context";
import { TextSkeleton } from "@/components/ui/skeletons";

function fmtDate(s: string) {
  return new Date(s).toLocaleDateString("tr-TR", { day: "numeric", month: "long", year: "numeric" });
}

/** Yapay Zeka Portföy Yorumcusu — son yorumu gösterir, isteğe bağlı yeni yorum üretir. */
export function AIInsightCard() {
  const { accessToken } = useAuth();
  const [insights, setInsights] = useState<AIInsight[]>([]);
  const [loading, setLoading] = useState(true);
  const [generating, setGenerating] = useState(false);
  const [selected, setSelected] = useState(0);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await aiInsightsApi.list(accessToken);
      setInsights(res?.data ?? []);
      setSelected(0);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "AI yorumları yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function onGenerate() {
    if (!accessToken) return;
    setGenerating(true);
    try {
      await aiInsightsApi.generate(accessToken);
      toast.success("Yeni portföy yorumu hazır");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yorum üretilemedi");
    } finally {
      setGenerating(false);
    }
  }

  const current = insights[selected];

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 space-y-0 sm:flex-row sm:items-start sm:justify-between">
        <div className="space-y-1.5">
          <CardTitle className="flex items-center gap-2">
            <Sparkles className="h-5 w-5 text-primary" />
            AI Portföy Yorumcusu
          </CardTitle>
          <CardDescription>
            Her ayın 1&apos;inde geçen ayın dağılımı ve performansı yapay zekayla yorumlanır.
          </CardDescription>
        </div>
        <Button size="sm" onClick={onGenerate} disabled={generating}>
          {generating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Sparkles className="h-4 w-4" />}
          {generating ? "Yorumlanıyor…" : "Son 30 günü yorumla"}
        </Button>
      </CardHeader>
      <CardContent className="space-y-4">
        {loading ? (
          <TextSkeleton lines={5} />
        ) : !current ? (
          <p className="text-sm text-muted-foreground">
            Henüz yorum yok. Önce{" "}
            <Link
              href="/ayarlar?tab=baglantilar"
              className="font-medium text-primary underline-offset-4 hover:underline"
            >
              Ayarlar › Bağlantılar
            </Link>
            &apos;dan bir Claude veya Gemini anahtarı ekle, sonra yorum oluştur.
          </p>
        ) : (
          <>
            <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
              <span>
                {fmtDate(current.period_start)} – {fmtDate(current.period_end)}
              </span>
              <span>·</span>
              <span>
                {llmProviderLabels[current.provider]} · {current.model}
              </span>
              {insights.length > 1 && (
                <select
                  aria-label="Önceki yorumlar"
                  className="ml-auto h-8 rounded-md border border-input bg-background px-2 text-xs"
                  value={selected}
                  onChange={(e) => setSelected(Number(e.target.value))}
                >
                  {insights.map((i, idx) => (
                    <option key={i.id} value={idx}>
                      {new Date(i.created_at).toLocaleDateString("tr-TR")}
                    </option>
                  ))}
                </select>
              )}
            </div>
            <div className="whitespace-pre-wrap rounded-lg border bg-muted/30 p-4 text-sm leading-relaxed">
              {current.content}
            </div>
          </>
        )}
      </CardContent>
    </Card>
  );
}
