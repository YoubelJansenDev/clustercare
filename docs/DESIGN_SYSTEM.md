# Design System — ClusterCare

## 01 Brand Identity
**Modern, Asri, Bersih, Terpercaya, dan Jelas.**
Antarmuka ClusterCare memadukan nuansa hunian modern yang hijau dan tenang (*Emerald Green*) dengan ketegasan operasional kelas enterprise (*Deep Slate*), sehingga terasa ramah bagi penghuni di layar ponsel sekaligus efisien dan terstruktur bagi Admin/PIC serta Staf Departemen di layar desktop.

## 02 Colour Palette

| Nama | Kode Hex | Kegunaan |
| :--- | :--- | :--- |
| Primary | `#0F172A` | Teks utama (heading & body), navigasi aktif gelap, elemen UI kunci |
| Accent | `#059669` | Tombol utama (CTA), tautan aktif, sorotan step aktif, identitas merek Emerald |
| Accent Hover | `#047857` | Status hover tombol utama & tautan aksen |
| Accent Soft | `#ECFDF5` | Latar badge aktif, highlight kartu terpilih, latar ikon fitur |
| Secondary | `#475569` | Teks subjudul, ikon sekunder, tombol sekunder |
| Background | `#F8FAFC` | Latar belakang utama halaman aplikasi |
| Surface | `#FFFFFF` | Latar belakang kartu (card), modal, formulir, tabel, sidebar |
| Border | `#E2E8F0` | Garis pembatas kartu, border input default, pembatas baris tabel |
| Success | `#16A34A` | Status selesai/terverifikasi (`COMPLETED`, pembayaran valid) |
| Warning | `#D97706` | Status sedang direview, menunggu pembayaran/konfirmasi (`UNDER_REVIEW`, `AWAITING_PAYMENT`, `PENDING_RESIDENT_CONFIRMATION`) |
| Info | `#0284C7` | Status diteruskan & sedang dikerjakan departemen (`DISPATCHED`, `IN_PROGRESS`) |
| Error | `#DC2626` | Pesan galat, aksi destruktif/tolak, tiket `REOPENED` atau `REJECTED` |
| Muted | `#64748B` | Teks pendukung, timestamp, label formulir, placeholder |

> **Aturan Warna Status Tiket (Badge):** Gunakan kombinasi latar pastel lembut (10% opacity / tint) dengan teks warna semantik di atas agar tetap memenuhi rasio kontras minimal WCAG AA (4.5:1):
> - `OPEN`: Latar `#F1F5F9`, Teks `#334155`
> - `UNDER_REVIEW` / `AWAITING_PAYMENT` / `PAYMENT_VERIFICATION` / `PENDING_RESIDENT_CONFIRMATION`: Latar `#FEF3C7`, Teks `#B45309`
> - `DISPATCHED` / `IN_PROGRESS`: Latar `#E0F2FE`, Teks `#0369A1`
> - `COMPLETED`: Latar `#DCFCE7`, Teks `#15803D`
> - `REOPENED` / `REJECTED`: Latar `#FEE2E2`, Teks `#B91C1C`

## 03 Typography
- **Font Utama:** `Plus Jakarta Sans` (fallback: `Inter`, `system-ui`, `sans-serif`) — dimuat optimal melalui `next/font/google`.
- **Font Monospace (Nomor Tiket & Nominal Tagihan):** `JetBrains Mono` (atau `tabular-nums` pada `Plus Jakarta Sans`) agar angka biaya renovasi dan kode tiket (misal `TKT-2026-0142`) rata dan mudah dipindai.
- **H1 (Judul Halaman Utama):** `32px–40px` (Mobile: `24px–28px`), Bold (`700`), line-height `1.2`, tracking `-0.02em`
- **H2 (Judul Bagian / Section):** `24px–28px` (Mobile: `20px`), Semibold (`600`), line-height `1.3`
- **H3 (Judul Kartu / Sub-bagian):** `18px–20px`, Semibold (`600`), line-height `1.35`
- **Body (Teks Konten & Deskripsi):** `15px–16px`, Regular (`400`), line-height `1.5`
- **Caption / Label / Badge:** `12px–14px`, Medium (`500`), line-height `1.4`

## 04 Spacing
Gunakan skala kelipatan `8px` secara ketat (dengan `4px` hanya untuk micro-gap di dalam badge atau ikon-teks):
- `4px` (`0.25rem`): Jarak mikro antara ikon kecil dan label badge
- `8px` (`0.5rem`): Jarak antar elemen rapat dalam satu grup (label ke input, gap tombol kecil)
- `16px` (`1rem`): Padding standar kartu di mobile, jarak antar kolom form, margin konten standar
- `24px` (`1.5rem`): Padding kartu di desktop, jarak antar bagian dalam halaman
- `32px` (`2rem`): Jarak antar blok/section besar
- `48px` (`3rem`): Padding vertikal kontainer utama desktop
- `64px` (`4rem`): Spasi hero atau pemisah bagian utama halaman publik/landing

