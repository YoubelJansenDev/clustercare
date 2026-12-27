"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Plus } from "lucide-react";
import { AdminShell } from "@/components/layout/AdminShell";
import { Button } from "@/components/ui/Button";
import { Input, Select, Textarea } from "@/components/ui/FormFields";
import { TableSkeleton } from "@/components/ui/Skeleton";
import { ErrorState } from "@/components/ui/States";
import { renovationService } from "@/services/renovationService";
import { COMPLEXITY_LABELS, formatRupiah } from "@/utils/format";
import { feeCatalogSchema } from "@/utils/validation";
import type {
  ComplexityLevel,
  RenovationFeeCatalog,
  RenovationType,
} from "@/types";

export default function AdminFeeCatalogPage() {
  const [items, setItems] = useState<RenovationFeeCatalog[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [form, setForm] = useState({
    renovation_type: "MINOR" as RenovationType,
    complexity_level: "MEDIUM" as ComplexityLevel,
    item_name: "",
    description: "",
    unit_price_idr: 500000,
    is_deposit: false,
  });
  const [saving, setSaving] = useState(false);
  const [formMsg, setFormMsg] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      setItems(await renovationService.listFeeCatalogAdmin());
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat master tarif.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault();
    setFormMsg(null);
    const parsed = feeCatalogSchema.safeParse({
      ...form,
      unit_price_idr: Number(form.unit_price_idr),
    });
    if (!parsed.success) {
      setFormMsg(parsed.error.issues[0]?.message || "Input tarif tidak valid.");
      return;
    }
    setSaving(true);
    try {
      await renovationService.createFeeCatalog(parsed.data);
      setForm((p) => ({ ...p, item_name: "", description: "" }));
      await load();
    } catch (err) {
      setFormMsg(err instanceof Error ? err.message : "Gagal menyimpan tarif.");
    } finally {
      setSaving(false);
    }
  }

  async function toggleActive(item: RenovationFeeCatalog) {
    await renovationService.updateFeeCatalog(item.id, {
      is_active: !item.is_active,
    });
    await load();
  }

  return (
    <AdminShell title="Master Tarif Izin Renovasi (Minor & Mayor)">
      <div className="grid gap-6 lg:grid-cols-12">
        <div className="lg:col-span-4">
          <form
            onSubmit={handleCreate}
            className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-4"
          >
            <h2 className="text-sm font-bold text-[#0F172A]">
              Tambah Komponen Tarif Baru
            </h2>
            <p className="text-xs text-[#64748B]">
              Nominal ini menjadi satu-satunya sumber kebenaran saat server
              menghitung tagihan renovasi penghuni.
            </p>
            <Select
              id="reno_type"
              label="Jenis Renovasi"
              value={form.renovation_type}
              onChange={(e) =>
                setForm({ ...form, renovation_type: e.target.value as RenovationType })
              }
            >
              <option value="MINOR">Renovasi Minor</option>
              <option value="MAJOR">Renovasi Mayor</option>
            </Select>
            <Select
              id="complexity"
              label="Tingkat Kompleksitas"
              value={form.complexity_level}
              onChange={(e) =>
                setForm({
                  ...form,
                  complexity_level: e.target.value as ComplexityLevel,
                })
              }
            >
              <option value="LOW">Ringan</option>
              <option value="MEDIUM">Sedang</option>
              <option value="HIGH">Tinggi</option>
              <option value="STRUCTURAL">Struktural</option>
            </Select>
            <Input
              id="item_name"
              label="Nama Komponen Tarif"
              placeholder="Contoh: Izin Kanopi Carport"
              value={form.item_name}
              onChange={(e) => setForm({ ...form, item_name: e.target.value })}
            />
            <Input
              id="unit_price"
              label="Nominal (Rupiah)"
              type="number"
              min={0}
              value={form.unit_price_idr}
              onChange={(e) =>
                setForm({ ...form, unit_price_idr: Number(e.target.value) })
              }
            />
            <Textarea
              id="desc"
              label="Keterangan"
              placeholder="Deskripsi ruang lingkup tarif..."
              value={form.description}
              onChange={(e) => setForm({ ...form, description: e.target.value })}
            />
            <label className="flex items-center gap-2 text-xs font-medium text-[#0F172A] cursor-pointer">
              <input
                type="checkbox"
                checked={form.is_deposit}
                onChange={(e) => setForm({ ...form, is_deposit: e.target.checked })}
                className="accent-[#059669]"
              />
              Komponen ini adalah Deposit Jaminan (dapat dikembalikan)
            </label>
            {formMsg && <p className="text-xs text-[#DC2626]">{formMsg}</p>}
            <Button type="submit" loading={saving} className="w-full">
              <Plus className="h-4 w-4" strokeWidth={1.5} />
              Simpan Tarif
            </Button>
          </form>
        </div>

        <div className="lg:col-span-8">
          <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4">
            {error ? (
              <ErrorState message={error} onRetry={load} />
            ) : loading ? (
              <TableSkeleton rows={6} />
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-left text-xs">
                  <thead className="border-b border-[#E2E8F0] bg-[#F8FAFC] text-[11px] uppercase tracking-wider text-[#64748B]">
                    <tr>
                      <th className="px-3 py-3">Komponen Tarif</th>
                      <th className="px-3 py-3">Jenis</th>
                      <th className="px-3 py-3">Kompleksitas</th>
                      <th className="px-3 py-3 text-right">Harga Resmi</th>
                      <th className="px-3 py-3">Status</th>
                      <th className="px-3 py-3 text-right">Aksi</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[#E2E8F0]">
                    {items.map((item) => (
                      <tr key={item.id}>
                        <td className="px-3 py-3.5">
                          <p className="font-semibold text-[#0F172A]">
                            {item.item_name}
                          </p>
                          <p className="text-[11px] text-[#64748B]">
                            {item.is_deposit ? "Deposit Jaminan" : "Biaya Izin"}
                          </p>
                        </td>
                        <td className="px-3 py-3.5">{item.renovation_type}</td>
                        <td className="px-3 py-3.5">
                          {COMPLEXITY_LABELS[item.complexity_level]}
                        </td>
                        <td className="px-3 py-3.5 text-right font-mono font-semibold text-[#0F172A]">
                          {formatRupiah(item.unit_price_idr)}
                        </td>
                        <td className="px-3 py-3.5">
                          <span
                            className={`inline-flex rounded-full px-2 py-0.5 text-[11px] font-medium ${
                              item.is_active
                                ? "bg-[#DCFCE7] text-[#15803D]"
                                : "bg-[#F1F5F9] text-[#64748B]"
                            }`}
                          >
                            {item.is_active ? "Aktif" : "Nonaktif"}
                          </span>
                        </td>
                        <td className="px-3 py-3.5 text-right">
                          <Button
                            variant="secondary"
                            size="sm"
                            onClick={() => toggleActive(item)}
                          >
                            {item.is_active ? "Nonaktifkan" : "Aktifkan"}
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </div>
        </div>
      </div>
    </AdminShell>
  );
}
