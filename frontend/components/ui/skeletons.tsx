"use client";

import { Skeleton } from "@/components/ui/skeleton";
import { useI18n } from "@/lib/i18n/i18n-context";
import { cn } from "@/lib/utils";

// Yükleme iskeletleri: her biri yüklenince gelecek içeriğin şeklini taklit eder,
// böylece veri geldiğinde sayfa zıplamaz. Ekran okuyucuya tek bir "Yükleniyor"
// duyurusu yapılır; iskelet parçaları aria-hidden'dır.

/** Erişilebilir yükleme alanı: role=status + gizli "Yükleniyor" metni. */
export function LoadingRegion({ className, children }: { className?: string; children: React.ReactNode }) {
  const { t } = useI18n();
  return (
    <div role="status" aria-live="polite" aria-busy="true" className={className}>
      <span className="sr-only">{t("common.loading")}</span>
      {children}
    </div>
  );
}

// Satır genişlikleri sabit bir diziden gelir: rastgele değer SSR/CSR uyuşmazlığı yaratır.
const titleWidths = ["w-2/5", "w-1/3", "w-1/2", "w-1/4", "w-2/5"];
const subtitleWidths = ["w-1/4", "w-1/5", "w-1/3", "w-1/6", "w-1/4"];

/** `ul.divide-y` listeleri için: [ikon] başlık + alt satır ··· sağda tutar. */
export function ListSkeleton({
  rows = 3,
  icon = true,
  trailing = true,
  className,
}: {
  rows?: number;
  icon?: boolean;
  trailing?: boolean;
  className?: string;
}) {
  return (
    <LoadingRegion className={className}>
      <ul className="divide-y">
        {Array.from({ length: rows }, (_, i) => (
          <li key={i} className="flex items-center gap-3 py-3">
            {icon && <Skeleton className="h-9 w-9 shrink-0 rounded-full" />}
            <div className="min-w-0 flex-1 space-y-2">
              <Skeleton className={cn("h-4", titleWidths[i % titleWidths.length])} />
              <Skeleton className={cn("h-3", subtitleWidths[i % subtitleWidths.length])} />
            </div>
            {trailing && <Skeleton className="h-4 w-20 shrink-0" />}
          </li>
        ))}
      </ul>
    </LoadingRegion>
  );
}

/** Tablolar için: başlık satırı + gövde; ilk sütun geniş, diğerleri sağa yaslı. */
export function TableSkeleton({ rows = 5, cols = 3, className }: { rows?: number; cols?: number; className?: string }) {
  const row = (key: number, header = false) => (
    <div key={key} className={cn("flex items-center gap-4 py-2.5", header ? "border-b pb-3" : "")}>
      {Array.from({ length: cols }, (_, c) => (
        <div key={c} className={cn("flex", c === 0 ? "flex-[2]" : "flex-1 justify-end")}>
          <Skeleton
            className={cn(
              header ? "h-3" : "h-4",
              c === 0 ? titleWidths[key % titleWidths.length] : "w-16",
              c === 0 && "min-w-[6rem]",
            )}
          />
        </div>
      ))}
    </div>
  );
  return (
    <LoadingRegion className={className}>
      {row(0, true)}
      <div className="divide-y">{Array.from({ length: rows }, (_, i) => row(i + 1))}</div>
    </LoadingRegion>
  );
}

const barHeights = [45, 70, 55, 85, 40, 65, 90, 50, 75, 60, 35, 80];