## 05 Border Radius
- **Elemen kecil (badge, tag status, chip filter):** `8px` (atau `9999px` khusus pill status)
- **Input formulir & dropdown:** `8px`
- **Tombol (button):** `8px`
- **Kartu, panel detail, tabel kontainer, modal (card):** `12px`

## 06 Components
- **Primary Button:** Latar `#059669`, teks `#FFFFFF`, radius `8px`, tinggi minimal `44px` (ramah sentuh mobile), hover `#047857`, fokus ring `2px solid #059669` dengan offset `2px`, status disabled opacity `50%` dan cursor `not-allowed`.
- **Secondary Button:** Latar `#FFFFFF`, border `1px solid #E2E8F0`, teks `#0F172A`, radius `8px`, hover latar `#F8FAFC` dan border `#CBD5E1`.
- **Destructive / Reopen Button:** Latar `#DC2626` (atau outline merah `#FEE2E2` / teks `#B91C1C` untuk aksi sekunder), teks `#FFFFFF`, radius `8px`.
- **Inputs, Textarea & Select:** Latar `#FFFFFF`, border `1px solid #E2E8F0`, radius `8px`, padding horizontal `12px–16px`, tinggi `44px`. Saat fokus: border `#059669` dengan ring lembut `#059669/20`. Saat error: border `#DC2626` disertai teks pesan error `13px` berwarna `#DC2626` tepat di bawah kolom input.
- **Cards:** Latar `#FFFFFF`, border `1px solid #E2E8F0`, radius `12px`, shadow halus (`0 1px 2px rgba(15, 23, 42, 0.05)`). Hindari shadow berlebihan.
- **Status Stepper / Timeline Tiket:** Garis vertikal (mobile) atau horizontal (desktop) dengan titik aktif `#059669`, titik selesai `#16A34A`, titik tertunda `#CBD5E1`, menampilkan label status berbahasa Indonesia yang jelas, stempel waktu, dan aktor.
- **Tables (Dashboard Admin/PIC & Departemen):** Header berlatar `#F8FAFC` dengan teks `12px` uppercase `#64748B`, tinggi baris nyaman (`52px–60px`), border bawah `1px solid #E2E8F0`, wajib dilengkapi bar paginasi (20–50 item/halaman). Pada mobile, daftar tabel dikonversi menjadi tampilan kartu (card list).
- **Loading State (Wajib Skeleton Screen):** Dilarang menampilkan layar putih kosong atau hanya spinner tunggal untuk memuat daftar/detail tiket. Wajib menggunakan **Skeleton Screen** berwarna `#E2E8F0` dengan animasi pulse halus yang menyerupai bentuk kartu/baris tabel asli untuk mencegah *layout shift* (CLS).
- **Empty & Error State:** Setiap daftar kosong wajib menampilkan ilustrasi ikon Lucide (`40px`, warna `#94A3B8`), pesan ramah, dan tombol aksi lanjutan (misalnya *"Belum ada tiket komplain — Buat Tiket Pertama"*). State error wajib menampilkan pesan ramah dan tombol *"Coba Lagi"*.

## 07 Icons
- **Pustaka Ikon:** `lucide-react` (konsisten di seluruh aplikasi).
- **Gaya & Ketebalan:** Hanya gunakan ikon garis (*outline*) dengan ketebalan `strokeWidth={1.5}` (atau `1.75` pada ukuran sangat kecil `16px`).
- **Ukuran Standar:** `16px` (dalam tombol/badge), `20px` (navigasi sidebar & bottom bar), `24px` (header kartu/kategori), `32px–40px` (empty state).

## 08 Breakpoints & Rules
- **Mobile:** di bawah `640px` (`< sm`) — Navigasi penghuni menggunakan **Bottom Navigation Bar** (Beranda, Tiket Saya, + Buat Tiket, Tagihan, Profil) agar mudah dijangkau satu ibu jari.
- **Tablet:** `640px` hingga `1024px` (`sm` – `lg`) — Tata letak grid 2 kolom dan drawer navigasi.
- **Desktop:** di atas `1024px` (`>= lg`) — Navigasi **Sidebar Kiri** tetap (`260px`) + Top Header untuk Dashboard Penghuni, Admin/PIC, dan Staf Departemen.
- **Aturan Ketat UI:**
  1. Pendekatan **Mobile-First** wajib diterapkan untuk seluruh halaman Penghuni.
  2. **Dilarang keras** menggunakan warna hex atau font di luar palet dan tipografi yang ditetapkan pada dokumen ini.
  3. Semua gambar di bawah lipatan layar (*below the fold*, seperti daftar lampiran tiket & galeri foto bukti) wajib memakai `loading="lazy"` dan disajikan dalam format modern **WebP/AVIF** (kecuali hero/gambar utama di bagian paling atas halaman).
  4. Seluruh antarmuka menggunakan Bahasa Indonesia yang konsisten, sopan, dan mudah dipahami warga perumahan.
