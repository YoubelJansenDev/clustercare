"use client";

import React, { useState } from "react";
import { FileText, Image as ImageIcon, ExternalLink } from "lucide-react";
import { ticketService } from "@/services/ticketService";
import { formatFileSize } from "@/utils/format";
import type { TicketAttachment } from "@/types";

const TYPE_LABEL: Record<string, string> = {
  COMPLAINT_PHOTO: "Foto Laporan",
  RENOVATION_PLAN: "Dokumen Rencana",
  WORK_PROOF: "Bukti Selesai",
  REOPEN_PROOF: "Foto Perbaikan Ulang",
};

export function AttachmentGallery({
  ticketId,
  attachments,
}: {
  ticketId: string;
  attachments: TicketAttachment[];
}) {
  const [urls, setUrls] = useState<Record<string, string>>({});
  const [loadingId, setLoadingId] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  if (!attachments.length) {
    return <p className="text-xs text-[#64748B]">Belum ada lampiran file.</p>;
  }

  async function openAttachment(att: TicketAttachment) {
    setError(null);
    setLoadingId(att.id);
    try {
      const url = urls[att.id] || (await ticketService.getAttachmentUrl(ticketId, att.id));
      setUrls((prev) => ({ ...prev, [att.id]: url }));
      window.open(url, "_blank", "noopener,noreferrer");
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal membuka lampiran.");
    } finally {
      setLoadingId(null);
    }
  }

  return (
    <div className="space-y-2">
      {error && <p className="text-xs text-[#DC2626]">{error}</p>}
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
        {attachments.map((att) => {
          const isPdf = att.mime_type === "application/pdf";
          return (
            <button
              key={att.id}
              type="button"
              onClick={() => openAttachment(att)}
              disabled={loadingId === att.id}
              className="flex items-center justify-between gap-2 rounded-[8px] border border-[#E2E8F0] bg-[#F8FAFC] px-3 py-2 text-left hover:border-[#059669] transition-colors cursor-pointer disabled:opacity-60"
            >
              <div className="flex items-center gap-2 min-w-0">
                {isPdf ? (
                  <FileText className="h-4 w-4 shrink-0 text-[#059669]" strokeWidth={1.5} />
                ) : (
                  <ImageIcon className="h-4 w-4 shrink-0 text-[#059669]" strokeWidth={1.5} />
                )}
                <div className="min-w-0">
                  <p className="truncate text-xs font-medium text-[#0F172A]">
                    {TYPE_LABEL[att.attachment_type] || att.attachment_type}
                  </p>
                  <p className="text-[11px] text-[#64748B]">
                    {att.mime_type.split("/")[1]?.toUpperCase()} ·{" "}
                    {formatFileSize(att.file_size_bytes)}
                  </p>
                </div>
              </div>
              <ExternalLink className="h-3.5 w-3.5 shrink-0 text-[#64748B]" strokeWidth={1.5} />
            </button>
          );
        })}
      </div>
    </div>
  );
}
