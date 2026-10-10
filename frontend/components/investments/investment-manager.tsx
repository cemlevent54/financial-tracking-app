"use client";

import { useEffect, useState } from "react";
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
  type InvestmentTypeInput,
  type Investment,
  type InvestmentInput,
  type InvestmentValue,
  type InvestmentUnitTransaction,
  type InstrumentMarket,
  type ComputeTask,
} from "@/lib/api/investments";
import {
  transactionsApi,
} from "@/lib/api/transactions";
import { categoriesApi, type Category } from "@/lib/api/categories";
import { accountsApi, type Account } from "@/lib/api/accounts";
import { useAuth } from "@/lib/auth-context";
import { useCurrencyDisplay } from "@/lib/currency-display-context";
import { useConfirm } from "@/hooks/use-confirm";
import { InvestmentTypeDonut } from "./investment-type-donut";
import { PortfolioHistoryChart } from "./portfolio-history-chart";
import { exchangeRatesApi } from "@/lib/api/exchange-rates";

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

const emptyTypeForm: InvestmentTypeInput = { name: "", color_hex: "#3B82F6" };

const emptyInvForm: InvestmentInput = {
  investment_type_id: "",
  name: "",
  custody_name: "",
  currency: "TRY",
  symbol_code: "",
  instrument_market: "TR",
  note: "",
};

