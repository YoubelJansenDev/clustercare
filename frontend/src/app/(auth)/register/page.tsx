"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { masterService } from "@/services/masterService";
import { Button } from "@/components/ui/Button";
import { Input, Select } from "@/components/ui/FormFields";
import { registerSchema } from "@/utils/validation";
import type { Cluster } from "@/types";

export default function RegisterPage() {
  const { register } = useAuth();
  const router = useRouter();
  const [clusters, setClusters] = useState<Cluster[]>([]);
  const [form, setForm] = useState({
    full_name: "",
    email: "",
    phone: "",
    password: "",
    cluster_id: "",
    block: "",
    house_number: "",
  });
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    masterService
      .listClusters()
      .then((data) => {
        setClusters(data);
        if (data.length > 0) {
          setForm((prev) => ({ ...prev, cluster_id: data[0].id }));
        }
      })
      .catch(() => setClusters([]));
  }, []);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = registerSchema.safeParse(form);
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Periksa kembali data Anda.");
      return;
    }

    setLoading(true);
    try {
      await register(parsed.data);
      router.replace("/resident");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Pendaftaran gagal.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 py-10">
      <div className="w-full max-w-lg rounded-[12px] border border-[#E2E8F0] bg-white p-6 sm:p-8 space-y-6">
        <div className="space-y-2 text-center">
          <Link href="/" className="inline-flex items-center gap-2">
            <div className="flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#059669] text-white">
              <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
            </div>
            <span className="text-xl font-bold text-[#0F172A]">ClusterCare</span>
          </Link>
          <h1 className="text-xl font-bold text-[#0F172A]">
            Pendaftaran Akun Penghuni
          </h1>
          <p className="text-sm text-[#64748B]">
            Hubungkan akun Anda dengan unit rumah cluster
          </p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            id="full_name"
            label="Nama Lengkap"
            placeholder="Budi Santoso"
            value={form.full_name}
            onChange={(e) => setForm({ ...form, full_name: e.target.value })}
          />
          <div className="grid gap-4 sm:grid-cols-2">
            <Input
              id="email"
              label="Email"
              type="email"
              placeholder="nama@email.com"
              value={form.email}
              onChange={(e) => setForm({ ...form, email: e.target.value })}
            />
            <Input
              id="phone"
              label="No. Telepon / WA"
              placeholder="0812xxxxxxxx"
              value={form.phone}
              onChange={(e) => setForm({ ...form, phone: e.target.value })}
            />
          </div>
          <Select
            id="cluster_id"
            label="Pilih Cluster"
            value={form.cluster_id}
            onChange={(e) => setForm({ ...form, cluster_id: e.target.value })}
          >
            {clusters.length === 0 && (
              <option value="">Memuat daftar cluster...</option>
            )}
            {clusters.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </Select>
          <div className="grid grid-cols-2 gap-4">
            <Input
              id="block"
              label="Blok"
              placeholder="B"
              value={form.block}
              onChange={(e) => setForm({ ...form, block: e.target.value })}
            />
            <Input
              id="house_number"
              label="No. Rumah"
              placeholder="12"
              value={form.house_number}
              onChange={(e) => setForm({ ...form, house_number: e.target.value })}
            />
          </div>
          <Input
            id="password"
            label="Kata Sandi (min. 8 karakter)"
            type="password"
            placeholder="Minimal 8 karakter"
            value={form.password}
            onChange={(e) => setForm({ ...form, password: e.target.value })}
          />
          {error && (
            <div className="rounded-[8px] border border-[#FCA5A5] bg-[#FEE2E2] px-3 py-2 text-xs font-medium text-[#B91C1C]">
              {error}
            </div>
          )}
          <Button type="submit" loading={loading} className="w-full">
            Daftar & Masuk
          </Button>
        </form>

        <p className="text-center text-xs text-[#64748B]">
          Sudah memiliki akun?{" "}
          <Link
            href="/login"
            className="font-semibold text-[#059669] hover:underline"
          >
            Masuk di sini
          </Link>
        </p>
      </div>
    </div>
  );
}
