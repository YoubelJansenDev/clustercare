# Product Requirements Document (PRD)

## 01 Product Overview
- **Product Name:** ClusterCare
- **Tagline:** Portal Layanan Komplain, Izin Renovasi, dan Pemantauan Hunian Cluster Terpadu.
- **Description:** ClusterCare adalah aplikasi web responsif (mobile-first dan desktop) untuk pengelolaan tiket komplain penghuni perumahan cluster, mulai dari keluhan unit rumah (kebocoran, listrik, saluran), fasilitas umum lingkungan (pohon tumbang, jalan banjir, penerangan jalan), hingga pengajuan izin renovasi minor dan mayor berbiaya. Aplikasi ini menghubungkan Penghuni, Admin/PIC, dan Staf Departemen dalam satu alur status transparan—dilengkapi verifikasi penyelesaian dua arah (PIC dan Penghuni) serta manajemen tagihan biaya renovasi yang dihitung aman di sisi server.

## 02 Problem
Pengelolaan komplain dan izin renovasi di perumahan cluster saat ini sering dilakukan secara manual melalui pesan chat (WhatsApp) atau formulir kertas yang tersebar, sehingga menimbulkan beberapa masalah:
- Penghuni tidak mengetahui status terkini laporannya (apakah sudah dibaca PIC, sudah diteruskan ke departemen terkait, atau sedang dikerjakan).
- Admin/PIC kesulitan melacak disposisi tiket ke departemen operasional (Sipil, Landscape, MEP/Infrastruktur) dan memantau SLA penyelesaian.
- Sering terjadi perselisihan status penyelesaian karena tiket ditutup sepihak tanpa konfirmasi dari penghuni apakah pekerjaan benar-benar sudah beres di lapangan.
- Perhitungan biaya izin renovasi minor dan mayor tidak terstandar, rawan kesalahan hitung manual, dan pencatatan bukti pembayarannya tidak terintegrasi dengan status izin.

## 03 Goal
Menyediakan sistem tiket komplain dan perizinan renovasi hunian yang transparan dan terukur, sehingga:
- Penghuni dapat membuat laporan komplain atau pengajuan renovasi kurang dari **3 menit** dari HP maupun desktop.
- 100% tiket memiliki jejak status yang jelas dari awal laporan, disposisi departemen, hingga verifikasi selesai oleh PIC dan penghuni.
- 100% perhitungan biaya izin renovasi minor/mayor mengacu pada master tarif resmi di server tanpa manipulasi dari sisi klien.

## 04 Target Users
- **Penghuni (Resident / User):** Pemilik atau penghuni unit rumah cluster yang mengajukan komplain unit/fasilitas umum, mengajukan izin renovasi minor/mayor, mengunggah bukti transfer biaya renovasi, memantau progres tiket, dan mengonfirmasi hasil penyelesaian pekerjaan.
- **Admin / PIC (Person In Charge):** Petugas pengelola perumahan (Estate Management) yang meninjau tiket masuk, memperbarui status review, meneruskan (disposisi) tiket ke departemen terkait, menetapkan tingkat kompleksitas renovasi & menerbitkan tagihan resmi, memverifikasi bukti transfer, serta menandai tiket selesai secara administratif.
- **Staf Departemen (Department Staff):** Tim operasional sesuai bidang (misalnya: *Departemen Sipil & Bangunan*, *Departemen Landscape & Kebersihan*, *Departemen Infrastruktur & MEP*, *Departemen Perizinan & Estate*) yang menerima disposisi tiket dari PIC, memperbarui progres lapangan, dan mengunggah foto bukti pekerjaan selesai.

## 05 Core Features (Version 1)
- **Autentikasi & Manajemen Peran (RBAC):** Login aman untuk 3 peran (Penghuni, Admin/PIC, Staf Departemen) beserta manajemen profil unit rumah (nama cluster, blok, nomor rumah) dan reset kata sandi terbatas (rate-limited).
- **Pembuatan Tiket Komplain & Pengajuan Renovasi (Mobile & Desktop):**
  - Kategori tiket: *Komplain Unit Rumah* (atap/pipa bocor, retak dinding, dll.), *Komplain Fasilitas Lingkungan* (pohon tumbang, jalan banjir, lampu jalan padam, drainase tersumbat), *Izin Renovasi Minor*, dan *Izin Renovasi Mayor*.
  - Unggah foto bukti kerusakan/lokasi atau lampiran denah/rencana renovasi (validasi ukuran, tipe file, dan magic bytes).
- **Alur Status Transparan & Disposisi PIC ke Departemen:**
  - Status terstruktur yang mudah dipahami penghuni:
    1. `OPEN` — *"Tiket diterima dan menunggu peninjauan"*
    2. `UNDER_REVIEW` — *"Tiket Anda sedang direview oleh PIC"*
    3. `AWAITING_PAYMENT` *(khusus renovasi berbayar)* — *"Tagihan izin renovasi diterbitkan, menunggu bukti transfer"*
    4. `PAYMENT_VERIFICATION` *(khusus renovasi)* — *"Bukti transfer sedang diverifikasi oleh PIC"*
    5. `DISPATCHED` — *"Tiket Anda sudah dikirim ke departemen terkait"*
    6. `IN_PROGRESS` — *"Sedang dikerjakan oleh departemen terkait"*
    7. `PENDING_RESIDENT_CONFIRMATION` — *"Pekerjaan dinyatakan selesai oleh PIC, menunggu konfirmasi Anda"*
    8. `COMPLETED` — *"Selesai dan terverifikasi oleh penghuni"*
    9. `REOPENED` — *"Penghuni melaporkan pekerjaan belum beres, dikembalikan ke PIC/departemen"*
    10. `REJECTED` — *"Pengajuan ditolak beserta alasan resmi"*
  - Riwayat log status (timeline) lengkap dengan waktu, aktor (PIC/Departemen/Penghuni), dan catatan progres.
