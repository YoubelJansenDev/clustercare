"use client";

import React from "react";
import { useRouter } from "next/navigation";
import { LogOut, ShieldCheck, Wrench } from "lucide-react";
import { useAuth } from "@/hooks/useAuth";

export function DepartmentShell({
  title,
  children,
}: {
  title: string;
  children: React.ReactNode;
}) {
  const router = useRouter();
  const { user, logout } = useAuth();

  async function handleLogout() {
    await logout();
    router.replace("/login");
  }

  return (
    <div className="min-h-screen bg-[#F8FAFC]">
      <header className="sticky top-0 z-20 border-b border-[#E2E8F0] bg-[#0F172A] text-white">
        <div className="mx-auto flex h-16 max-w-[1400px] items-center justify-between px-4 lg:px-8">
          <div className="flex items-center gap-3">
            <div className="flex h-9 w-9 items-center justify-center rounded-[8px] bg-[#059669] text-white">
              <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
            </div>
            <div>
              <p className="text-sm font-bold leading-none text-white">
                ClusterCare · {user?.department_name || "Departemen Operasional"}
              </p>
              <p className="mt-1 flex items-center gap-1 text-xs text-[#94A3B8]">
                <Wrench className="h-3.5 w-3.5" strokeWidth={1.5} />
                {title}
              </p>
            </div>
          </div>

          <div className="flex items-center gap-3">
            <span className="hidden text-sm text-[#CBD5E1] sm:inline">
              {user?.full_name}
            </span>
            <button
              type="button"
              onClick={handleLogout}
              className="inline-flex items-center gap-1.5 rounded-[8px] border border-white/20 bg-white/5 px-3 py-2 text-xs font-medium text-white hover:bg-white/10 cursor-pointer"
            >
              <LogOut className="h-4 w-4" strokeWidth={1.5} />
              Keluar
            </button>
          </div>
        </div>
      </header>
      <main className="mx-auto max-w-[1400px] p-4 lg:p-8">{children}</main>
    </div>
  );
}
