"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { Check, Loader2, Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  investmentsApi,
  type InstrumentMarket,
  type Investment,
  type InvestmentInput,
  type InvestmentType,
} from "@/lib/api/investments";
import { useAuth } from "@/lib/auth-context";

const selectClass =
  "flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2";

const emptyForm: InvestmentInput = {
  investment_type_id: "",
  name: "",
  custody_name: "",
  currency: "TRY",
  symbol_code: "",
  instrument_market: "TR",
  note: "",
};

function formFrom(inv: Investment): InvestmentInput {
  return {
    investment_type_id: inv.investment_type_id,
    name: inv.name,
    custody_name: inv.custody_name ?? "",
    currency: inv.currency,
    symbol_code: inv.symbol_code ?? "",
    instrument_market: inv.instrument_market ?? "TR",
    note: inv.note ?? "",
  };
}

/** Yatırım ekleme/düzenleme diyaloğu. `investment` verilirse düzenleme modundadır. */
export function InvestmentFormDialog({
  open,
  onOpenChange,
  types,
  investment,
  onSaved,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  types: InvestmentType[];
  investment: Investment | null;
  onSaved: () => void | Promise<void>;
}) {
  const { accessToken } = useAuth();
  const [form, setForm] = useState<InvestmentInput>(emptyForm);
  const [saving, setSaving] = useState(false);
  const editing = investment != null;

  // Diyalog her açıldığında formu düzenlenen yatırıma ya da boş hale getir.
  useEffect(() => {
    if (open) setForm(investment ? formFrom(investment) : emptyForm);
  }, [open, investment]);

  const hasSymbol = !!form.symbol_code && form.symbol_code.trim() !== "";

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    if (!form.investment_type_id) {
      toast.error("Yatırım türü seç");
      return;
    }
    const payload: InvestmentInput = {
      ...form,
      custody_name: form.custody_name && form.custody_name.trim() !== "" ? form.custody_name : null,
      symbol_code: hasSymbol ? form.symbol_code : null,
      instrument_market: hasSymbol ? form.instrument_market : null,
      note: form.note && form.note.trim() !== "" ? form.note : null,
    };
    setSaving(true);
    try {
      if (editing) {
        await investmentsApi.update(accessToken, investment.id, payload);
        toast.success("Yatırım güncellendi");
      } else {
        await investmentsApi.create(accessToken, payload);
        toast.success("Yatırım eklendi");
      }
      onOpenChange(false);
      await onSaved();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : editing ? "Yatırım güncellenemedi" : "Yatırım eklenemedi");
    } finally {
      setSaving(false);
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{editing ? "Yatırımı Düzenle" : "Yeni Yatırım"}</DialogTitle>
          <DialogDescription>
            Hisse/fon kodu girersen değeri her gün otomatik hesaplanır; girmezsen değeri elle güncellersin.
          </DialogDescription>
        </DialogHeader>
        {types.length === 0 ? (
          <p className="text-sm text-muted-foreground">
            Önce bir yatırım türü eklemelisin:{" "}
            <Link
              href="/ayarlar?tab=kategoriler"
              className="font-medium text-primary underline-offset-4 hover:underline"
            >
              Ayarlar › Kategoriler
            </Link>
          </p>
        ) : (
          <form onSubmit={onSubmit} className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-2">
              <Label htmlFor="inv-type">Tür</Label>
              <select
                id="inv-type"
                className={selectClass}
                value={form.investment_type_id}
                onChange={(e) => setForm((f) => ({ ...f, investment_type_id: e.target.value }))}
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
              <Label htmlFor="inv-name">İsim</Label>
              <Input
                id="inv-name"
                placeholder="ör. Emeklilik Fonu"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                required
              />
            </div>
            <div className="space-y-2">
              <Label htmlFor="inv-symbol">Hisse/Fon Kodu (opsiyonel)</Label>
              <Input
                id="inv-symbol"
                placeholder="ör. ATATP, PHE, AAPL"
                value={form.symbol_code ?? ""}
                onChange={(e) => setForm((f) => ({ ...f, symbol_code: e.target.value }))}
              />
            </div>
            {hasSymbol && (
              <div className="space-y-2">
                <Label htmlFor="inv-market">Piyasa</Label>
                <select
                  id="inv-market"
                  className={selectClass}
                  value={form.instrument_market ?? "TR"}
                  onChange={(e) =>
                    setForm((f) => ({ ...f, instrument_market: e.target.value as InstrumentMarket }))
                  }
                >
                  <option value="TR">TR (BIST/TEFAS)</option>
                  <option value="US">ABD (NYSE/NASDAQ)</option>
                </select>
              </div>
            )}
            <div className="space-y-2">
              <Label htmlFor="inv-currency">Para Birimi</Label>
              <select
                id="inv-currency"
                className={selectClass}
                value={form.currency}
                onChange={(e) => setForm((f) => ({ ...f, currency: e.target.value as InvestmentInput["currency"] }))}
              >
                <option value="TRY">TRY</option>
                <option value="USD">USD</option>
              </select>
            </div>
            <div className="space-y-2">
              <Label htmlFor="inv-custody">Saklama (opsiyonel)</Label>
              <Input
                id="inv-custody"
                placeholder="ör. İş Yatırım"
                value={form.custody_name ?? ""}
                onChange={(e) => setForm((f) => ({ ...f, custody_name: e.target.value }))}
              />
            </div>
            <div className="space-y-2 sm:col-span-2">
              <Label htmlFor="inv-note">Not (opsiyonel)</Label>
              <Input
                id="inv-note"
                value={form.note ?? ""}
                onChange={(e) => setForm((f) => ({ ...f, note: e.target.value }))}
              />
            </div>
            <Button type="submit" disabled={saving} className="sm:col-span-2">
              {saving ? (
                <Loader2 className="h-4 w-4 animate-spin" />
              ) : editing ? (
                <Check className="h-4 w-4" />
              ) : (
                <Plus className="h-4 w-4" />
              )}
              {editing ? "Kaydet" : "Ekle"}
            </Button>
          </form>
        )}
      </DialogContent>
    </Dialog>
  );
}
