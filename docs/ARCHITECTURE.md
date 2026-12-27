# Architecture — ClusterCare

## 01 System Overview
```text
Client (Browser Desktop & Mobile)
        │ HTTPS (TLS 1.3)
        ▼
Frontend (Next.js App Router — TypeScript + Tailwind CSS)
        │ HTTPS REST API (JSON + HttpOnly Cookie + CSRF Header)
        ▼
Backend API (Golang — Gin + Middleware Auth/RBAC/Rate-Limit/Validation)
   ├──► PostgreSQL 16+ (Data Relasional: User, Unit, Tiket, Log Status, Tarif & Tagihan Renovasi)
   ├──► Redis (Rate-Limiting Login/OTP & Antrean Background Job via Asynq)
   ├──► Object Storage (Cloudflare R2 / AWS S3 / MinIO — Foto Bukti, Denah, Bukti Transfer)
   └──► Worker Golang (Asynq — Kirim Email Notifikasi, Kompresi WebP, Ekspor Laporan)
```

## 02 Tech Stack

| Area | Teknologi / Alat yang Digunakan |
| :--- | :--- |
| Frontend | Next.js 15+ (App Router), React 19, TypeScript, Tailwind CSS, Lucide React, Zod |
| Backend | Go (Golang 1.23+), Gin HTTP Framework, `go-playground/validator/v10`, `rs/zerolog` |
| Database | PostgreSQL 16+ dengan driver `pgx/v5` (parameterized queries / `sqlc`) & `golang-migrate` |
| Autentikasi & Sesi | JWT / Session Token di `HttpOnly`, `Secure`, `SameSite=Lax` Cookie + Anti-CSRF Token + `Argon2id` (`golang.org/x/crypto/argon2`) |
| Object Storage | S3-Compatible: Cloudflare R2 / AWS S3 (Produksi), MinIO (Lokal) — terpisah dari server aplikasi |
| Background Jobs & Cache | Redis + Asynq (Golang distributed task queue) |
| Email Service | SMTP / Transactional Email (Resend / Postmark / SES) via Worker Golang dengan timeout 5–10 detik |
| Deployment & Proxy | Frontend di Vercel / Docker; Backend & Worker di VPS / Railway (Docker) di belakang Nginx Reverse Proxy (HTTPS + Security Headers + `autoindex off`) |

## 03 Project Structure
```text
complainticket/
├── frontend/                         # Aplikasi Next.js (Penghuni Mobile/Desktop, Admin/PIC, Staf Dept)
│   ├── public/                       # Aset statis publik (ikon, logo SVG/WebP)
│   └── src/
│       ├── app/                      # Next.js App Router (route groups: (auth), (resident), (admin), (department))
│       ├── components/               # Komponen UI reusable (ui/, tickets/, renovation/, layout/)
│       ├── hooks/                    # Custom React hooks (useAuth, useTickets, usePagination)
│       ├── services/                 # Klien pemanggilan API ke backend Go (terpusat & typed)
│       ├── types/                    # Definisi interface/type TypeScript (Ticket, User, Invoice, dll.)
│       └── utils/                    # Fungsi bantuan (format Rupiah, format tanggal, validator Zod)
├── backend/                          # API Server & Background Worker (Golang)
│   ├── cmd/
│   │   ├── api/                      # Entrypoint HTTP server (main.go)
│   │   └── worker/                   # Entrypoint Asynq background worker (main.go)
│   ├── internal/
│   │   ├── config/                   # Pemuatan & validasi variabel lingkungan (.env)
│   │   ├── routes/                   # Registrasi route API (/api/v1/...)
│   │   ├── handlers/                 # HTTP Controllers (binding request, response JSON terstandar)
│   │   ├── services/                 # Logika bisnis inti (state machine tiket, kalkulasi tarif renovasi server-side)
│   │   ├── middlewares/              # Auth Cookie/JWT, RBAC, Anti-CSRF, Rate-Limiter, Security Headers, Error Recovery
│   │   ├── repositories/             # Akses database PostgreSQL (parameterized queries / sqlc)
│   │   ├── models/                   # Struct domain & DTO request/response
│   │   ├── storage/                  # Integrasi S3/R2/MinIO + validasi magic bytes & UUID naming
│   │   └── jobs/                     # Definisi task & handler background job (email, kompresi WebP)
│   └── migrations/                   # File migrasi SQL berversi (golang-migrate) + dbeaver_setup.sql untuk DBeaver
├── docs/                             # Dokumentasi proyek
│   ├── PRD.md                        # Spesifikasi produk & alur bisnis
│   ├── DESIGN_SYSTEM.md              # Palet warna, tipografi, komponen UI
│   ├── ARCHITECTURE.md               # Arsitektur teknis & struktur proyek
│   ├── SECURITY.md                   # Kebijakan keamanan & 28 poin checklist
│   └── screenshots/                  # Tangkapan layar aplikasi jadi untuk README.md (Fase 3)
├── tampilan/                         # Referensi desain / mockup UI (User Mobile, User Desktop, Admin/PIC Desktop)
├── AGENTS.md                         # Aturan wajib AI Agent (di root proyek)
└── README.md                         # Dokumentasi repositori GitHub (dibuat pada Fase 3)
```

