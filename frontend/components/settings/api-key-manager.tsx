"use client";

import { useEffect, useState } from "react";
import { Loader2, KeyRound, Copy, Check, Trash2, RefreshCw, Plus } from "lucide-react";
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
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { apiKeysApi, type ApiKey } from "@/lib/api/api-keys";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { ListSkeleton } from "@/components/ui/skeletons";
import { ApiKeyUsage } from "./api-key-usage";

function formatDate(value: string | null) {
  if (!value) return "—";
  return new Date(value).toLocaleString("tr-TR");
}

export function ApiKeyManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [keys, setKeys] = useState<ApiKey[]>([]);
  const [loading, setLoading] = useState(true);
  const [name, setName] = useState("");
  const [expiresAt, setExpiresAt] = useState("");
  const [creating, setCreating] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);

  const [rawKey, setRawKey] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  useEffect(() => {
    if (!accessToken) return;
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function load() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await apiKeysApi.list(accessToken);
      setKeys(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "API anahtarları yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken || !name.trim()) return;
    setCreating(true);
    try {
      const res = await apiKeysApi.create(accessToken, {
        name: name.trim(),
        expires_at: expiresAt ? new Date(expiresAt).toISOString() : undefined,
      });
      setRawKey(res?.data?.raw_key ?? null);
      setName("");
      setExpiresAt("");
      toast.success("API anahtarı oluşturuldu");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "API anahtarı oluşturulamadı");
    } finally {
      setCreating(false);
    }
  }

  async function onToggleActive(key: ApiKey) {
    if (!accessToken) return;
    setBusyId(key.id);
    try {
      await apiKeysApi.update(accessToken, key.id, {
        name: key.name,
        is_active: !key.is_active,
        expires_at: key.expires_at,
      });
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Güncellenemedi");
    } finally {
      setBusyId(null);
    }
  }

  async function onRegenerate(key: ApiKey) {
    if (!accessToken) return;
    if (
      !(await confirm(
        `"${key.name}" anahtarını yenilemek istediğine emin misin? Eski anahtar hemen geçersiz olur.`,
      ))
    )
      return;
    setBusyId(key.id);
    try {
      const res = await apiKeysApi.regenerate(accessToken, key.id);
      setRawKey(res?.data?.raw_key ?? null);
      toast.success("API anahtarı yenilendi");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yenilenemedi");
    } finally {
      setBusyId(null);
    }
  }

  async function onDelete(key: ApiKey) {
    if (!accessToken) return;
    if (!(await confirm(`"${key.name}" anahtarını iptal etmek istediğine emin misin?`))) return;
    setBusyId(key.id);
    try {
      await apiKeysApi.remove(accessToken, key.id);
      toast.success("API anahtarı iptal edildi");
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "İptal edilemedi");
    } finally {
      setBusyId(null);
    }
  }

  async function onCopy() {
    if (!rawKey) return;
    try {
      await navigator.clipboard.writeText(rawKey);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      toast.error("Panoya kopyalanamadı");
    }
  }

  return (
    <div className="space-y-6">
      <Card>
        <CardHeader>
          <CardTitle>API Anahtarları</CardTitle>
          <CardDescription>
            Harici entegrasyonlar için Bearer token olarak kullanılabilecek anahtarlar oluştur.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <form
            onSubmit={onCreate}
            className="grid gap-3 sm:grid-cols-[1fr_200px_auto] sm:items-end"
          >
            <div className="space-y-2">
              <Label htmlFor="new-key-name">İsim</Label>
              <Input
                id="new-key-name"
                placeholder="ör. Mobil entegrasyon"
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-key-expires">Son geçerlilik (opsiyonel)</Label>
              <Input
                id="new-key-expires"
                type="date"
                value={expiresAt}
                onChange={(e) => setExpiresAt(e.target.value)}
              />
            </div>
            <Button type="submit" disabled={creating}>
              {creating ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Plus className="h-4 w-4" />
              )}
              Oluştur
            </Button>
          </form>

          {loading ? (
            <ListSkeleton rows={2} />
          ) : keys.length === 0 ? (
            <p className="text-sm text-muted-foreground">Henüz API anahtarı oluşturulmadı.</p>
          ) : (
            <ul className="divide-y">
              {keys.map((k) => (
                <li key={k.id} className="flex flex-wrap items-center gap-3 py-3">
                  <KeyRound className="h-4 w-4 shrink-0 text-muted-foreground" />
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="font-medium">{k.name}</span>
                      <Badge variant={k.is_active && !k.revoked_at ? "default" : "secondary"}>
                        {k.revoked_at ? "İptal edildi" : k.is_active ? "Aktif" : "Pasif"}
                      </Badge>
                    </div>
                    <p className="font-mono text-xs text-muted-foreground">{k.key_prefix}…</p>
                    <p className="text-xs text-muted-foreground">
                      Oluşturuldu: {formatDate(k.created_at)} · Son kullanım:{" "}
                      {formatDate(k.last_used_at)}
                      {k.expires_at ? ` · Geçerlilik: ${formatDate(k.expires_at)}` : ""}
                    </p>
                  </div>
                  <div className="ml-auto flex gap-1">
                    {!k.revoked_at && (
                      <Button
                        size="icon"
                        variant="ghost"
                        title={k.is_active ? "Pasifleştir" : "Aktifleştir"}
                        onClick={() => onToggleActive(k)}
                        disabled={busyId === k.id}
                      >
                        {busyId === k.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Check className="h-4 w-4" />
                        )}
                      </Button>
                    )}
                    <Button
                      size="icon"
                      variant="ghost"
                      title="Yenile"
                      onClick={() => onRegenerate(k)}
                      disabled={busyId === k.id}
                    >
                      <RefreshCw className="h-4 w-4" />
                    </Button>
                    {!k.revoked_at && (
                      <Button
                        size="icon"
                        variant="ghost"
                        title="İptal et"
                        onClick={() => onDelete(k)}
                        disabled={busyId === k.id}
                      >
                        <Trash2 className="h-4 w-4 text-destructive" />
                      </Button>
                    )}
                  </div>
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>

      <ApiKeyUsage keys={keys} />

      <Dialog open={!!rawKey} onOpenChange={(open) => !open && setRawKey(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>API Anahtarı Oluşturuldu</DialogTitle>
            <DialogDescription>
              Bu anahtar bir daha gösterilmeyecek — şimdi kopyala ve güvenli bir yere kaydet.
            </DialogDescription>
          </DialogHeader>
          <div className="flex items-center gap-2 rounded-md border bg-muted p-3">
            <code className="flex-1 break-all text-sm">{rawKey}</code>
            <Button size="icon" variant="ghost" onClick={onCopy}>
              {copied ? <Check className="h-4 w-4" /> : <Copy className="h-4 w-4" />}
            </Button>
          </div>
          <DialogFooter>
            <Button onClick={() => setRawKey(null)}>Kapat</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
      {confirmDialog}
    </div>
  );
}
