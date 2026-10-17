"use client";

import { useEffect, useState } from "react";
import { Loader2, Pencil, Trash2, X, Check, Plus } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { categoriesApi, type Category, type CategoryInput } from "@/lib/api/categories";
import { useAuth } from "@/lib/auth-context";
import { useConfirm } from "@/hooks/use-confirm";
import { ListSkeleton } from "@/components/ui/skeletons";

const typeLabels: Record<Category["type"], string> = {
  income: "Gelir",
  expense: "Gider",
  transfer: "Transfer",
};

const emptyForm: CategoryInput = {
  name: "",
  type: "expense",
  color_hex: "#94A3B8",
  icon: "",
};

export function CategoryManager() {
  const { accessToken } = useAuth();
  const { confirm, confirmDialog } = useConfirm();
  const [categories, setCategories] = useState<Category[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [form, setForm] = useState<CategoryInput>(emptyForm);

  const [editingId, setEditingId] = useState<string | null>(null);
  const [editForm, setEditForm] = useState<CategoryInput>(emptyForm);
  const [savingId, setSavingId] = useState<string | null>(null);
  const [deletingId, setDeletingId] = useState<string | null>(null);

  useEffect(() => {
    if (!accessToken) return;
    loadCategories();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [accessToken]);

  async function loadCategories() {
    if (!accessToken) return;
    setLoading(true);
    try {
      const res = await categoriesApi.list(accessToken);
      setCategories(res?.data ?? []);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kategoriler yüklenemedi");
    } finally {
      setLoading(false);
    }
  }

  async function onCreate(e: React.FormEvent) {
    e.preventDefault();
    if (!accessToken) return;
    setCreating(true);
    try {
      await categoriesApi.create(accessToken, form);
      toast.success("Kategori eklendi");
      setForm(emptyForm);
      await loadCategories();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kategori eklenemedi");
    } finally {
      setCreating(false);
    }
  }

  function startEdit(c: Category) {
    setEditingId(c.id);
    setEditForm({ name: c.name, type: c.type, color_hex: c.color_hex, icon: c.icon ?? "" });
  }

  function cancelEdit() {
    setEditingId(null);
    setEditForm(emptyForm);
  }

  async function onSaveEdit(id: string) {
    if (!accessToken) return;
    setSavingId(id);
    try {
      await categoriesApi.update(accessToken, id, editForm);
      toast.success("Kategori güncellendi");
      cancelEdit();
      await loadCategories();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kategori güncellenemedi");
    } finally {
      setSavingId(null);
    }
  }

  async function onDelete(id: string) {
    if (!accessToken) return;
    if (!(await confirm("Bu kategoriyi silmek istediğine emin misin?"))) return;
    setDeletingId(id);
    try {
      await categoriesApi.remove(accessToken, id);
      toast.success("Kategori silindi");
      await loadCategories();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : "Kategori silinemedi");
    } finally {
      setDeletingId(null);
    }
  }

  return (
    <>
    <Card>
      <CardHeader>
        <CardTitle>Kategoriler</CardTitle>
        <CardDescription>Gelir ve gider kategorilerini yönet.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-6">
        <form
          onSubmit={onCreate}
          className="grid gap-3 sm:grid-cols-[1fr_140px_72px_1fr_auto] sm:items-end"
        >
          <div className="space-y-2">
            <Label htmlFor="new-cat-name">İsim</Label>
            <Input
              id="new-cat-name"
              placeholder="ör. Market"
              value={form.name}
              onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
              required
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-cat-type">Tip</Label>
            <select
              id="new-cat-type"
              className="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
              value={form.type}
              onChange={(e) =>
                setForm((f) => ({ ...f, type: e.target.value as Category["type"] }))
              }
            >
              <option value="expense">Gider</option>
              <option value="income">Gelir</option>
              <option value="transfer">Transfer</option>
            </select>
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-cat-color">Renk</Label>
            <input
              id="new-cat-color"
              type="color"
              className="h-10 w-full cursor-pointer rounded-md border border-input bg-background p-1"
              value={form.color_hex || "#94A3B8"}
              onChange={(e) => setForm((f) => ({ ...f, color_hex: e.target.value }))}
            />
          </div>
          <div className="space-y-2">
            <Label htmlFor="new-cat-icon">İkon (opsiyonel)</Label>
            <Input
              id="new-cat-icon"
              placeholder="ör. 🛒"
              value={form.icon ?? ""}
              onChange={(e) => setForm((f) => ({ ...f, icon: e.target.value }))}
            />
          </div>
          <Button type="submit" disabled={creating}>
            {creating ? (
              <Loader2 className="h-4 w-4 animate-spin" />
            ) : (
              <Plus className="h-4 w-4" />
            )}
            Ekle
          </Button>
        </form>

        {loading ? (
          <ListSkeleton rows={4} />
        ) : categories.length === 0 ? (
          <p className="text-sm text-muted-foreground">Henüz kategori eklenmedi.</p>
        ) : (
          <ul className="divide-y">
            {categories.map((c) => (
              <li key={c.id} className="flex flex-wrap items-center gap-3 py-3">
                {editingId === c.id ? (
                  <>
                    <input
                      type="color"
                      className="h-8 w-8 cursor-pointer rounded-full border border-input"
                      value={editForm.color_hex || "#94A3B8"}
                      onChange={(e) =>
                        setEditForm((f) => ({ ...f, color_hex: e.target.value }))
                      }
                    />
                    <Input
                      className="w-40"
                      value={editForm.name}
                      onChange={(e) => setEditForm((f) => ({ ...f, name: e.target.value }))}
                    />
                    <select
                      className="h-10 rounded-md border border-input bg-background px-2 text-sm"
                      value={editForm.type}
                      onChange={(e) =>
                        setEditForm((f) => ({ ...f, type: e.target.value as Category["type"] }))
                      }
                    >
                      <option value="expense">Gider</option>
                      <option value="income">Gelir</option>
                      <option value="transfer">Transfer</option>
                    </select>
                    <Input
                      className="w-24"
                      placeholder="ikon"
                      value={editForm.icon ?? ""}
                      onChange={(e) => setEditForm((f) => ({ ...f, icon: e.target.value }))}
                    />
                    <div className="ml-auto flex gap-1">
                      <Button
                        size="icon"
                        variant="ghost"
                        onClick={() => onSaveEdit(c.id)}
                        disabled={savingId === c.id}
                      >
                        {savingId === c.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Check className="h-4 w-4" />
                        )}
                      </Button>
                      <Button size="icon" variant="ghost" onClick={cancelEdit}>
                        <X className="h-4 w-4" />
                      </Button>
                    </div>
                  </>
                ) : (
                  <>
                    <span
                      className="h-3 w-3 shrink-0 rounded-full"
                      style={{ backgroundColor: c.color_hex }}
                    />
                    <span className="font-medium">
                      {c.icon ? `${c.icon} ` : ""}
                      {c.name}
                    </span>
                    <Badge
                      variant={
                        c.type === "income"
                          ? "default"
                          : c.type === "transfer"
                            ? "outline"
                            : "secondary"
                      }
                    >
                      {typeLabels[c.type]}
                    </Badge>
                    <div className="ml-auto flex gap-1">
                      <Button size="icon" variant="ghost" onClick={() => startEdit(c)}>
                        <Pencil className="h-4 w-4" />
                      </Button>
                      <Button
                        size="icon"
                        variant="ghost"
                        onClick={() => onDelete(c.id)}
                        disabled={deletingId === c.id}
                      >
                        {deletingId === c.id ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4 text-destructive" />
                        )}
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
    </>
  );
}