## 04 Data Flow & Core Schema

### Alur Permintaan Standar (Request Lifecycle)
1. Pengguna berinteraksi dengan antarmuka Next.js (dari browser HP atau desktop).
2. Frontend mengirim request HTTPS ke endpoint Backend Go (`/api/v1/...`) dengan menyertakan cookie sesi (`HttpOnly`) dan header `X-CSRF-Token` untuk setiap metode mutasi (`POST`, `PUT`, `PATCH`, `DELETE`).
3. Middleware Backend Go memeriksa secara berurutan: **Security Headers -> CORS Origin -> Rate-Limit -> Autentikasi Sesi -> Proteksi CSRF -> Otorisasi Peran (RBAC)**.
4. Handler memvalidasi payload input menggunakan `validator/v10` (tipe data, panjang, format, enum) sebelum meneruskannya ke lapisan Service.
5. Service menjalankan logika bisnis inti:
   - Memverifikasi **kepemilikan objek (Anti-IDOR)** (misal: penghuni hanya dapat mengakses tiket dengan `resident_id == authUser.ID`; staf departemen hanya tiket yang didisposisikan ke `department_id`-nya).
   - Memverifikasi transisi status tiket sesuai *state machine* yang sah.
   - Menghitung seluruh nominal biaya izin renovasi minor/mayor **sepenuhnya di sisi server** dari tabel `renovation_fee_catalog` di PostgreSQL.
   - Mengakses PostgreSQL secara aman melalui **parameterized queries** (`$1, $2, ...`) dan memicu tugas asinkron (notifikasi email / optimasi gambar) ke antrean Redis/Asynq.
6. Backend mengembalikan response JSON terstruktur (`{ "data": ..., "meta": ... }` atau `{ "error": { "code": "...", "message": "..." } }`) tanpa pernah membocorkan stack trace, kueri SQL, atau data sensitif.
7. Frontend memperbarui antarmuka dengan menampilkan *Skeleton Screen* saat memuat, *Empty State* saat data kosong, atau pesan ramah saat terjadi galat.

