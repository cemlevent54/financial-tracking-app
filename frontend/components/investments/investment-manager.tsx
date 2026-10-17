"use client";

import { useEffect, useMemo, useState } from "react";
import {
  ChevronDown,
  ChevronUp,
  Loader2,
  Pencil,
  Trash2,
  X,
  Check,
  Plus,
  RefreshCw,
  TrendingUp,
} from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  investmentTypesApi,
  investmentsApi,
  type InvestmentType,
  type Investment,
  type InvestmentValue,
  type InvestmentUnitTransaction,
  type ComputeTask,
} from "@/lib/api/investments";
import {
  transactionsApi,
} from "@/lib/api/transactions";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { dividendsApi, type Dividend } from "@/lib/api/dividends";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { cn } from "@/lib/utils";
import { PortfolioHistoryChart } from "./portfolio-history-chart";
import { PortfolioSummary } from "./portfolio-summary";
import { InvestmentFormDialog } from "./investment-form-dialog";
import { InvestmentDividends } from "./investment-dividends";
import { exchangeRatesApi } from "@/lib/api/exchange-rates";
import { ListSkeleton } from "@/components/ui/skeletons";

function todayISO() {
  return new Date().toISOString().slice(0, 10);
}

function formatMoney(value: number, currency: Account["currency"]) {
  return new Intl.NumberFormat("tr-TR", {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(value);
}

// Backend'deki substring classification'ıyla aynı mantık (LIKE '%hisse%' /
// '%fon%') — sadece Hisse/Fon tipleri için piyasa (BIST/ABD) rozeti göster,
// Döviz/Altın'da instrument_market'in bir anlamı yok.
function isHisseOrFonType(typeName: string | undefined) {
  if (!typeName) return false;
  const lower = typeName.toLowerCase();
  return lower.includes("hisse") || lower.includes("fon");
}

type PanelTab = "values" | "dividends";

/**
 * Portföy: özet şeridi, yatırım listesi (ekleme/düzenleme diyalogda; satır açılınca
 * değer/adet ve temettüler) ve portföy geçmişi grafiği. Yatırım türleri Ayarlar'dadır.
 */
export function InvestmentManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();

  const [types, setTypes] = useState<InvestmentType[]>([]);
  const [typesLoading, setTypesLoading] = useState(true);

  const [investmentsList, setInvestmentsList] = useState<Investment[]>([]);
  const [invLoading, setInvLoading] = useState(true);
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editingInvestment, setEditingInvestment] = useState<Investment | null>(null);
  const [deletingInvId, setDeletingInvId] = useState<string | null>(null);
  const [isComputingAll, setIsComputingAll] = useState(false);
  const [computeTask, setComputeTask] = useState<ComputeTask | null>(null);

  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [panelTab, setPanelTab] = useState<PanelTab>("values");
  const [valuesByInvestment, setValuesByInvestment] = useState<Record<string, InvestmentValue[]>>({});
  const [valuesLoading, setValuesLoading] = useState(false);
  const [valueForm, setValueForm] = useState({ value: "", value_date: todayISO(), note: "" });
  const [addingValue, setAddingValue] = useState(false);
  const [editingValueId, setEditingValueId] = useState<string | null>(null);
  const [editValueForm, setEditValueForm] = useState({ value: "", value_date: todayISO(), note: "" });
  const [savingValueId, setSavingValueId] = useState<string | null>(null);
  const [deletingValueId, setDeletingValueId] = useState<string | null>(null);

  // Faz 2.5 — Hisse/Fon adet hareketleri (symbol_code dolu yatırımlar için).
  const [unitTxByInvestment, setUnitTxByInvestment] = useState<
    Record<string, InvestmentUnitTransaction[]>
  >({});
  const [unitTxForm, setUnitTxForm] = useState({
    type: "buy" as "buy" | "sell",
    quantity: "",
    unitPrice: "",
    totalAmount: "",
    transaction_date: todayISO(),
    note: "",
    syncCash: false,
    accountId: "",
    categoryId: "",
  });
  const [addingUnitTx, setAddingUnitTx] = useState(false);
  const [computingValueId, setComputingValueId] = useState<string | null>(null);

  const [categories, setCategories] = useState<Category[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);

  // Temettüler: son 12 ay + önümüzdeki 3 ay (yaklaşan ödemeler).
  const [dividends, setDividends] = useState<Dividend[]>([]);
  const [syncingDividends, setSyncingDividends] = useState(false);
  const dividendRange = useMemo(() => {
    const from = new Date();
    from.setFullYear(from.getFullYear() - 1);
    const to = new Date();
    to.setMonth(to.getMonth() + 3);
    return { from: from.toISOString().slice(0, 10), to: to.toISOString().slice(0, 10) };
  }, []);

  const [usdRate, setUsdRate] = useState<number | null>(null);

  useEffect(() => {
    if (!accessToken) return;
    loadTypes();
    loadInvestments();
    loadUsdRate();
    loadLookups();
    loadDividends();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function loadLookups() {
    if (!accessToken) return;
    try {
      const [catRes, accRes] = await Promise.all([
        categoriesApi.list(accessToken),
        accountsApi.list(accessToken),
      ]);
      setCategories(catRes?.data ?? []);
      setAccounts(accRes?.data ?? []);
    } catch {
      // sessiz hata, toast çok meşgul etmesin
    }
  }

  async function loadUsdRate() {
    if (!accessToken) return;
    try {
      const res = await exchangeRatesApi.latest(accessToken);
      setUsdRate(res?.data?.rate ?? null);
    } catch {
      setUsdRate(null);
    }
  }

  // Bir yatırımın en son girilen değerini (latest_value) TRY'ye çevirir.
  // symbol_code'lu (otomatik fiyatlanan Hisse/Fon/Döviz/Altın) yatırımların
  // değeri fiyat kaynağından (CollectAPI/Fonoloji) zaten TRY olarak
  // hesaplanıp kaydediliyor — inv.currency sadece kullanıcının o yatırımı
  // hangi birimde tuttuğunu gösterir (ör. Döviz için "USD"), tekrar kur
  // çarpmaya gerek yok. Manuel USD girişlerde ise kur çevrimi gerekir; kur
  // yoksa null dönüp o yatırım toplamdan hariç tutulur (yanlış sayı
  // göstermemek için).
  function valueInTRY(inv: Investment): number | null {
    if (inv.latest_value == null) return null;
    if (inv.currency === "USD" && !inv.symbol_code) {
      return usdRate ? inv.latest_value * usdRate : null;
    }
    return inv.latest_value;
  }

  const totalValueTRY = investmentsList.reduce((sum, inv) => sum + (valueInTRY(inv) ?? 0), 0);
  const missingUsdRateForTotal =
    usdRate == null &&
    investmentsList.some((inv) => inv.currency === "USD" && !inv.symbol_code && inv.latest_value != null);

  // Yatırım türüne göre TRY dağılımı — pasta grafik için.
  const typeBreakdown = types
    .map((t) => ({
      id: t.id,
      name: t.name,
      color_hex: t.color_hex,
      value: investmentsList
        .filter((inv) => inv.investment_type_id === t.id)
        .reduce((sum, inv) => sum + (valueInTRY(inv) ?? 0), 0),
    }))
    .filter((d) => d.value > 0);

  async function loadTypes() {
    if (!accessToken) return;
    setTypesLoading(true);
    try {
      const res = await investmentTypesApi.list(accessToken);
      setTypes(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım türleri yüklenemedi");
    } finally {
      setTypesLoading(false);
    }
  }

  // quiet: liste iskelete dönmeden (açık panel kapanmadan) yenilenir.
  async function loadInvestments({ quiet = false } = {}) {
    if (!accessToken) return;
    if (!quiet) setInvLoading(true);
    try {
      const res = await investmentsApi.list(accessToken);
      setInvestmentsList(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırımlar yüklenemedi");
    } finally {
      setInvLoading(false);
    }
  }

  async function loadDividends() {
    if (!accessToken) return;
    try {
      const res = await dividendsApi.list(accessToken, dividendRange);
      setDividends(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Temettüler yüklenemedi");
    }
  }

  async function onSyncDividends() {
    if (!accessToken) return;
    setSyncingDividends(true);
    try {
      const res = await dividendsApi.syncUS(accessToken);
      const n = res?.data?.inserted ?? 0;
      toast.success(n > 0 ? `${n} yeni temettü eklendi` : "Yeni temettü bulunamadı");
      await loadDividends();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Senkronizasyon başarısız");
    } finally {
      setSyncingDividends(false);
    }
  }

  // Son 12 ayda alınan temettü (TRY; USD için güncel kur, kur yoksa hariç).
  const today = todayISO();
  const receivedDividends = dividends.filter((d) => d.payment_date.slice(0, 10) <= today);
  const dividends12mTRY = receivedDividends.reduce((sum, d) => {
    if (d.currency === "TRY") return sum + d.amount;
    return usdRate ? sum + d.amount * usdRate : sum;
  }, 0);
  const missingDividendRate = !usdRate && receivedDividends.some((d) => d.currency === "USD");
  const activeAccounts = accounts.filter((a) => a.is_active);

  function openCreate() {
    setEditingInvestment(null);
    setDialogOpen(true);
  }

  function openEdit(inv: Investment) {
    setEditingInvestment(inv);
    setDialogOpen(true);
  }

  async function onDeleteInvestment(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu yatırımı silmek istediğine emin misin?"))) return;
    setDeletingInvId(id);
    try {
      await investmentsApi.remove(accessToken, id);
      toast.success("Yatırım silindi");
      if (expandedId === id) setExpandedId(null);
      await loadInvestments();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım silinemedi");
    } finally {
      setDeletingInvId(null);
    }
  }

  async function toggleExpand(inv: Investment) {
    if (expandedId === inv.id) {
      setExpandedId(null);
      return;
    }
    setExpandedId(inv.id);
    setPanelTab("values");
    setValueForm({ value: "", value_date: todayISO(), note: "" });
    setUnitTxForm({ type: "buy", quantity: "", unitPrice: "", totalAmount: "", transaction_date: todayISO(), note: "", syncCash: false, accountId: "", categoryId: "" });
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
      setUnitTxForm({ type: "buy", quantity: "", unitPrice: "", totalAmount: "", transaction_date: todayISO(), note: "", syncCash: false, accountId: "", categoryId: "" });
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

  async function handleComputeAll() {
    if (!accessToken) return;
    setIsComputingAll(true);
    setComputeTask(null);

    try {
      const res = await investmentsApi.computeAllAsync(accessToken);
      const taskId = res.data?.task_id;
      if (!taskId) throw new Error("Task ID alınamadı");

      const intervalId = setInterval(async () => {
        try {
          const statusRes = await investmentsApi.getComputeAllStatus(accessToken, taskId);
          const task = statusRes.data as ComputeTask;
          setComputeTask(task);

          if (task.status === "completed" || task.status === "failed") {
            clearInterval(intervalId);
            setIsComputingAll(false);
            
            await loadInvestments(); // Değerleri yenile
            
            if (task.status === "completed") {
              toast.success(`${task.success_count} yatırım güncellendi, ${task.error_count} hata.`);
            } else {
              toast.error("Toplu hesaplama görevi başarısız oldu.");
            }
            setTimeout(() => setComputeTask(null), 3000);
          }
        } catch (err) {
          console.error("Polling error", err);
          clearInterval(intervalId);
          setIsComputingAll(false);
          toast.error("Durum sorgulanamadı.");
        }
      }, 1500);

    } catch (err) {
      toast.error("Toplu hesaplama başlatılamadı.");
      setIsComputingAll(false);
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
      setValueForm({ value: "", value_date: todayISO(), note: "" });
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
    await loadInvestments({ quiet: true });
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
    setEditValueForm({ value: "", value_date: todayISO(), note: "" });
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

  function typeById(id: string) {
    return types.find((t) => t.id === id);
  }

  return (
    <div className="space-y-6">
      <PortfolioSummary
        loading={invLoading || typesLoading}
        totalTRY={totalValueTRY}
        missingUsdRate={missingUsdRateForTotal}
        dividends12mTRY={dividends12mTRY}
        missingDividendRate={missingDividendRate}
        allocation={typeBreakdown}
        onSyncDividends={onSyncDividends}
        syncingDividends={syncingDividends}
      />

      <Card>
        <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-3 space-y-0 pb-4">
          <div>
            <CardTitle>Yatırımlar</CardTitle>
            <CardDescription className="mt-1">
              Değer, adet ve temettü girişleri için yatırımın satırını aç.
            </CardDescription>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={handleComputeAll}
              disabled={isComputingAll || invLoading}
            >
              {isComputingAll ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <RefreshCw className="h-4 w-4" />
              )}
              {computeTask && computeTask.total > 0
                ? `Hesaplanıyor (${computeTask.processed}/${computeTask.total})`
                : "Tümünü Hesapla"}
            </Button>
            <Button size="sm" onClick={openCreate}>
              <Plus className="h-4 w-4" />
              Yatırım Ekle
            </Button>
          </div>
        </CardHeader>
        <CardContent>
          {invLoading ? (
            <ListSkeleton rows={4} />
          ) : investmentsList.length === 0 ? (
            <div className="flex flex-col items-center gap-3 py-8 text-center">
              <span className="grid h-10 w-10 place-items-center rounded-full bg-muted text-muted-foreground">
                <TrendingUp className="h-5 w-5" />
              </span>
              <div className="space-y-1">
                <p className="font-medium">Henüz yatırım yok</p>
                <p className="text-sm text-muted-foreground">
                  Hisse, fon, BES, döviz veya altın varlıklarını ekleyerek portföyünü takip etmeye başla.
                </p>
              </div>
              <Button size="sm" onClick={openCreate}>
                <Plus className="h-4 w-4" />
                İlk yatırımını ekle
              </Button>
            </div>
          ) : (
            <ul className="divide-y">
              {investmentsList.map((inv) => {
                const type = typeById(inv.investment_type_id);
                const values = valuesByInvestment[inv.id];
                // "Değerler" paneli açılıp taze veri çekildiyse onu, yoksa
                // liste endpoint'inin döndürdüğü latest_value'yu kullan —
                // panel hiç açılmasa bile satırda güncel değer görünsün.
                const latestValue = values?.[0]?.value ?? inv.latest_value ?? null;
                // symbol_code'lu yatırımların (otomatik fiyatlanan Hisse/Fon/
                // Döviz/Altın) değeri her zaman TRY olarak hesaplanır — bu
                // yatırımın kendi para birimi (ör. Döviz için USD) sadece adet
                // takibi içindir, hesaplanan değer için geçerli değildir.
                const valueCurrency: Account["currency"] = inv.symbol_code ? "TRY" : inv.currency;
                const expanded = expandedId === inv.id;
                const invDividends = dividends.filter((d) => d.investment_id === inv.id);

                return (
                  <li key={inv.id} className="py-3">
                    <div className="flex flex-wrap items-center gap-3">
                      <button
                        type="button"
                        onClick={() => toggleExpand(inv)}
                        aria-expanded={expanded}
                        className="flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-1 text-left"
                      >
                        <span
                          className="h-3 w-3 shrink-0 rounded-full"
                          style={{ backgroundColor: type?.color_hex ?? "#94A3B8" }}
                        />
                        <span className="font-medium">{inv.name}</span>
                        {type && <span className="text-sm text-muted-foreground">{type.name}</span>}
                        {inv.custody_name && (
                          <span className="text-xs text-muted-foreground">{inv.custody_name}</span>
                        )}
                        {inv.symbol_code && (
                          <span className="rounded-full border px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
                            {inv.symbol_code}
                          </span>
                        )}
                        {isHisseOrFonType(type?.name) && inv.instrument_market && (
                          <span className="rounded-full border px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                            {inv.instrument_market === "US" ? "ABD" : "BIST"}
                          </span>
                        )}
                      </button>
                      {latestValue != null && (
                        <span className="text-sm font-semibold tabular-nums">
                          {formatMoney(latestValue, valueCurrency)}
                        </span>
                      )}
                      <div className="flex gap-1">
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label={expanded ? "Detayı kapat" : "Detayı aç"}
                          onClick={() => toggleExpand(inv)}
                        >
                          {expanded ? <ChevronUp className="h-4 w-4" /> : <ChevronDown className="h-4 w-4" />}
                        </Button>
                        <Button size="icon" variant="ghost" aria-label="Düzenle" onClick={() => openEdit(inv)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                        <Button
                          size="icon"
                          variant="ghost"
                          aria-label="Sil"
                          onClick={() => onDeleteInvestment(inv.id)}
                          disabled={deletingInvId === inv.id}
                        >
                          {deletingInvId === inv.id ? (
                            <Loader2 className="h-4 w-4 animate-spin" />
                          ) : (
                            <Trash2 className="h-4 w-4 text-destructive" />
                          )}
                        </Button>
                      </div>
                    </div>

                    {expanded && (
                      <div className="mt-3 space-y-3 rounded-md border bg-muted/30 p-3">
                        <div role="tablist" className="flex gap-1 rounded-lg bg-muted/60 p-0.5 text-sm sm:w-fit">
                          {(
                            [
                              ["values", inv.symbol_code ? "Adet ve Değer" : "Değer"],
                              ["dividends", `Temettüler${invDividends.length ? ` (${invDividends.length})` : ""}`],
                            ] as const
                          ).map(([key, label]) => (
                            <button
                              key={key}
                              type="button"
                              role="tab"
                              aria-selected={panelTab === key}
                              onClick={() => setPanelTab(key)}
                              className={cn(
                                "flex-1 rounded-md px-3 py-1.5 font-medium transition-colors sm:flex-none",
                                panelTab === key
                                  ? "bg-background text-foreground shadow-sm"
                                  : "text-muted-foreground hover:text-foreground",
                              )}
                            >
                              {label}
                            </button>
                          ))}
                        </div>

                        {panelTab === "dividends" ? (
                          <InvestmentDividends
                            investment={inv}
                            dividends={invDividends}
                            accounts={activeAccounts}
                            onChanged={loadDividends}
                          />
                        ) : (
                          <div className="space-y-3">
                            {inv.symbol_code ? (
                              <div className="space-y-3">
                                <div className="flex flex-wrap items-center gap-2">
                                  <p className="text-xs text-muted-foreground">
                                    {inv.symbol_code} · Güncel adet:{" "}
                                    <span className="font-medium tabular-nums text-foreground">
                                      {currentQuantity(inv.id) ?? "…"}
                                    </span>{" "}
                                    — değer her gün 18:20'de otomatik hesaplanır, veya
                                    &quot;Şimdi Hesapla&quot;ya basarak anında CollectAPI/Fonoloji'den
                                    güncel fiyatı çekip hesaplayabilirsin.
                                  </p>
                                  <Button
                                    type="button"
                                    size="sm"
                                    variant="outline"
                                    className="ml-auto"
                                    onClick={() => onComputeValue(inv)}
                                    disabled={computingValueId === inv.id}
                                  >
                                    {computingValueId === inv.id ? (
                                      <Loader2 className="h-4 w-4 animate-spin" />
                                    ) : (
                                      <RefreshCw className="h-4 w-4" />
                                    )}
                                    Şimdi Hesapla
                                  </Button>
                                </div>
                                <form
                                  onSubmit={(e) => {
                                    e.preventDefault();
                                    onAddUnitTransaction(inv);
                                  }}
                                  className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4 sm:items-end"
                                >
                                  <div className="space-y-1">
                                    <Label htmlFor={`qty-type-${inv.id}`}>İşlem Yönü</Label>
                                    <select
                                      id={`qty-type-${inv.id}`}
                                      className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                                      value={unitTxForm.type}
                                      onChange={(e) =>
                                        setUnitTxForm((f) => ({ ...f, type: e.target.value as "buy" | "sell", categoryId: "" }))
                                      }
                                    >
                                      <option value="buy">Alış (+)</option>
                                      <option value="sell">Satış (-)</option>
                                    </select>
                                  </div>
                                  <div className="space-y-1">
                                    <Label htmlFor={`qty-${inv.id}`}>Adet</Label>
                                    <Input
                                      id={`qty-${inv.id}`}
                                      type="number"
                                      step="0.0001"
                                      min="0.0001"
                                      placeholder="ör. 40"
                                      value={unitTxForm.quantity}
                                      onChange={(e) => {
                                        const val = e.target.value;
                                        setUnitTxForm((f) => {
                                          let newTotal = f.totalAmount;
                                          if (val && f.unitPrice) {
                                            newTotal = (parseFloat(val) * parseFloat(f.unitPrice)).toFixed(2);
                                          }
                                          return { ...f, quantity: val, totalAmount: newTotal };
                                        });
                                      }}
                                      required
                                    />
                                  </div>
                                  <div className="space-y-1">
                                    <Label htmlFor={`qty-price-${inv.id}`}>Birim Fiyat (Ops.)</Label>
                                    <Input
                                      id={`qty-price-${inv.id}`}
                                      type="number"
                                      step="0.01"
                                      min="0"
                                      placeholder="ör. 3.50"
                                      value={unitTxForm.unitPrice}
                                      onChange={(e) => {
                                        const val = e.target.value;
                                        setUnitTxForm((f) => {
                                          let newQty = f.quantity;
                                          let newTotal = f.totalAmount;
                                          if (val && f.quantity) {
                                            newTotal = (parseFloat(f.quantity) * parseFloat(val)).toFixed(2);
                                          } else if (val && f.totalAmount && !f.quantity) {
                                            newQty = (parseFloat(f.totalAmount) / parseFloat(val)).toFixed(4);
                                          }
                                          return { ...f, unitPrice: val, quantity: newQty, totalAmount: newTotal };
                                        });
                                      }}
                                    />
                                  </div>
                                  <div className="space-y-1">
                                    <Label htmlFor={`qty-total-${inv.id}`}>Toplam Tutar (Ops.)</Label>
                                    <Input
                                      id={`qty-total-${inv.id}`}
                                      type="number"
                                      step="0.01"
                                      min="0"
                                      placeholder="ör. 150"
                                      value={unitTxForm.totalAmount}
                                      onChange={(e) => {
                                        const val = e.target.value;
                                        setUnitTxForm((f) => {
                                          let newQty = f.quantity;
                                          if (val && f.unitPrice) {
                                            newQty = (parseFloat(val) / parseFloat(f.unitPrice)).toFixed(4);
                                          }
                                          return { ...f, totalAmount: val, quantity: newQty };
                                        });
                                      }}
                                    />
                                  </div>
                                  <div className="space-y-1">
                                    <Label htmlFor={`qty-date-${inv.id}`}>Tarih</Label>
                                    <Input
                                      id={`qty-date-${inv.id}`}
                                      type="date"
                                      value={unitTxForm.transaction_date}
                                      onChange={(e) =>
                                        setUnitTxForm((f) => ({ ...f, transaction_date: e.target.value }))
                                      }
                                      required
                                    />
                                  </div>
                                  <div className="space-y-1 lg:col-span-3">
                                    <Label htmlFor={`qty-note-${inv.id}`}>Not (opsiyonel)</Label>
                                    <Input
                                      id={`qty-note-${inv.id}`}
                                      value={unitTxForm.note}
                                      onChange={(e) =>
                                        setUnitTxForm((f) => ({ ...f, note: e.target.value }))
                                      }
                                    />
                                  </div>

                                  <div className="space-y-2 lg:col-span-4 rounded-md border p-3">
                                    <div className="flex items-center gap-2">
                                      <input
                                        type="checkbox"
                                        id={`qty-sync-${inv.id}`}
                                        className="h-4 w-4 rounded border-gray-300"
                                        checked={unitTxForm.syncCash}
                                        onChange={(e) =>
                                          setUnitTxForm((f) => ({ ...f, syncCash: e.target.checked }))
                                        }
                                      />
                                      <Label htmlFor={`qty-sync-${inv.id}`}>
                                        Bu işlemi Nakit Cüzdanıma (Transfer olarak) yansıt
                                      </Label>
                                    </div>
                                    {unitTxForm.syncCash && (
                                      <div className="grid gap-2 sm:grid-cols-2 mt-2">
                                        <select
                                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                                          value={unitTxForm.accountId}
                                          onChange={(e) =>
                                            setUnitTxForm((f) => ({ ...f, accountId: e.target.value }))
                                          }
                                          required
                                        >
                                          <option value="" disabled>Hesap Seçin</option>
                                          {accounts.map((a) => (
                                            <option key={a.id} value={a.id}>
                                              {a.name}
                                            </option>
                                          ))}
                                        </select>
                                        <select
                                          className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                                          value={unitTxForm.categoryId}
                                          onChange={(e) =>
                                            setUnitTxForm((f) => ({ ...f, categoryId: e.target.value }))
                                          }
                                          required
                                        >
                                          <option value="" disabled>Kategori Seçin</option>
                                          {categories
                                            .filter((c) => c.type === "transfer")
                                            .map((c) => (
                                              <option key={c.id} value={c.id}>
                                                {c.name}
                                              </option>
                                            ))}
                                        </select>
                                        <p className="sm:col-span-2 text-xs text-muted-foreground mt-1">
                                          Toplam Tutar:{" "}
                                          {/* Kaydederken kullanılan tutarla aynı: girilen toplam, yoksa adet × fiyat. */}
                                          {(parseFloat(unitTxForm.totalAmount) > 0
                                            ? parseFloat(unitTxForm.totalAmount)
                                            : unitTxForm.quantity && unitTxForm.unitPrice
                                              ? parseFloat(unitTxForm.quantity) * parseFloat(unitTxForm.unitPrice)
                                              : 0
                                          ).toLocaleString("tr-TR", { maximumFractionDigits: 2 })}{" "}
                                          {accounts.find(a => a.id === unitTxForm.accountId)?.currency || "TRY"}
                                          {unitTxForm.type === "buy"
                                            ? " hesabınızdan portföye aktarılacak (Transfer)."
                                            : " portföyden hesabınıza aktarılacak (Transfer)."}
                                        </p>
                                      </div>
                                    )}
                                  </div>
                                  <div className="lg:col-span-4 flex justify-end">
                                    <Button type="submit" size="sm" disabled={addingUnitTx}>
                                      {addingUnitTx ? (
                                        <Loader2 className="h-4 w-4 animate-spin" />
                                      ) : (
                                        <Plus className="h-4 w-4" />
                                      )}
                                      Kaydet
                                    </Button>
                                  </div>
                                </form>
                              </div>
                            ) : (
                              <form
                                onSubmit={(e) => {
                                  e.preventDefault();
                                  onAddValue(inv);
                                }}
                                className="grid gap-2 sm:grid-cols-[1fr_1fr_1fr_auto] sm:items-end"
                              >
                                <div className="space-y-1">
                                  <Label htmlFor={`val-amount-${inv.id}`}>Değer</Label>
                                  <Input
                                    id={`val-amount-${inv.id}`}
                                    type="number"
                                    step="0.01"
                                    placeholder="0.00"
                                    value={valueForm.value}
                                    onChange={(e) =>
                                      setValueForm((f) => ({ ...f, value: e.target.value }))
                                    }
                                    required
                                  />
                                </div>
                                <div className="space-y-1">
                                  <Label htmlFor={`val-date-${inv.id}`}>Tarih</Label>
                                  <Input
                                    id={`val-date-${inv.id}`}
                                    type="date"
                                    value={valueForm.value_date}
                                    onChange={(e) =>
                                      setValueForm((f) => ({ ...f, value_date: e.target.value }))
                                    }
                                    required
                                  />
                                </div>
                                <div className="space-y-1">
                                  <Label htmlFor={`val-note-${inv.id}`}>Not (opsiyonel)</Label>
                                  <Input
                                    id={`val-note-${inv.id}`}
                                    value={valueForm.note}
                                    onChange={(e) =>
                                      setValueForm((f) => ({ ...f, note: e.target.value }))
                                    }
                                  />
                                </div>
                                <Button type="submit" size="sm" disabled={addingValue}>
                                  {addingValue ? (
                                    <Loader2 className="h-4 w-4 animate-spin" />
                                  ) : (
                                    <Plus className="h-4 w-4" />
                                  )}
                                  Kaydet
                                </Button>
                              </form>
                            )}

                            {valuesLoading ? (
                              <ListSkeleton rows={2} icon={false} />
                            ) : !values || values.length === 0 ? (
                              <p className="text-sm text-muted-foreground">Henüz değer girişi yok.</p>
                            ) : (
                              <ul className="divide-y text-sm">
                                {values.map((v) =>
                                  editingValueId === v.id ? (
                                    <li key={v.id} className="flex flex-wrap items-center gap-2 py-2">
                                      <Input
                                        className="w-28"
                                        type="number"
                                        step="0.01"
                                        value={editValueForm.value}
                                        onChange={(e) =>
                                          setEditValueForm((f) => ({ ...f, value: e.target.value }))
                                        }
                                      />
                                      <Input
                                        className="w-36"
                                        type="date"
                                        value={editValueForm.value_date}
                                        onChange={(e) =>
                                          setEditValueForm((f) => ({ ...f, value_date: e.target.value }))
                                        }
                                      />
                                      <Input
                                        className="w-40"
                                        placeholder="Not (opsiyonel)"
                                        value={editValueForm.note}
                                        onChange={(e) =>
                                          setEditValueForm((f) => ({ ...f, note: e.target.value }))
                                        }
                                      />
                                      <div className="ml-auto flex gap-1">
                                        <Button
                                          size="icon"
                                          variant="ghost"
                                          onClick={() => onSaveEditValue(inv, v.id)}
                                          disabled={savingValueId === v.id}
                                        >
                                          {savingValueId === v.id ? (
                                            <Loader2 className="h-4 w-4 animate-spin" />
                                          ) : (
                                            <Check className="h-4 w-4" />
                                          )}
                                        </Button>
                                        <Button size="icon" variant="ghost" onClick={cancelEditValue}>
                                          <X className="h-4 w-4" />
                                        </Button>
                                      </div>
                                    </li>
                                  ) : (
                                    <li key={v.id} className="flex items-center gap-3 py-2">
                                      <span className="tabular-nums font-medium">
                                        {formatMoney(v.value, valueCurrency)}
                                      </span>
                                      <span className="text-muted-foreground">
                                        {new Date(v.value_date).toLocaleDateString("tr-TR")}
                                      </span>
                                      {v.source === "auto" && (
                                        <span className="text-xs text-muted-foreground">(otomatik)</span>
                                      )}
                                      {v.note && (
                                        <span className="truncate text-muted-foreground">{v.note}</span>
                                      )}
                                      <div className="ml-auto flex gap-1">
                                        <Button
                                          size="icon"
                                          variant="ghost"
                                          onClick={() => startEditValue(v)}
                                        >
                                          <Pencil className="h-4 w-4" />
                                        </Button>
                                        <Button
                                          size="icon"
                                          variant="ghost"
                                          onClick={() => onDeleteValue(inv, v.id)}
                                          disabled={deletingValueId === v.id}
                                        >
                                          {deletingValueId === v.id ? (
                                            <Loader2 className="h-4 w-4 animate-spin" />
                                          ) : (
                                            <Trash2 className="h-4 w-4 text-destructive" />
                                          )}
                                        </Button>
                                      </div>
                                    </li>
                                  )
                                )}
                              </ul>
                            )}
                          </div>
                        )}
                      </div>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </CardContent>
      </Card>

      <PortfolioHistoryChart />

      <InvestmentFormDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        types={types}
        investment={editingInvestment}
        onSaved={loadInvestments}
      />
      {confirmDialog}
    </div>
  );
}
