import { cn } from "@/lib/utils";

/** Marka işareti: yükselen üç sütun (ledger/büyüme) + emerald kimlik. */
export function Logo({ className }: { className?: string }) {
  return (
    <span className={cn("inline-flex items-center gap-2", className)}>
      <span className="grid h-8 w-8 place-items-center rounded-lg bg-primary text-primary-foreground shadow-sm">
        <svg viewBox="0 0 24 24" className="h-4 w-4" fill="none" aria-hidden>
          <rect x="4" y="13" width="3.4" height="7" rx="1" fill="currentColor" />
          <rect x="10.3" y="9" width="3.4" height="11" rx="1" fill="currentColor" opacity="0.8" />
          <rect x="16.6" y="4" width="3.4" height="16" rx="1" fill="currentColor" opacity="0.6" />
        </svg>
      </span>
      <span className="font-display text-lg font-semibold tracking-tight">
        Finans
      </span>
    </span>
  );
}
