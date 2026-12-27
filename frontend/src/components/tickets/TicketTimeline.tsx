"use client";

import React from "react";
import { CheckCircle2, Clock } from "lucide-react";
import { formatDateTimeID, TICKET_STATUS_META } from "@/utils/format";
import type { TicketStatusLog } from "@/types";

export function TicketTimeline({
  logs,
  showInternalNote = false,
}: {
  logs: TicketStatusLog[];
  showInternalNote?: boolean;
}) {
  if (!logs.length) {
    return (
      <p className="text-sm text-[#64748B]">Belum ada riwayat perubahan status.</p>
    );
  }

  return (
    <ol className="relative space-y-4 border-l-2 border-[#E2E8F0] pl-5">
      {logs.map((log, idx) => {
        const isLatest = idx === logs.length - 1;
        const meta = TICKET_STATUS_META[log.to_status];
        return (
          <li key={log.id} className="relative">
            <span
              className={`absolute -left-[27px] top-0.5 flex h-5 w-5 items-center justify-center rounded-full bg-white ${
                isLatest ? "text-[#059669]" : "text-[#16A34A]"
              }`}
            >
              {isLatest ? (
                <Clock className="h-4 w-4" strokeWidth={2} />
              ) : (
                <CheckCircle2 className="h-4 w-4" strokeWidth={2} />
              )}
            </span>
            <div className="space-y-1">
              <div className="flex flex-wrap items-center gap-2">
                <span className="text-sm font-semibold text-[#0F172A]">
                  {meta?.label || log.to_status}
                </span>
                <span className="text-xs text-[#64748B]">
                  {formatDateTimeID(log.created_at)}
                </span>
              </div>
              <p className="text-sm text-[#475569]">{log.public_note}</p>
              {showInternalNote && log.internal_note && (
                <p className="rounded-[8px] bg-[#F8FAFC] border border-[#E2E8F0] px-2.5 py-1.5 text-xs text-[#475569]">
                  <strong className="text-[#0F172A]">Catatan Internal:</strong>{" "}
                  {log.internal_note}
                </p>
              )}
              <p className="text-[11px] text-[#64748B]">Oleh: {log.actor_name}</p>
            </div>
          </li>
        );
      })}
    </ol>
  );
}