/** Grafik alanı: çubuk grafik için çubuklar, çizgi/alan grafik için yumuşak bir alan. */
export function ChartSkeleton({
  height = 260,
  variant = "area",
  className,
}: {
  height?: number;
  variant?: "area" | "bar";
  className?: string;
}) {
  return (
    <LoadingRegion className={cn("w-full", className)}>
      <div className="flex w-full flex-col gap-3" style={{ height }}>
        {variant === "bar" ? (
          <div className="flex flex-1 items-end gap-2 px-2">
            {barHeights.map((h, i) => (
              <Skeleton key={i} className="flex-1 rounded-b-none rounded-t-md" style={{ height: `${h}%` }} />
            ))}
          </div>
        ) : (
          <div className="relative flex-1 overflow-hidden rounded-lg">
            <Skeleton className="absolute inset-0 rounded-lg opacity-60" />
            {/* Alan grafiğini andıran dalga */}
            <svg
              aria-hidden="true"
              viewBox="0 0 100 40"
              preserveAspectRatio="none"
              className="absolute inset-x-0 bottom-0 h-3/4 w-full text-muted-foreground/10"
            >
              <path d="M0 30 C 15 18, 25 26, 40 16 S 65 6, 80 14 S 95 8, 100 4 L100 40 L0 40 Z" fill="currentColor" />
            </svg>
          </div>
        )}
        <div className="flex justify-between px-2">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="h-3 w-8" />
          ))}
        </div>
      </div>
    </LoadingRegion>
  );
}

/** Halka (donut) grafik + açıklama satırları. */
export function DonutSkeleton({ className }: { className?: string }) {
  return (
    <LoadingRegion className={cn("flex flex-col items-center gap-5 py-2", className)}>
      <div className="skeleton-shimmer h-44 w-44 rounded-full border-[18px] border-muted/70" aria-hidden="true" />
      <div className="w-full space-y-2.5">
        {[0, 1, 2].map((i) => (
          <div key={i} className="flex items-center gap-2">
            <Skeleton className="h-3 w-3 rounded-full" />
            <Skeleton className={cn("h-3", titleWidths[i])} />
            <Skeleton className="ml-auto h-3 w-12" />
          </div>
        ))}
      </div>
    </LoadingRegion>
  );
}

/** StatCard ile aynı ölçülerde kart iskeletleri. */
export function StatGridSkeleton({ count = 4, className }: { count?: number; className?: string }) {
  return (
    <LoadingRegion className={cn("grid gap-4 sm:grid-cols-2 lg:grid-cols-4", className)}>
      {Array.from({ length: count }, (_, i) => (
        <div key={i} className="rounded-xl border bg-card p-5">
          <div className="flex items-center justify-between">
            <Skeleton className="h-4 w-24" />
            <Skeleton className="h-8 w-8 rounded-lg" />
          </div>
          <Skeleton className="mt-4 h-7 w-32" />
        </div>
      ))}
    </LoadingRegion>
  );
}

/** Tek büyük değer (ör. toplam portföy değeri). */
export function ValueSkeleton({ className }: { className?: string }) {
  return (
    <LoadingRegion className={cn("space-y-2", className)}>
      <Skeleton className="h-9 w-48" />
      <Skeleton className="h-3 w-32" />
    </LoadingRegion>
  );
}

/** Paragraf metni (ör. AI yorumu): üstte meta satırı, altında satırlar. */
export function TextSkeleton({ lines = 4, className }: { lines?: number; className?: string }) {
  const widths = ["w-full", "w-11/12", "w-full", "w-4/5", "w-full", "w-2/3"];
  return (
    <LoadingRegion className={cn("space-y-3", className)}>
      <Skeleton className="h-3 w-40" />
      <div className="space-y-2">
        {Array.from({ length: lines }, (_, i) => (
          <Skeleton key={i} className={cn("h-3.5", i === lines - 1 ? "w-3/5" : widths[i % widths.length])} />
        ))}
      </div>
    </LoadingRegion>
  );
}

/** İlerleme çubuklu liste (hedefler): başlık + tutar satırı, altında çubuk. */
export function ProgressListSkeleton({ rows = 2, className }: { rows?: number; className?: string }) {
  return (
    <LoadingRegion className={cn("space-y-5", className)}>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="space-y-2">
          <div className="flex items-center gap-2">
            <Skeleton className={cn("h-4", titleWidths[i % titleWidths.length])} />
            <Skeleton className="h-4 w-14 rounded-full" />
            <Skeleton className="ml-auto h-4 w-28" />
            <Skeleton className="h-4 w-10" />
          </div>
          <Skeleton className="h-2 w-full rounded-full" />
        </div>
      ))}
    </LoadingRegion>
  );
}

