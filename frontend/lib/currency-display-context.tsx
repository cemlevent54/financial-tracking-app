"use client";

import { createContext, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { exchangeRatesApi } from "@/lib/api/exchange-rates";
import { useAuth } from "@/lib/auth-context";
import {
  convertAmount,
  currencySymbol,
  formatCurrency,
  type DisplayCurrency,
} from "@/lib/currency";

const STORAGE_KEY = "finans.display-currency";

interface CurrencyDisplayValue {
  /** Kullanıcının seçtiği görüntüleme birimi. */
  selected: DisplayCurrency;
  setSelected: (c: DisplayCurrency) => void;
  /** Gerçekte kullanılan birim: USD seçili ama kur yoksa TRY'ye düşer. */
  currency: DisplayCurrency;
  symbol: string;
  /** Güncel USDTRY (exchange_rates, TCMB) — yoksa null. */
  usdRate: number | null;
  /** TRY tutarı görüntüleme birimine çevirir. rate verilirse o kur kullanılır (ör. snapshot'ın kendi kuru). */
  fromTRY: (tryValue: number, rate?: number | null) => number;
  /** TRY tutarı görüntüleme biriminde biçimler. */
  formatTRY: (tryValue: number, cents?: boolean, rate?: number | null) => string;
  /** Kendi biriminde (TRY/USD) tutulan tutarı görüntüleme biriminde biçimler. */
  formatNative: (value: number, nativeCurrency: DisplayCurrency, cents?: boolean) => string;
  /** Zaten görüntüleme birimine çevrilmiş bir değeri biçimler (grafik tooltip'leri). */
  formatDisplay: (displayValue: number, cents?: boolean) => string;
}

const CurrencyDisplayContext = createContext<CurrencyDisplayValue | null>(null);

export function CurrencyDisplayProvider({ children }: { children: React.ReactNode }) {
  const { accessToken } = useAuth();
  const [selected, setSelectedState] = useState<DisplayCurrency>("TRY");
  const [usdRate, setUsdRate] = useState<number | null>(null);

  useEffect(() => {
    try {
      const saved = window.localStorage.getItem(STORAGE_KEY);
      if (saved === "USD" || saved === "TRY") setSelectedState(saved);
    } catch {
      // localStorage erişilemezse varsayılan TRY kalır.
    }
  }, []);

  useEffect(() => {
    if (!accessToken) return;
    exchangeRatesApi
      .latest(accessToken)
      .then((res) => {
        const rate = Number(res?.data?.rate);
        setUsdRate(Number.isFinite(rate) && rate > 0 ? rate : null);
      })
      .catch(() => setUsdRate(null));
  }, [accessToken]);

  const setSelected = useCallback((c: DisplayCurrency) => {
    setSelectedState(c);
    try {
      window.localStorage.setItem(STORAGE_KEY, c);
    } catch {
      // yoksay
    }
  }, []);

  const value = useMemo<CurrencyDisplayValue>(() => {
    const currency: DisplayCurrency = selected === "USD" && usdRate ? "USD" : "TRY";
    const fromTRY = (tryValue: number, rate?: number | null) =>
      convertAmount(tryValue, "TRY", currency, rate ?? usdRate) ?? tryValue;
    const formatDisplay = (displayValue: number, cents = true) =>
      formatCurrency(displayValue, currency, cents);
    return {
      selected,
      setSelected,
      currency,
      symbol: currencySymbol[currency],
      usdRate,
      fromTRY,
      formatTRY: (tryValue, cents = true, rate) => {
        const converted = convertAmount(tryValue, "TRY", currency, rate ?? usdRate);
        return converted == null
          ? formatCurrency(tryValue, "TRY", cents)
          : formatCurrency(converted, currency, cents);
      },
      formatNative: (v, nativeCurrency, cents = true) => {
        const converted = convertAmount(v, nativeCurrency, currency, usdRate);
        return converted == null
          ? formatCurrency(v, nativeCurrency, cents)
          : formatCurrency(converted, currency, cents);
      },
      formatDisplay,
    };
  }, [selected, setSelected, usdRate]);

  return <CurrencyDisplayContext.Provider value={value}>{children}</CurrencyDisplayContext.Provider>;
}

export function useCurrencyDisplay(): CurrencyDisplayValue {
  const ctx = useContext(CurrencyDisplayContext);
  if (!ctx) throw new Error("useCurrencyDisplay must be used within CurrencyDisplayProvider");
  return ctx;
}
