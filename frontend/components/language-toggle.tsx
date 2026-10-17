"use client";

import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/i18n-context";
import { locales } from "@/lib/i18n/locale";

/** Header'daki [TR / EN] arayüz dili anahtarı. */
export function LanguageToggle({ className }: { className?: string }) {
  const { locale, setLocale, t } = useI18n();

  return (
    <div
      role="radiogroup"
      aria-label={t("language.label")}
      className={cn("flex items-center rounded-lg border bg-muted/40 p-0.5 text-xs font-medium", className)}
    >
      {locales.map((l) => {
        const active = locale === l;
        return (
          <button
            key={l}
            type="button"
            role="radio"
            aria-checked={active}
            aria-label={t(`language.${l}`)}
            onClick={() => setLocale(l)}
            className={cn(
              "rounded-md px-2.5 py-1 uppercase transition-colors",
              active ? "bg-background text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {l}
          </button>
        );
      })}
    </div>
  );
}