- **Verifikasi Penyelesaian Dua Arah (Two-Way Resolution Check):**
  - Staf Departemen mengunggah foto bukti pengerjaan selesai dan menandai siap diperiksa PIC.
  - PIC memverifikasi hasil kerja dan mengubah status menjadi menunggu konfirmasi penghuni (`PENDING_RESIDENT_CONFIRMATION`).
  - Penghuni dapat mengonfirmasi **"Pekerjaan Benar-Benar Beres"** (`COMPLETED`) disertai rating/catatan singkat, atau **"Belum Beres / Ajukan Perbaikan Ulang"** (`REOPENED`) beserta alasan dan foto bukti agar ditangani ulang.
- **Manajemen Biaya & Pembayaran Izin Renovasi (Minor & Mayor):**
  - PIC mengelola **Master Tarif Renovasi** di database berdasarkan jenis renovasi (*Minor* / *Mayor*) dan tingkat kompleksitas (misalnya: *Minor Ringan*, *Minor Sedang*, *Mayor Standar*, *Mayor Struktural*, serta komponen deposit jaminan kebersihan/infrastruktur).
  - PIC memilih komponen tarif kompleksitas untuk tiket renovasi -> **Server menghitung total tagihan secara otomatis** berdasarkan data database (tanpa menerima nominal harga dari browser) dan menerbitkan invoice resmi.
  - Penghuni melihat rincian tagihan & nomor rekening pengelola, lalu mengunggah foto/PDF bukti transfer.
  - PIC memverifikasi (setujui/tolak dengan alasan) bukti transfer; setelah terverifikasi, tiket renovasi otomatis dapat diteruskan ke departemen terkait.
- **Dashboard & Filter Operasional:**
  - **Dashboard Penghuni (HP & Desktop):** Ringkasan status tiket aktif, tombol cepat buat komplain/renovasi, daftar tiket dengan paginasi, dan detail timeline + aksi konfirmasi selesai.
  - **Dashboard Admin/PIC (Desktop):** Ringkasan KPI (tiket baru, sedang direview, di departemen, menunggu verifikasi bayar, reopened), tabel antrean tiket dengan filter (kategori, status, cluster, departemen) & paginasi, panel disposisi cepat, serta menu Master Tarif Renovasi.
  - **Dashboard Staf Departemen (Desktop/Responsif):** Daftar tiket yang khusus didisposisikan ke departemennya, form update progres pengerjaan, dan unggah foto bukti penyelesaian.
- **Notifikasi Email Asinkron:** Pengiriman notifikasi email otomatis melalui antrean background job saat tiket dibuat, status berubah, tagihan renovasi diterbitkan, dan saat pekerjaan menunggu konfirmasi penghuni.

## 06 Out of Scope (Tidak Dibangun di Versi 1)
- Aplikasi mobile native terpisah (iOS Swift / Android Kotlin / Flutter) — V1 menggunakan Web App responsif (*mobile-first*).
- Integrasi Payment Gateway otomatis (Midtrans, Xendit, Virtual Account real-time) — V1 menggunakan tagihan resmi terhitung server + unggah bukti transfer & verifikasi manual PIC.
- Fitur *live chat real-time* (WebSocket) antar penghuni, PIC, dan tukang — komunikasi V1 berbasis catatan/komentar terstruktur pada timeline tiket.
- Integrasi notifikasi WhatsApp Business API atau SMS OTP berbayar — V1 menggunakan notifikasi email dan notifikasi di dalam aplikasi (in-app).
- Modul keuangan/akuntansi umum estate (IPL bulanan, tagihan air/listrik, payroll karyawan) di luar biaya izin renovasi.
- Pelacakan GPS live posisi teknisi di peta perumahan.

## 07 Success Metrics
- **Kecepatan Akses:** Waktu muat halaman utama (LCP) di bawah **2 detik** pada koneksi 4G standar.
- **Kecepatan Pelaporan:** Penghuni dapat menyelesaikan pembuatan tiket komplain/renovasi beserta unggah foto dalam waktu kurang dari **3 menit**.
- **Integritas Alur Bisnis:** **100%** alur utama (Buat Tiket -> Review PIC -> Disposisi Departemen -> Bukti Selesai -> Konfirmasi Penghuni, serta alur Tagihan & Verifikasi Bayar Renovasi) berjalan tanpa error pada pengujian end-to-end.
- **Kepatuhan Keamanan:** Lolos **100%** dari 28 poin *Checklist Keamanan & Performa Pra-Peluncuran* (termasuk bebas IDOR antar penghuni/departemen, validasi harga murni di server, dan validasi magic bytes pada setiap file upload).
