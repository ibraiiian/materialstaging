# Fase 2 — Kasir Cepat, Staging Atomik & Dashboard Omzet

**Referensi PRD:** [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md) (Bagian 2.1, 2.3, 2.4, 2.5, 4, & 5)
**Prasyarat:** Seluruh DoD [Fase 1](./fase-1-setup-dan-fondasi-data.md) selesai.

## Tujuan Fase 2
Membangun alur utama kasir cepat (1 barang per submit dengan autocomplete dari `staging_items`), mekanisme deduplikasi & upsert staging yang atomik, kalkulasi omzet real-time dalam zona waktu `Asia/Jakarta` (WIB), serta daftar transaksi hari ini lengkap dengan fitur edit dan hapus (void).

---

## Ruang Lingkup & Langkah Pengerjaan

### 2.1 Request Validation (`go.laravel.com/validation`)
Buat struct form & aturan validasi menggunakan `validation.For` dan `rule.Field` (dipanggil via `r.Validate[T]()`):
- **`StoreTransaction` & `UpdateTransaction`:**
  - `name`: wajib, string tidak kosong setelah di-trim.
  - `size`: opsional string.
  - `unit`: opsional string.
  - `category`: opsional saat input (jika kosong, diisi `categorizer.Detect(name)`; jika diisi manual, validasi termasuk dalam daftar kategori resmi).
  - `qty`: wajib, `float64 > 0`.
  - `price`: wajib, `int64 > 0` (Rupiah bulat).

### 2.2 Service Kasir & Staging Atomik (`services/cashier`)
- **Kalkulasi Subtotal:** `subtotal = int64(math.Round(qty * float64(price)))`.
- **Simpan Transaksi (`CreateTransaction`):** jalankan dalam **1 database transaction**:
  1. Normalisasi `name`, `size`, `unit` dan hasilkan kunci deduplikasi (`normalized_name`, `normalized_size`, `normalized_unit`).
  2. Tentukan `category` (manual jika dipilih kasir, atau otomatis lewat `categorizer`).
  3. Cari `staging_items` berdasarkan unique key `(normalized_name, normalized_size, normalized_unit)`:
     - **Belum ada:** insert baris baru `staging_items` dengan `latest_price = price`, `sync_status = "pending"`.
     - **Sudah ada:** perbarui `name`, `size`, `unit`, `category`, `latest_price = price`, `updated_at = now`.
       - Jika `price` berbeda dari `latest_price` sebelumnya **atau** `sync_status == "pending"` → set `sync_status = "pending"`.
       - Jika `sync_status == "synced"` dan `price` tetap sama → pertahankan `sync_status = "synced"`.
  4. Insert `transactions` dengan `staging_item_id` mengarah ke ID `staging_items` di atas.
- **Edit & Void Transaksi (`UpdateTransaction`, `DeleteTransaction`):** jalankan dalam **1 database transaction**:
  - **Edit:** update detail/qty/price & hitung ulang `subtotal`.
  - **Void (Hapus):** hapus record dari `transactions`.
  - **Sinkronisasi `latest_price`:** jika transaksi yang diubah/dihapus memiliki `staging_item_id` dan merupakan transaksi terbaru untuk item tersebut, cari transaksi aktif paling akhir yang tersisa untuk `staging_item_id` itu lalu perbarui `latest_price` (dan set `sync_status = "pending"` bila harga berubah); jika tidak ada transaksi aktif tersisa, pertahankan harga terakhir pada `staging_items`.

### 2.3 Service Dashboard Omzet WIB (`services/revenue`)
Implementasikan agregasi omzet berbasis `time.LoadLocation("Asia/Jakarta")`:
- **Omzet Hari Ini:** sum `subtotal` + count transaksi dengan `created_at >= awal hari ini 00:00:00 WIB`.
- **Omzet Minggu Ini:** sum `subtotal` dengan `created_at >= Senin 00:00:00 WIB` pada minggu berjalan.
- **Omzet Bulan Ini:** sum `subtotal` dengan `created_at >= tanggal 1 00:00:00 WIB` pada bulan berjalan.
- **Pending Staging Count:** count `staging_items` dengan `sync_status = 'pending'`.

### 2.4 Routes & Handlers (`routes/web.go`, `handlers/transactions/`)
Daftarkan route di `routes/web.go` dengan `model.FromRoute`:
- `GET /` → render `Cashier/Index` dengan props: ringkasan omzet WIB, `pendingCount`, daftar transaksi hari ini (atau hasil filter tanggal/pencarian), daftar autocomplete `staging_items` (id, name, size, unit, category, latest_price), dan daftar kategori + satuan default.
- `POST /transactions` → validasi `StoreTransaction`, panggil `cashier.CreateTransaction`, redirect back + flash message sukses.
- `PUT /transactions/{transaction}` → validasi `UpdateTransaction`, panggil `cashier.UpdateTransaction`, redirect back + flash message.
- `DELETE /transactions/{transaction}` → panggil `cashier.DeleteTransaction`, redirect back + flash message.