export function InvestmentManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();

  const [types, setTypes] = useState<InvestmentType[]>([]);
  const [typesLoading, setTypesLoading] = useState(true);
  const [creatingType, setCreatingType] = useState(false);
  const [typeForm, setTypeForm] = useState<InvestmentTypeInput>(emptyTypeForm);
  const [editingTypeId, setEditingTypeId] = useState<string | null>(null);
  const [editTypeForm, setEditTypeForm] = useState<InvestmentTypeInput>(emptyTypeForm);
  const [savingTypeId, setSavingTypeId] = useState<string | null>(null);

  const [investmentsList, setInvestmentsList] = useState<Investment[]>([]);
  const [invLoading, setInvLoading] = useState(true);
  const [creatingInv, setCreatingInv] = useState(false);
  const [invForm, setInvForm] = useState<InvestmentInput>(emptyInvForm);
  const [editingInvId, setEditingInvId] = useState<string | null>(null);
  const [editInvForm, setEditInvForm] = useState<InvestmentInput>(emptyInvForm);
  const [savingInvId, setSavingInvId] = useState<string | null>(null);
  const [deletingInvId, setDeletingInvId] = useState<string | null>(null);
  const [isComputingAll, setIsComputingAll] = useState(false);
  const [computeTask, setComputeTask] = useState<ComputeTask | null>(null);

  const [expandedId, setExpandedId] = useState<string | null>(null);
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

  const [usdRate, setUsdRate] = useState<number | null>(null);
  const { formatTRY: formatDisplayTRY, currency: displayCurrency } = useCurrencyDisplay();

  useEffect(() => {
    if (!accessToken) return;
    loadTypes();
    loadInvestments();
    loadUsdRate();
    loadLookups();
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

  async function loadInvestments() {
    if (!accessToken) return;
    setInvLoading(true);
    try {
      const res = await investmentsApi.list(accessToken);
      setInvestmentsList(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırımlar yüklenemedi");
    } finally {
      setInvLoading(false);
    }
  }

  async function onCreateType(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setCreatingType(true);
    try {
      await investmentTypesApi.create(accessToken, typeForm);
      toast.success("Yatırım türü eklendi");
      setTypeForm(emptyTypeForm);
      await loadTypes();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Tür eklenemedi");
    } finally {
      setCreatingType(false);
    }
  }

  function startEditType(t: InvestmentType) {
    setEditingTypeId(t.id);
    setEditTypeForm({ name: t.name, color_hex: t.color_hex });
  }

  function cancelEditType() {
    setEditingTypeId(null);
    setEditTypeForm(emptyTypeForm);
  }

  async function onSaveEditType(id: string) {
    if (!accessToken) return;
    setSavingTypeId(id);
    try {
      await investmentTypesApi.update(accessToken, id, editTypeForm);
      toast.success("Tür güncellendi");
      cancelEditType();
      await loadTypes();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Tür güncellenemedi");
    } finally {
      setSavingTypeId(null);
    }
  }

  async function onCreateInvestment(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    if (!invForm.investment_type_id) {
      toast.error("Yatırım türü seç");
      return;
    }
    setCreatingInv(true);
    try {
      const hasSymbol = !!invForm.symbol_code && invForm.symbol_code.trim() !== "";
      await investmentsApi.create(accessToken, {
        ...invForm,
        custody_name: invForm.custody_name && invForm.custody_name.trim() !== "" ? invForm.custody_name : null,
        symbol_code: hasSymbol ? invForm.symbol_code : null,
        instrument_market: hasSymbol ? invForm.instrument_market : null,
        note: invForm.note && invForm.note.trim() !== "" ? invForm.note : null,
      });
      toast.success("Yatırım eklendi");
      setInvForm(emptyInvForm);
      await loadInvestments();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım eklenemedi");
    } finally {
      setCreatingInv(false);
    }
  }

  function startEditInvestment(inv: Investment) {
    setEditingInvId(inv.id);
    setEditInvForm({
      investment_type_id: inv.investment_type_id,
      name: inv.name,
      custody_name: inv.custody_name ?? "",
      currency: inv.currency,
      symbol_code: inv.symbol_code ?? "",
      instrument_market: inv.instrument_market ?? "TR",
      note: inv.note ?? "",
    });
  }

  function cancelEditInvestment() {
    setEditingInvId(null);
    setEditInvForm(emptyInvForm);
  }

  async function onSaveEditInvestment(id: string) {
    if (!accessToken) return;
    setSavingInvId(id);
    try {
      const hasSymbol = !!editInvForm.symbol_code && editInvForm.symbol_code.trim() !== "";
      await investmentsApi.update(accessToken, id, {
        ...editInvForm,
        custody_name:
          editInvForm.custody_name && editInvForm.custody_name.trim() !== ""
            ? editInvForm.custody_name
            : null,
        symbol_code: hasSymbol ? editInvForm.symbol_code : null,
        instrument_market: hasSymbol ? editInvForm.instrument_market : null,
        note: editInvForm.note && editInvForm.note.trim() !== "" ? editInvForm.note : null,
      });
      toast.success("Yatırım güncellendi");
      cancelEditInvestment();
      await loadInvestments();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım güncellenemedi");
    } finally {
      setSavingInvId(null);
    }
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
      const res = await investmentsApi.listValues(accessToken, inv.id);
      setValuesByInvestment((prev) => ({ ...prev, [inv.id]: res?.data ?? [] }));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Değer kaydedilemedi");
    } finally {
      setAddingValue(false);
    }
  }

  async function refreshValues(investmentId: string) {
    if (!accessToken) return;
    const res = await investmentsApi.listValues(accessToken, investmentId);
    setValuesByInvestment((prev) => ({ ...prev, [investmentId]: res?.data ?? [] }));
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
      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Toplam Portföy Değeri</CardTitle>
            <CardDescription>
              Her yatırımın en son girilen değerinin toplamı ({displayCurrency}).
            </CardDescription>
          </CardHeader>
          <CardContent>
            {invLoading ? (
              <p className="text-sm text-muted-foreground">Yükleniyor…</p>
            ) : (
              <div className="space-y-1">
                <p className="font-display text-3xl font-semibold tabular-nums">
                  {formatDisplayTRY(totalValueTRY)}
                </p>
                {missingUsdRateForTotal && (
                  <p className="text-xs text-muted-foreground">
                    USDTRY kuru girilmediği için USD yatırımlar toplama dahil edilmedi.
                  </p>
                )}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Yatırım Türleri Dağılımı</CardTitle>
            <CardDescription>Portföyünün türlere göre dağılımı ({displayCurrency}).</CardDescription>
          </CardHeader>
          <CardContent>
            {invLoading ? (
              <p className="text-sm text-muted-foreground">Yükleniyor…</p>
            ) : (
              <InvestmentTypeDonut data={typeBreakdown} />
            )}
          </CardContent>
        </Card>
      </div>

      <PortfolioHistoryChart />

      <Card>
        <CardHeader className="flex flex-row items-start justify-between space-y-0 pb-4">
          <div>
            <CardTitle>Yatırımlar</CardTitle>
            <CardDescription className="mt-1">Varlıklarını ve güncel değerlerini yönet.</CardDescription>
          </div>
          <Button
            variant="outline"
            size="sm"
            onClick={handleComputeAll}
            disabled={isComputingAll || invLoading}
          >
            {isComputingAll ? (
              <Loader2 className="h-4 w-4 mr-2 animate-spin" />
            ) : (
              <RefreshCw className="h-4 w-4 mr-2" />
            )}
            {computeTask && computeTask.total > 0 
              ? `Hesaplanıyor (${computeTask.processed}/${computeTask.total})` 
              : "Tümünü Hesapla"}
          </Button>
        </CardHeader>
        <CardContent className="space-y-6">
          <form
            onSubmit={onCreateInvestment}
            className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5 sm:items-end"
          >
            <div className="space-y-2">
              <Label htmlFor="new-inv-type">Tür</Label>
              <select
                id="new-inv-type"
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                value={invForm.investment_type_id}
                onChange={(e) =>
                  setInvForm((f) => ({ ...f, investment_type_id: e.target.value }))
                }
                required
              >
                <option value="" disabled>
                  Seç
                </option>
                {types.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-inv-name">İsim</Label>
              <Input
                id="new-inv-name"
                placeholder="ör. Emeklilik Fonu"
                value={invForm.name}
                onChange={(e) => setInvForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-inv-custody">Saklama (opsiyonel)</Label>
              <Input
                id="new-inv-custody"
                placeholder="ör. İş Yatırım"
                value={invForm.custody_name ?? ""}
                onChange={(e) => setInvForm((f) => ({ ...f, custody_name: e.target.value }))}
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-inv-currency">Para Birimi</Label>
              <select
                id="new-inv-currency"
                className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                value={invForm.currency}
                onChange={(e) =>
                  setInvForm((f) => ({ ...f, currency: e.target.value as Account["currency"] }))
                }
              >
                <option value="TRY">TRY</option>
                <option value="USD">USD</option>
              </select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-inv-symbol">Hisse/Fon Kodu (opsiyonel)</Label>
              <Input
                id="new-inv-symbol"
                placeholder="ör. ATATP, PHE"
                value={invForm.symbol_code ?? ""}
                onChange={(e) => setInvForm((f) => ({ ...f, symbol_code: e.target.value }))}
              />
            </div>
            {invForm.symbol_code && invForm.symbol_code.trim() !== "" && (
              <div className="space-y-2">
                <Label htmlFor="new-inv-market">Piyasa</Label>
                <select
                  id="new-inv-market"
                  className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
                  value={invForm.instrument_market ?? "TR"}
                  onChange={(e) =>
                    setInvForm((f) => ({
                      ...f,
                      instrument_market: e.target.value as InstrumentMarket,
                    }))
                  }
                >
                  <option value="TR">TR (BIST/TEFAS)</option>
                  <option value="US">ABD (NYSE/NASDAQ)</option>
                </select>
              </div>
            )}
            <Button type="submit" disabled={creatingInv}>
              {creatingInv ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Plus className="h-4 w-4" />
              )}
              Ekle
            </Button>
          </form>

          {invLoading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
          ) : investmentsList.length === 0 ? (
            <p className="text-sm text-muted-foreground">Henüz yatırım eklenmedi.</p>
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

                return (
                  <li key={inv.id} className="py-3">
                    <div className="flex flex-wrap items-center gap-3">
                      {editingInvId === inv.id ? (
                        <>
                          <select
                            className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                            value={editInvForm.investment_type_id}
                            onChange={(e) =>
                              setEditInvForm((f) => ({ ...f, investment_type_id: e.target.value }))
                            }
                          >
                            {types.map((t) => (
                              <option key={t.id} value={t.id}>
                                {t.name}
                              </option>
                            ))}
                          </select>
                          <Input
                            className="w-40"
                            value={editInvForm.name}
                            onChange={(e) =>
                              setEditInvForm((f) => ({ ...f, name: e.target.value }))
                            }
                          />
                          <Input
                            className="w-36"
                            placeholder="Saklama"
                            value={editInvForm.custody_name ?? ""}
                            onChange={(e) =>
                              setEditInvForm((f) => ({ ...f, custody_name: e.target.value }))
                            }
                          />
                          <Input
                            className="w-28"
                            placeholder="Hisse/Fon Kodu"
                            value={editInvForm.symbol_code ?? ""}
                            onChange={(e) =>
                              setEditInvForm((f) => ({ ...f, symbol_code: e.target.value }))
                            }
                          />
                          {editInvForm.symbol_code && editInvForm.symbol_code.trim() !== "" && (
                            <select
                              className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                              value={editInvForm.instrument_market ?? "TR"}
                              onChange={(e) =>
                                setEditInvForm((f) => ({
                                  ...f,
                                  instrument_market: e.target.value as InstrumentMarket,
                                }))
                              }
                            >
                              <option value="TR">TR (BIST/TEFAS)</option>
                              <option value="US">ABD (NYSE/NASDAQ)</option>
                            </select>
                          )}
                          <select
                            className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                            value={editInvForm.currency}
                            onChange={(e) =>
                              setEditInvForm((f) => ({
                                ...f,
                                currency: e.target.value as Account["currency"],
                              }))
                            }
                          >
                            <option value="TRY">TRY</option>
                            <option value="USD">USD</option>
                          </select>
                          <div className="ml-auto flex gap-1">
                            <Button
                              size="icon"
                              variant="ghost"
                              onClick={() => onSaveEditInvestment(inv.id)}
                              disabled={savingInvId === inv.id}
                            >
                              {savingInvId === inv.id ? (
                                <Loader2 className="h-4 w-4 animate-spin" />
                              ) : (
                                <Check className="h-4 w-4" />
                              )}
                            </Button>
                            <Button size="icon" variant="ghost" onClick={cancelEditInvestment}>
                              <X className="h-4 w-4" />
                            </Button>
                          </div>
                        </>
                      ) : (
                        <>
                          <span
                            className="h-3 w-3 shrink-0 rounded-full"
                            style={{ backgroundColor: type?.color_hex ?? "#94A3B8" }}
                          />
                          <span className="font-medium">{inv.name}</span>
                          {type && (
                            <span className="text-sm text-muted-foreground">{type.name}</span>
                          )}
                          {inv.custody_name && (
                            <span className="text-xs text-muted-foreground">
                              {inv.custody_name}
                            </span>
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
                          {latestValue != null && (
                            <span
                              className="text-sm font-medium tabular-nums"
                              style={{ color: type?.color_hex ?? undefined }}
                            >
                              {formatMoney(latestValue, valueCurrency)}
                            </span>
                          )}
                          <div className="ml-auto flex gap-1">
                            <Button size="sm" variant="ghost" onClick={() => toggleExpand(inv)}>
                              Değerler
                              {expanded ? (
                                <ChevronUp className="h-4 w-4" />
                              ) : (
                                <ChevronDown className="h-4 w-4" />
                              )}
                            </Button>
                            <Button
                              size="icon"
                              variant="ghost"
                              onClick={() => startEditInvestment(inv)}
                            >
                              <Pencil className="h-4 w-4" />
                            </Button>
                            <Button
                              size="icon"
                              variant="ghost"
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
                        </>
                      )}
                    </div>

                    {expanded && (
                      <div className="mt-3 space-y-3 rounded-md border bg-muted/30 p-3">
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
                                      {unitTxForm.quantity && unitTxForm.unitPrice
                                        ? (parseFloat(unitTxForm.quantity) * parseFloat(unitTxForm.unitPrice)).toLocaleString("tr-TR")
                                        : 0}{" "}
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
                          <p className="text-sm text-muted-foreground">Yükleniyor…</p>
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
                  </li>
                );
              })}
            </ul>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Yatırım Türleri</CardTitle>
          <CardDescription>
            BES, Fon, Hisse, Döviz, Kıymetli Maden gibi türler ve renkleri.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-6">
          <form
            onSubmit={onCreateType}
            className="grid gap-3 sm:grid-cols-[1fr_72px_auto] sm:items-end"
          >
            <div className="space-y-2">
              <Label htmlFor="new-type-name">İsim</Label>
              <Input
                id="new-type-name"
                placeholder="ör. BES"
                value={typeForm.name}
                onChange={(e) => setTypeForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="new-type-color">Renk</Label>
              <input
                id="new-type-color"
                type="color"
                className="h-10 w-full cursor-pointer rounded-md border border-input bg-background p-1"
                value={typeForm.color_hex}
                onChange={(e) => setTypeForm((f) => ({ ...f, color_hex: e.target.value }))}
              />
            </div>
            <Button type="submit" disabled={creatingType}>
              {creatingType ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : (
                <Plus className="h-4 w-4" />
              )}
              Ekle
            </Button>
          </form>

          {typesLoading ? (
            <p className="text-sm text-muted-foreground">Yükleniyor…</p>
          ) : types.length === 0 ? (
            <p className="text-sm text-muted-foreground">Henüz tür eklenmedi.</p>
          ) : (
            <ul className="divide-y">
              {types.map((t) => (
                <li key={t.id} className="flex flex-wrap items-center gap-3 py-3">
                  {editingTypeId === t.id ? (
                    <>
                      <input
                        type="color"
                        className="h-8 w-8 cursor-pointer rounded-full border border-input"
                        value={editTypeForm.color_hex}
                        onChange={(e) =>
                          setEditTypeForm((f) => ({ ...f, color_hex: e.target.value }))
                        }
                      />
                      <Input
                        className="w-40"
                        value={editTypeForm.name}
                        onChange={(e) => setEditTypeForm((f) => ({ ...f, name: e.target.value }))}
                      />
                      <div className="ml-auto flex gap-1">
                        <Button
                          size="icon"
                          variant="ghost"
                          onClick={() => onSaveEditType(t.id)}
                          disabled={savingTypeId === t.id}
                        >
                          {savingTypeId === t.id ? (
                            <Loader2 className="h-4 w-4 animate-spin" />
                          ) : (
                            <Check className="h-4 w-4" />
                          )}
                        </Button>
                        <Button size="icon" variant="ghost" onClick={cancelEditType}>
                          <X className="h-4 w-4" />
                        </Button>
                      </div>
                    </>
                  ) : (
                    <>
                      <span
                        className="h-3 w-3 shrink-0 rounded-full"
                        style={{ backgroundColor: t.color_hex }}
                      />
                      <span className="font-medium">{t.name}</span>
                      <div className="ml-auto">
                        <Button size="icon" variant="ghost" onClick={() => startEditType(t)}>
                          <Pencil className="h-4 w-4" />
                        </Button>
                      </div>
                    </>
                  )}
                </li>
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
      {confirmDialog}
    </div>
  );
}
