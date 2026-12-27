"use client";

import React, { useEffect } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  ShieldCheck,
  Home,
  Trees,
  Hammer,
  CheckCircle2,
  ArrowRight,
  Lock,
} from "lucide-react";
import { useAuth, roleHomePath } from "@/hooks/useAuth";
import { Button } from "@/components/ui/Button";

export default function LandingPage() {
  const { user, loading } = useAuth();
  const router = useRouter();

  useEffect(() => {
    if (!loading && user) {
      router.replace(roleHomePath(user.role));
    }
  }, [loading, user, router]);

  return (
    <div className="min-h-screen bg-[#F8FAFC] text-[#0F172A]">
      <header className="border-b border-[#E2E8F0] bg-white">
        <div className="mx-auto flex h-16 max-w-[1200px] items-center justify-between px-4 sm:px-6">
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-[8px] bg-[#059669] text-white">
              <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
            </div>
            <span className="text-lg font-bold tracking-tight text-[#0F172A]">
              ClusterCare
            </span>
          </div>
          <div className="flex items-center gap-2">
            <Link href="/login">
              <Button variant="secondary" size="sm">
                Masuk
              </Button>
            </Link>
            <Link href="/register">
              <Button size="sm">Daftar Penghuni</Button>
            </Link>
          </div>
        </div>
      </header>

      <main className="mx-auto max-w-[1200px] px-4 py-12 sm:px-6 sm:py-20">
        <div className="grid items-center gap-12 lg:grid-cols-2">
          <div className="space-y-6">
            <span className="inline-flex items-center gap-2 rounded-full bg-[#ECFDF5] px-3 py-1 text-xs font-semibold text-[#059669]">
              <CheckCircle2 className="h-4 w-4" strokeWidth={1.5} />
              Portal Layanan & Izin Renovasi Hunian Cluster
            </span>
            <h1 className="text-3xl font-bold leading-tight tracking-tight text-[#0F172A] sm:text-5xl">
              Kelola Komplain & Izin Renovasi Lebih Transparan.
            </h1>
            <p className="text-base leading-relaxed text-[#475569]">
              Laporkan kebocoran rumah, fasilitas umum lingkungan seperti pohon
              tumbang atau jalan banjir, hingga pengajuan izin renovasi minor dan
              mayor langsung dari ponsel atau desktop. Pantau setiap disposisi
              PIC dan konfirmasi penyelesaian secara dua arah.
            </p>
            <div className="flex flex-wrap gap-3">
              <Link href="/register">
                <Button>
                  Mulai Lapor Sekarang
                  <ArrowRight className="h-4 w-4" strokeWidth={1.5} />
                </Button>
              </Link>
              <Link href="/login">
                <Button variant="secondary">Masuk ke Portal</Button>
              </Link>
            </div>
            <p className="flex items-center gap-2 text-xs text-[#64748B]">
              <Lock className="h-3.5 w-3.5 text-[#059669]" strokeWidth={1.5} />
              Dilindungi Argon2id, Cookie HttpOnly, Anti-CSRF, & kalkulasi tarif
              server-side.
            </p>
          </div>

          <div className="grid gap-4 sm:grid-cols-2">
            {[
              {
                icon: Home,
                title: "Komplain Unit Rumah",
                desc: "Atap bocor, saluran air, dinding retak, dan keluhan teknis di dalam unit.",
              },
              {
                icon: Trees,
                title: "Fasilitas Lingkungan",
                desc: "Pohon tumbang, jalan banjir, lampu jalan padam, dan area publik cluster.",
              },
              {
                icon: Hammer,
                title: "Izin Renovasi Minor & Mayor",
                desc: "Perhitungan biaya & deposit terstandar langsung dari master tarif server.",
              },
              {
                icon: CheckCircle2,
                title: "Verifikasi Dua Arah",
                desc: "Tiket hanya ditutup setelah PIC dan penghuni sama-sama menyatakan beres.",
              },
            ].map((item) => {
              const Icon = item.icon;
              return (
                <div
                  key={item.title}
                  className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-2.5"
                >
                  <div className="flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#ECFDF5] text-[#059669]">
                    <Icon className="h-5 w-5" strokeWidth={1.5} />
                  </div>
                  <h2 className="text-base font-semibold text-[#0F172A]">
                    {item.title}
                  </h2>
                  <p className="text-sm text-[#475569]">{item.desc}</p>
                </div>
              );
            })}
          </div>
        </div>
      </main>
    </div>
  );
}
