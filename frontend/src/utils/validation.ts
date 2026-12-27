import { z } from "zod";

export const loginSchema = z.object({
  email: z.string().email("Format email tidak valid"),
  password: z.string().min(1, "Kata sandi wajib diisi"),
});

export const registerSchema = z.object({
  full_name: z.string().min(2, "Nama lengkap minimal 2 karakter").max(120),
  email: z.string().email("Format email tidak valid").max(160),
  phone: z.string().min(8, "Nomor telepon minimal 8 digit").max(32),
  password: z.string().min(8, "Kata sandi minimal 8 karakter").max(128),
  cluster_id: z.string().uuid("Pilih cluster terlebih dahulu"),
  block: z.string().min(1, "Blok wajib diisi").max(16),
  house_number: z.string().min(1, "Nomor rumah wajib diisi").max(16),
});

export const createTicketSchema = z.object({
  category: z.enum([
    "UNIT_COMPLAINT",
    "PUBLIC_FACILITY",
    "MINOR_RENOVATION",
    "MAJOR_RENOVATION",
  ]),
  title: z.string().min(5, "Judul laporan minimal 5 karakter").max(180),
  description: z
    .string()
    .min(10, "Jelaskan detail keluhan/renovasi minimal 10 karakter")
    .max(2000),
  location_detail: z.string().max(200).optional(),
});

export const reopenSchema = z.object({
  reason: z
    .string()
    .min(5, "Jelaskan bagian yang belum beres minimal 5 karakter")
    .max(500),
});

export const feeCatalogSchema = z.object({
  renovation_type: z.enum(["MINOR", "MAJOR"]),
  complexity_level: z.enum(["LOW", "MEDIUM", "HIGH", "STRUCTURAL"]),
  item_name: z.string().min(3, "Nama item minimal 3 karakter").max(160),
  description: z.string().max(500).optional(),
  unit_price_idr: z
    .number()
    .int("Nominal harus berupa bilangan bulat Rupiah")
    .min(0, "Nominal tidak boleh negatif"),
  is_deposit: z.boolean(),
});

export const paymentProofMetaSchema = z.object({
  sender_name: z.string().min(2, "Nama pengirim minimal 2 karakter").max(120),
  transfer_date: z
    .string()
    .regex(/^\d{4}-\d{2}-\d{2}$/, "Format tanggal transfer wajib YYYY-MM-DD"),
});
