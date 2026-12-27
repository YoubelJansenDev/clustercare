"use client";

import React, { Suspense, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import Link from "next/link";
import { ArrowLeft, Home, Trees, Hammer, HardHat, Upload } from "lucide-react";
import { ResidentShell } from "@/components/layout/ResidentShell";
import { Button } from "@/components/ui/Button";
import { Input, Textarea } from "@/components/ui/FormFields";
import { ticketService } from "@/services/ticketService";
import { createTicketSchema } from "@/utils/validation";
import type { TicketCategory } from "@/types";

const CATEGORIES: Array<{
  key: TicketCategory;
  title: string;
  desc: string;
  icon: typeof Home;
}> = [
  {
    key: "UNIT_COMPLAINT",
    title: "Komplain Unit Rumah",
    desc: "Bocor, retak, listrik, atau saluran dalam unit",
    icon: Home,
  },
  {
    key: "PUBLIC_FACILITY",
    title: "Fasilitas Lingkungan",
    desc: "Pohon tumbang, jalan banjir, lampu jalan, drainase",
    icon: Trees,
  },
  {
    key: "MINOR_RENOVATION",
    title: "Izin Renovasi Minor",
    desc: "Kanopi, pagar, pengecatan fasad, perbaikan ringan",
    icon: Hammer,
  },
  {
    key: "MAJOR_RENOVATION",
    title: "Izin Renovasi Mayor",
    desc: "Tambah lantai, ubah struktur, perluasan bangunan",
    icon: HardHat,
  },
];

function CreateTicketForm() {
  const router = useRouter();
  const params = useSearchParams();
  const initialCat = (params.get("category") as TicketCategory) || "UNIT_COMPLAINT";

  const [category, setCategory] = useState<TicketCategory>(
    CATEGORIES.some((c) => c.key === initialCat) ? initialCat : "UNIT_COMPLAINT"
  );
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [locationDetail, setLocationDetail] = useState("");
  const [files, setFiles] = useState<File[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  const isRenovation =
    category === "MINOR_RENOVATION" || category === "MAJOR_RENOVATION";

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = createTicketSchema.safeParse({
      category,
      title,
      description,
      location_detail: locationDetail,
    });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Periksa kembali formulir Anda.");
      return;
    }

    setLoading(true);
    try {
      const created = await ticketService.create(parsed.data);
      const attType = isRenovation ? "RENOVATION_PLAN" : "COMPLAINT_PHOTO";
      for (const file of files.slice(0, 5)) {
        await ticketService.uploadAttachment(created.id, file, attType);
      }
      router.replace(`/resident/tickets/${created.id}`);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal membuat tiket.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-2xl space-y-5">
      <Link
        href="/resident"
        className="inline-flex items-center gap-1.5 text-sm font-medium text-[#475569] hover:text-[#0F172A]"
      >
        <ArrowLeft className="h-4 w-4" strokeWidth={1.5} />
        Kembali ke Daftar Tiket
      </Link>

      <form
        onSubmit={handleSubmit}
        className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 sm:p-6 space-y-5"
      >
        <div className="space-y-2">
          <p className="text-sm font-semibold text-[#0F172A]">Pilih Kategori</p>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            {CATEGORIES.map((c) => {
              const Icon = c.icon;
              const selected = category === c.key;
              return (
                <button
                  key={c.key}
                  type="button"
                  onClick={() => setCategory(c.key)}
                  className={`flex items-start gap-3 rounded-[12px] border p-3.5 text-left transition-colors cursor-pointer ${
                    selected
                      ? "border-[#059669] bg-[#ECFDF5]"
                      : "border-[#E2E8F0] bg-white hover:border-[#CBD5E1]"
                  }`}
                >
                  <div
                    className={`flex h-9 w-9 shrink-0 items-center justify-center rounded-[8px] ${
                      selected
                        ? "bg-[#059669] text-white"
                        : "bg-[#F1F5F9] text-[#475569]"
                    }`}
                  >
                    <Icon className="h-4 w-4" strokeWidth={1.5} />
                  </div>
                  <div>
                    <p className="text-sm font-semibold text-[#0F172A]">{c.title}</p>
                    <p className="text-xs text-[#64748B]">{c.desc}</p>
                  </div>
                </button>
              );
            })}
          </div>
        </div>

        {isRenovation && (
          <div className="rounded-[8px] border border-[#FCD34D] bg-[#FEF3C7] px-3.5 py-2.5 text-xs text-[#B45309]">
            Untuk izin renovasi minor/mayor, PIC akan meninjau kompleksitas
            pekerjaan Anda dan menerbitkan tagihan resmi berdasarkan master tarif
            server sebelum pekerjaan diteruskan ke departemen.
          </div>
        )}

        <Input
          id="title"
          label="Judul Laporan / Pengajuan"
          placeholder={
            isRenovation
              ? "Contoh: Pemasangan Kanopi Carport Depan"
              : "Contoh: Atap Ruang Tamu Bocor"
          }
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />

        <Input
          id="location_detail"
          label="Detail Lokasi (opsional)"
          placeholder="Contoh: Area ruang tamu sisi timur / Dekat gerbang utara"
          value={locationDetail}
          onChange={(e) => setLocationDetail(e.target.value)}
        />

        <Textarea
          id="description"
          label="Deskripsi Lengkap"
          placeholder="Jelaskan kronologi, kondisi saat ini, atau rencana renovasi secara jelas..."
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />

        <div className="space-y-1.5">
          <label
            htmlFor="attachments"
            className="block text-sm font-medium text-[#0F172A]"
          >
            {isRenovation
              ? "Lampiran Denah / Foto Area (JPEG/PNG/WebP/PDF, maks 10 MB/file)"
              : "Foto Bukti Laporan (JPEG/PNG/WebP, maks 5 MB/file)"}
          </label>
          <div className="rounded-[8px] border border-dashed border-[#CBD5E1] bg-[#F8FAFC] p-4">
            <label
              htmlFor="attachments"
              className="flex cursor-pointer flex-col items-center gap-1.5 text-center"
            >
              <Upload className="h-5 w-5 text-[#059669]" strokeWidth={1.5} />
              <span className="text-xs font-medium text-[#0F172A]">
                Pilih hingga 5 file lampiran
              </span>
              <span className="text-[11px] text-[#64748B]">
                File diverifikasi secara biner (magic bytes) di server
              </span>
            </label>
            <input
              id="attachments"
              type="file"
              multiple
              accept={
                isRenovation
                  ? "image/jpeg,image/png,image/webp,application/pdf"
                  : "image/jpeg,image/png,image/webp"
              }
              onChange={(e) => setFiles(Array.from(e.target.files || []).slice(0, 5))}
              className="sr-only"
            />
            {files.length > 0 && (
              <ul className="mt-3 space-y-1 text-xs text-[#475569]">
                {files.map((f, idx) => (
                  <li key={idx}>• {f.name}</li>
                ))}
              </ul>
            )}
          </div>
        </div>

        {error && (
          <div className="rounded-[8px] border border-[#FCA5A5] bg-[#FEE2E2] px-3 py-2 text-xs font-medium text-[#B91C1C]">
            {error}
          </div>
        )}

        <Button type="submit" loading={loading} className="w-full">
          Kirim Tiket Laporan
        </Button>
      </form>
    </div>
  );
}

export default function NewTicketPage() {
  return (
    <ResidentShell title="Buat Tiket Baru">
      <Suspense fallback={<p className="text-sm text-[#64748B]">Memuat formulir...</p>}>
        <CreateTicketForm />
      </Suspense>
    </ResidentShell>
  );
}
