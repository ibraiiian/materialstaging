# Fase 4 — Polish UX, Uji Menyeluruh & Kesiapan Pakai

**Referensi PRD:** [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md) (Bagian 5 & 6)
**Prasyarat:** Seluruh DoD [Fase 3](./fase-3-manajemen-staging-dan-ekspor-csv.md) selesai.

## Tujuan Fase 4
Memastikan aplikasi nyaman dipakai dalam tempo kasir toko bangunan yang cepat, tahan terhadap kasus pinggiran (*edge cases*), teruji end-to-end dari UI hingga database PostgreSQL, serta memiliki dokumentasi operasional yang jelas untuk penggunaan harian.

---

## Ruang Lingkup & Langkah Pengerjaan

### 4.1 Polish UX Kasir & Navigasi Harian
- **Kecepatan keyboard kasir:**
  - Pastikan urutan `Tab` antar input logis (`Nama Barang` → `Ukuran` → `Satuan` → `Kategori` → `Qty` → `Harga Jual` → `Simpan`).
  - Navigasi saran autocomplete menggunakan panah atas/bawah + `Enter` untuk memilih, serta `Esc` untuk menutup dropdown saran.
  - Setelah transaksi tersimpan, reset form dengan bersih dan kembalikan fokus kursor ke `Nama Barang`.
- **Proteksi & kejelasan feedback:**
  - Nonaktifkan tombol submit selama request berjalan (*loading state*) untuk mencegah input ganda akibat klik berulang.
  - Tampilkan toast / flash banner Bahasa Indonesia untuk sukses simpan, edit, void, reset status, dan validasi error.
  - Tampilkan dialog konfirmasi yang jelas untuk aksi destruktif (void transaksi & hapus item staging).
  - Format seluruh tampilan nominal ke format Rupiah Indonesia (`Rp 15.000`) dan `Qty` pecahan tanpa trailing zero yang mengganggu (`1` bukan `1.000`, `1.5` tetap `1.5`).
  - Pastikan tampilan responsif tetap rapi di layar laptop kasir maupun tablet, dengan navigasi atas yang jelas antara **Kasir Cepat (`/`)** dan **Master Staging (`/staging`)**.

### 4.2 Uji Edge-Case, Performa, & Kompatibilitas Spreadsheet
- **Uji volume data:** Seed data uji lokal (~500–1.000 item staging dan transaksi) dan verifikasi autocomplete kasir serta pencarian `/staging` tetap responsif tanpa lag.
- **Uji batas waktu WIB (`Asia/Jakarta`):** Verifikasi query omzet untuk transaksi pada batas hari (`23:59 WIB` vs `00:01 WIB`), batas pergantian minggu (Minggu malam vs Senin pagi), dan batas pergantian bulan.
- **Uji hasil CSV di aplikasi spreadsheet nyata:**
  - Buka file `.csv` hasil ekspor di Microsoft Excel / Apple Numbers / Google Sheets.
  - Pastikan tidak ada karakter aneh (*mojibake*), kolom terpisah rapi, ukuran seperti `3/4"` tidak merusak kolom, dan nilai `4x4` atau `15000` tetap akurat.

### 4.3 Verifikasi Build & Pengujian End-to-End
Jalankan rangkaian pengecekan final pada kondisi kode terakhir:
1. `go test ./...` — semua unit & feature test lulus tanpa skip.
2. `npm run build` — bundle aset Vue 3 + Vite berhasil dikompilasi tanpa error/warning kritis.
3. `go build` — binary Go terkompilasi bersih.
4. **Walkthrough End-to-End:**
   - Input barang baru (`Pipa PVC Rucika`, `3/4 inch`, `batang`, `2`, `45000`) → cek normalisasi menjadi `3/4"`, kategori `Pipa & Fitting`, omzet bertambah `Rp 90.000`.
   - Input barang sama via autocomplete dengan qty `0.5` atau harga baru → cek tidak ada duplikat di `/staging` dan harga terbaru terupdate.
   - Edit & void satu transaksi → cek omzet & `latest_price` tersinkronisasi.
   - Ekspor CSV di `/staging` → cek status menjadi `synced`, jual lagi dengan harga berbeda → cek status kembali `pending`, uji **Reset Status** dan **Ekspor Semua**.

### 4.4 Panduan Operasional Toko (`README.md`)
Buat `README.md` di root proyek berisi panduan praktis pemakaian harian:
- Cara memastikan service PostgreSQL Homebrew aktif (`brew services start postgresql@17`).
- Cara menjalankan aplikasi saat development (`laravel dev`) maupun mode produksi (build frontend + jalankan binary Go).
- Cara backup dan restore database harian menggunakan `pg_dump` / `pg_restore` untuk database `staging_toko_bangunan`.
- Troubleshooting singkat (port `5432` belum nyala, reset koneksi `.env`, cara re-export CSV jika unduhan gagal).

---

## Checklist Acceptance Criteria Final (PRD v2.0.0)

- [x] Kasir dapat mencatat transaksi dengan cepat (1 barang per submit) memakai autocomplete dari `staging_items` maupun barang baru, termasuk qty pecahan dan satuan opsional.
- [x] Normalisasi ukuran/teks dan auto-kategori berjalan otomatis saat input, dan kasir tetap bisa mengubah kategori secara manual.
- [x] Kombinasi `(normalized_name, normalized_size, normalized_unit)` yang sama tidak menghasilkan baris ganda di `staging_items`; harga baru mengupdate `latest_price` dan mengembalikan `sync_status` menjadi `"pending"`.
- [x] Transaksi dapat diedit atau dihapus (void), dengan omzet dashboard dan `latest_price` staging tetap akurat.
- [x] Dashboard menampilkan omzet Hari Ini, Minggu Ini, dan Bulan Ini secara akurat dalam zona waktu `Asia/Jakarta` (WIB).
- [x] Ekspor CSV mengunduh file UTF-8 BOM yang valid untuk seluruh item `pending` lalu menandainya sebagai `synced`, serta tersedia fitur **Ekspor Semua** dan **Reset Status**.
- [x] Aplikasi terhubung ke PostgreSQL native (tanpa OrbStack), seluruh test `go test ./...` lulus, dan build produksi (`npm run build` & `go build`) berhasil.

---

## Definition of Done (DoD) Fase 4

- [x] Seluruh polish UX kasir, proteksi double-submit, dan responsivitas selesai diverifikasi.
- [x] Uji volume data, uji batas waktu WIB, dan pembukaan CSV di spreadsheet terverifikasi rapi.
- [x] `go test ./...`, `npm run build`, dan `go build` lulus pada kode final.
- [x] `README.md` operasional proyek tersedia dan seluruh Acceptance Criteria PRD v2.0.0 tercentang.

