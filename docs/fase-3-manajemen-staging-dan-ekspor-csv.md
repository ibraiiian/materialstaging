# Fase 3 — Manajemen Master Staging & Ekspor CSV

**Referensi PRD:** [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md) (Bagian 2.3, 2.6, 4, & 5)
**Prasyarat:** Seluruh DoD [Fase 2](./fase-2-kasir-cepat-dan-staging-engine.md) selesai.

## Tujuan Fase 3
Menyediakan halaman manajemen master staging (`/staging`) untuk audit, filter, koreksi data, dan reset status, serta membangun fitur ekspor CSV UTF-8 BOM yang aman dan siap diimpor ke sistem manajemen utama (lengkap dengan opsi **Ekspor Semua** untuk pemulihan).

---

## Ruang Lingkup & Langkah Pengerjaan

### 3.1 Service CSV Exporter (`services/exporter`)
Bangun service khusus ekspor CSV dengan spesifikasi ketat:
- **Encoding & Format:**
  - Awali byte stream dengan UTF-8 BOM (`\xEF\xBB\xBF`) agar kolom terbaca otomatis dengan benar di Microsoft Excel / Google Sheets / sistem utama.
  - Delimiter koma `,` dan escaping standar RFC 4180 (`encoding/csv` di Go) untuk nilai yang mengandung koma, tanda kutip ganda (mis. ukuran `3/4"`), atau baris baru.
  - **Header kolom:** `name,size,unit,category,latest_price,updated_at`.
  - **Format isi:**
    - `latest_price`: angka bulat murni tanpa pemisah ribuan (`15000`, bukan `15.000`).
    - `updated_at`: diformat ke zona waktu `Asia/Jakarta` (`2006-01-02 15:04:05`).
- **Nama file unduhan:** `staging-toko-bangunan-YYYYMMDD-HHMMSS.csv` (menggunakan waktu WIB).
- **Mode Ekspor:**
  1. **Mode `pending` (Utama):**
     - Jalankan dalam **1 database transaction**: ambil semua `staging_items` berstatus `"pending"` (urut `category`, `name`, `size`), susun buffer CSV, lalu update seluruh ID yang diekspor menjadi `sync_status = "synced"` dan `last_exported_at = now`.
     - Jika tidak ada item `pending`, kembalikan flash error/informasi yang jelas (tidak mengunduh file kosong atau mengubah data).
  2. **Mode `all` (Ekspor Semua / Recovery):**
     - Mengambil seluruh isi `staging_items` (baik `pending` maupun `synced`) sebagai cadangan apabila file CSV sebelumnya gagal terunduh atau hilang.
     - Tidak merusak status item yang sudah `synced` (bersifat read-only snapshot, atau hanya menandai yang `pending` jika diinginkan sesuai kontrol eksplisit).

### 3.2 Routes & Handlers Staging (`routes/web.go`, `handlers/staging/`)
- `GET /staging`:
  - Mendukung query param: `status` (`all` | `pending` | `synced`), `category`, dan `search` (pencarian case-insensitive di nama/ukuran/satuan).
  - Mengirim props: daftar `staging_items` terfilter, ringkasan statistik (`totalCount`, `pendingCount`, `syncedCount`), daftar kategori, dan daftar satuan.
- `PUT /staging/{item}`:
  - Validasi input dengan `go.laravel.com/validation` + `r.Validate[UpdateStagingItem]()`.
  - Normalisasi ulang `name`, `size`, `unit` dan cek apakah kombinasi `(normalized_name, normalized_size, normalized_unit)` bertabrakan dengan item lain (`ID != item.ID`); jika bentrok, kembalikan pesan error validasi yang jelas agar kasir tidak tidak sengaja membuat duplikat.
  - Update item staging dan set `sync_status = "pending"` bila ada perubahan data master/harga agar perubahan ikut terekspor.
- `DELETE /staging/{item}`:
  - Hapus item duplikat/salah input dari `staging_items`. Karena FK pada `transactions.staging_item_id` memakai `ON DELETE SET NULL`, riwayat transaksi dan omzet harian tetap utuh.
- `POST /staging/{item}/reset-status`:
  - Mengembalikan `sync_status` satu item dari `"synced"` menjadi `"pending"`.
- `POST /staging/export`:
  - Menerima parameter `mode` (`pending` atau `all`).
  - Mengembalikan response file CSV menggunakan helper response `go.laravel.com/web` (`web.Download` atau chaining `.WithHeader("Content-Type", "text/csv; charset=utf-8").WithHeader("Content-Disposition", ...)`).

