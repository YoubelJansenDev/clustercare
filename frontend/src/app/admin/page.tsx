"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import {
  Search,
  Tags,
  Clock,
  Wrench,
  CreditCard,
  RotateCcw,
  ExternalLink,
} from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { AdminShell } from "@/components/layout/AdminShell";
import { Button } from "@/components/ui/Button";
import { Input, Select, Textarea } from "@/components/ui/FormFields";
import {
  InvoiceStatusBadge,
  TicketStatusBadge,
} from "@/components/ui/StatusBadge";
import {
  DetailPanelSkeleton,
  KpiGridSkeleton,
  TableSkeleton,
} from "@/components/ui/Skeleton";
import { EmptyState, ErrorState, Pagination } from "@/components/ui/States";
import { TicketTimeline } from "@/components/tickets/TicketTimeline";
import { AttachmentGallery } from "@/components/tickets/AttachmentGallery";
import { ticketService } from "@/services/ticketService";
import { masterService } from "@/services/masterService";
import { renovationService } from "@/services/renovationService";
import {
  CATEGORY_LABELS,
  COMPLEXITY_LABELS,
  formatRupiah,
  isRenovationCategory,
} from "@/utils/format";
import type {
  Cluster,
  DashboardSummary,
  Department,
  PaginationMeta,
  RenovationFeeCatalog,
  Ticket,
  TicketCategory,
  TicketDetail,
  TicketStatus,
} from "@/types";

