"use client";

import { useEffect, useMemo, useState } from "react";
import { toast } from "sonner";
import {
  investmentTypesApi,
  investmentsApi,
  type InvestmentType,
  type Investment,
  type ComputeTask,
} from "@/lib/api/investments";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { dividendsApi, type Dividend } from "@/lib/api/dividends";
import { exchangeRatesApi } from "@/lib/api/exchange-rates";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { InvestmentFormDialog } from "./investment-form-dialog";
import { InvestmentList } from "./investment-list";
import { todayISO } from "./investment-utils";
import { PortfolioHistoryChart } from "./portfolio-history-chart";
import { PortfolioSummary } from "./portfolio-summary";
import { useInvestmentPanel } from "./use-investment-panel";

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

  const panel = useInvestmentPanel({
    confirm,
    onValuesChanged: () => loadInvestments({ quiet: true }),
  });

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
      if (panel.expandedId === id) panel.collapse();
      await loadInvestments();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım silinemedi");
    } finally {
      setDeletingInvId(null);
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

      <InvestmentList
        investments={investmentsList}
        types={types}
        dividends={dividends}
        accounts={accounts}
        categories={categories}
        loading={invLoading}
        panel={panel}
        computingAll={isComputingAll}
        computeTask={computeTask}
        deletingId={deletingInvId}
        onComputeAll={handleComputeAll}
        onCreate={openCreate}
        onEdit={openEdit}
        onDelete={onDeleteInvestment}
        onDividendsChanged={loadDividends}
      />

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
