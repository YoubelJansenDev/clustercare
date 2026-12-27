"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { ResidentShell } from "@/components/layout/ResidentShell";
import { TicketStatusBadge } from "@/components/ui/StatusBadge";
import { DetailPanelSkeleton } from "@/components/ui/Skeleton";
import { ErrorState } from "@/components/ui/States";
import { TicketTimeline } from "@/components/tickets/TicketTimeline";
import { AttachmentGallery } from "@/components/tickets/AttachmentGallery";
import { ResidentConfirmationCard } from "@/components/tickets/ResidentConfirmationCard";
import { InvoiceCard } from "@/components/tickets/InvoiceCard";
import { ticketService } from "@/services/ticketService";
import { CATEGORY_LABELS, formatDateTimeID } from "@/utils/format";
import type { TicketDetail } from "@/types";

export default function ResidentTicketDetailPage() {
  const params = useParams<{ id: string }>();
  const ticketId = params?.id || "";

  const [detail, setDetail] = useState<TicketDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    if (!ticketId) return;
    setLoading(true);
    setError(null);
    try {
      const data = await ticketService.getDetail(ticketId);
      setDetail(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat detail tiket.");
    } finally {
      setLoading(false);
    }
  }, [ticketId]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <ResidentShell title="Detail Tiket">
      <div className="mx-auto max-w-2xl space-y-4">
        <Link
          href="/resident"
          className="inline-flex items-center gap-1.5 text-sm font-medium text-[#475569] hover:text-[#0F172A]"
        >
          <ArrowLeft className="h-4 w-4" strokeWidth={1.5} />
          Kembali ke Daftar Tiket
        </Link>

        {loading ? (
          <DetailPanelSkeleton />
        ) : error || !detail ? (
          <ErrorState message={error || "Tiket tidak ditemukan."} onRetry={load} />
        ) : (
          <div className="space-y-4">
            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-2">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="font-mono text-xs font-medium text-[#64748B]">
                  #{detail.ticket.ticket_code}
                </span>
                <TicketStatusBadge status={detail.ticket.status} />
              </div>
              <h2 className="text-lg font-bold text-[#0F172A]">
                {detail.ticket.title}
              </h2>
              <p className="text-xs text-[#64748B]">
                {CATEGORY_LABELS[detail.ticket.category]} · Dibuat{" "}
                {formatDateTimeID(detail.ticket.created_at)}
              </p>
              {detail.ticket.location_detail && (
                <p className="text-xs text-[#475569]">
                  <strong>Lokasi:</strong> {detail.ticket.location_detail}
                </p>
              )}
              <p className="pt-2 text-sm text-[#475569]">
                {detail.ticket.description}
              </p>
            </div>

            {detail.ticket.status === "PENDING_RESIDENT_CONFIRMATION" && (
              <ResidentConfirmationCard
                ticketId={detail.ticket.id}
                onSuccess={() => void load()}
              />
            )}

            {detail.invoice && (
              <InvoiceCard
                invoice={detail.invoice}
                canUploadProof
                onUpdated={() => void load()}
              />
            )}

            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-4">
              <h3 className="text-sm font-semibold text-[#0F172A]">
                Status Pengerjaan
              </h3>
              <TicketTimeline logs={detail.logs} />
            </div>

            <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-5 space-y-3">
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
    </ResidentShell>
  );
}
