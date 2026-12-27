"use client";

import React, { useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { useAuth, roleHomePath } from "@/hooks/useAuth";
import { Button } from "@/components/ui/Button";
import { Input } from "@/components/ui/FormFields";
import { loginSchema } from "@/utils/validation";

export default function LoginPage() {
  const { login } = useAuth();
  const router = useRouter();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    const parsed = loginSchema.safeParse({ email, password });
    if (!parsed.success) {
      setError(parsed.error.issues[0]?.message || "Periksa kembali input Anda.");
      return;
    }

    setLoading(true);
    try {
      const user = await login(email, password);
      router.replace(roleHomePath(user.role));
    } catch (err) {
      setError(
        err instanceof Error ? err.message : "Email atau kata sandi salah."
      );
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#F8FAFC] px-4 py-10">
      <div className="w-full max-w-md rounded-[12px] border border-[#E2E8F0] bg-white p-6 sm:p-8 space-y-6">
        <div className="space-y-2 text-center">
          <Link href="/" className="inline-flex items-center gap-2">
            <div className="flex h-10 w-10 items-center justify-center rounded-[8px] bg-[#059669] text-white">
              <ShieldCheck className="h-5 w-5" strokeWidth={1.5} />
            </div>
            <span className="text-xl font-bold text-[#0F172A]">ClusterCare</span>
          </Link>
          <h1 className="text-xl font-bold text-[#0F172A]">Masuk ke Akun Anda</h1>
          <p className="text-sm text-[#64748B]">
            Untuk Penghuni, Admin/PIC, dan Staf Departemen
          </p>
        </div>

        <form onSubmit={handleSubmit} className="space-y-4">
          <Input
            id="email"
            label="Alamat Email"
            type="email"
            autoComplete="email"
            placeholder="nama@email.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
          />
          <Input
            id="password"
            label="Kata Sandi"
            type="password"
            autoComplete="current-password"
            placeholder="Masukkan kata sandi"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
          {error && (
            <div className="rounded-[8px] border border-[#FCA5A5] bg-[#FEE2E2] px-3 py-2 text-xs font-medium text-[#B91C1C]">
              {error}
            </div>
          )}
          <Button type="submit" loading={loading} className="w-full">
            Masuk
          </Button>
        </form>

        <div className="flex items-center justify-between text-xs text-[#64748B]">
          <Link href="/forgot-password" className="text-[#059669] hover:underline">
            Lupa kata sandi?
          </Link>
          <span>
            Belum punya akun?{" "}
            <Link
              href="/register"
              className="font-semibold text-[#059669] hover:underline"
            >
              Daftar Penghuni
            </Link>
          </span>
        </div>
      </div>
    </div>
  );
}
