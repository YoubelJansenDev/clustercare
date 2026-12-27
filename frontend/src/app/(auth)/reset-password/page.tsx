"use client";

import React, { Suspense, useState } from "react";
import Link from "next/link";
import { useSearchParams } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { authService } from "@/services/authService";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/FormFields";

function ResetForm() {
  const searchParams = useSearchParams();
  const token = searchParams.get("token") || "";
  const [newPassword, setNewPassword] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setMessage(null);
    if (!token) {
      setError("Token reset tidak ditemukan pada tautan.");
      return;
    }
    if (newPassword.length < 8) {
      setError("Kata sandi baru minimal 8 karakter.");
      return;
    }
    setLoading(true);
    try {
      const res = await authService.resetPassword(token, newPassword);
      setMessage(res.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal mereset kata sandi.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <Input
        id="new_password"
        label="Kata Sandi Baru"
        type="password"
        placeholder="Minimal 8 karakter"
        value={newPassword}
        onChange={(e) => setNewPassword(e.target.value)}
      />
      {error && <p className="text-xs font-medium text-[#DC2626]">{error}</p>}
      {message && (
        <div className="rounded-[8px] border border-[#059669]/30 bg-[#ECFDF5] px-3 py-2 text-xs text-[#047857]">
          {message}
        </div>
      )}
      <Button type="submit" loading={loading} className="w-full">
        Simpan Kata Sandi Baru
      </Button>
    </form>
  );
}

export default function ResetPasswordPage() {
  return (
    <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 py-10">
      <div className="w-full max-w-md rounded-[12px] border border-[#E2E8F0] bg-white p-6 sm:p-8 space-y-6">
        <div className="space-y-2 text-center">
          <div className="inline-flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#059669] text-white">
            <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
          </div>
          <h1 className="text-xl font-bold text-[#0F172A]">Reset Kata Sandi</h1>
        </div>
        <Suspense fallback={<p className="text-center text-sm text-[#64748B]">Memuat...</p>}>
          <ResetForm />
        </Suspense>
        <p className="text-center text-xs">
          <Link href="/login" className="text-[#059669] hover:underline">
            Kembali ke halaman masuk
          </Link>
        </p>
      </div>
    </div>
  );
}
