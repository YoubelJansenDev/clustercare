"use client";

import React, { useState } from "react";
import { CheckCircle2, RotateCcw } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Textarea } from "@/components/ui/FormFields";
import { ticketService } from "@/services/ticketService";
import { reopenSchema } from "@/utils/validation";

export function ResidentConfirmationCard({
  ticketId,
  onSuccess,
}: {
  ticketId: string;
  onSuccess: () => void;
}) {
  const [mode, setMode] = useState<"idle" | "resolve" | "reopen">("idle");
  const [rating, setRating] = useState(5);
  const [feedback, setFeedback] = useState("");
  const [reason, setReason] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submitResolved() {
    setError(null);
    setLoading(true);
    try {
      await ticketService.confirm(ticketId, {
        is_resolved: true,
        rating,
        feedback,
      });
      onSuccess();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal menyimpan konfirmasi.");
    } finally {
      setLoading(false);
    }
  }

  async function submitReopen() {
    setError(null);
    const parsed = reopenSchema.safeParse({ reason });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Alasan wajib diisi.");
      return;
    }
    setLoading(true);
    try {
      await ticketService.confirm(ticketId, {
        is_resolved: false,
        reason,
      });
      onSuccess();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Gagal membuka ulang tiket.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="rounded-[12px] border border-[#059669]/30 bg-[#ECFDF5] p-4 space-y-3">
      <div>
        <h4 className="text-sm font-semibold text-[#0F172A]">
          Konfirmasi Penyelesaian Pekerjaan
        </h4>
        <p className="mt-0.5 text-xs text-[#475569]">
          PIC menyatakan pekerjaan telah selesai. Apakah di lapangan benar-benar sudah beres?
        </p>
      </div>

      {error && <p className="text-xs font-medium text-[#DC2626]">{error}</p>}

      {mode === "idle" && (
        <div className="flex flex-wrap gap-2">
          <Button size="sm" onClick={() => setMode("resolve")}>
            <CheckCircle2 className="h-4 w-4" strokeWidth={1.5} />
            Ya, Sudah Beres
          </Button>
          <Button
            variant="danger-outline"
            size="sm"
            onClick={() => setMode("reopen")}
          >
            <RotateCcw className="h-4 w-4" strokeWidth={1.5} />
            Belum Beres
          </Button>
        </div>
      )}

      {mode === "resolve" && (
        <div className="space-y-3 rounded-[8px] bg-white p-3 border border-[#E2E8F0]">
          <div className="flex items-center gap-2">
            <span className="text-xs font-medium text-[#0F172A]">Penilaian:</span>
            {[1, 2, 3, 4, 5].map((n) => (
              <button
                key={n}
                type="button"
                onClick={() => setRating(n)}
                className={`h-7 w-7 rounded-[8px] text-xs font-semibold cursor-pointer ${
                  n <= rating
                    ? "bg-[#059669] text-white"
                    : "bg-[#F1F5F9] text-[#475569]"
                }`}
              >
                {n}
              </button>
            ))}
          </div>
          <Textarea
            label="Catatan (opsional)"
            placeholder="Misal: Perbaikan rapi dan cepat"
            value={feedback}
            onChange={(e) => setFeedback(e.target.value)}
          />
          <div className="flex gap-2">
            <Button size="sm" loading={loading} onClick={submitResolved}>
              Konfirmasi Selesai
            </Button>
            <Button variant="secondary" size="sm" onClick={() => setMode("idle")}>
              Batal
            </Button>
          </div>
        </div>
      )}

      {mode === "reopen" && (
        <div className="space-y-3 rounded-[8px] bg-white p-3 border border-[#FCA5A5]">
          <Textarea
            label="Alasan pekerjaan belum beres"
            placeholder="Jelaskan bagian yang masih bermasalah..."
            value={reason}
            onChange={(e) => setReason(e.target.value)}
          />
          <div className="flex gap-2">
            <Button
              variant="danger"
              size="sm"
              loading={loading}
              onClick={submitReopen}
            >
              Ajukan Perbaikan Ulang
            </Button>
            <Button variant="secondary" size="sm" onClick={() => setMode("idle")}>
              Batal
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
