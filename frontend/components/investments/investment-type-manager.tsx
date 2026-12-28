"use client";

import { useEffect, useState } from "react";
import { Check, Loader2, Pencil, Plus, X } from "lucide-react";
import { toast } from "sonner";
import { Badge } from "@/components/ui/badge";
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
  type InvestmentType,
  type InvestmentTypeInput,
  type PricingClass,
} from "@/lib/api/investments";
import { useAuth } from "@/lib/auth-context";
import { ListSkeleton } from "@/components/ui/skeletons";

const emptyTypeForm: InvestmentTypeInput = { name: "", color_hex: "#3B82F6", pricing_class: "" };

const pricingLabels: Record<PricingClass, string> = {
  hisse: "Hisse",
  fon: "Fon",
  doviz: "Döviz",
  altin: "Altın",
};

function PricingSelect({
  id,
  className,
  value,
  onChange,
}: {
  id?: string;
  className: string;
  value: InvestmentTypeInput["pricing_class"];
  onChange: (value: PricingClass | "") => void;
}) {
  return (
    <select
      id={id}
      aria-label={id ? undefined : "Fiyatlama"}
      className={`h-10 rounded-md border border-input bg-background px-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 ${className}`}
      value={value ?? ""}
      onChange={(e) => onChange(e.target.value as PricingClass | "")}
    >
      <option value="">Elle</option>
      {Object.entries(pricingLabels).map(([key, label]) => (
        <option key={key} value={key}>
          {label}
        </option>
      ))}
    </select>
  );
}

/** Yatırım türleri (BES, Fon, Hisse, ...) — bir kez kurulan ayar, Ayarlar > Kategoriler'de durur. */
export function InvestmentTypeManager() {
  const { accessToken } = useAuth();
  const [types, setTypes] = useState<InvestmentType[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [form, setForm] = useState<InvestmentTypeInput>(emptyTypeForm);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<InvestmentTypeInput>(emptyTypeForm);
  const [savingId, setSavingId] = useState<string | null>(null);

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function load() {
    if (!accessToken) return;
    try {
      const res = await investmentTypesApi.list(accessToken);
      setTypes(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Yatırım türleri yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setCreating(true);
    try {
      await investmentTypesApi.create(accessToken, form);
      toast.success("Yatırım türü eklendi");
      setForm(emptyTypeForm);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Tür eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  function startEdit(t: InvestmentType) {
    setEditingId(t.id);
    setEditForm({ name: t.name, color_hex: t.color_hex, pricing_class: t.pricing_class ?? "" });
  }

  function cancelEdit() {
    setEditingId(null);
    setEditForm(emptyTypeForm);
  }

  async function onSaveEdit(id: string) {
    if (!accessToken) return;
    setSavingId(id);
    try {
      await investmentTypesApi.update(accessToken, id, editForm);
      toast.success("Tür güncellendi");
      cancelEdit();
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Tür güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Yatırım Türleri</CardTitle>
        <CardDescription>
          BES, Fon, Hisse, Döviz, Kıymetli Maden gibi türler ve renkleri. Portföydeki dağılım bu türlere göre gösterilir.
          Fiyatlama seçilen türlerdeki kodlu yatırımların değeri otomatik hesaplanır; &quot;Elle&quot; seçilirse değeri sen girersin.
        </CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form onSubmit={onCreate} className="grid gap-3 sm:grid-cols-[1fr_130px_72px_auto] sm:items-end">
          <div className="space-y-2">
            <Label htmlFor="new-type-name">İsim</Label>
            <Input
              id="new-type-name"
              placeholder="ör. BES"
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-type-pricing">Fiyatlama</Label>
            <PricingSelect
              id="new-type-pricing"
              className="w-full"
              value={form.pricing_class}
              onChange={(pricing_class) => setForm((f) => ({ ...f, pricing_class }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-type-color">Renk</Label>
            <input
              id="new-type-color"
              type="color"
              className="h-10 w-full cursor-pointer rounded-md border border-input bg-background p-1"
              value={form.color_hex}
              onChange={(e) => setForm((f) => ({ ...f, color_hex: e.target.value }))}
            />
          </div>
          <Button type="submit" disabled={creating}>
            {creating ? <Loader2 className="h-4 w-4 animate-spin" /> : <Plus className="h-4 w-4" />}
            Ekle
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={3} trailing={false} />
        ) : types.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz tür eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {types.map((t) => (
              <li key={t.id} className="flex flex-wrap items-center gap-3 py-3">
                {editingId === t.id ? (
                  <>
                    <input
                      type="color"
                      aria-label="Renk"
                      className="h-8 w-8 cursor-pointer rounded-full border border-input"
                      value={editForm.color_hex}
                      onChange={(e) => setEditForm((f) => ({ ...f, color_hex: e.target.value }))}
                    />
                    <Input
                      className="w-40"
                      aria-label="İsim"
                      value={editForm.name}
                      onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                    />
                    <PricingSelect
                      className="w-28"
                      value={editForm.pricing_class}
                      onChange={(pricing_class) => setEditForm((f) => ({ ...f, pricing_class }))}
                    />
                    <div className="ml-auto flex gap-1">
                      <Button
                        size="icon"
                        variant="ghost"
                        aria-label="Kaydet"
                        onClick={() => onSaveEdit(t.id)}
                        disabled={savingId === t.id}
                      >
                        {savingId === t.id ? <Loader2 className="h-4 w-4 animate-spin" /> : <Check className="h-4 w-4" />}
                      </Button>
                      <Button size="icon" variant="ghost" aria-label="Vazgeç" onClick={cancelEdit}>
                        <X className="h-4 w-4" />
                      </Button>
                    </div>
                  </>
                ) : (
                  <>
                    <span className="h-3 w-3 shrink-0 rounded-full" style={{ backgroundColor: t.color_hex }} />
                    <span className="font-medium">{t.name}</span>
                    <Badge variant="secondary">{t.pricing_class ? pricingLabels[t.pricing_class] : "Elle"}</Badge>
                    <div className="ml-auto">
                      <Button size="icon" variant="ghost" aria-label="Düzenle" onClick={() => startEdit(t)}>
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
  );
}
