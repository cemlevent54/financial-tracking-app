"use client";

import { useEffect, useState } from "react";
import { KeyRound, Loader2, Save, Trash2 } from "lucide-react";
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
import { llmKeysApi, llmProviderLabels, type LLMKey, type LLMProvider } from "@/lib/api/ai-insights";
import { useAuth } from "@/lib/auth-context";
import { ListSkeleton } from "@/components/ui/skeletons";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm";

const modelPlaceholder: Record<LLMProvider, string> = {
  claude: "claude-opus-5-5 (varsayılan)",
  gemini: "gemini-3.5-flash-lite (varsayılan)",
};

/** AI Portföy Yorumcusu için kullanıcının kendi LLM anahtarları (şifreli saklanır). */
export function LLMKeyManager() {
  const { accessToken } = useAuth();
  const [keys, setKeys] = useState<LLMKey[]>([]);
  const [loading, setLoading] = useState(true);
  const [provider, setProvider] = useState<LLMProvider>("claude");
  const [apiKey, setApiKey] = useState("");
  const [model, setModel] = useState("");
  const [saving, setSaving] = useState(false);
  const [deleting, setDeleting] = useState<LLMProvider | null>(null);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await llmKeysApi.list(accessToken);
      setKeys(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "LLM anahtarları yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function onSave(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken || apiKey.trim() === "") return;
    setSaving(true);
    try {
      await llmKeysApi.set(accessToken, provider, {
        api_key: apiKey.trim(),
        model: model.trim() === "" ? null : model.trim(),
      });
      toast.success("Anahtar kaydedildi");
      setApiKey("");
      setModel("");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kaydedilemedi");
    } finally {
      setSaving(false);
    }
  }

  async function onDelete(p: LLMProvider) {
    if (!accessToken) return;
    setDeleting(p);
    try {
      await llmKeysApi.delete(accessToken, p);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Silinemedi");
    } finally {
      setDeleting(null);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Yapay Zeka (LLM) Anahtarları</CardTitle>
        <CardDescription>
          AI Portföy Yorumcusu kendi Claude veya Gemini anahtarınla çalışır. Anahtar şifreli saklanır,
          yalnızca son 4 karakteri gösterilir. İkisi de tanımlıysa Claude kullanılır.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-5">
        <form onSubmit={onSave} className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4 sm:items-end">
          <div className="space-y-2">
            <Label htmlFor="llm-provider">Sağlayıcı</Label>
            <select
              id="llm-provider"
              className={selectClass}
              value={provider}
              onChange={(e) => setProvider(e.target.value as LLMProvider)}
            >
              {(Object.keys(llmProviderLabels) as LLMProvider[]).map((p) => (
                <option key={p} value={p}>
                  {llmProviderLabels[p]}
                </option>
              ))}
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="llm-key">API anahtarı</Label>
            <Input
              id="llm-key"
              type="password"
              autoComplete="off"
              value={apiKey}
              onChange={(e) => setApiKey(e.target.value)}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="llm-model">Model (opsiyonel)</Label>
            <Input
              id="llm-model"
              placeholder={modelPlaceholder[provider]}
              value={model}
              onChange={(e) => setModel(e.target.value)}
            />
          </div>
          <Button type="submit" disabled={saving}>
            {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4" />}
            Kaydet
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={2} />
        ) : keys.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz LLM anahtarı eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {keys.map((k) => (
              <li key={k.id} className="flex flex-wrap items-center gap-3 py-3 text-sm">
                <KeyRound className="h-4 w-4 text-muted-foreground" />
                <span className="font-medium">{llmProviderLabels[k.provider]}</span>
                <span className="font-mono text-muted-foreground">{k.key_hint}</span>
                <span className="text-muted-foreground">{k.model ?? "varsayılan model"}</span>
                <Button
                  size="icon"
                  variant="ghost"
                  className="ml-auto"
                  aria-label="Anahtarı sil"
                  onClick={() => onDelete(k.provider)}
                  disabled={deleting === k.provider}
                >
                  {deleting === k.provider ? (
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
