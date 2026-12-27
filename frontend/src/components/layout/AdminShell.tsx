"use client";

import React from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  ClipboardList,
  Tags,
  LogOut,
  ShieldCheck,
} from "lucide-react";
import { useAuth } from "@/hooks/useAuth";

const adminNav = [
  { href: "/admin", label: "Antrean Tiket & Disposisi", icon: ClipboardList },
  { href: "/admin/fee-catalog", label: "Master Tarif Renovasi", icon: Tags },
];

export function AdminShell({
  title,
  action,
  children,
}: {
  title: string;
  action?: React.ReactNode;
  children: React.ReactNode;
}) {
  const pathname = usePathname();
  const router = useRouter();
  const { user, logout } = useAuth();

  async function handleLogout() {
    await logout();
    router.replace("/login");
  }

  return (
    <div className="min-h-screen bg-[#F8FAFC] lg:flex">
      {/* Deep Slate Admin Sidebar — matches tampilan/admin-pic-desktop-ui.jpg */}
      <aside className="hidden lg:flex lg:w-[260px] lg:flex-col lg:fixed lg:inset-y-0 bg-[#0F172A] text-white">
        <div className="flex h-16 items-center gap-2.5 border-b border-white/10 px-5">
          <div className="flex h-9 w-9 items-center justify-center rounded-[8px] bg-[#059669] text-white">
            <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
          </div>
          <div>
            <p className="text-base font-bold leading-none text-white">
              ClusterCare
            </p>
            <span className="mt-1 inline-block rounded bg-[#059669] px-1.5 py-0.5 text-[10px] font-semibold tracking-wider text-white">
              ADMIN PIC
            </span>
          </div>
        </div>

        <nav className="flex-1 space-y-1 p-3">
          {adminNav.map((item) => {
            const active =
              item.href === "/admin"
                ? pathname === "/admin"
                : pathname.startsWith(item.href);
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-3 rounded-[8px] px-3 py-2.5 text-sm font-medium transition-colors ${
                  active
                    ? "bg-[#059669] text-white"
                    : "text-[#CBD5E1] hover:bg-white/10 hover:text-white"
                }`}
              >
                <Icon className="h-5 w-5" strokeWidth={1.5} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>

        <div className="border-t border-white/10 p-4 space-y-3">
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-[#059669] text-sm font-semibold text-white">
              {(user?.full_name || "P").charAt(0).toUpperCase()}
            </div>
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-white">
                {user?.full_name || "Admin PIC"}
              </p>
              <p className="truncate text-xs text-[#94A3B8]">Estate PIC</p>
            </div>
          </div>
          <button
            type="button"
            onClick={handleLogout}
            className="flex w-full items-center justify-center gap-2 rounded-[8px] border border-white/15 bg-white/5 px-3 py-2 text-xs font-medium text-[#E2E8F0] hover:bg-white/10 cursor-pointer"
          >
            <LogOut className="h-4 w-4" strokeWidth={1.5} />
            Keluar
          </button>
        </div>
      </aside>

      <div className="flex-1 lg:pl-[260px]">
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-[#E2E8F0] bg-white px-4 lg:px-8">
          <h1 className="truncate text-lg font-bold text-[#0F172A] lg:text-xl">
            {title}
          </h1>
          <div className="flex items-center gap-2">{action}</div>
        </header>
        <main className="p-4 lg:p-6">{children}</main>
      </div>
    </div>
  );
}