/** Etiket + input çiftleri ve kaydet butonu. */
export function FormSkeleton({ fields = 3, className }: { fields?: number; className?: string }) {
  return (
    <LoadingRegion className={cn("space-y-5", className)}>
      {Array.from({ length: fields }, (_, i) => (
        <div key={i} className="space-y-2 sm:max-w-xs">
          <Skeleton className="h-3.5 w-32" />
          <Skeleton className="h-9 w-full" />
        </div>
      ))}
      <Skeleton className="h-9 w-24" />
    </LoadingRegion>
  );
}

/** Aylık takvim ızgarası (7 sütun). */
export function CalendarSkeleton({ className }: { className?: string }) {
  return (
    <LoadingRegion className={cn("grid grid-cols-7 gap-1", className)}>
      {Array.from({ length: 7 }, (_, i) => (
        <Skeleton key={`h${i}`} className="mx-auto mb-2 h-3 w-6" />
      ))}
      {Array.from({ length: 35 }, (_, i) => (
        <Skeleton key={i} className="aspect-square w-full rounded-lg sm:aspect-[4/3]" />
      ))}
    </LoadingRegion>
  );
}

/** Kart başlığı + içerik bloğu; sayfa iskeletlerinde kullanılır. */
function CardSkeleton({ children }: { children: React.ReactNode }) {
  return (
    <div className="rounded-xl border bg-card p-6">
      <Skeleton className="h-5 w-40" />
      <Skeleton className="mt-2 h-3.5 w-64 max-w-full" />
      <div className="mt-6">{children}</div>
    </div>
  );
}

/** Sekmeli sayfaların Suspense yedeği: başlık, sekme çubuğu, iki kart. */
export function PageSkeleton({ tabs = 3, className }: { tabs?: number; className?: string }) {
  return (
    <LoadingRegion className={cn("mx-auto max-w-6xl space-y-6", className)}>
      <div className="space-y-2">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-4 w-80 max-w-full" />
      </div>
      {tabs > 0 && (
        <div className="flex gap-3 border-b pb-3">
          {Array.from({ length: tabs }, (_, i) => (
            <Skeleton key={i} className="h-5 w-24" />
          ))}
        </div>
      )}
      <CardSkeleton>
        <div className="space-y-3">
          {[0, 1, 2].map((i) => (
            <div key={i} className="flex items-center gap-3">
              <Skeleton className="h-9 w-9 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className={cn("h-4", titleWidths[i])} />
                <Skeleton className={cn("h-3", subtitleWidths[i])} />
              </div>
              <Skeleton className="h-4 w-20" />
            </div>
          ))}
        </div>
      </CardSkeleton>
      <CardSkeleton>
        <Skeleton className="h-40 w-full rounded-lg opacity-60" />
      </CardSkeleton>
    </LoadingRegion>
  );
}

/** Oturum doğrulanırken uygulama kabuğu: kenar çubuğu, üst bar ve sayfa iskeleti. */
export function AppShellSkeleton() {
  return (
    <div className="min-h-dvh">
      <aside className="fixed inset-y-0 left-0 hidden w-64 flex-col border-r bg-card/40 lg:flex" aria-hidden="true">
        <div className="flex h-16 items-center border-b px-6">
          <Skeleton className="h-7 w-28" />
        </div>
        <div className="space-y-2 px-3 py-4">
          {Array.from({ length: 5 }, (_, i) => (
            <div key={i} className="flex items-center gap-3 px-3 py-2">
              <Skeleton className="h-[18px] w-[18px] rounded" />
              <Skeleton className={cn("h-4", ["w-16", "w-20", "w-24", "w-16", "w-14"][i])} />
            </div>
          ))}
        </div>
      </aside>
      <div className="flex min-h-dvh flex-col lg:pl-64">
        <header className="flex h-16 items-center gap-3 border-b px-4 lg:px-8" aria-hidden="true">
          <Skeleton className="h-6 w-32" />
          <div className="ml-auto flex items-center gap-2">
            <Skeleton className="h-8 w-20 rounded-lg" />
            <Skeleton className="h-8 w-8 rounded-full" />
            <Skeleton className="h-8 w-24 rounded-lg" />
          </div>
        </header>
        <main className="flex-1 p-4 pb-24 lg:p-8">
          <PageSkeleton tabs={0} />
        </main>
      </div>
    </div>
  );
}
