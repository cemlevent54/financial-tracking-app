"use client";

import { useEffect, useState } from "react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { ListSkeleton } from "@/components/ui/skeletons";
import type { ApiKey } from "@/lib/api/api-keys";
import { auditLogsApi, type AuditLog } from "@/lib/api/audit-logs";
import { useAuth } from "@/lib/auth-context";

const MAX_ROWS = 10;

/** API anahtarlarıyla yapılan son değişiklikler (denetim kaydından; okumalar kaydedilmez). */
export function ApiKeyUsage({ keys }: { keys: ApiKey[] }) {
  const { accessToken } = useAuth();
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!accessToken) return;
    (async () => {
      try {
        const res = await auditLogsApi.list(accessToken, { actor_type: "api_key" });
        setLogs((res?.data ?? []).slice(0, MAX_ROWS));
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Son kullanım yüklenemedi");
      } finally {
        setLoading(false);
      }
    })();
  }, [accessToken]);

  return (
    <Card>
      <CardHeader>
        <CardTitle>Son Kullanım</CardTitle>
        <CardDescription>
          API anahtarlarınla yapılan son {MAX_ROWS} değişiklik. Yalnızca okuma yapan istekler
          kaydedilmez.
        </CardDescription>
      </CardHeader>
      <CardContent>
        {loading ? (
          <ListSkeleton rows={3} icon={false} />
        ) : logs.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            API anahtarlarınla henüz bir değişiklik yapılmadı.
          </p>
        ) : (
          <ul className="divide-y text-sm">
            {logs.map((log) => (
              <li key={log.id} className="flex flex-wrap items-center gap-x-3 gap-y-1 py-2">
                <span className="font-medium">
                  {keys.find((k) => k.id === log.api_key_id)?.name ?? "API anahtarı"}
                </span>
                <span className="min-w-0 break-all font-mono text-xs text-muted-foreground">
                  {log.http_method} {log.endpoint}
                </span>
                <Badge variant={log.status_code < 400 ? "default" : "secondary"}>
                  {log.status_code}
                </Badge>
                <span className="text-xs text-muted-foreground sm:ml-auto">
                  {new Date(log.created_at).toLocaleString("tr-TR")}
                </span>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