export default function AdminDashboardPage() {
  const { user, loading: authLoading } = useAuth();
  const router = useRouter();

  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [clusters, setClusters] = useState<Cluster[]>([]);
  const [departments, setDepartments] = useState<Department[]>([]);
  const [feeCatalog, setFeeCatalog] = useState<RenovationFeeCatalog[]>([]);
  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>({
    page: 1,
    limit: 20,
    total: 0,
    total_pages: 0,
  });

  const [clusterFilter, setClusterFilter] = useState("");
  const [categoryFilter, setCategoryFilter] = useState<TicketCategory | "">("");
  const [statusFilter, setStatusFilter] = useState<TicketStatus | "">("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  // Action panel state
  const [actionDeptId, setActionDeptId] = useState("");
  const [publicNote, setPublicNote] = useState("");
  const [internalNote, setInternalNote] = useState("");
  const [rejectReason, setRejectReason] = useState("");
  const [selectedFeeIds, setSelectedFeeIds] = useState<Record<string, number>>({});
  const [actionBusy, setActionBusy] = useState(false);
  const [actionMsg, setActionMsg] = useState<{ type: "ok" | "err"; text: string } | null>(null);

  useEffect(() => {
    if (!authLoading && !user) {
      router.replace("/login");
    } else if (!authLoading && user && user.role !== "PIC") {
      router.replace(user.role === "DEPARTMENT_STAFF" ? "/department" : "/resident");
    }
  }, [authLoading, user, router]);

  const loadMaster = useCallback(async () => {
    if (!user || user.role !== "PIC") return;
    try {
      const [cls, depts, fees] = await Promise.all([
        masterService.listClusters(),
        masterService.listDepartments(),
        masterService.listActiveFeeCatalog(),
      ]);
      setClusters(cls);
      setDepartments(depts);
      setFeeCatalog(fees);
      if (depts.length > 0 && !actionDeptId) setActionDeptId(depts[0].id);
    } catch {
      // handled per action
    }
  }, [user, actionDeptId]);

  const loadTickets = useCallback(async () => {
    if (!user || user.role !== "PIC") return;
    setLoading(true);
    setError(null);
    try {
      const [sum, list] = await Promise.all([
        ticketService.summary("admin"),
        ticketService.listAdmin({
          page,
          limit: 20,
          cluster_id: clusterFilter,
          category: categoryFilter,
          status: statusFilter,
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
      setError(e instanceof Error ? e.message : "Gagal memuat antrean tiket.");
    } finally {
      setLoading(false);
    }
  }, [user, page, clusterFilter, categoryFilter, statusFilter, search, selectedId]);

  useEffect(() => {
    void loadMaster();
  }, [loadMaster]);

  useEffect(() => {
    void loadTickets();
  }, [loadTickets]);

  const loadDetail = useCallback(async (id: string) => {
    setDetailLoading(true);
    setActionMsg(null);
    setSelectedFeeIds({});
    try {
      const d = await ticketService.getDetail(id);
      setDetail(d);
      if (d.ticket.assigned_department_id) {
        setActionDeptId(d.ticket.assigned_department_id);
      }
    } catch {
      setDetail(null);
    } finally {
      setDetailLoading(false);
    }
  }, []);

  useEffect(() => {
    if (selectedId) void loadDetail(selectedId);
  }, [selectedId, loadDetail]);

  async function runAction(fn: () => Promise<void>, successText: string) {
    setActionBusy(true);
    setActionMsg(null);
    try {
      await fn();
      setActionMsg({ type: "ok", text: successText });
      setPublicNote("");
      setInternalNote("");
      setRejectReason("");
      await Promise.all([loadTickets(), selectedId ? loadDetail(selectedId) : Promise.resolve()]);
    } catch (e) {
      setActionMsg({
        type: "err",
        text: e instanceof Error ? e.message : "Aksi gagal dijalankan.",
      });
    } finally {
      setActionBusy(false);
    }
  }

  function toggleFeeItem(id: string) {
    setSelectedFeeIds((prev) => {
      const copy = { ...prev };
      if (copy[id]) delete copy[id];
      else copy[id] = 1;
      return copy;
    });
  }

  const relevantCatalog = detail
    ? feeCatalog.filter((f) =>
        detail.ticket.category === "MAJOR_RENOVATION"
          ? f.renovation_type === "MAJOR"
          : f.renovation_type === "MINOR"
      )
    : [];

  const previewTotal = relevantCatalog.reduce((sum, item) => {
    const qty = selectedFeeIds[item.id] || 0;
    return sum + item.unit_price_idr * qty;
  }, 0);

  if (authLoading || !user) {
    return (
      <AdminShell title="Manajemen Tiket & Disposisi PIC">
        <KpiGridSkeleton />
      </AdminShell>
    );
  }

  return (
    <AdminShell
      title="Manajemen Tiket & Disposisi PIC"
      action={
        <Link href="/admin/fee-catalog">
          <Button variant="secondary" size="sm">
            <Tags className="h-4 w-4" strokeWidth={1.5} />
            Master Tarif
          </Button>
        </Link>
      }
    >
      <div className="space-y-6">
        {/* KPI Row — matches tampilan/admin-pic-desktop-ui.jpg */}
        {loading && !summary ? (
          <KpiGridSkeleton />
        ) : summary ? (
          <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Perlu Review PIC
                </span>
                <span className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-[#FEF3C7] text-[#D97706]">
                  <Clock className="h-4 w-4" strokeWidth={1.5} />
                </span>
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.open_or_review}
              </p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Diproses Departemen
                </span>
                <span className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-[#E0F2FE] text-[#0284C7]">
                  <Wrench className="h-4 w-4" strokeWidth={1.5} />
                </span>
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.dispatched_or_in_progress}
              </p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Tagihan / Verifikasi Bayar
                </span>
                <span className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-[#ECFDF5] text-[#059669]">
                  <CreditCard className="h-4 w-4" strokeWidth={1.5} />
                </span>
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.awaiting_payment_or_verify}
              </p>
            </div>
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-medium text-[#64748B]">
                  Reopen / Belum Beres
                </span>
                <span className="flex h-8 w-8 items-center justify-center rounded-[8px] bg-[#FEE2E2] text-[#DC2626]">
                  <RotateCcw className="h-4 w-4" strokeWidth={1.5} />
                </span>
              </div>
              <p className="mt-2 text-2xl font-bold text-[#0F172A]">
                {summary.reopened}
              </p>
            </div>
          </div>
        ) : null}

        {/* Split Workspace: 65% Left Table + 35% Right PIC Action Panel */}
        <div className="grid gap-6 xl:grid-cols-12">
          <div className="space-y-4 xl:col-span-7">
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 space-y-4">
              {/* Filters */}
              <div className="grid gap-2 sm:grid-cols-4">
                <div className="relative sm:col-span-2">
                  <Search
                    className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748B]"
                    strokeWidth={1.5}
                  />
                  <input
                    type="search"
                    placeholder="Cari tiket / penghuni..."
                    value={search}
                    onChange={(e) => {
                      setSearch(e.target.value);
                      setPage(1);
                    }}
                    className="h-10 w-full rounded-[8px] border border-[#E2E8F0] bg-white pl-9 pr-3 text-xs text-[#0F172A] focus:border-[#059669] focus:outline-none"
                  />
                </div>
                <select
                  value={clusterFilter}
                  onChange={(e) => {
                    setClusterFilter(e.target.value);
                    setPage(1);
                  }}
                  className="h-10 rounded-[8px] border border-[#E2E8F0] bg-white px-2.5 text-xs text-[#0F172A]"
                >
                  <option value="">Semua Cluster</option>
                  {clusters.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
                <select
                  value={categoryFilter}
                  onChange={(e) => {
                    setCategoryFilter(e.target.value as TicketCategory | "");
                    setPage(1);
                  }}
                  className="h-10 rounded-[8px] border border-[#E2E8F0] bg-white px-2.5 text-xs text-[#0F172A]"
                >
                  <option value="">Semua Kategori</option>
                  <option value="UNIT_COMPLAINT">Komplain Unit</option>
                  <option value="PUBLIC_FACILITY">Fasilitas Umum</option>
                  <option value="MINOR_RENOVATION">Renovasi Minor</option>
                  <option value="MAJOR_RENOVATION">Renovasi Mayor</option>
                </select>
              </div>

              <div className="flex flex-wrap gap-1.5">
                {[
                  { v: "", l: "Semua Status" },
                  { v: "OPEN", l: "Baru" },
                  { v: "UNDER_REVIEW", l: "Direview" },
                  { v: "PAYMENT_VERIFICATION", l: "Verifikasi Bayar" },
                  { v: "DISPATCHED", l: "Di Dept." },
                  { v: "REOPENED", l: "Reopen" },
                  { v: "COMPLETED", l: "Selesai" },
                ].map((s) => (
                  <button
                    key={s.v}
                    type="button"
                    onClick={() => {
                      setStatusFilter(s.v as TicketStatus | "");
                      setPage(1);
                    }}
                    className={`rounded-full px-2.5 py-1 text-xs font-medium cursor-pointer ${
                      statusFilter === s.v
                        ? "bg-[#0F172A] text-white"
                        : "bg-[#F1F5F9] text-[#475569] hover:bg-[#E2E8F0]"
                    }`}
                  >
                    {s.l}
                  </button>
                ))}
              </div>

              {error ? (
                <ErrorState message={error} onRetry={loadTickets} />
              ) : loading ? (
                <TableSkeleton rows={6} />
              ) : tickets.length === 0 ? (
                <EmptyState
                  title="Tidak ada tiket pada filter ini"
                  description="Ubah filter pencarian atau status untuk melihat antrean tiket lainnya."
                />
              ) : (
                <>
                  <div className="overflow-x-auto">
                    <table className="w-full text-left text-xs">
                      <thead className="border-b border-[#E2E8F0] bg-[#F8FAFC] text-[11px] uppercase tracking-wider text-[#64748B]">
                        <tr>
                          <th className="px-3 py-3">ID Tiket</th>
                          <th className="px-3 py-3">Penghuni & Unit</th>
                          <th className="px-3 py-3">Kategori</th>
                          <th className="px-3 py-3">Departemen</th>
                          <th className="px-3 py-3">Status</th>
                        </tr>
                      </thead>
                      <tbody className="divide-y divide-[#E2E8F0]">
                        {tickets.map((t) => {
                          const selected = selectedId === t.id;
                          return (
                            <tr
                              key={t.id}
                              onClick={() => setSelectedId(t.id)}
                              className={`cursor-pointer transition-colors ${
                                selected
                                  ? "bg-[#ECFDF5]"
                                  : "hover:bg-[#F8FAFC]"
                              }`}
                            >
                              <td className="px-3 py-3.5 font-mono font-medium text-[#0F172A]">
                                #{t.ticket_code}
                              </td>
                              <td className="px-3 py-3.5">
                                <p className="font-semibold text-[#0F172A]">
                                  {t.resident_name}
                                </p>
                                <p className="text-[11px] text-[#64748B]">
                                  {t.cluster_name} · {t.block}-{t.house_number}
                                </p>
                              </td>
                              <td className="px-3 py-3.5 text-[#475569]">
                                {CATEGORY_LABELS[t.category]}
                              </td>
                              <td className="px-3 py-3.5 text-[#475569]">
                                {t.assigned_department_name || "Belum Disposisi"}
                              </td>
                              <td className="px-3 py-3.5">
                                <TicketStatusBadge status={t.status} />
                              </td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                  <Pagination meta={meta} onPageChange={setPage} />
                </>
              )}
            </div>
          </div>

          {/* Right Panel: PIC Action Drawer */}
          <div className="xl:col-span-5">
            {detailLoading ? (
              <DetailPanelSkeleton />
            ) : !detail ? (
              <EmptyState
                title="Pilih tiket dari tabel"
                description="Klik baris tiket untuk meninjau, mendisposisikan ke departemen, atau memverifikasi tagihan renovasi."
              />
            ) : (
              <div className="sticky top-20 rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-5">
                <div className="space-y-1 border-b border-[#E2E8F0] pb-3">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-mono text-xs font-semibold text-[#64748B]">
                      Panel Aksi PIC · #{detail.ticket.ticket_code}
                    </span>
                    <TicketStatusBadge status={detail.ticket.status} />
                  </div>
                  <h2 className="text-base font-bold text-[#0F172A]">
                    {detail.ticket.title}
                  </h2>
                  <p className="text-xs text-[#64748B]">
                    {detail.ticket.resident_name} · Blok {detail.ticket.block}-
                    {detail.ticket.house_number} ({CATEGORY_LABELS[detail.ticket.category]})
                  </p>
                  <p className="pt-1 text-xs text-[#475569]">
                    {detail.ticket.description}
                  </p>
                </div>

                {actionMsg && (
                  <div
                    className={`rounded-[8px] px-3 py-2 text-xs font-medium ${
                      actionMsg.type === "ok"
                        ? "bg-[#ECFDF5] text-[#047857] border border-[#059669]/30"
                        : "bg-[#FEE2E2] text-[#B91C1C] border border-[#FCA5A5]"
                    }`}
                  >
                    {actionMsg.text}
                  </div>
                )}

                {/* Renovation Invoice Issuance (Server-Side Calculation Only — Security #3) */}
                {isRenovationCategory(detail.ticket.category) &&
                  !detail.invoice &&
                  (detail.ticket.status === "OPEN" ||
                    detail.ticket.status === "UNDER_REVIEW") && (
                    <div className="rounded-[12px] border border-[#E2E8F0] bg-[#F8FAFC] p-3.5 space-y-3">
                      <h3 className="text-xs font-bold uppercase tracking-wider text-[#0F172A]">
                        Terbitkan Tagihan Renovasi (Hitung Server)
                      </h3>
                      <div className="space-y-2 max-h-48 overflow-y-auto pr-1">
                        {relevantCatalog.map((item) => {
                          const checked = Boolean(selectedFeeIds[item.id]);
                          return (
                            <label
                              key={item.id}
                              className={`flex items-start justify-between gap-2 rounded-[8px] border p-2.5 text-xs cursor-pointer ${
                                checked
                                  ? "border-[#059669] bg-[#ECFDF5]"
                                  : "border-[#E2E8F0] bg-white"
                              }`}
                            >
                              <div className="flex items-start gap-2">
                                <input
                                  type="checkbox"
                                  checked={checked}
                                  onChange={() => toggleFeeItem(item.id)}
                                  className="mt-0.5 accent-[#059669]"
                                />
                                <div>
                                  <p className="font-semibold text-[#0F172A]">
                                    {item.item_name}
                                  </p>
                                  <p className="text-[11px] text-[#64748B]">
                                    {COMPLEXITY_LABELS[item.complexity_level]}
                                    {item.is_deposit ? " · Deposit" : ""}
                                  </p>
                                </div>
                              </div>
                              <span className="font-mono font-medium text-[#0F172A] whitespace-nowrap">
                                {formatRupiah(item.unit_price_idr)}
                              </span>
                            </label>
                          );
                        })}
                      </div>
                      <div className="flex items-center justify-between border-t border-[#E2E8F0] pt-2 text-xs font-bold">
                        <span>Estimasi Total Katalog:</span>
                        <span className="font-mono text-[#059669]">
                          {formatRupiah(previewTotal)}
                        </span>
                      </div>
                      <Button
                        size="sm"
                        className="w-full"
                        loading={actionBusy}
                        disabled={Object.keys(selectedFeeIds).length === 0}
                        onClick={() =>
                          runAction(async () => {
                            const items = Object.entries(selectedFeeIds).map(
                              ([fee_catalog_id, quantity]) => ({
                                fee_catalog_id,
                                quantity,
                              })
                            );
                            await renovationService.issueInvoice(
                              detail.ticket.id,
                              items,
                              publicNote
                            );
                          }, "Tagihan izin renovasi resmi berhasil diterbitkan.")
                        }
                      >
                        Terbitkan Tagihan Resmi
                      </Button>
                    </div>
                  )}

                {/* Payment Verification Block */}
                {detail.invoice && (
                  <div className="rounded-[12px] border border-[#E2E8F0] bg-[#F8FAFC] p-3.5 space-y-2.5">
                    <div className="flex items-center justify-between">
                      <span className="font-mono text-xs font-semibold text-[#0F172A]">
                        {detail.invoice.invoice_number}
                      </span>
                      <InvoiceStatusBadge status={detail.invoice.status} />
                    </div>
                    <p className="font-mono text-sm font-bold text-[#059669]">
                      Total: {formatRupiah(detail.invoice.total_idr)}
                    </p>
                    {detail.invoice.payment_proofs?.map((p) => (
                      <button
                        key={p.id}
                        type="button"
                        onClick={async () => {
                          const url = await renovationService.getPaymentProofUrl(
                            detail.invoice!.id,
                            p.id
                          );
                          window.open(url, "_blank", "noopener,noreferrer");
                        }}
                        className="flex w-full items-center justify-between rounded-[8px] border border-[#E2E8F0] bg-white px-3 py-2 text-xs hover:border-[#059669] cursor-pointer"
                      >
                        <span>Bukti dari {p.sender_name}</span>
                        <ExternalLink className="h-3.5 w-3.5 text-[#059669]" strokeWidth={1.5} />
                      </button>
                    ))}
                    {detail.invoice.status === "PROOF_UPLOADED" && (
                      <div className="space-y-2 pt-1">
                        <Select
                          id="verify-dept"
                          label="Sekaligus kirim ke departemen:"
                          value={actionDeptId}
                          onChange={(e) => setActionDeptId(e.target.value)}
                        >
                          {departments.map((d) => (
                            <option key={d.id} value={d.id}>
                              {d.name}
                            </option>
                          ))}
                        </Select>
                        <div className="flex gap-2">
                          <Button
                            size="sm"
                            loading={actionBusy}
                            className="flex-1"
                            onClick={() =>
                              runAction(
                                () =>
                                  renovationService.verifyPayment(detail.invoice!.id, {
                                    approved: true,
                                    department_id: actionDeptId || undefined,
                                    public_note: publicNote,
                                  }),
                                "Pembayaran diverifikasi lunas dan tiket didisposisikan."
                              )
                            }
                          >
                            Verifikasi Lunas & Kirim
                          </Button>
                          <Button
                            variant="danger-outline"
                            size="sm"
                            loading={actionBusy}
                            onClick={() =>
                              runAction(
                                () =>
                                  renovationService.verifyPayment(detail.invoice!.id, {
                                    approved: false,
                                    rejection_reason:
                                      rejectReason || "Bukti transfer kurang jelas",
                                  }),
                                "Bukti pembayaran ditolak."
                              )
                            }
                          >
                            Tolak Bukti
                          </Button>
                        </div>
                      </div>
                    )}
                  </div>
                )}

                {/* Status & Disposition Actions */}
                <div className="space-y-3">
                  <Select
                    id="action-dept"
                    label="Departemen Tujuan Disposisi"
                    value={actionDeptId}
                    onChange={(e) => setActionDeptId(e.target.value)}
                  >
                    {departments.map((d) => (
                      <option key={d.id} value={d.id}>
                        {d.name}
                      </option>
                    ))}
                  </Select>

                  <Textarea
                    id="pub-note"
                    label="Catatan untuk Penghuni (opsional)"
                    placeholder="Contoh: Tiket Anda sudah dikirim ke departemen terkait"
                    value={publicNote}
                    onChange={(e) => setPublicNote(e.target.value)}
                  />
                  <Input
                    id="int-note"
                    label="Catatan Internal PIC/Dept (tersembunyi dari penghuni)"
                    placeholder="Koordinasi internal..."
                    value={internalNote}
                    onChange={(e) => setInternalNote(e.target.value)}
                  />

                  <div className="flex flex-wrap gap-2">
                    {(detail.ticket.status === "OPEN" ||
                      detail.ticket.status === "REOPENED") && (
                      <Button
                        variant="secondary"
                        size="sm"
                        loading={actionBusy}
                        onClick={() =>
                          runAction(
                            () =>
                              ticketService.review(
                                detail.ticket.id,
                                publicNote,
                                internalNote
                              ),
                            "Status tiket diubah menjadi Sedang Direview."
                          )
                        }
                      >
                        Tandai Direview
                      </Button>
                    )}

                    {(detail.ticket.status === "OPEN" ||
                      detail.ticket.status === "UNDER_REVIEW" ||
                      detail.ticket.status === "REOPENED") && (
                      <Button
                        size="sm"
                        loading={actionBusy}
                        onClick={() =>
                          runAction(
                            () =>
                              ticketService.dispatch(
                                detail.ticket.id,
                                actionDeptId,
                                publicNote,
                                internalNote
                              ),
                            "Tiket berhasil dikirim ke departemen terkait."
                          )
                        }
                      >
                        Kirim ke Departemen
                      </Button>
                    )}

                    {(detail.ticket.status === "DISPATCHED" ||
                      detail.ticket.status === "IN_PROGRESS" ||
                      detail.ticket.status === "REOPENED") && (
                      <Button
                        size="sm"
                        loading={actionBusy}
                        onClick={() =>
                          runAction(
                            () =>
                              ticketService.complete(
                                detail.ticket.id,
                                publicNote,
                                internalNote
                              ),
                            "Ditandai selesai & menunggu konfirmasi penghuni."
                          )
                        }
                      >
                        Tandai Selesai (Tunggu Warga)
                      </Button>
                    )}
                  </div>

                  {detail.ticket.status !== "COMPLETED" &&
                    detail.ticket.status !== "REJECTED" && (
                      <div className="flex gap-2 border-t border-[#E2E8F0] pt-3">
                        <input
                          type="text"
                          placeholder="Alasan penolakan (min. 5 karakter)..."
                          value={rejectReason}
                          onChange={(e) => setRejectReason(e.target.value)}
                          className="h-9 flex-1 rounded-[8px] border border-[#E2E8F0] px-3 text-xs focus:border-[#DC2626] focus:outline-none"
                        />
                        <Button
                          variant="danger-outline"
                          size="sm"
                          loading={actionBusy}
                          onClick={() =>
                            runAction(
                              () =>
                                ticketService.reject(
                                  detail.ticket.id,
                                  rejectReason,
                                  internalNote
                                ),
                              "Tiket telah ditolak."
                            )
                          }
                        >
                          Tolak Tiket
                        </Button>
                      </div>
                    )}
                </div>

                <div className="space-y-2 border-t border-[#E2E8F0] pt-3">
                  <h3 className="text-xs font-bold uppercase tracking-wider text-[#64748B]">
                    Lampiran
                  </h3>
                  <AttachmentGallery
                    ticketId={detail.ticket.id}
                    attachments={detail.attachments}
                  />
                </div>

                <div className="space-y-2 border-t border-[#E2E8F0] pt-3">
                  <h3 className="text-xs font-bold uppercase tracking-wider text-[#64748B]">
                    Riwayat Timeline
                  </h3>
                  <TicketTimeline logs={detail.logs} showInternalNote />
                </div>
              </div>
            )}
          </div>
        </div>
      </div>
    </AdminShell>
  );
}
