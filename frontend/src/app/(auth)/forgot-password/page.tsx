"use client";

import React, { useState } from "react";
import Link from "next/link";
import { ShieldCheck } from "lucide-react";
import { authService } from "@/services/authService";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/FormFields";

export default function ForgotPasswordPage() {
  const [email, setEmail] = useState("");
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setMessage(null);
    setLoading(true);
    try {
      const res = await authService.forgotPassword(email);
      setMessage(res.message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Gagal mengirim permintaan.");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 py-10">
      <div className="w-full max-w-md rounded-[12px] border border-[#E2E8F0] bg-white p-6 sm:p-8 space-y-6">
        <div className="space-y-2 text-center">
          <div className="inline-flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#059669] text-white">
            <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
          </div>
          <h1 className="text-xl font-bold text-[#0F172A]">Lupa Kata Sandi</h1>
          <p className="text-sm text-[#64748B]">
            Masukkan email terdaftar untuk menerima tautan reset kata sandi.
          </p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            id="email"
            label="Alamat Email"
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="nama@email.com"
          />
          {error && <p className="text-xs font-medium text-[#DC2626]">{error}</p>}
          {message && (
            <div className="rounded-[8px] border border-[#059669]/30 bg-[#ECFDF5] px-3 py-2 text-xs text-[#047857]">
              {message}
            </div>
          )}
          <Button type="submit" loading={loading} className="w-full">
            Kirim Tautan Reset
          </Button>
        </form>

        <p className="text-center text-xs">
          <Link href="/login" className="text-[#059669] hover:underline">
            Kembali ke halaman masuk
          </Link>
        </p>
      </div>
    </div>
  );
}
