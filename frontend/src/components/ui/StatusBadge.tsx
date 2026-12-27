import React from "react";
import { INVOICE_STATUS_META, TICKET_STATUS_META } from "@/utils/format";
import type { InvoiceStatus, TicketStatus } from "@/types";

export function TicketStatusBadge({ status }: { status: TicketStatus }) {
  const meta = TICKET_STATUS_META[status] ?? {
    label: status,
    bgClass: "bg-[#F1F5F9]",
    textClass: "text-[#334155]",
  };
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium whitespace-nowrap ${meta.bgClass} ${meta.textClass}`}
    >
      {meta.label}
    </span>
  );
}

export function InvoiceStatusBadge({ status }: { status: InvoiceStatus }) {
  const meta = INVOICE_STATUS_META[status] ?? {
    label: status,
    bgClass: "bg-[#F1F5F9]",
    textClass: "text-[#334155]",
  };
  return (
    <span
      className={`inline-flex items-center rounded-full px-2.5 py-1 text-xs font-medium whitespace-nowrap ${meta.bgClass} ${meta.textClass}`}
    >
      {meta.label}
    </span>
  );
}
