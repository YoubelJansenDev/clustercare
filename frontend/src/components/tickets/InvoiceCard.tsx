"use client";

import React, { useState } from "react";
import { Upload, ExternalLink, Copy, Check } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/FormFields";
import { InvoiceStatusBadge } from "@/components/ui/StatusBadge";
import { renovationService } from "@/services/renovationService";
import { formatDateID, formatRupiah } from "@/utils/format";
import { paymentProofMetaSchema } from "@/utils/validation";
import type { RenovationInvoice } from "@/types";

export function InvoiceCard({
  invoice,
  canUploadProof = false,
  onUpdated,
}: {
  invoice: RenovationInvoice;
  canUploadProof?: boolean;
  onUpdated?: () => void;
}) {
  const [senderName, setSenderName] = useState("");
  const [transferDate, setTransferDate] = useState(
    new Date().toISOString().slice(0, 10)
  );
  const [file, setFile] = useState<File | null>(null);
  const [uploading, setUploading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const allowUpload =
    canUploadProof &&
    (invoice.status === "ISSUED" || invoice.status === "REJECTED");

  async function handleCopyAccount() {
    await navigator.clipboard.writeText("8290482910");
    setCopied(true);
    setTimeout(() => setCopied(false), 1800);
  }

  async function handleUpload(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = paymentProofMetaSchema.safeParse({
      sender_name: senderName,
      transfer_date: transferDate,
    });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Data transfer belum lengkap.");
      return;
    }
    if (!file) {
      setError("Pilih file bukti transfer terlebih dahulu (JPEG/PNG/WebP/PDF, maks 5 MB).");
      return;
    }

    setUploading(true);
    try {
      await renovationService.uploadPaymentProof(
        invoice.id,
        senderName,
        transferDate,
        file
      );
      setSenderName("");
      setFile(null);
      onUpdated?.();
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Gagal mengunggah bukti transfer."
      );
    } finally {
      setUploading(false);
    }
  }

  async function openProof(proofId: string) {
    try {
      const url = await renovationService.getPaymentProofUrl(invoice.id, proofId);
      window.open(url, "_blank", "noopener,noreferrer");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal membuka bukti bayar.");
    }
  }

  return (
    <div className="rounded-[12px] border border-[#E2E8F0] bg-white p-4 space-y-4">
      <div className="flex flex-wrap items-start justify-between gap-2">
        <div>
          <p className="font-mono text-xs font-medium text-[#64748B]">
            {invoice.invoice_number}
          </p>
          <h4 className="text-sm font-semibold text-[#0F172A]">
            Rincian Biaya Izin Renovasi
          </h4>
        </div>
        <InvoiceStatusBadge status={invoice.status} />
      </div>

      {invoice.items && invoice.items.length > 0 && (
        <div className="divide-y divide-[#E2E8F0] rounded-[8px] border border-[#E2E8F0] bg-[#F8FAFC] px-3">
          {invoice.items.map((item) => (
            <div
              key={item.id}
              className="flex items-center justify-between gap-3 py-2.5 text-xs"
            >
              <div>
                <p className="font-medium text-[#0F172A]">
                  {item.item_name_snapshot}
                </p>
                <p className="text-[#64748B]">
                  {item.quantity} × {formatRupiah(item.unit_price_snapshot)}
                  {item.is_deposit_snapshot ? " · Deposit" : ""}
                </p>
              </div>
              <span className="font-mono font-medium text-[#0F172A]">
                {formatRupiah(item.line_total_idr)}
              </span>
            </div>
          ))}
        </div>
      )}

      <div className="space-y-1.5 border-t border-[#E2E8F0] pt-3 text-xs">
        <div className="flex justify-between text-[#475569]">
          <span>Subtotal Biaya Izin</span>
          <span className="font-mono">{formatRupiah(invoice.subtotal_idr)}</span>
        </div>
        <div className="flex justify-between text-[#475569]">
          <span>Deposit Jaminan</span>
          <span className="font-mono">{formatRupiah(invoice.deposit_idr)}</span>
        </div>
        <div className="flex justify-between border-t border-[#E2E8F0] pt-2 text-sm font-bold text-[#0F172A]">
          <span>Total Tagihan</span>
          <span className="font-mono text-[#059669]">
            {formatRupiah(invoice.total_idr)}
          </span>
        </div>
      </div>

      {invoice.rejection_reason && (
        <div className="rounded-[8px] border border-[#FCA5A5] bg-[#FEE2E2] px-3 py-2 text-xs text-[#B91C1C]">
          <strong>Alasan penolakan:</strong> {invoice.rejection_reason}
        </div>
      )}

      {allowUpload && (
        <div className="space-y-3 border-t border-[#E2E8F0] pt-3">
          <div className="flex items-center justify-between rounded-[8px] bg-[#F8FAFC] border border-[#E2E8F0] px-3 py-2.5 text-xs">
            <div>
              <p className="font-semibold text-[#0F172A]">
                BCA · Estate ClusterCare
              </p>
              <p className="font-mono text-[#475569]">8290-4829-10</p>
            </div>
            <button
              type="button"
              onClick={handleCopyAccount}
              className="inline-flex items-center gap-1 rounded-[8px] border border-[#E2E8F0] bg-white px-2.5 py-1.5 text-xs font-medium text-[#0F172A] hover:bg-[#F1F5F9] cursor-pointer"
            >
              {copied ? (
                <>
                  <Check className="h-3.5 w-3.5 text-[#16A34A]" strokeWidth={1.5} />
                  Tersalin
                </>
              ) : (
                <>
                  <Copy className="h-3.5 w-3.5" strokeWidth={1.5} />
                  Salin
                </>
              )}
            </button>
          </div>

          <form onSubmit={handleUpload} className="space-y-3">
            <Input
              id={`sender-${invoice.id}`}
              label="Nama Pengirim Rekening"
              placeholder="Sesuai nama di bukti transfer"
              value={senderName}
              onChange={(e) => setSenderName(e.target.value)}
            />
            <Input
              id={`date-${invoice.id}`}
              label="Tanggal Transfer"
              type="date"
              value={transferDate}
              onChange={(e) => setTransferDate(e.target.value)}
            />
            <div className="space-y-1.5">
              <label
                htmlFor={`proof-${invoice.id}`}
                className="block text-sm font-medium text-[#0F172A]"
              >
                File Bukti Transfer (JPEG/PNG/WebP/PDF, maks 5 MB)
              </label>
              <input
                id={`proof-${invoice.id}`}
                type="file"
                accept="image/jpeg,image/png,image/webp,application/pdf"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
                className="block w-full text-xs text-[#475569] file:mr-3 file:rounded-[8px] file:border file:border-[#E2E8F0] file:bg-white file:px-3 file:py-2 file:text-xs file:font-medium file:text-[#0F172A] hover:file:bg-[#F8FAFC]"
              />
            </div>
            {error && <p className="text-xs font-medium text-[#DC2626]">{error}</p>}
            <Button type="submit" loading={uploading} className="w-full">
              <Upload className="h-4 w-4" strokeWidth={1.5} />
              Unggah Bukti Transfer
            </Button>
          </form>
        </div>
      )}

      {invoice.payment_proofs && invoice.payment_proofs.length > 0 && (
        <div className="space-y-2 border-t border-[#E2E8F0] pt-3">
          <p className="text-xs font-semibold text-[#0F172A]">
            Riwayat Bukti Transfer
          </p>
          {invoice.payment_proofs.map((p) => (
            <button
              key={p.id}
              type="button"
              onClick={() => openProof(p.id)}
              className="flex w-full items-center justify-between rounded-[8px] border border-[#E2E8F0] bg-[#F8FAFC] px-3 py-2 text-xs hover:border-[#059669] cursor-pointer"
            >
              <span>
                <strong className="text-[#0F172A]">{p.sender_name}</strong> ·{" "}
                {formatDateID(p.transfer_date)}
              </span>
              <span className="inline-flex items-center gap-1 text-[#059669]">
                Lihat <ExternalLink className="h-3.5 w-3.5" strokeWidth={1.5} />
              </span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}