### 3.3 Antarmuka Halaman Manajemen Staging (`resources/js/pages/Staging/Index.vue`)
- **Header & Aksi Ekspor:**
  - Ringkasan kartu kecil: Total Item, Siap Ekspor (`Pending`), Sudah Sinkron (`Synced`).
  - Tombol utama **Ekspor Pending ke CSV (`N` item)** (nonaktif bila `pendingCount === 0`).
  - Tombol sekunder **Ekspor Semua (Backup/Recovery)** untuk mengunduh seluruh master staging.
  - *Catatan teknis Inertia:* Gunakan form HTML biasa (non-Inertia submit dengan CSRF token) untuk memicu `POST /staging/export` agar browser langsung mengunduh file CSV secara native, lalu perbarui state UI/reload props Inertia setelah unduhan dipicu.
- **Filter & Pencarian:**
  - Tab filter status (`Semua`, `Pending`, `Synced`), dropdown filter kategori, dan kolom pencarian real-time (debounced Inertia `router.get` dengan `preserveState: true`).
- **Tabel Master Staging:**
  - Kolom: Nama Barang, Ukuran, Satuan, Kategori, Harga Terakhir (`Rp ...`), Status badge (`Pending` kuning / `Synced` hijau), Terakhir Update / Ekspor, dan Aksi.
  - Aksi per baris: **Edit** (modal edit master), **Reset ke Pending** (khusus status `Synced`), dan **Hapus** (dengan konfirmasi).

### 3.4 Unit & Feature Tests Fase 3
- Uji `exporter`:
  - Output diawali byte UTF-8 BOM `\xEF\xBB\xBF`.
  - Header kolom sesuai kontrak `name,size,unit,category,latest_price,updated_at`.
  - Harga tampil bulat tanpa pemisah ribuan, dan ukuran bertanda kutip (`3/4"`) ter-escape rapi sesuai RFC 4180.
  - Mode `pending` menandai item yang diekspor menjadi `synced` dan mengisi `last_exported_at`.
  - Mode `pending` saat kosong tidak melakukan update status dan memberi respons error terkontrol.
  - Mode `all` mengekspor seluruh item tanpa mengubah status `synced`.
- Uji manajemen staging:
  - Edit item staging mendeteksi bentrok `(normalized_name, normalized_size, normalized_unit)`.
  - Hapus item staging membuat `transactions.staging_item_id = NULL` tanpa menghapus omzet.
  - Reset status mengembalikan `synced` → `pending`.

---

## Target File Fase 3

- `routes/web.go` (penambahan route `/staging*`)
- `handlers/staging/index.go`, `update.go`, `destroy.go`, `reset_status.go`, `export.go`
- `services/exporter/csv_exporter.go` & `services/exporter/csv_exporter_test.go`
- `resources/js/pages/Staging/Index.vue`
- `resources/js/components/staging/*` (Tabel master, Filter bar, Modal edit item staging, Tombol ekspor CSV)

---

## Verifikasi Teknis Fase 3

1. `go test ./...` seluruhnya lulus (termasuk uji ekspor CSV, escaping RFC 4180, BOM, dan manajemen staging).
2. Alur manual via `laravel dev`:
   - Buka `/staging`, cek filter `Pending` / `Synced` / Kategori / Search bekerja cepat.
   - Klik **Ekspor Pending ke CSV** → browser mengunduh file `staging-toko-bangunan-*.csv`, seluruh item pending berubah menjadi `Synced`.
   - Jual kembali salah satu item `Synced` di halaman kasir dengan harga baru → item tersebut otomatis muncul lagi sebagai `Pending` di `/staging`.
   - Klik **Reset ke Pending** dan **Ekspor Semua** → kedua fungsi berjalan tanpa error.

---

## Definition of Done (DoD) Fase 3

- [x] Halaman `/staging` menampilkan master barang dengan filter status, kategori, dan pencarian.
- [x] Edit item staging memvalidasi keunikan `(normalized_name, normalized_size, normalized_unit)` dan mencegah duplikasi.
- [x] Hapus item staging aman dan tidak menghilangkan riwayat omzet transaksi.
- [x] Ekspor CSV menghasilkan file UTF-8 BOM valid dengan header `name,size,unit,category,latest_price,updated_at` dan harga bulat.
- [x] Ekspor mode `pending` menandai item menjadi `synced` secara atomik; tersedia tombol **Ekspor Semua** dan **Reset Status**.
- [x] Seluruh unit & feature tests `go test` Fase 3 lulus.

