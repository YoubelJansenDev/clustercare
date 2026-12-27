"use client";

import React, { useCallback, useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { Upload } from "lucide-react";
import { useAuth } from "@/hooks/useAuth";
import { DepartmentShell } from "@/components/layout/DepartmentShell";
import { Button } from "@/components/ui/Button";
import { Input, Textarea } from "@/components/ui/FormFields";
import { TicketStatusBadge } from "@/components/ui/StatusBadge";
import { DetailPanelSkeleton, TicketListSkeleton } from "@/components/ui/Skeleton";
import { EmptyState, ErrorState, Pagination } from "@/components/ui/States";
import { TicketTimeline } from "@/components/tickets/TicketTimeline";
import { AttachmentGallery } from "@/components/tickets/AttachmentGallery";
import { ticketService } from "@/services/ticketService";
import { CATEGORY_LABELS, formatDateID } from "@/utils/format";
import type { PaginationMeta, Ticket, TicketDetail } from "@/types";

export default function DepartmentDashboardPage() {
  const { user, loading: authLoading } = useAuth();
  const router = useRouter();

  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>({
    page: 1,
    limit: 20,
    total: 0,
    total_pages: 0,
  });
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);

  const [progressNote, setProgressNote] = useState("");
  const [internalNote, setInternalNote] = useState("");
  const [proofFile, setProofFile] = useState<File | null>(null);
  const [busy, setBusy] = useState(false);
  const [msg, setMsg] = useState<{ type: "ok" | "err"; text: string } | null>(null);

  useEffect(() => {
    if (!authLoading && !user) router.replace("/login");
    else if (!authLoading && user && user.role !== "DEPARTMENT_STAFF") {
      router.replace(user.role === "PIC" ? "/admin" : "/resident");
    }
  }, [authLoading, user, router]);

  const loadList = useCallback(async () => {
    if (!user || user.role !== "DEPARTMENT_STAFF") return;
    setLoading(true);
    setError(null);
    try {
      const res = await ticketService.listDepartment({ page, limit: 20 });
      setTickets(res.data);
      setMeta(res.meta);
      if (res.data.length > 0 && !selectedId) setSelectedId(res.data[0].id);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat daftar tugas.");
    } finally {
      setLoading(false);
    }
  }, [user, page, selectedId]);

  useEffect(() => {
    void loadList();
  }, [loadList]);

  const loadDetail = useCallback(async (id: string) => {
    setDetailLoading(true);
    setMsg(null);
    try {
      setDetail(await ticketService.getDetail(id));
    } catch {
      setDetail(null);
    } finally {
      setDetailLoading(false);
    }
  }, []);

  useEffect(() => {
    if (selectedId) void loadDetail(selectedId);
  }, [selectedId, loadDetail]);

  async function submitProgress(e: React.FormEvent) {
    e.preventDefault();
    if (!detail) return;
    setMsg(null);
    if (progressNote.trim().length < 3) {
      setMsg({ type: "err", text: "Catatan progres minimal 3 karakter." });
      return;
    }
    setBusy(true);
    try {
      await ticketService.updateDepartmentProgress(
        detail.ticket.id,
        progressNote,
        internalNote,
        true
      );
      if (proofFile) {
        await ticketService.uploadWorkProof(detail.ticket.id, proofFile);
      }
      setProgressNote("");
      setInternalNote("");
      setProofFile(null);
      setMsg({ type: "ok", text: "Progres lapangan berhasil diperbarui." });
      await Promise.all([loadList(), loadDetail(detail.ticket.id)]);
    } catch (err) {
      setMsg({
        type: "err",
        text: err instanceof Error ? err.message : "Gagal memperbarui progres.",
      });
    } finally {
      setBusy(false);
    }
  }

  return (
    <DepartmentShell title="Tugas Disposisi Departemen">
      <div className="grid gap-6 lg:grid-cols-12">
        <div className="space-y-4 lg:col-span-6">
          <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 space-y-3">
            <h2 className="text-sm font-bold text-[#0F172A]">
              Daftar Tiket Departemen Anda
            </h2>
            {error ? (
              <ErrorState message={error} onRetry={loadList} />
            ) : loading ? (
              <TicketListSkeleton rows={4} />
            ) : tickets.length === 0 ? (
              <EmptyState
                title="Belum ada tiket disposisi"
                description="Tiket yang dikirim oleh PIC ke departemen Anda akan tampil di sini."
              />
            ) : (
              <>
                <div className="space-y-2.5">
                  {tickets.map((t) => (
                    <button
                      key={t.id}
                      type="button"
                      onClick={() => setSelectedId(t.id)}
                      className={`w-full rounded-[12px] border p-4 text-left transition-colors cursor-pointer ${
                        selectedId === t.id
                          ? "border-[#059669] bg-[#ECFDF5]/40"
                          : "border-[#E2E8F0] bg-white hover:border-[#CBD5E1]"
                      }`}
                    >
                      <div className="flex items-center justify-between gap-2">
                        <span className="font-mono text-xs text-[#64748B]">
                          #{t.ticket_code}
                        </span>
                        <TicketStatusBadge status={t.status} />
                      </div>
                      <p className="mt-1 text-sm font-semibold text-[#0F172A]">
                        {t.title}
                      </p>
                      <p className="mt-0.5 text-xs text-[#64748B]">
                        {t.cluster_name} · Blok {t.block}-{t.house_number} ·{" "}
                        {CATEGORY_LABELS[t.category]} · {formatDateID(t.updated_at)}
                      </p>
                    </button>
                  ))}
                </div>
                <Pagination meta={meta} onPageChange={setPage} />
              </>
            )}
          </div>
        </div>

        <div className="lg:col-span-6">
          {detailLoading ? (
            <DetailPanelSkeleton />
          ) : !detail ? (
            <EmptyState
              title="Pilih tiket"
              description="Pilih salah satu tiket untuk memperbarui progres lapangan dan mengunggah foto bukti selesai."
            />
          ) : (
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-5">
              <div className="border-b border-[#E2E8F0] pb-3 space-y-1">
                <div className="flex items-center justify-between">
                  <span className="font-mono text-xs text-[#64748B]">
                    #{detail.ticket.ticket_code}
                  </span>
                  <TicketStatusBadge status={detail.ticket.status} />
                </div>
                <h3 className="text-base font-bold text-[#0F172A]">
                  {detail.ticket.title}
                </h3>
                <p className="text-xs text-[#475569]">{detail.ticket.description}</p>
              </div>

              {(detail.ticket.status === "DISPATCHED" ||
                detail.ticket.status === "IN_PROGRESS" ||
                detail.ticket.status === "REOPENED") && (
                <form onSubmit={submitProgress} className="space-y-3">
                  <Textarea
                    id="dept-progress"
                    label="Update Progres Lapangan"
                    placeholder="Contoh: Tim sudah melakukan penambalan atap dan uji siram air."
                    value={progressNote}
                    onChange={(e) => setProgressNote(e.target.value)}
                  />
                  <Input
                    id="dept-internal"
                    label="Catatan Internal (khusus PIC & Dept)"
                    value={internalNote}
                    onChange={(e) => setInternalNote(e.target.value)}
                  />
                  <div className="space-y-1">
                    <label
                      htmlFor="work-proof"
                      className="block text-xs font-medium text-[#0F172A]"
                    >
                      Foto Bukti Pekerjaan (opsional, JPEG/PNG/WebP, maks 5 MB)
                    </label>
                    <input
                      id="work-proof"
                      type="file"
                      accept="image/jpeg,image/png,image/webp"
                      onChange={(e) => setProofFile(e.target.files?.[0] || null)}
                      className="block w-full text-xs text-[#475569] file:mr-3 file:rounded-[8px] file:border file:border-[#E2E8F0] file:bg-white file:px-3 file:py-2 file:text-xs"
                    />
                  </div>
                  {msg && (
                    <p
                      className={`text-xs font-medium ${
                        msg.type === "ok" ? "text-[#047857]" : "text-[#DC2626]"
                      }`}
                    >
                      {msg.text}
                    </p>
                  )}
                  <Button type="submit" loading={busy} size="sm" className="w-full">
                    <Upload className="h-4 w-4" strokeWidth={1.5} />
                    Simpan Progres & Bukti
                  </Button>
                </form>
              )}

              <div className="space-y-2 border-t border-[#E2E8F0] pt-3">
                <h4 className="text-xs font-bold uppercase tracking-wider text-[#64748B]">
                  Lampiran
                </h4>
                <AttachmentGallery
                  ticketId={detail.ticket.id}
                  attachments={detail.attachments}
                />
              </div>

              <div className="space-y-2 border-t border-[#E2E8F0] pt-3">
                <h4 className="text-xs font-bold uppercase tracking-wider text-[#64748B]">
                  Riwayat Timeline
                </h4>
                <TicketTimeline logs={detail.logs} showInternalNote />
              </div>
            </div>
          )}
        </div>
      </div>
    </DepartmentShell>
  );
}
