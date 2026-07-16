"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { auditLogsApi, type AuditLog, type AuditLogFilter } from "@/lib/api/audit-logs";
import { useAuth } from "@/lib/auth-context";

const actorTypeLabels: Record<string, string> = {
  user: "Kullanıcı",
  api_key: "API Anahtarı",
  system: "Sistem",
};

const emptyFilter: AuditLogFilter = { actor_type: "", from: "", to: "", endpoint: "" };

function formatDate(value: string) {
  return new Date(value).toLocaleString("tr-TR");
}

export default function AuditLoglarPage() {
  const { accessToken } = useAuth();
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<AuditLogFilter>(emptyFilter);

  useEffect(() => {
    if (!accessToken) return;
    load(emptyFilter);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function load(f: AuditLogFilter) {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await auditLogsApi.list(accessToken, f);
      setLogs(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Audit logları yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  function onFilterSubmit(e: React.FormEvent) {
    e.preventDefault();
    load(filter);
  }

  return (
    <div className="mx-auto max-w-5xl space-y-6">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">Audit Loglar</h2>
        <p className="text-sm text-muted-foreground">
          Hesabında yapılan değişikliklerin (create/update/delete) işlem kaydı.
        </p>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Filtrele</CardTitle>
          <CardDescription>Aktör tipi, tarih aralığı veya endpoint'e göre daralt.</CardDescription>
        </CardHeader>
        <CardContent>
          <form
            onSubmit={onFilterSubmit}
            className="grid gap-3 sm:grid-cols-[160px_160px_160px_1fr_auto] sm:items-end"
          >
            <div className="space-y-2">
              <Label htmlFor="filter-actor">Aktör tipi</Label>
              <select
                id="filter-actor"
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                value={filter.actor_type}
                onChange={(e) => setFilter((f) => ({ ...f, actor_type: e.target.value }))}
              >
                <option value="">Tümü</option>
                <option value="user">Kullanıcı</option>
                <option value="api_key">API Anahtarı</option>
                <option value="system">Sistem</option>
              </select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="filter-from">Başlangıç</Label>
              <Input
                id="filter-from"
                type="date"
                value={filter.from}
                onChange={(e) => setFilter((f) => ({ ...f, from: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="filter-to">Bitiş</Label>
              <Input
                id="filter-to"
                type="date"
                value={filter.to}
                onChange={(e) => setFilter((f) => ({ ...f, to: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="filter-endpoint">Endpoint</Label>
              <Input
                id="filter-endpoint"
                placeholder="ör. /accounts"
                value={filter.endpoint}
                onChange={(e) => setFilter((f) => ({ ...f, endpoint: e.target.value }))}
              />
            </div>
            <Button type="submit">Uygula</Button>
          </form>
        </CardContent>
      </Card>

      <Card>
        <CardContent className="pt-6">
          {loading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
          ) : logs.length === 0 ? (
            <p className="text-sm text-muted-foreground">Kayıt bulunamadı.</p>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-xs uppercase text-muted-foreground">
                    <th className="py-2 pr-4">Tarih</th>
                    <th className="py-2 pr-4">Aktör</th>
                    <th className="py-2 pr-4">Metod</th>
                    <th className="py-2 pr-4">Endpoint</th>
                    <th className="py-2 pr-4">Durum</th>
                    <th className="py-2 pr-4">Varlık</th>
                    <th className="py-2 pr-4">Aksiyon</th>
                  </tr>
                </thead>
                <tbody className="divide-y">
                  {logs.map((log) => (
                    <tr key={log.id}>
                      <td className="py-2 pr-4 whitespace-nowrap">{formatDate(log.created_at)}</td>
                      <td className="py-2 pr-4">
                        <Badge variant="secondary">
                          {actorTypeLabels[log.actor_type] ?? log.actor_type}
                        </Badge>
                      </td>
                      <td className="py-2 pr-4 font-mono text-xs">{log.http_method}</td>
                      <td className="py-2 pr-4 font-mono text-xs">{log.endpoint}</td>
                      <td className="py-2 pr-4">
                        <Badge variant={log.status_code < 400 ? "default" : "destructive"}>
                          {log.status_code}
                        </Badge>
                      </td>
                      <td className="py-2 pr-4 text-muted-foreground">
                        {log.entity_type ?? "—"}
                      </td>
                      <td className="py-2 pr-4 text-muted-foreground">{log.action ?? "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
