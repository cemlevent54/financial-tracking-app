"use client";

import { cn } from "@/lib/utils";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import type { DisplayCurrency } from "@/lib/currency";

const options: DisplayCurrency[] = ["TRY", "USD"];

/** Header'daki [TRY / USD] görüntüleme birimi anahtarı. */
export function CurrencyToggle() {
  const { selected, setSelected, usdRate } = useCurrencyDisplay();

  return (
    <div
      role="radiogroup"
      aria-label="Görüntüleme para birimi"
      className="flex items-center rounded-lg border bg-muted/40 p-0.5 text-xs font-medium"
      title={usdRate ? `USDTRY: ${usdRate.toLocaleString("tr-TR")}` : "USDTRY kuru yok — USD görünümü kullanılamaz"}
    >
      {options.map((c) => {
        const active = selected === c;
        const disabled = c === "USD" && !usdRate;
        return (
          <button
            key={c}
            type="button"
            role="radio"
            aria-checked={active}
            disabled={disabled}
            onClick={() => setSelected(c)}
            className={cn(
              "rounded-md px-2.5 py-1 transition-colors disabled:cursor-not-allowed disabled:opacity-50",
              active ? "bg-background text-foreground shadow-sm" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {c}
          </button>
        );
      })}
    </div>
  );
}
