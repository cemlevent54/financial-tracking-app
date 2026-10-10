"use client";

import { useCallback } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import type { LucideIcon } from "lucide-react";
import { cn } from "@/lib/utils";

export interface TabDef<K extends string = string> {
  key: K;
  label: string;
  icon?: LucideIcon;
}

/**
 * Aktif sekmeyi URL'deki `?tab=` parametresinde tutar: geri tuşu, yenileme
 * ve link paylaşımı doğru sekmeyi açar. Diğer query parametreleri korunur.
 * useSearchParams kullandığı için çağıran sayfa <Suspense> içinde olmalı.
 */
export function useUrlTab<K extends string>(tabs: readonly TabDef<K>[], fallback: K) {
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const raw = searchParams.get("tab");
  const active = (tabs.find((t) => t.key === raw)?.key ?? fallback) as K;

  const setActive = useCallback(
    (key: K) => {
      const params = new URLSearchParams(searchParams.toString());
      if (key === fallback) params.delete("tab");
      else params.set("tab", key);
      const qs = params.toString();
      router.replace(qs ? `${pathname}?${qs}` : pathname, { scroll: false });
    },
    [router, pathname, searchParams, fallback],
  );

  return [active, setActive] as const;
}

export function TabBar<K extends string>({
  tabs,
  active,
  onChange,
  className,
}: {
  tabs: readonly TabDef<K>[];
  active: K;
  onChange: (key: K) => void;
  className?: string;
}) {
  return (
    <div
      role="tablist"
      className={cn(
        "-mx-4 flex gap-1 overflow-x-auto border-b px-4 lg:mx-0 lg:px-0",
        className,
      )}
    >
      {tabs.map((t) => {
        const selected = t.key === active;
        return (
          <button
            key={t.key}
            type="button"
            role="tab"
            aria-selected={selected}
            onClick={() => onChange(t.key)}
            className={cn(
              "-mb-px flex shrink-0 items-center gap-2 border-b-2 px-3 py-2.5 text-sm font-medium transition-colors",
              selected
                ? "border-primary text-foreground"
                : "border-transparent text-muted-foreground hover:text-foreground",
            )}
          >
            {t.icon && <t.icon className="h-4 w-4" />}
            {t.label}
          </button>
        );
      })}
    </div>
  );
}

/** Sayfa başlığı — tüm sekmeli sayfalarda aynı görünüm. */
export function PageHeader({
  title,
  description,
  actions,
}: {
  title: string;
  description?: string;
  actions?: React.ReactNode;
}) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 className="font-display text-2xl font-semibold tracking-tight">{title}</h2>
        {description && <p className="text-sm text-muted-foreground">{description}</p>}
      </div>
      {actions}
    </div>
  );
}
