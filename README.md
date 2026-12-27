# ClusterCare

**ClusterCare** adalah portal layanan tiket komplain dan perizinan renovasi untuk perumahan cluster. Aplikasi ini menghubungkan **Penghuni**, **Admin/PIC**, dan **Staf Departemen** dalam satu alur status transparan—mulai dari pelaporan kerusakan unit rumah atau fasilitas umum (atap bocor, pohon tumbang, jalan banjir), pengajuan izin renovasi minor/mayor berbiaya yang dihitung aman di sisi server, hingga verifikasi penyelesaian pekerjaan secara dua arah.

## Fitur Utama
- **3 Peran Terpisah (RBAC):** Penghuni (`RESIDENT`), Admin/PIC (`PIC`), dan Staf Departemen (`DEPARTMENT_STAFF`) dengan otorisasi ketat di setiap endpoint.
- **Kategori Laporan Lengkap:** Komplain Unit Rumah, Komplain Fasilitas Lingkungan, Izin Renovasi Minor, dan Izin Renovasi Mayor disertai unggah lampiran foto/PDF aman.
- **10 Status Transparan & Disposisi PIC:** Alur jelas dari `OPEN` → `UNDER_REVIEW` → `AWAITING_PAYMENT` / `PAYMENT_VERIFICATION` → `DISPATCHED` → `IN_PROGRESS` → `PENDING_RESIDENT_CONFIRMATION` → `COMPLETED` / `REOPENED` / `REJECTED` lengkap dengan timeline riwayat.
- **Verifikasi Penyelesaian Dua Arah:** PIC menandai pekerjaan selesai setelah departemen mengunggah bukti, lalu penghuni dapat mengonfirmasi **"Ya, Sudah Beres"** (`COMPLETED`) atau **"Belum Beres"** (`REOPENED`) beserta alasan perbaikan ulang.
- **Integritas Biaya Renovasi (Server-Side Pricing):** Nominal biaya izin dan deposit dihitung sepenuhnya di Backend Go dari tabel `renovation_fee_catalog` berdasarkan ID & kuantitas, dilengkapi unggah dan verifikasi bukti transfer manual oleh PIC.
- **Responsif (Mobile-First):** Navigasi *bottom bar* untuk Penghuni di ponsel, serta tampilan *split dashboard* desktop untuk Penghuni, Admin/PIC, dan Staf Departemen.

---

## Pratinjau Antarmuka (UI Reference & Screenshots)

> Referensi desain UI saat ini tersimpan di folder `tampilan/`. Tangkapan layar aplikasi produksi nantinya disimpan dalam format `.webp` terkompresi di folder `docs/screenshots/`.

| Portal Penghuni — Mobile | Portal Penghuni — Desktop |
| :---: | :---: |
| ![ClusterCare User Mobile](tampilan/user-mobile-ui.jpg) | ![ClusterCare User Desktop](tampilan/user-desktop-ui.jpg) |

| Dashboard Admin & PIC — Desktop |
| :---: |
| ![ClusterCare Admin PIC Desktop](tampilan/admin-pic-desktop-ui.jpg) |

---

## Tech Stack yang Digunakan

### Frontend (`frontend/`)
- **Framework:** Next.js 15 (App Router) + React 19
- **Bahasa:** TypeScript (strict mode)
- **Styling & Ikon:** Tailwind CSS v4, `Plus Jakarta Sans`, `JetBrains Mono`, Lucide React (`1.5px` stroke)
- **Validasi & Pengujian:** Zod, Vitest, ESLint

### Backend & Database (`backend/`)
- **Bahasa & Framework:** Go (Golang) + Gin HTTP Framework
- **Database:** PostgreSQL 16+ dengan driver `pgx/v5` (*parameterized queries*)
- **Validasi & Logging:** `go-playground/validator/v10`, `rs/zerolog` (dengan redaksi field sensitif)
- **Autentikasi:** `Argon2id` (`golang.org/x/crypto/argon2`) + JWT dalam cookie `HttpOnly`, `Secure`, `SameSite=Lax` + Double-Submit Anti-CSRF
- **Object Storage:** S3-Compatible (Cloudflare R2 / AWS S3 / MinIO) wajib di produksi; fallback penyimpanan lokal bertanda tangan HMAC khusus *development*
- **Background Jobs & Rate-Limiting:** Redis + Asynq (otomatis fallback in-memory saat *development*)
- **Reverse Proxy (Produksi):** Nginx (`infra/nginx.conf`) dengan TLS 1.3, `autoindex off`, dan HTTP Security Headers

---

## Keamanan yang Diterapkan (Security)

