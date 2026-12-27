"use client";

import React from "react";
import { AlertCircle, Inbox, ChevronLeft, ChevronRight } from "lucide-react";
import { Button } from "./Button";
import type { PaginationMeta } from "@/types";

export function EmptyState({
  title,
  description,
  action,
}: {
  title: string;
  description: string;
  action?: React.ReactNode;
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-[12px] border border-[#E2E8F0] bg-white px-6 py-12 text-center">
      <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-full bg-[#F1F5F9]">
        <Inbox className="h-6 w-6 text-[#64748B]" strokeWidth={1.5} />
      </div>
      <h3 className="text-base font-semibold text-[#0F172A]">{title}</h3>
      <p className="mt-1 max-w-sm text-sm text-[#64748B]">{description}</p>
      {action && <div className="mt-5">{action}</div>}
    </div>
  );
}

export function ErrorState({
  message = "Gagal memuat data. Silakan coba lagi.",
  onRetry,
}: {
  message?: string;
  onRetry?: () => void;
}) {
  return (
    <div className="flex flex-col items-center justify-center rounded-[12px] border border-[#FCA5A5] bg-[#FEF2F2] px-6 py-10 text-center">
      <AlertCircle className="mb-3 h-8 w-8 text-[#DC2626]" strokeWidth={1.5} />
      <h3 className="text-base font-semibold text-[#0F172A]">Terjadi Kendala</h3>
      <p className="mt-1 max-w-md text-sm text-[#475569]">{message}</p>
      {onRetry && (
        <Button variant="secondary" size="sm" onClick={onRetry} className="mt-4">
          Coba Lagi
        </Button>
      )}
    </div>
  );
}

export function Pagination({
  meta,
  onPageChange,
}: {
  meta: PaginationMeta;
  onPageChange: (page: number) => void;
}) {
  if (meta.total_pages <= 1 && meta.total === 0) return null;
  const start = meta.total === 0 ? 0 : (meta.page - 1) * meta.limit + 1;
  const end = Math.min(meta.page * meta.limit, meta.total);

  return (
    <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[#E2E8F0] pt-4 text-sm text-[#64748B]">
      <span>
        Menampilkan <strong className="text-[#0F172A]">{start}–{end}</strong> dari{" "}
        <strong className="text-[#0F172A]">{meta.total}</strong> data
      </span>
      <div className="flex items-center gap-2">
        <Button
          variant="secondary"
          size="sm"
          disabled={meta.page <= 1}
          onClick={() => onPageChange(meta.page - 1)}
          aria-label="Halaman sebelumnya"
        >
          <ChevronLeft className="h-4 w-4" strokeWidth={1.5} />
          Sebelumnya
        </Button>
        <span className="px-2 text-xs font-medium text-[#0F172A]">
          {meta.page} / {Math.max(1, meta.total_pages)}
        </span>
        <Button
          variant="secondary"
          size="sm"
          disabled={meta.page >= meta.total_pages}
          onClick={() => onPageChange(meta.page + 1)}
          aria-label="Halaman berikutnya"
        >
          Berikutnya
          <ChevronRight className="h-4 w-4" strokeWidth={1.5} />
        </Button>
      </div>
    </div>
  );
}
