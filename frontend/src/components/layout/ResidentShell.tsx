"use client";

import React from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import {
  Home,
  Ticket,
  Receipt,
  UserCircle,
  Plus,
  LogOut,
  ShieldCheck,
} from "lucide-react";
import { useAuth } from "@/hooks/useAuth";

const navItems = [
  { href: "/resident", label: "Beranda & Tiket", icon: Home, short: "Beranda" },
  {
    href: "/resident/tickets/new",
    label: "Buat Tiket Baru",
    icon: Plus,
    short: "Lapor",
  },
  {
    href: "/resident/invoices",
    label: "Izin & Tagihan",
    icon: Receipt,
    short: "Tagihan",
  },
  {
    href: "/resident/profile",
    label: "Profil Unit",
    icon: UserCircle,
    short: "Profil",
  },
];

export function ResidentShell({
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
      {/* Desktop Left Sidebar — matches tampilan/user-desktop-ui.jpg */}
      <aside className="hidden lg:flex lg:w-[240px] lg:flex-col lg:fixed lg:inset-y-0 lg:border-r lg:border-[#E2E8F0] lg:bg-white">
        <div className="flex h-16 items-center gap-2.5 border-b border-[#E2E8F0] px-5">
          <div className="flex h-9 w-9 items-center justify-center rounded-[8px] bg-[#059669] text-white">
            <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
          </div>
          <div>
            <p className="text-base font-bold leading-none text-[#0F172A]">
              ClusterCare
            </p>
            <p className="mt-1 text-xs text-[#64748B]">Portal Penghuni</p>
          </div>
        </div>

        <nav className="flex-1 space-y-1 p-3">
          {navItems.map((item) => {
            const active =
              item.href === "/resident"
                ? pathname === "/resident" ||
                  (pathname.startsWith("/resident/tickets/") &&
                    pathname !== "/resident/tickets/new")
                : pathname.startsWith(item.href);
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-3 rounded-[8px] px-3 py-2.5 text-sm font-medium transition-colors ${
                  active
                    ? "bg-[#ECFDF5] text-[#059669]"
                    : "text-[#475569] hover:bg-[#F8FAFC] hover:text-[#0F172A]"
                }`}
              >
                <Icon className="h-5 w-5" strokeWidth={1.5} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>

        <div className="border-t border-[#E2E8F0] p-4 space-y-3">
          <div className="flex items-center gap-2.5">
            <div className="flex h-9 w-9 items-center justify-center rounded-full bg-[#ECFDF5] text-sm font-semibold text-[#059669]">
              {(user?.full_name || "W").charAt(0).toUpperCase()}
            </div>
            <div className="min-w-0">
              <p className="truncate text-sm font-semibold text-[#0F172A]">
                {user?.full_name || "Warga"}
              </p>
              <p className="truncate text-xs text-[#64748B]">
                {user?.unit
                  ? `${user.unit.cluster_name} · ${user.unit.block}-${user.unit.house_number}`
                  : "Unit belum terhubung"}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={handleLogout}
            className="flex w-full items-center justify-center gap-2 rounded-[8px] border border-[#E2E8F0] bg-white px-3 py-2 text-xs font-medium text-[#475569] hover:bg-[#F8FAFC] hover:text-[#0F172A] cursor-pointer"
          >
            <LogOut className="h-4 w-4" strokeWidth={1.5} />
            Keluar
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex-1 lg:pl-[240px]">
        <header className="sticky top-0 z-20 flex h-16 items-center justify-between gap-4 border-b border-[#E2E8F0] bg-white px-4 lg:px-8">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-[#059669] text-white lg:hidden">
              <ShieldCheck className="h-4 w-4" strokeWidth={1.5} />
            </div>
            <div className="min-w-0">
              <h1 className="truncate text-base font-bold text-[#0F172A] lg:text-xl">
                {title}
              </h1>
              {user?.unit && (
                <p className="truncate text-[11px] text-[#64748B] lg:hidden">
                  {user.unit.cluster_name} · Blok {user.unit.block}-
                  {user.unit.house_number}
                </p>
              )}
            </div>
          </div>
          <div className="flex items-center gap-2 shrink-0">{action}</div>
        </header>

        <main className="mx-auto max-w-[1280px] p-4 pb-24 lg:p-8 lg:pb-8">
          {children}
        </main>
      </div>

      {/* Mobile Bottom Navigation Bar — matches tampilan/user-mobile-ui.jpg */}
      <nav
        aria-label="Navigasi bawah penghuni"
        className="fixed inset-x-0 bottom-0 z-30 flex h-16 items-center justify-around border-t border-[#E2E8F0] bg-white lg:hidden"
      >
        <Link
          href="/resident"
          className={`flex flex-col items-center gap-1 px-3 py-1 text-[11px] font-medium ${
            pathname === "/resident" ? "text-[#059669]" : "text-[#64748B]"
          }`}
        >
          <Ticket className="h-5 w-5" strokeWidth={1.5} />
          Tiket
        </Link>
        <Link
          href="/resident/tickets/new"
          className="flex flex-col items-center gap-1 px-3 py-1 text-[11px] font-medium text-[#059669]"
        >
          <span className="flex h-8 w-8 items-center justify-center rounded-full bg-[#059669] text-white">
            <Plus className="h-4 w-4" strokeWidth={2} />
          </span>
          Lapor
        </Link>
        <Link
          href="/resident/invoices"
          className={`flex flex-col items-center gap-1 px-3 py-1 text-[11px] font-medium ${
            pathname.startsWith("/resident/invoices")
              ? "text-[#059669]"
              : "text-[#64748B]"
          }`}
        >
          <Receipt className="h-5 w-5" strokeWidth={1.5} />
          Tagihan
        </Link>
        <Link
          href="/resident/profile"
          className={`flex flex-col items-center gap-1 px-3 py-1 text-[11px] font-medium ${
            pathname.startsWith("/resident/profile")
              ? "text-[#059669]"
              : "text-[#64748B]"
          }`}
        >
          <UserCircle className="h-5 w-5" strokeWidth={1.5} />
          Profil
        </Link>
      </nav>
    </div>
  );
}