Aplikasi ini dikembangkan mengacu pada **28 poin Checklist Keamanan & Performa Pra-Peluncuran** (detail lengkap di [docs/SECURITY.md](docs/SECURITY.md)):
- **Autentikasi & Sesi:** Hashing kata sandi satu arah menggunakan **Argon2id** (salt acak 16 byte), cookie `HttpOnly` + `Secure` + `SameSite=Lax`, proteksi **Anti-CSRF** (`X-CSRF-Token`), serta *rate-limiting* (maks 5 percobaan/menit) pada endpoint autentikasi.
- **Otorisasi & Integritas Bisnis:** Pencegahan **IDOR** di tingkat objek (penghuni hanya melihat tiket miliknya; departemen hanya tiket yang didisposisikan ke departemennya; `internal_note` disaring untuk penghuni) dan **perhitungan biaya renovasi murni di server** dari `renovation_fee_catalog`.
- **Validasi & Perlindungan Injeksi:** Validasi input ganda (Zod + `validator/v10`), seluruh kueri database menggunakan *parameterized queries* (`pgx/v5`) untuk mencegah SQL Injection, dan *output escaping* bawaan React untuk mencegah XSS.
- **Unggah File Aman:** Pembatasan ukuran (5 MB foto / 10 MB dokumen), allowlist tipe file, **validasi isi biner asli (*magic bytes*)**, pengacakan nama file dengan UUID v4, serta akses via *presigned URL* berjangka pendek.
- **Infrastruktur & Performa:** Paksa HTTPS, CORS allowlist ketat, HTTP Security Headers (HSTS, CSP, `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`), *timeout* 8 detik untuk layanan eksternal, *Skeleton Screen* di setiap state pemuatan, paginasi wajib (20–50 item), serta penyembunyian stack trace pada error produksi.

---

## Cara Menjalankan Secara Lokal

### Prasyarat
- **Go** `1.23+`
- **Node.js** `20+` & **npm**
- **PostgreSQL** `15+` (dikelola via DBeaver / pgAdmin)

### 1. Siapkan Database PostgreSQL (via DBeaver)
1. Buka DBeaver dan buat database baru:
   ```sql
   CREATE DATABASE clustercare;
   ```
2. Aktifkan koneksi ke database `clustercare`, lalu jalankan seluruh isi file **`backend/migrations/dbeaver_setup.sql`** (`Alt+X` / *Execute SQL Script*).
   Script ini bersifat *idempotent* dan akan membuat 12 tabel, seluruh indeks, serta data awal cluster, departemen, dan master tarif renovasi.

### 2. Konfigurasi & Jalankan Backend (Go)
```powershell
cd backend
Copy-Item .env.example .env
# Edit .env: isi DATABASE_URL dan JWT_SECRET (minimal 32 karakter acak)

# (Opsional) Buat akun testing lokal dengan mengisi SEED_* di .env lalu jalankan:
go run ./cmd/seed

# Jalankan API Server (berjalan di http://localhost:8080)
go run ./cmd/api
```

### 3. Konfigurasi & Jalankan Frontend (Next.js)
```powershell
cd frontend
Copy-Item .env.example .env.local
npm install
npm run dev
```
Buka **`http://localhost:3000`** di browser Anda.

### Variabel Lingkungan (`.env.example`)

| File | Variabel | Keterangan |
| :--- | :--- | :--- |
| `backend/.env` | `APP_ENV` | `development` atau `production` |
| `backend/.env` | `PORT` | Port API server (default `8080`) |
| `backend/.env` | `DATABASE_URL` | Koneksi PostgreSQL (`postgres://USER:PASSWORD@localhost:5432/clustercare?sslmode=disable`) |
| `backend/.env` | `JWT_SECRET` | Secret signing JWT (wajib min. 32 karakter acak) |
| `backend/.env` | `COOKIE_SECURE` | `false` di localhost HTTP, `true` di produksi HTTPS |
| `backend/.env` | `ALLOWED_ORIGINS` | Allowlist origin CORS (tanpa wildcard `*` di produksi) |
| `backend/.env` | `REDIS_ADDR` | Opsional di dev; wajib di produksi untuk rate-limit & worker Asynq |
| `backend/.env` | `S3_ENDPOINT`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET` | Opsional di dev (otomatis pakai `LOCAL_STORAGE_DIR`); wajib di produksi |
| `backend/.env` | `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASSWORD` | Opsional untuk pengiriman email notifikasi di background worker |
| `frontend/.env.local` | `API_INTERNAL_URL` | URL backend Go untuk Next.js rewrite proxy (`http://localhost:8080`) |

> **Penting:** Jangan pernah meng-commit file `.env` atau `.env.local` berisi kredensial asli ke repositori Git.

---

## Pengujian & Build Produksi

```powershell
# Backend Go
cd backend
go test -v ./...
go vet ./...
go build -o bin/api.exe ./cmd/api
go build -o bin/worker.exe ./cmd/worker

# Frontend Next.js
cd frontend
npm run typecheck
npm run lint
npm run test
npm run build
```

---

## Struktur Repositori & Dokumentasi

```text
clustercare/
├── backend/              # API Server, Background Worker, Migrasi SQL & Seed (Golang)
├── frontend/             # Web App Responsif Penghuni, Admin/PIC & Departemen (Next.js)
├── docs/
│   ├── PRD.md            # Spesifikasi produk, peran, alur status & Out of Scope
│   ├── DESIGN_SYSTEM.md  # Palet warna, tipografi, spacing & aturan komponen UI
│   ├── ARCHITECTURE.md   # Arsitektur teknis, skema DB & kontrak endpoint API
│   ├── SECURITY.md       # Kebijakan keamanan & matriks 28 poin pra-peluncuran
│   └── screenshots/      # Folder tangkapan layar aplikasi jadi (.webp)
├── tampilan/             # Referensi desain UI (Mobile User, Desktop User, Desktop Admin/PIC)
├── infra/nginx.conf      # Template reverse proxy produksi (HTTPS + Security Headers)
└── AGENTS.md             # Panduan operasional AI Coding Agent
```