### 2.5 Antarmuka Kasir Cepat Vue 3 + Inertia (`resources/js/pages/Cashier/Index.vue`)
- **Bagian Atas — Dashboard Omzet:** 3 kartu omzet (Hari Ini + jumlah transaksi, Minggu Ini, Bulan Ini) + badge/tautan cepat jumlah item `pending` menuju `/staging`.
- **Bagian Utama — Form Input Transaksi Cepat (1 Barang per Submit):**
  - Field `Nama Barang` (autofocus saat halaman dibuka & kembali fokus otomatis setelah submit) dengan dropdown **autocomplete** dari `staging_items`.
  - Memilih item autocomplete otomatis mengisi `Ukuran`, `Satuan`, `Kategori`, dan `Harga Jual` terakhir.
  - Field `Ukuran` (opsional), `Satuan` (combobox/quick-pick satuan umum seperti `pcs`, `batang`, `meter`, `kg`, `sak`, `kaleng`, `pail`, `dus`, `lembar`, `roll`, `set`), `Kategori` (otomatis terprediksi di client/server + bisa diubah manual), `Qty` (desimal `step="any"`, default `1`), dan `Harga Jual` (Rupiah bulat).
  - Live preview **Subtotal** (`Rp ...`) sebelum disimpan.
  - Submit via Inertia form (`useForm`) dengan feedback error validasi per field.
- **Bagian Bawah — Riwayat Transaksi:**
  - Daftar transaksi hari ini secara default + kontrol filter tanggal / pencarian barang.
  - Tombol **Edit** (modal edit cepat) dan **Hapus (Void)** dengan dialog konfirmasi.

### 2.6 Unit & Feature Tests Fase 2
- Uji `cashier`:
  - Insert barang baru → terbuat 1 transaksi + 1 `staging_item` berstatus `pending`.
  - Insert barang sama dengan variasi ukuran (`4X4` vs `4x4`) dan satuan sama → tidak membuat baris duplikat di `staging_items`.
  - Barang `synced` dijual dengan harga baru → `latest_price` terupdate dan `sync_status` kembali menjadi `pending`.
  - Barang `synced` dijual dengan harga sama → tetap `synced`.
  - Edit & void transaksi → omzet & `latest_price` tersinkronisasi dengan benar.
- Uji `revenue`:
  - Perhitungan omzet batas pergantian hari (`23:59 WIB` vs `00:01 WIB`), awal minggu (Senin WIB), dan awal bulan.

---

## Target File Fase 2

- `routes/web.go`
- `handlers/transactions/index.go`, `store.go`, `update.go`, `destroy.go`
- `services/cashier/cashier.go` & `services/cashier/cashier_test.go`
- `services/revenue/revenue.go` & `services/revenue/revenue_test.go`
- `resources/js/pages/Cashier/Index.vue`
- `resources/js/components/cashier/*` (Form transaksi, Autocomplete, Kartu Omzet, Tabel Riwayat & Modal Edit)

---

## Verifikasi Teknis Fase 2

1. `go test ./...` seluruhnya lulus (termasuk uji transaksi atomik, deduplikasi, transisi `SyncStatus`, dan omzet WIB).
2. Alur manual via `laravel dev`:
   - Input barang baru dengan qty desimal (`1.5` meter) → subtotal bulat benar, omzet bertambah real-time.
   - Ketik ulang nama barang → autocomplete muncul, field terisi otomatis, submit dengan harga baru → tidak ada duplikat di DB.
   - Edit & hapus transaksi → omzet langsung berubah sesuai data tersisa.

---

## Definition of Done (DoD) Fase 2

- [ ] Halaman Kasir Cepat (`/`) berfungsi end-to-end dengan 1 barang per submit dan autocomplete dari `staging_items`.
- [ ] Validasi input memakai `go.laravel.com/validation` + `r.Validate[T]()`.
- [ ] Penyimpanan transaksi & upsert staging berjalan atomik dalam 1 database transaction tanpa duplikasi kunci ternormalisasi.
- [ ] Item `synced` yang dijual dengan harga berbeda otomatis kembali menjadi `pending`.
- [ ] Edit dan void transaksi bekerja akurat dan menyinkronkan ulang omzet serta `latest_price`.
- [ ] Dashboard menampilkan omzet Hari Ini, Minggu Ini, dan Bulan Ini dalam zona waktu `Asia/Jakarta` (WIB).
- [ ] Seluruh unit & feature tests `go test` Fase 2 lulus.

