# Agent Instructions (Antigravity) — ClusterCare

## 01 Purpose
File ini memberikan konteks dan aturan operasional wajib bagi AI Coding Agent (Antigravity) dalam mengembangkan aplikasi **ClusterCare** (Portal Layanan Komplain & Izin Renovasi Perumahan Cluster). Patuhi seluruh aturan di setiap sesi tanpa terkecuali.

## 02 Before You Start (Wajib Dibaca Sebelum Menulis Kode)
1. Baca `docs/PRD.md` untuk memahami tujuan produk, 3 peran pengguna (Penghuni, Admin/PIC, Staf Departemen), alur status tiket, verifikasi dua arah, biaya renovasi, dan batasan **Out of Scope**.
2. Baca `docs/DESIGN_SYSTEM.md` sebelum membuat atau mengubah antarmuka (UI), serta jadikan referensi visual di folder `tampilan/` sebagai acuan tata letak.
3. Baca `docs/ARCHITECTURE.md` sebelum membuat file baru, skema database, endpoint API, atau menambah dependensi (stack: Next.js + Golang + PostgreSQL).
4. Baca `docs/SECURITY.md` sebelum membuat fitur autentikasi, otorisasi, endpoint API, pengolahan database, kalkulasi biaya renovasi, atau unggah file.
5. Periksa komponen, service, dan fungsi yang sudah ada sebelum membuat yang baru agar tidak terjadi duplikasi.

## 03 General Rules
- Ikuti `docs/DESIGN_SYSTEM.md` secara persis (Emerald Green `#059669`, Deep Slate `#0F172A`, `Plus Jakarta Sans`, skala spacing kelipatan `8px`, radius `8px`/`12px`, `lucide-react` stroke `1.5px`); **dilarang** menambah warna hex atau font baru secara sepihak.
- Bangun **hanya** fitur yang tercantum di `docs/PRD.md` (Version 1). Tanyakan terlebih dahulu kepada pemilik proyek sebelum menambah fitur di luar lingkup (*Out of Scope*).
- Jaga kode tetap modular (*single responsibility*): pisahkan tegas `handlers`, `services`, dan `repositories` di Backend Go, serta `components`, `hooks`, dan `services` di Frontend Next.js.
- Jangan membuat file yang tidak perlu dan jangan meninggalkan akun uji coba (`admin@test.com`), rute testing rahasia, atau kode debug di repositori.

## 04 Code Guidelines
- Gunakan penamaan variabel, fungsi, struct, tabel SQL, dan file yang jelas, konsisten, dan bertipe kuat (*strict TypeScript* di frontend, idiomatic Go di backend).
- Tangani seluruh state UI di setiap halaman: **Loading (wajib Skeleton Screen)**, **Error (pesan ramah + tombol coba lagi)**, dan **Empty State**.
- Pastikan setiap halaman Penghuni responsif (**mobile-first** dengan bottom navigation bar di mobile dan sidebar di desktop), serta Dashboard Admin/PIC optimal di layar desktop.
- Terapkan **paginasi wajib (20–50 item)** pada seluruh daftar data panjang dan gunakan `loading="lazy"` hanya pada gambar di bawah lipatan layar (*below the fold*, bukan hero image) dalam format modern **WebP/AVIF**.

## 05 Security Mandate
- Patuhi **seluruh aturan** di `docs/SECURITY.md` dan **28 poin Checklist Keamanan & Performa Pra-Peluncuran**.
- Jangan pernah menaruh API key, DB credential, atau secret di kode frontend (`NEXT_PUBLIC_*`).
- Hash kata sandi wajib memakai **Argon2id**; sesi memakai cookie `HttpOnly`, `Secure`, `SameSite=Lax` + proteksi **Anti-CSRF**; terapkan **rate-limiting** pada login & reset kata sandi.
- Validasi semua input di sisi server Go (`validator/v10`), gunakan **parameterized queries** (`pgx/v5`) untuk mencegah SQL Injection, dan pastikan otorisasi di tingkat objek (**cegah IDOR** antar penghuni dan antar departemen).
- **Integritas Biaya Renovasi:** Dilarang mempercayai nominal harga, deposit, atau total tagihan dari browser. Hitung seluruh biaya izin renovasi minor/mayor sepenuhnya di Backend Go dari tabel `renovation_fee_catalog`.
- **Unggah File Aman:** Validasi ukuran, allowlist tipe, dan **magic bytes** asli di Backend Go; acak nama file dengan UUID; simpan di Object Storage terpisah (S3/R2/MinIO) di luar direktori eksekusi server.

## 06 Useful Commands
### Frontend (`frontend/` — Next.js + TypeScript)
- Install dependensi: `npm install`
- Jalankan dev server: `npm run dev`
- Build produksi: `npm run build`
- Jalankan lint & typecheck: `npm run lint`
- Jalankan pengujian: `npm run test`
- Audit keamanan paket: `npm audit`

### Backend (`backend/` — Golang + PostgreSQL)
- Sinkronisasi modul Go: `go mod tidy`
- Jalankan API server lokal: `go run ./cmd/api`
- Jalankan Background Worker lokal: `go run ./cmd/worker`
- Build binary produksi: `go build -o bin/api ./cmd/api`
- Jalankan pengujian Go: `go test ./...`
- Audit keamanan dependensi Go: `govulncheck ./...`

## 07 When Unsure & Documentation Sync
- Periksa folder `docs/` dan `tampilan/` terlebih dahulu, lalu lihat pola kode yang sudah ada sebelum mengambil keputusan teknis.
- Jika ragu terhadap perubahan besar (skema database, alur status tiket, atau penambahan dependensi baru), tanyakan kepada pemilik proyek sebelum mengeksekusi.
- Setiap kali tech stack, fitur, skema database, atau cara menjalankan aplikasi berubah, segera perbarui dokumen terkait di `docs/`, `AGENTS.md`, dan `README.md`.