### Ringkasan Entitas Database (PostgreSQL)
- `users`: `id (UUID)`, `full_name`, `email (UNIQUE)`, `phone`, `password_hash (Argon2id)`, `role (RESIDENT | PIC | DEPARTMENT_STAFF)`, `department_id (nullable FK)`, `is_active`, `created_at`, `updated_at`
- `clusters` & `units`: `cluster_id`, `cluster_name`, `block`, `house_number`, `resident_id (FK -> users)`
- `departments`: `id (UUID)`, `code`, `name` (Sipil & Bangunan, Landscape & Lingkungan, Infrastruktur & MEP, Perizinan & Estate)
- `tickets`: `id (UUID)`, `ticket_code (UNIQUE, mis. TKT-2026-0001)`, `resident_id (FK)`, `unit_id (FK)`, `category (UNIT_COMPLAINT | PUBLIC_FACILITY | MINOR_RENOVATION | MAJOR_RENOVATION)`, `title`, `description`, `location_detail`, `status`, `assigned_pic_id (FK)`, `assigned_department_id (FK)`, `resident_confirmed_at`, `reopen_count`, `created_at`, `updated_at`
- `ticket_status_logs`: `id (UUID)`, `ticket_id (FK)`, `actor_id (FK)`, `from_status`, `to_status`, `public_note` (teks status ramah untuk penghuni), `internal_note` (khusus PIC/Departemen), `created_at`
- `ticket_attachments`: `id (UUID)`, `ticket_id (FK)`, `uploaded_by (FK)`, `attachment_type (COMPLAINT_PHOTO | RENOVATION_PLAN | WORK_PROOF | REOPEN_PROOF)`, `storage_key (UUID)`, `mime_type`, `file_size_bytes`, `created_at`
- `renovation_fee_catalog`: `id (UUID)`, `renovation_type (MINOR | MAJOR)`, `complexity_level (LOW | MEDIUM | HIGH | STRUCTURAL)`, `item_name`, `unit_price_idr (BIGINT)`, `is_deposit (BOOLEAN)`, `is_active`, `updated_by (FK)`
- `renovation_invoices`: `id (UUID)`, `ticket_id (UNIQUE FK)`, `invoice_number (UNIQUE)`, `subtotal_idr (BIGINT)`, `deposit_idr (BIGINT)`, `total_idr (BIGINT)`, `status (ISSUED | PROOF_UPLOADED | VERIFIED | REJECTED)`, `issued_by (FK)`, `verified_by (FK)`, `verified_at`, `rejection_reason`
- `renovation_invoice_items`: `id (UUID)`, `invoice_id (FK)`, `fee_catalog_id (FK)`, `item_name_snapshot`, `unit_price_snapshot (BIGINT)`, `quantity (INT)`, `line_total_idr (BIGINT)`
- `payment_proofs`: `id (UUID)`, `invoice_id (FK)`, `uploaded_by (FK)`, `storage_key (UUID)`, `transfer_date`, `sender_name`, `created_at`

### Ringkasan Endpoint API Utama (`/api/v1`)
- **Auth:** `POST /auth/login`, `POST /auth/logout`, `POST /auth/forgot-password`, `POST /auth/reset-password`, `GET /auth/me`, `GET /auth/csrf`
- **Tickets (Penghuni):** `GET /tickets` (paginasi, terfilter `resident_id`), `POST /tickets`, `GET /tickets/:id`, `POST /tickets/:id/attachments`, `POST /tickets/:id/confirm` (beres / belum beres)
- **Tickets (PIC):** `GET /admin/tickets` (filter kategori, status, cluster, departemen + paginasi), `PATCH /admin/tickets/:id/review`, `PATCH /admin/tickets/:id/dispatch`, `PATCH /admin/tickets/:id/complete`, `PATCH /admin/tickets/:id/reject`
- **Tickets (Staf Departemen):** `GET /department/tickets` (terfilter `department_id` + paginasi), `PATCH /department/tickets/:id/progress`, `POST /department/tickets/:id/work-proof`
- **Renovasi & Tagihan:** `GET /admin/fee-catalog`, `POST /admin/fee-catalog`, `PATCH /admin/fee-catalog/:id`, `POST /admin/tickets/:id/invoice` (input hanya `fee_catalog_id` & `quantity`), `POST /invoices/:id/payment-proof` (Penghuni), `PATCH /admin/invoices/:id/verify` (PIC)

## 05 Scalability & Maintainability
- **Modular Clean Architecture:** Pemisahan ketat antara `handlers` (HTTP), `services` (aturan bisnis & otorisasi), dan `repositories` (kueri SQL) di Golang memudahkan pengujian unit dan pemeliharaan jangka panjang.
- **Paginasi & Indexing Wajib:** Seluruh daftar tiket, log, dan tagihan wajib menerapkan paginasi (default `20` item, maksimal `50` item per halaman). Indeks komposit PostgreSQL dipasang pada `(resident_id, created_at DESC)`, `(assigned_department_id, status)`, dan `(status, category, created_at DESC)`.
- **Pemrosesan Asinkron (Background Jobs):** Pengiriman email notifikasi, kompresi foto unggahan ke format WebP, dan ekspor laporan CSV/PDF diproses di luar siklus HTTP menggunakan **Asynq + Redis** agar waktu respons API tetap di bawah 200 ms.
- **Penyimpanan Media Terpisah:** Seluruh file lampiran disimpan di Object Storage (S3/R2/MinIO) dan diakses melalui *presigned URL* berdurasi singkat agar server API tetap stateless dan mudah di-scale secara horizontal.
- **Backup & Observability:** Backup PostgreSQL otomatis terjadwal setiap hari ke penyimpanan terpisah (dengan uji restore rutin), dipadukan dengan pelacakan galat (Sentry) dan pemantauan uptime server.
