# Security Policy & Implementation Rules — ClusterCare

Dokumen ini menjadi **kontrak keamanan wajib** bagi setiap kode Frontend (Next.js), Backend (Golang), Database (PostgreSQL), dan konfigurasi infrastruktur ClusterCare, mengacu penuh pada **28 Poin Checklist Keamanan & Performa Pra-Peluncuran**.

## 01 Autentikasi & Manajemen Kata Sandi
- **[Poin #7] Hashing Kata Sandi Kuat:** Penyimpanan kata sandi WAJIB menggunakan **Argon2id** (`golang.org/x/crypto/argon2`, contoh parameter: `time=1`, `memory=64*1024`, `threads=4`, `keyLen=32`, salt acak kriptografis 16 byte per pengguna). **DILARANG** menggunakan MD5, SHA-1, SHA-256, atau enkripsi dua arah.
- **[Poin #9] Rate-Limiting Autentikasi:** Terapkan *rate limiting* berbasis Redis pada endpoint `POST /api/v1/auth/login`, `POST /api/v1/auth/forgot-password`, `POST /api/v1/auth/reset-password`, dan verifikasi OTP (maksimal **5 percobaan gagal per menit** per kombinasi IP dan email/akun) untuk mencegah *brute-force* dan penyalahgunaan pengiriman email massal.
- **[Poin #24] Keamanan Cookie Sesi & Proteksi Anti-CSRF:**
  - Token autentikasi/sesi WAJIB disimpan dalam cookie dengan flag `HttpOnly=true`, `Secure=true` (wajib HTTPS di produksi), dan `SameSite=Lax` (atau `Strict`). Dilarang menyimpan token akses di `localStorage` atau `sessionStorage`.
  - Seluruh request perubahan data (`POST`, `PUT`, `PATCH`, `DELETE`) berbasis cookie WAJIB melewati validasi token **Anti-CSRF** (pola *Double-Submit Cookie* atau *Synchronizer Token* lewat header `X-CSRF-Token`).
- **[Poin #18] Bebas Akun Uji Coba & Debug Flag:** Sebelum rilis ke produksi, seluruh akun dummy (`admin@test.com`, password default), endpoint seeding/testing rahasia, serta *feature flag* pengembangan WAJIB dihapus total.

## 02 Otorisasi & Integritas Logika Bisnis
- **[Poin #2] Pencegahan IDOR (Object-Level Authorization):** Setiap endpoint yang membaca, mengubah, mengunggah lampiran, atau mengonfirmasi resource berdasarkan ID (`/tickets/:id`, `/invoices/:id`, `/attachments/:id`) WAJIB memverifikasi kepemilikan dan peran di sisi server Golang:
  - **Penghuni (`RESIDENT`):** Hanya boleh mengakses tiket/tagihan dengan `ticket.resident_id == authUser.ID`. Catatan internal (`internal_note`) dilarang ikut dikirim pada response penghuni.
  - **Staf Departemen (`DEPARTMENT_STAFF`):** Hanya boleh mengakses dan memperbarui progres tiket dengan `ticket.assigned_department_id == authUser.DepartmentID`.
  - **Admin/PIC (`PIC`):** Berhak mengakses seluruh tiket dan memverifikasi pembayaran sesuai otoritas peran PIC, dengan setiap aksi tercatat di `ticket_status_logs`.
- **[Poin #3] Jangan Pernah Percaya Harga dari Browser (Integritas Biaya Renovasi):**
  - Dalam penerbitan tagihan izin renovasi minor/mayor (`POST /api/v1/admin/tickets/:id/invoice`), frontend **DILARANG** mengirimkan nominal harga, diskon, deposit, atau total tagihan yang langsung dipercaya server.
  - Frontend hanya mengirimkan array `{ "fee_catalog_id": "...", "quantity": 1 }`. Backend Go WAJIB mengambil harga resmi dari tabel `renovation_fee_catalog` di PostgreSQL dan menghitung seluruh subtotal, deposit, serta `total_idr` secara penuh di sisi server menggunakan tipe integer (`int64` / Rupiah bulat, hindari `float64`).
- **[Poin #5] Validasi Input & Aturan Bisnis di Sisi Server:** Validasi Zod di Next.js hanyalah bantuan UX. Setiap payload API wajib divalidasi ulang di Backend Go menggunakan `validator/v10` (tipe data, panjang maksimum teks, format email/telepon, rentang angka kuantitas positif, dan validasi *state machine* transisi status tiket).

## 03 Rahasia (Secrets) & Konfigurasi Lingkungan
- **[Poin #1] API Key & Secret Hanya di Sisi Server:** Seluruh kredensial database PostgreSQL, Redis password, JWT/Session signing secret, kunci S3/R2, dan SMTP/Email API key WAJIB berada di variabel lingkungan backend Go (`.env`). **DILARANG** menaruh rahasia apa pun pada variabel `NEXT_PUBLIC_*` atau kode frontend.
- **[Poin #6] Perlindungan File `.env` & File Rahasia:** File `.env`, `.env.*` (kecuali `.env.example` tanpa nilai asli), `.pem`, `.key`, dan kredensial sertifikat WAJIB terdaftar di `.gitignore` dan diblokir akses publiknya pada konfigurasi Nginx (`location ~ /\.(env|git)` -> `deny all;`).
- **[Poin #4] Matikan Mode Debug di Produksi:** Pastikan `APP_ENV=production` dan `GIN_MODE=release` aktif pada lingkungan produksi.
- **[Poin #12] Dilarang Mencatat Data Sensitif di Log:** Sistem logging (`rs/zerolog`) WAJIB menyaring (*redact/mask*) field `password`, `password_hash`, `authorization`, `cookie`, `csrf_token`, `api_key`, dan data pribadi sensitif sebelum ditulis ke file log atau layanan monitoring.

## 04 Validasi Input, Database & Output
- **[Poin #23] Pencegahan SQL Injection:** Seluruh kueri PostgreSQL melalui `pgx/v5` / `sqlc` WAJIB menggunakan **parameterized queries / prepared statements** (`$1, $2, ...`). **DILARANG** menggabungkan string input pengguna langsung ke dalam string SQL (`fmt.Sprintf("SELECT ... %s", input)`).
- **[Poin #23] Pencegahan XSS (Cross-Site Scripting):**
  - Gunakan *output encoding* bawaan React/Next.js saat merender seluruh teks input penghuni (judul komplain, deskripsi, catatan penolakan).
  - **DILARANG** menggunakan `dangerouslySetInnerHTML` untuk konten buatan pengguna.
  - Perkuat dengan header `Content-Security-Policy (CSP)` ketat tanpa `unsafe-inline` untuk script.

## 05 Keamanan Unggah File (File Upload)
- **[Poin #20] Batas Ukuran, Allowlist, Magic Bytes & Penyimpanan Terpisah:**
  - **Batas Ukuran:** Maksimal **5 MB** per file untuk foto bukti komplain, bukti kerja selesai, dan bukti transfer; maksimal **10 MB** untuk dokumen denah/rencana renovasi. Batasi juga jumlah lampiran per tiket (misal maks 5 file).
  - **Daftar Putih (Allowlist):** Hanya izinkan `image/jpeg`, `image/png`, `image/webp` (serta `application/pdf` khusus untuk lampiran denah renovasi dan bukti transfer).
  - **Validasi Magic Bytes:** Backend Go WAJIB membaca 512 byte pertama dari isi biner asli file (`http.DetectContentType` serta verifikasi signature header biner JPEG/PNG/WebP/PDF) — **jangan pernah** hanya mempercayai ekstensi nama file (`.jpg`) atau header `Content-Type` dari browser.
  - **Acak Nama File & Isolasi Storage:** Ubah seluruh nama file menjadi **UUID v4** (contoh: `tickets/2026/05/<uuid>.webp`), hapus metadata EXIF dari foto penghuni (termasuk koordinat GPS), dan simpan di Object Storage terpisah (Cloudflare R2 / AWS S3 / MinIO) di luar direktori eksekusi server. Sajikan file sensitif (seperti bukti transfer & foto rumah) hanya melalui **presigned URL berjangka pendek** setelah verifikasi anti-IDOR.

## 06 Infrastruktur, Jaringan & Error Handling
- **[Poin #8] Paksa HTTPS di Seluruh Halaman:** Enkripsi seluruh trafik menggunakan SSL/TLS dan aktifkan pengalihan otomatis (`301 Permanent Redirect`) dari HTTP ke HTTPS.
- **[Poin #10] Kunci CORS Hanya untuk Domain Resmi:** Konfigurasi CORS di Backend Go WAJIB hanya mengizinkan origin domain resmi frontend (misal `https://clustercare.domainanda.com` dan `http://localhost:3000` khusus dev). **DILARANG** menggunakan wildcard `*` pada API terautentikasi. Ingat: CORS hanya proteksi browser; autentikasi & otorisasi sisi server tetap wajib pada setiap endpoint.
- **[Poin #25] HTTP Security Headers:** Pasang header keamanan pada setiap response (via Nginx & middleware Go/Next.js):
  - `Strict-Transport-Security: max-age=31536000; includeSubDomains; preload`
  - `Content-Security-Policy` (ketat sesuai domain aplikasi & Object Storage)
  - `X-Frame-Options: DENY`
  - `X-Content-Type-Options: nosniff`
  - `Referrer-Policy: strict-origin-when-cross-origin`
- **[Poin #19] Sembunyikan Stack Trace pada Halaman Error:** Pada galat server (`HTTP 500`), kembalikan hanya pesan ramah dan umum (`"Terjadi kesalahan pada sistem, silakan coba lagi nanti."`) beserta `request_id`. Simpan detail stack trace hanya di log internal server.
- **[Poin #21] Matikan Directory Listing:** Konfigurasi web server (Nginx) wajib mengaktifkan `autoindex off;` pada seluruh blok server agar isi folder tidak pernah terekspos.
- **[Poin #11] Timeout Panggilan Eksternal:** Setiap pemanggilan layanan eksternal (SMTP email, S3/R2 storage, API pihak ketiga) di Golang WAJIB dibungkus `context.WithTimeout` berdurasi **5–10 detik** agar layanan eksternal yang lambat tidak menyebabkan server macet (*hang*).

## 07 Performa, Skalabilitas & Operasional Pra-Peluncuran
- **[Poin #13] Skeleton Screen:** Semua halaman pemuatan data wajib memakai Skeleton Screen (bukan layar kosong).
- **[Poin #14] Format Gambar Modern:** Konversi & kompresi gambar aset maupun unggahan foto ke format **WebP/AVIF** yang ringan.
- **[Poin #17] Lazy Loading Tepat Sasaran:** Terapkan `loading="lazy"` pada gambar di bawah lipatan layar (*below the fold*, misal daftar lampiran & galeri), dan **jangan** pasang lazy loading pada gambar utama teratas (*hero/LCP*).
- **[Poin #15] Paginasi Daftar Panjang:** Seluruh kueri daftar (`tickets`, `logs`, `invoices`, `users`) wajib dipaginasi (20–50 item/halaman); dilarang menjalankan `SELECT *` tanpa `LIMIT`.
- **[Poin #16] Proses Lambat di Background Job:** Kirim email notifikasi, kompresi media, dan ekspor laporan melalui antrean **Asynq + Redis**, bukan di dalam siklus HTTP request.
- **[Poin #26] Audit Dependensi Rutin:** Jalankan `npm audit` (frontend) dan `govulncheck ./...` (backend Go) secara berkala dan sebelum rilis.
- **[Poin #27] Backup Database & Uji Pemulihan:** Jadwalkan `pg_dump` / automated snapshot PostgreSQL harian ke lokasi penyimpanan terpisah dan lakukan uji *restore* berkala.
- **[Poin #28] Monitoring Error & Uptime:** Integrasikan Sentry (dengan scrubbing data sensitif) dan layanan pemantau uptime (seperti UptimeRobot / Better Stack) dengan alert ke tim pengelola.
- **[Poin #22] Pengujian & Laporan Audit Transparan:** Lakukan pengujian otomatis (unit, integration, otorisasi IDOR, kalkulasi harga) serta pengujian manual pada seluruh alur utama, lalu laporkan secara jujur poin apa pun yang masih terbuka sebelum go-live.

## 08 Matriks Audit 28 Poin Pra-Peluncuran

| No | Area | Poin Checklist | Implementasi di ClusterCare |
| :---: | :--- | :--- | :--- |
| 1 | Secrets | Simpan API Key di Sisi Server (#1) | Semua key di `.env` Backend Go; nol secret di Next.js client |
| 2 | AuthZ | Cegah IDOR (#2) | Verifikasi `resident_id` / `department_id` / role di Go Service |
| 3 | Bisnis | Jangan Percaya Harga dari Browser (#3) | Hitung biaya renovasi murni di Go Service dari `renovation_fee_catalog` |
| 4 | Config | Matikan Mode Debug di Produksi (#4) | `APP_ENV=production`, `GIN_MODE=release` |
| 5 | Input | Validasi Formulir & API di Server (#5) | `validator/v10` + validasi state-machine status tiket di Go |
| 6 | Secrets | Sembunyikan `.env` & File Rahasia (#6) | `.gitignore` + aturan blokir Nginx |
| 7 | AuthN | Hashing Kata Sandi Kuat (#7) | `Argon2id` dengan salt acak per pengguna |
| 8 | Network | Paksa HTTPS di Seluruh Halaman (#8) | TLS 1.3 + redirect 301 HTTP -> HTTPS |
| 9 | AuthN | Rate-Limit Login & Reset Sandi (#9) | Redis rate-limiter (maks 5 gagal/menit per IP/akun) |
| 10 | Network | Kunci CORS Hanya Domain Resmi (#10) | Whitelist origin frontend di Go + auth server tetap wajib |
| 11 | Network | Timeout Panggilan API Eksternal (#11) | `context.WithTimeout` 5–10 detik untuk SMTP/S3/eksternal |
| 12 | Logging | Jangan Catat Token/Sandi di Log (#12) | Redaksi/masking otomatis di `zerolog` |
| 13 | UX | Skeleton Screen Saat Memuat Data (#13) | Komponen skeleton Tailwind di semua tabel & kartu |
| 14 | Perf | Format Gambar Modern WebP/AVIF (#14) | Konversi/kompresi gambar via Next Image & worker WebP |
| 15 | Perf | Paginasi Daftar Panjang (#15) | Limit wajib 20–50 baris di seluruh endpoint daftar |
| 16 | Perf | Pindahkan Proses Lambat ke Queue (#16) | Asynq + Redis untuk email, kompresi foto, dan ekspor |
| 17 | Perf | Lazy Loading Gambar Below the Fold (#17) | `loading="lazy"` hanya untuk gambar di bawah layar |
| 18 | AuthN | Hapus Akun Uji Coba & Debug Flag (#18) | Pembersihan seed dummy & debug route sebelum rilis |
| 19 | Error | Sembunyikan Stack Trace Error (#19) | Middleware recovery Go kirim pesan umum + `request_id` |
| 20 | Upload | Batasi Ukuran, Magic Bytes & UUID (#20) | Cek biner asli di Go, UUID filename, simpan di S3/R2/MinIO |
| 21 | Server | Matikan Directory Listing (#21) | `autoindex off;` di konfigurasi Nginx |
| 22 | QA | Uji Semuanya & Laporan Terbuka (#22) | Test suite + laporan audit transparan pra-rilis |
| 23 | Input | Cegah SQL Injection & XSS (#23) | Parameterized query `pgx/v5` + React escape & CSP ketat |
| 24 | AuthN | Cookie Sesi Aman & Proteksi CSRF (#24) | `HttpOnly`, `Secure`, `SameSite=Lax` + `X-CSRF-Token` |
| 25 | Network | HTTP Security Headers (#25) | CSP, HSTS, X-Frame-Options, X-Content-Type-Options |
| 26 | Ops | Audit Dependensi Pihak Ketiga (#26) | `npm audit` & `govulncheck ./...` |
| 27 | Ops | Backup Database & Uji Restore (#27) | Backup harian PostgreSQL terpisah + uji restore berkala |
| 28 | Ops | Monitoring Error & Uptime (#28) | Sentry (tersaring) + pemantau uptime server |
