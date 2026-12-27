"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { ResidentShell } from "@/components/layout/ResidentShell";
import { InvoiceCard } from "@/components/tickets/InvoiceCard";
import { TicketListSkeleton } from "@/components/ui/Skeleton";
import { EmptyState, ErrorState, Pagination } from "@/components/ui/States";
import { renovationService } from "@/services/renovationService";
import type { PaginationMeta, RenovationInvoice } from "@/types";

export default function ResidentInvoicesPage() {
  const [invoices, setInvoices] = useState<RenovationInvoice[]>([]);
  const [meta, setMeta] = useState<PaginationMeta>({
    page: 1,
    limit: 20,
    total: 0,
    total_pages: 0,
  });
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await renovationService.listResidentInvoices(page, 20);
      setInvoices(res.data);
      setMeta(res.meta);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal memuat tagihan renovasi.");
    } finally {
      setLoading(false);
    }
  }, [page]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <ResidentShell title="Izin Renovasi & Tagihan">
      <div className="mx-auto max-w-3xl space-y-4">
        {error ? (
          <ErrorState message={error} onRetry={load} />
        ) : loading ? (
          <TicketListSkeleton rows={3} />
        ) : invoices.length === 0 ? (
          <EmptyState
            title="Belum ada tagihan izin renovasi"
            description="Tagihan akan muncul di sini setelah PIC meninjau pengajuan izin renovasi minor atau mayor Anda."
          />
        ) : (
          <>
            {invoices.map((inv) => (
              <div key={inv.id} className="space-y-1.5">
                {inv.ticket_id && (
                  <Link
                    href={`/resident/tickets/${inv.ticket_id}`}
                    className="text-xs font-medium text-[#059669] hover:underline"
                  >
                    #{inv.ticket_code} — {inv.ticket_title}
                  </Link>
                )}
                <InvoiceCard invoice={inv} canUploadProof onUpdated={() => void load()} />
              </div>
            ))}
            <Pagination meta={meta} onPageChange={setPage} />
          </>
        )}
      </div>
    </ResidentShell>
  );
}
