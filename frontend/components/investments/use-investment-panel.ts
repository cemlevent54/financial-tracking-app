"use client";

import { useState } from "react";
import { toast } from "sonner";
import {
  investmentsApi,
  type Investment,
  type InvestmentUnitTransaction,
  type InvestmentValue,
} from "@/lib/api/investments";
import { transactionsApi } from "@/lib/api/transactions";
import { useAuth } from "@/lib/auth-context";
import { todayISO } from "./investment-utils";

export type PanelTab = "values" | "dividends";

function emptyValueForm() {
  return { value: "", value_date: todayISO(), note: "" };
}

function emptyUnitTxForm() {
  return {
    type: "buy" as "buy" | "sell",
    quantity: "",
    unitPrice: "",
    totalAmount: "",
    transaction_date: todayISO(),
    note: "",
    syncCash: false,
    accountId: "",
    categoryId: "",
  };
}

/**
 * Yatırım satırının açılan paneli: değer geçmişi, adet hareketleri ve formları.
 * Durum panelde değil burada tutulur; sekme değişince form, satır kapanınca
 * çekilmiş geçmiş kaybolmaz.
 */
export function useInvestmentPanel({
  confirm,
  onValuesChanged,
}: {
  confirm: (message: string) => Promise<boolean>;
  /** Değer eklenince/değişince liste (son değer ve özet toplamı) yenilenir. */
  onValuesChanged: () => Promise<void>;
}) {
  const { accessToken } = useAuth();

  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [panelTab, setPanelTab] = useState<PanelTab>("values");
  const [valuesByInvestment, setValuesByInvestment] = useState<Record<string, InvestmentValue[]>>({});
  const [valuesLoading, setValuesLoading] = useState(false);
  const [valueForm, setValueForm] = useState(emptyValueForm);
  const [addingValue, setAddingValue] = useState(false);
  const [editingValueId, setEditingValueId] = useState<string | null>(null);
  const [editValueForm, setEditValueForm] = useState(emptyValueForm);
  const [savingValueId, setSavingValueId] = useState<string | null>(null);
  const [deletingValueId, setDeletingValueId] = useState<string | null>(null);

  // Faz 2.5 — Hisse/Fon adet hareketleri (symbol_code dolu yatırımlar için).
  const [unitTxByInvestment, setUnitTxByInvestment] = useState<
    Record<string, InvestmentUnitTransaction[]>
  >({});
  const [unitTxForm, setUnitTxForm] = useState(emptyUnitTxForm);
  const [addingUnitTx, setAddingUnitTx] = useState(false);
  const [computingValueId, setComputingValueId] = useState<string | null>(null);

  async function toggleExpand(inv: Investment) {
    if (expandedId === inv.id) {
      setExpandedId(null);
      return;
    }
    setExpandedId(inv.id);
    setPanelTab("values");
    setValueForm(emptyValueForm());
    setUnitTxForm(emptyUnitTxForm());
    if (!accessToken) return;

    if (!valuesByInvestment[inv.id]) {
      setValuesLoading(true);
      try {
        const res = await investmentsApi.listValues(accessToken, inv.id);
        setValuesByInvestment((prev) => ({ ...prev, [inv.id]: res?.data ?? [] }));
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Değer geçmişi yüklenemedi");
      } finally {
        setValuesLoading(false);
      }
    }

    if (inv.symbol_code && !unitTxByInvestment[inv.id]) {
      try {
        const res = await investmentsApi.listUnitTransactions(accessToken, inv.id);
        setUnitTxByInvestment((prev) => ({ ...prev, [inv.id]: res?.data ?? [] }));
      } catch (err) {
        toast.error(err instanceof Error ? err.message : "Adet hareketleri yüklenemedi");
      }
    }
  }

  function currentQuantity(investmentId: string): number | null {
    const txs = unitTxByInvestment[investmentId];
    if (!txs) return null;
    return txs.reduce((sum, t) => sum + t.quantity_delta, 0);
  }

  async function onAddUnitTransaction(inv: Investment) {
    if (!accessToken) return;
    const qty = parseFloat(unitTxForm.quantity);
    if (Number.isNaN(qty) || qty <= 0) {
      toast.error("Geçerli bir adet gir (0'dan büyük)");
      return;
    }

    const quantity_delta = unitTxForm.type === "buy" ? qty : -qty;
    const isSell = unitTxForm.type === "sell";

    let totalAmount = 0;
    if (unitTxForm.syncCash) {
      if (!unitTxForm.accountId || !unitTxForm.categoryId) {
        toast.error("Nakit hesabına yansıtmak için Hesap ve Kategori seçmelisiniz");
        return;
      }

      const parsedTotal = parseFloat(unitTxForm.totalAmount);
      if (!Number.isNaN(parsedTotal) && parsedTotal > 0) {
        totalAmount = parsedTotal;
      } else {
        const price = parseFloat(unitTxForm.unitPrice);
        if (Number.isNaN(price) || price <= 0) {
          toast.error("Geçerli bir birim fiyat veya toplam tutar girin");
          return;
        }
        totalAmount = qty * price;
      }
    }

    setAddingUnitTx(true);
    try {
      await investmentsApi.addUnitTransaction(accessToken, inv.id, {
        quantity_delta,
        transaction_date: unitTxForm.transaction_date,
        note: unitTxForm.note.trim() === "" ? null : unitTxForm.note,
      });

      if (unitTxForm.syncCash && totalAmount > 0) {
        await transactionsApi.create(accessToken, {
          // Portföy <-> kasa arası para hareketi gerçek gelir/gider değildir;
          // "transfer" tipi gelir/gider raporlarını kirletmez.
          type: "transfer",
          transfer_direction: isSell ? "in" : "out", // Satış -> kasaya giriş, Alış -> kasadan çıkış
          category_id: unitTxForm.categoryId,
          account_id: unitTxForm.accountId,
          amount: totalAmount,
          currency: inv.currency || "TRY", // Yatırımın kendi para biriminden (Örn: USD) düş veya ekle
          transaction_date: unitTxForm.transaction_date,
          status: "paid",
          note: `Yatırım İşlemi (${inv.name} - ${qty} adet)`,
        });
      }

      toast.success("Adet hareketi kaydedildi");
      setUnitTxForm(emptyUnitTxForm());
      const res = await investmentsApi.listUnitTransactions(accessToken, inv.id);
      setUnitTxByInvestment((prev) => ({ ...prev, [inv.id]: res?.data ?? [] }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Adet hareketi kaydedilemedi");
    } finally {
      setAddingUnitTx(false);
    }
  }

  async function onComputeValue(inv: Investment) {
    if (!accessToken) return;
    setComputingValueId(inv.id);
    try {
      await investmentsApi.computeValue(accessToken, inv.id);
      toast.success("Güncel değer hesaplandı");
      await refreshValues(inv.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Değer hesaplanamadı");
    } finally {
      setComputingValueId(null);
    }
  }

  async function onAddValue(inv: Investment) {
    if (!accessToken) return;
    const amount = parseFloat(valueForm.value);
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error("Geçerli bir değer gir");
      return;
    }
    setAddingValue(true);
    try {
      await investmentsApi.addValue(accessToken, inv.id, {
        value: amount,
        value_date: valueForm.value_date,
        note: valueForm.note.trim() === "" ? null : valueForm.note,
      });
      toast.success("Değer kaydedildi");
      setValueForm(emptyValueForm());
      await refreshValues(inv.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Değer kaydedilemedi");
    } finally {
      setAddingValue(false);
    }
  }

  // Değer geçmişini ve listedeki son değeri (özet şeridi toplamı buradan gelir) birlikte yeniler.
  async function refreshValues(investmentId: string) {
    if (!accessToken) return;
    const res = await investmentsApi.listValues(accessToken, investmentId);
    setValuesByInvestment((prev) => ({ ...prev, [investmentId]: res?.data ?? [] }));
    await onValuesChanged();
  }

  function startEditValue(v: InvestmentValue) {
    setEditingValueId(v.id);
    setEditValueForm({
      value: String(v.value),
      value_date: v.value_date.slice(0, 10),
      note: v.note ?? "",
    });
  }

  function cancelEditValue() {
    setEditingValueId(null);
    setEditValueForm(emptyValueForm());
  }

  async function onSaveEditValue(inv: Investment, valueId: string) {
    if (!accessToken) return;
    const amount = parseFloat(editValueForm.value);
    if (Number.isNaN(amount) || amount <= 0) {
      toast.error("Geçerli bir değer gir");
      return;
    }
    setSavingValueId(valueId);
    try {
      await investmentsApi.updateValue(accessToken, inv.id, valueId, {
        value: amount,
        value_date: editValueForm.value_date,
        note: editValueForm.note.trim() === "" ? null : editValueForm.note,
      });
      toast.success("Değer güncellendi");
      cancelEditValue();
      await refreshValues(inv.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Değer güncellenemedi");
    } finally {
      setSavingValueId(null);
    }
  }

  async function onDeleteValue(inv: Investment, valueId: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu değer kaydını silmek istediğine emin misin?"))) return;
    setDeletingValueId(valueId);
    try {
      await investmentsApi.removeValue(accessToken, inv.id, valueId);
      toast.success("Değer silindi");
      await refreshValues(inv.id);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Değer silinemedi");
    } finally {
      setDeletingValueId(null);
    }
  }

  return {
    expandedId,
    toggleExpand,
    collapse: () => setExpandedId(null),
    panelTab,
    setPanelTab,
    valuesByInvestment,
    valuesLoading,
    valueForm,
    setValueForm,
    addingValue,
    onAddValue,
    editingValueId,
    editValueForm,
    setEditValueForm,
    savingValueId,
    startEditValue,
    cancelEditValue,
    onSaveEditValue,
    deletingValueId,
    onDeleteValue,
    currentQuantity,
    unitTxForm,
    setUnitTxForm,
    addingUnitTx,
    onAddUnitTransaction,
    computingValueId,
    onComputeValue,
  };
}

export type InvestmentPanelState = ReturnType<typeof useInvestmentPanel>;
