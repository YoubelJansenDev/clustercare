"use client";

import React from "react";
import { useRouter } from "next/navigation";
import { Home, Mail, Phone, LogOut } from "lucide-react";
import { ResidentShell } from "@/components/layout/ResidentShell";
import { Button } from "@/components/ui/Button";
import { useAuth } from "@/hooks/useAuth";

export default function ResidentProfilePage() {
  const { user, logout } = useAuth();
  const router = useRouter();

  async function handleLogout() {
    await logout();
    router.replace("/login");
  }

  return (
    <ResidentShell title="Profil & Unit Rumah">
      <div className="mx-auto max-w-xl space-y-4">
        <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-6 space-y-4">
          <div className="flex items-center gap-3">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-[#ECFDF5] text-lg font-bold text-[#059669]">
              {(user?.full_name || "W").charAt(0).toUpperCase()}
            </div>
            <div>
              <h2 className="text-base font-bold text-[#0F172A]">
                {user?.full_name}
              </h2>
              <p className="text-xs text-[#64748B]">Akun Penghuni Cluster</p>
            </div>
          </div>

          <div className="space-y-3 border-t border-[#E2E8F0] pt-4 text-sm">
            <div className="flex items-center gap-3 text-[#475569]">
              <Mail className="h-4 w-4 text-[#059669]" strokeWidth={1.5} />
              <span>{user?.email}</span>
            </div>
            <div className="flex items-center gap-3 text-[#475569]">
              <Phone className="h-4 w-4 text-[#059669]" strokeWidth={1.5} />
              <span>{user?.phone || "-"}</span>
            </div>
            <div className="flex items-center gap-3 text-[#475569]">
              <Home className="h-4 w-4 text-[#059669]" strokeWidth={1.5} />
              <span>
                {user?.unit
                  ? `${user.unit.cluster_name} · Blok ${user.unit.block}-${user.unit.house_number}`
                  : "Unit belum terhubung"}
              </span>
            </div>
          </div>

          <div className="border-t border-[#E2E8F0] pt-4">
            <Button variant="secondary" onClick={handleLogout} className="w-full">
              <LogOut className="h-4 w-4" strokeWidth={1.5} />
              Keluar dari Akun
            </Button>
          </div>
        </div>
      </div>
    </ResidentShell>
  );
}
