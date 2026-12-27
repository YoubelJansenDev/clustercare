import type {
  ComplexityLevel,
  InvoiceStatus,
  TicketCategory,
  TicketStatus,
} from "@/types";

export function formatRupiah(amount: number): string {
  const safe = Number.isFinite(amount) ? Math.round(amount) : 0;
  return new Intl.NumberFormat("id-ID", {
    style: "currency",
    currency: "IDR",
    maximumFractionDigits: 0,
  }).format(safe);
}

export function formatDateTimeID(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  }).format(d);
}

export function formatDateID(iso: string): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso;
  return new Intl.DateTimeFormat("id-ID", {
    day: "2-digit",
    month: "short",
    year: "numeric",
  }).format(d);
}

export const CATEGORY_LABELS: Record<TicketCategory, string> = {
  UNIT_COMPLAINT: "Komplain Unit",
  PUBLIC_FACILITY: "Fasilitas Umum",
  MINOR_RENOVATION: "Renovasi Minor",
  MAJOR_RENOVATION: "Renovasi Mayor",
};

export const COMPLEXITY_LABELS: Record<ComplexityLevel, string> = {
  LOW: "Ringan",
  MEDIUM: "Sedang",
  HIGH: "Tinggi",
  STRUCTURAL: "Struktural",
};

export interface StatusMeta {
  label: string;
  bgClass: string;
  textClass: string;
}

// Color mappings follow docs/DESIGN_SYSTEM.md §02 strictly
export const TICKET_STATUS_META: Record<TicketStatus, StatusMeta> = {
  OPEN: {
    label: "Baru Diterima",
    bgClass: "bg-[#F1F5F9]",
    textClass: "text-[#334155]",
  },
  UNDER_REVIEW: {
    label: "Sedang Direview PIC",
    bgClass: "bg-[#FEF3C7]",
    textClass: "text-[#B45309]",
  },
  AWAITING_PAYMENT: {
    label: "Menunggu Pembayaran",
    bgClass: "bg-[#FEF3C7]",
    textClass: "text-[#B45309]",
  },
  PAYMENT_VERIFICATION: {
    label: "Verifikasi Pembayaran",
    bgClass: "bg-[#FEF3C7]",
    textClass: "text-[#B45309]",
  },
  DISPATCHED: {
    label: "Dikirim ke Departemen",
    bgClass: "bg-[#E0F2FE]",
    textClass: "text-[#0369A1]",
  },
  IN_PROGRESS: {
    label: "Sedang Dikerjakan",
    bgClass: "bg-[#E0F2FE]",
    textClass: "text-[#0369A1]",
  },
  PENDING_RESIDENT_CONFIRMATION: {
    label: "Menunggu Konfirmasi Anda",
    bgClass: "bg-[#FEF3C7]",
    textClass: "text-[#B45309]",
  },
  COMPLETED: {
    label: "Selesai",
    bgClass: "bg-[#DCFCE7]",
    textClass: "text-[#15803D]",
  },
  REOPENED: {
    label: "Dibuka Ulang (Belum Beres)",
    bgClass: "bg-[#FEE2E2]",
    textClass: "text-[#B91C1C]",
  },
  REJECTED: {
    label: "Ditolak",
    bgClass: "bg-[#FEE2E2]",
    textClass: "text-[#B91C1C]",
  },
};

export const INVOICE_STATUS_META: Record<InvoiceStatus, StatusMeta> = {
  ISSUED: {
    label: "Menunggu Pembayaran",
    bgClass: "bg-[#FEF3C7]",
    textClass: "text-[#B45309]",
  },
  PROOF_UPLOADED: {
    label: "Menunggu Verifikasi PIC",
    bgClass: "bg-[#E0F2FE]",
    textClass: "text-[#0369A1]",
  },
  VERIFIED: {
    label: "Lunas Terverifikasi",
    bgClass: "bg-[#DCFCE7]",
    textClass: "text-[#15803D]",
  },
  REJECTED: {
    label: "Bukti Ditolak",
    bgClass: "bg-[#FEE2E2]",
    textClass: "text-[#B91C1C]",
  },
};

export function isRenovationCategory(category: TicketCategory): boolean {
  return category === "MINOR_RENOVATION" || category === "MAJOR_RENOVATION";
}

export function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
