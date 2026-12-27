"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  Plus,
  Home,
  Trees,
  Hammer,
  HardHat,
  Search,
  CheckCircle2,
  Clock,
  Receipt,
  Ticket as TicketIcon,
} from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { ResidentShell } from "@/components/layout/ResidentShell";
import { Button } from "@/components/ui/Button";
import { TicketStatusBadge } from "@/components/ui/StatusBadge";
import {
  DetailPanelSkeleton,
  KpiGridSkeleton,
  TicketListSkeleton,
} from "@/components/ui/Skeleton";
import { EmptyState, ErrorState, Pagination } from "@/components/ui/States";
import { TicketTimeline } from "@/components/tickets/TicketTimeline";
import { AttachmentGallery } from "@/components/tickets/AttachmentGallery";
import { ResidentConfirmationCard } from "@/components/tickets/ResidentConfirmationCard";
import { InvoiceCard } from "@/components/tickets/InvoiceCard";
import { ticketService } from "@/services/ticketService";
import {
  CATEGORY_LABELS,
  formatDateID,
  formatRupiah,
} from "@/utils/format";
import type {
  DashboardSummary,
  PaginationMeta,
  Ticket,
  TicketCategory,
  TicketDetail,
} from "@/types";

export default function ResidentDashboardPage() {
  const { user, loading: authLoading } = useAuth();
  const router = useRouter();

  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>({
    page: 1,
    limit: 20,
    total: 0,
    total_pages: 0,
  });
  const [filterGroup, setFilterGroup] = useState<"ALL" | "COMPLAINT" | "RENOVATION">("ALL");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
    } else if (!authLoading && user && user.role !== "RESIDENT") {
      router.replace(user.role === "PIC" ? "/admin" : "/department");
    }
  }, [authLoading, user, router]);

  const loadData = useCallback(async () => {
    if (!user || user.role !== "RESIDENT") return;
    setLoading(true);
    setError(null);
    try {
      const catFilter: TicketCategory | "" =
        filterGroup === "COMPLAINT"
          ? "UNIT_COMPLAINT"
          : filterGroup === "RENOVATION"
          ? "MINOR_RENOVATION"
          : "";
      const [sum, list] = await Promise.all([
        ticketService.summary("resident"),
        ticketService.listResident({
          page,
          limit: 20,
          category: filterGroup === "ALL" ? "" : catFilter,
          search: search.trim(),
        }),
      ]);
      setSummary(sum);
      setTickets(list.data);
      setMeta(list.meta);
      if (list.data.length > 0 && !selectedId) {
        setSelectedId(list.data[0].id);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat data tiket.");
    } finally {
      setLoading(false);
    }
  }, [user, page, filterGroup, search, selectedId]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const loadDetail = useCallback(async (id: string) => {
    setDetailLoading(true);
    try {
      const d = await ticketService.getDetail(id);
      setDetail(d);
    } catch {
      setDetail(null);
    } finally {
      setDetailLoading(false);
    }
  }, []);

  useEffect(() => {
    if (selectedId) {
      void loadDetail(selectedId);
    }
  }, [selectedId, loadDetail]);

  if (authLoading || !user) {
    return (
      <ResidentShell title="Tiket & Layanan Hunian">
        <KpiGridSkeleton />
      </ResidentShell>
    );
  }

  return (
    <ResidentShell
      title="Tiket & Layanan Hunian"
      action={
        <Link href="/resident/tickets/new" className="hidden sm:inline-flex">
          <Button size="sm">
            <Plus className="h-4 w-4" strokeWidth={1.75} />
            Buat Tiket Baru
          </Button>
        </Link>
      }
    >
      <div className="space-y-6">
        {/* Mobile Quick Welcome & 2x2 Categories — matches tampilan/user-mobile-ui.jpg */}
        <section className="space-y-4 lg:hidden">
          <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 space-y-3">
            <div>
              <p className="text-base font-bold text-[#0F172A]">
                Halo, {user.full_name}
              </p>
              <p className="text-xs text-[#64748B]">
                Ada keluhan hunian atau rencana renovasi hari ini?
              </p>
            </div>
            <Link href="/resident/tickets/new" className="block">
              <Button className="w-full">
                <Plus className="h-4 w-4" strokeWidth={2} />
                Buat Tiket Baru
              </Button>
            </Link>
          </div>

          <div className="grid grid-cols-2 gap-3">
            {[
              { cat: "UNIT_COMPLAINT", label: "Komplain Rumah", icon: Home },
              { cat: "PUBLIC_FACILITY", label: "Fasilitas Umum", icon: Trees },
              { cat: "MINOR_RENOVATION", label: "Renovasi Minor", icon: Hammer },
              { cat: "MAJOR_RENOVATION", label: "Renovasi Mayor", icon: HardHat },
            ].map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.cat}
                  href={`/resident/tickets/new?category=${item.cat}`}
                  className="flex flex-col items-center gap-2 rounded-[12px] border border-[#E2E8F0] bg-white p-4 text-center hover:border-[#059669]"
                >
                  <div className="flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#ECFDF5] text-[#059669]">
                    <Icon className="h-5 w-5" strokeWidth={1.5} />
                  </div>
                  <span className="text-xs font-semibold text-[#0F172A]">
                    {item.label}
                  </span>
                </Link>
              );
            })}
          </div>
        </section>

        {/* KPI Cards */}
        {loading && !summary ? (
          <KpiGridSkeleton />
        ) : summary ? (
          <section className="grid grid-cols-2 gap-4 lg:grid-cols-4">
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 lg:p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">Tiket Aktif</span>
                <TicketIcon className="h-4 w-4 text-[#0284C7]" strokeWidth={1.5} />
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.open_or_review +
                  summary.dispatched_or_in_progress +
                  summary.reopened}
              </p>
              <p className="mt-1 text-xs text-[#64748B]">Dalam penanganan</p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 lg:p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Perlu Konfirmasi
                </span>
                <Clock className="h-4 w-4 text-[#D97706]" strokeWidth={1.5} />
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.pending_confirmation}
              </p>
              <p className="mt-1 text-xs text-[#B45309]">Menunggu respon Anda</p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 lg:p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Tagihan Renovasi
                </span>
                <Receipt className="h-4 w-4 text-[#059669]" strokeWidth={1.5} />
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.awaiting_payment_or_verify}
              </p>
              <p className="mt-1 font-mono text-xs text-[#64748B]">
                {formatRupiah(summary.pending_invoice_total_idr)}
              </p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 lg:p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Tiket Selesai
                </span>
                <CheckCircle2 className="h-4 w-4 text-[#16A34A]" strokeWidth={1.5} />
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.completed}
              </p>
              <p className="mt-1 text-xs text-[#15803D]">Terverifikasi beres</p>
            </div>
          </section>
        ) : null}

        {/* Desktop 60/40 Split Workspace — matches tampilan/user-desktop-ui.jpg */}
        <section className="grid gap-6 lg:grid-cols-12">
          <div className="space-y-4 lg:col-span-7">
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div className="flex gap-1 rounded-[8px] bg-[#F1F5F9] p-1">
                  {[
                    { key: "ALL", label: "Semua" },
                    { key: "COMPLAINT", label: "Komplain" },
                    { key: "RENOVATION", label: "Renovasi" },
                  ].map((tab) => (
                    <button
                      key={tab.key}
                      type="button"
                      onClick={() => {
                        setFilterGroup(tab.key as "ALL" | "COMPLAINT" | "RENOVATION");
                        setPage(1);
                      }}
                      className={`rounded-[6px] px-3 py-1.5 text-xs font-medium cursor-pointer transition-colors ${
                        filterGroup === tab.key
                          ? "bg-white text-[#0F172A] shadow-xs"
                          : "text-[#64748B] hover:text-[#0F172A]"
                      }`}
                    >
                      {tab.label}
                    </button>
                  ))}
                </div>

                <div className="relative flex-1 min-w-[180px] sm:max-w-[240px]">
                  <Search
                    className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748B]"
                    strokeWidth={1.5}
                  />
                  <input
                    type="search"
                    placeholder="Cari nomor atau judul..."
                    value={search}
                    onChange={(e) => {
                      setSearch(e.target.value);
                      setPage(1);
                    }}
                    className="h-9 w-full rounded-[8px] border border-[#E2E8F0] bg-white pl-9 pr-3 text-xs text-[#0F172A] placeholder:text-[#64748B] focus:border-[#059669] focus:outline-none"
                  />
                </div>
              </div>

              {error ? (
                <ErrorState message={error} onRetry={loadData} />
              ) : loading ? (
                <TicketListSkeleton rows={4} />
              ) : tickets.length === 0 ? (
                <EmptyState
                  title="Belum ada tiket laporan"
                  description="Anda belum memiliki komplain atau pengajuan izin renovasi pada filter ini."
                  action={
                    <Link href="/resident/tickets/new">
                      <Button size="sm">Buat Tiket Pertama</Button>
                    </Link>
                  }
                />
              ) : (
                <div className="space-y-3">
                  {tickets.map((t) => {
                    const active = selectedId === t.id;
                    return (
                      <div key={t.id}>
                        {/* Mobile navigates to full detail page */}
                        <Link
                          href={`/resident/tickets/${t.id}`}
                          className="block rounded-[12px] border border-[#E2E8F0] bg-white p-4 hover:border-[#059669] lg:hidden"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <span className="font-mono text-xs text-[#64748B]">
                              #{t.ticket_code}
                            </span>
                            <TicketStatusBadge status={t.status} />
                          </div>
                          <h3 className="mt-1.5 text-sm font-semibold text-[#0F172A]">
                            {t.title}
                          </h3>
                          <p className="mt-1 text-xs text-[#64748B]">
                            {CATEGORY_LABELS[t.category]} · {formatDateID(t.updated_at)}
                            {t.invoice_total_idr
                              ? ` · ${formatRupiah(t.invoice_total_idr)}`
                              : ""}
                          </p>
                        </Link>

                        {/* Desktop selects ticket for split panel */}
                        <button
                          type="button"
                          onClick={() => setSelectedId(t.id)}
                          className={`hidden w-full text-left rounded-[12px] border p-4 transition-colors cursor-pointer lg:block ${
                            active
                              ? "border-[#059669] border-l-4 bg-[#ECFDF5]/40"
                              : "border-[#E2E8F0] bg-white hover:border-[#CBD5E1]"
                          }`}
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex items-center gap-2">
                              <span className="font-mono text-xs font-medium text-[#64748B]">
                                #{t.ticket_code}
                              </span>
                              <span className="rounded bg-[#F1F5F9] px-2 py-0.5 text-[11px] font-medium text-[#475569]">
                                {CATEGORY_LABELS[t.category]}
                              </span>
                            </div>
                            <TicketStatusBadge status={t.status} />
                          </div>
                          <h3 className="mt-1.5 text-sm font-semibold text-[#0F172A]">
                            {t.title}
                          </h3>
                          <p className="mt-1 text-xs text-[#64748B]">
                            Diperbarui {formatDateID(t.updated_at)}
                            {t.assigned_department_name
                              ? ` · ${t.assigned_department_name}`
                              : ""}
                            {t.invoice_total_idr
                              ? ` · ${formatRupiah(t.invoice_total_idr)}`
                              : ""}
                          </p>
                        </button>
                      </div>
                    );
                  })}
                  <Pagination meta={meta} onPageChange={setPage} />
                </div>
              )}
            </div>
          </div>

          {/* Right Detail Panel (Desktop) */}
          <div className="hidden lg:block lg:col-span-5">
            {detailLoading ? (
              <DetailPanelSkeleton />
            ) : !detail ? (
              <EmptyState
                title="Pilih tiket untuk melihat progres"
                description="Klik salah satu tiket di sebelah kiri untuk melihat timeline status, lampiran, dan tagihan."
              />
            ) : (
              <div className="sticky top-24 rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-5">
                <div className="space-y-1.5 border-b border-[#E2E8F0] pb-4">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-xs font-semibold text-[#64748B]">
                      #{detail.ticket.ticket_code}
                    </span>
                    <TicketStatusBadge status={detail.ticket.status} />
                  </div>
                  <h2 className="text-base font-bold text-[#0F172A]">
                    {detail.ticket.title}
                  </h2>
                  <p className="text-xs text-[#64748B]">
                    {CATEGORY_LABELS[detail.ticket.category]} · Blok{" "}
                    {detail.ticket.block}-{detail.ticket.house_number}
                  </p>
                  <p className="pt-1 text-sm text-[#475569]">
                    {detail.ticket.description}
                  </p>
                </div>

                {detail.ticket.status === "PENDING_RESIDENT_CONFIRMATION" && (
                  <ResidentConfirmationCard
                    ticketId={detail.ticket.id}
                    onSuccess={() => {
                      void loadData();
                      void loadDetail(detail.ticket.id);
                    }}
                  />
                )}

                {detail.invoice && (
                  <InvoiceCard
                    invoice={detail.invoice}
                    canUploadProof
                    onUpdated={() => {
                      void loadData();
                      void loadDetail(detail.ticket.id);
                    }}
                  />
                )}

                <div className="space-y-2.5">
                  <h3 className="text-sm font-semibold text-[#0F172A]">
                    Riwayat Status
                  </h3>
                  <TicketTimeline logs={detail.logs} />
                </div>

                <div className="space-y-2.5 border-t border-[#E2E8F0] pt-4">
                  <h3 className="text-sm font-semibold text-[#0F172A]">
                    Lampiran & Bukti Foto
                  </h3>
                  <AttachmentGallery
                    ticketId={detail.ticket.id}
                    attachments={detail.attachments}
                  />
                </div>
              </div>
            )}
          </div>
        </section>
      </div>
    </ResidentShell>
  );
}
