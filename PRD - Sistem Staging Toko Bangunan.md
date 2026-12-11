# Product Requirements Document (PRD)

- **Project Name:** Sistem Staging Data & Kasir Cepat Toko Bangunan
- **Tech Stack:** Laravel Go (`go.laravel.com`, Go 1.27+), Vue.js 3 (Inertia.js built-in), PostgreSQL (native, tanpa OrbStack)
- **Version:** 2.0.0
- **Timezone Default:** `Asia/Jakarta` (WIB)
- **Autentikasi MVP:** Tanpa login (single-store kasir lokal/internal; opsi autentikasi untuk fase berikutnya)

---

## 1. Ringkasan Proyek

Aplikasi ini adalah sistem pencatatan transaksi (kasir cepat) berbasis single-page application (SPA) yang sekaligus berfungsi sebagai pengumpul (*staging*) data master barang dan harga jual toko bangunan. Tujuannya menangkap nama barang, ukuran, satuan, dan harga jual secara instan saat transaksi berlangsung, menghitung omzet real-time, serta menyediakan data bersih terdeduplikasi yang siap diekspor ke format CSV untuk diimpor ke sistem manajemen utama tanpa memikirkan HPP (Harga Pokok Penjualan).

---

## 2. Fitur Utama

### 2.1 Input Transaksi Cepat (1 Barang per Submit + Autocomplete)
- Alur kasir **1 barang per submit** yang ramah keyboard (`Enter` untuk lanjut/simpan, fokus otomatis kembali ke kolom Nama Barang setelah submit).
- **Autocomplete dari `staging_items`:** Saat kasir mengetik Nama Barang, muncul saran barang yang sudah pernah tercatat. Memilih saran otomatis mengisi `Ukuran`, `Satuan`, `Kategori`, dan `Harga Jual` terakhir (masih dapat diubah sebelum disimpan).
- **Field input form:**
  - `Nama Barang` *(wajib)*: teks nama produk.
  - `Ukuran` *(opsional)*: mis. `4x4`, `3/4"`, `50kg`, atau kosong jika barang tidak memiliki ukuran (mis. kuas, lem).
  - `Satuan` *(opsional)*: quick-pick/combobox satuan umum toko bangunan (`pcs`, `batang`, `meter`, `kg`, `sak`, `kaleng`, `pail`, `kotak`, `dus`, `lembar`, `roll`, `set`, `m3`, `liter`) atau ketik bebas.
  - `Kategori` *(otomatis + override manual)*: terisi otomatis saat mengetik berdasarkan aturan auto-kategori, namun kasir dapat menggantinya lewat dropdown.
  - `Qty` *(wajib)*: angka desimal (`float64 > 0`), mendukung pecahan seperti `0.5` kg atau `1.5` meter (default `1`).
  - `Harga Jual` *(wajib)*: bilangan bulat Rupiah (`int64 > 0`), tanpa desimal.
- **Live Subtotal Preview:** Menampilkan `Subtotal = round(Qty * Price)` dalam Rupiah bulat (`int64`) secara real-time sebelum transaksi disimpan.

### 2.2 Normalisasi & Auto-Kategori
- **Normalisasi teks & kunci deduplikasi:**
  - Trim spasi di awal/akhir dan rapikan spasi ganda menjadi satu spasi.
  - Simpan versi tampilan yang rapi pada `name`, `size`, `unit`, serta kunci pencarian/deduplikasi huruf kecil pada `normalized_name`, `normalized_size`, `normalized_unit`.
  - **Standarisasi `Size`:** Ubah variasi pemisah dimensi `4X4`, `4 X 4`, `4×4` menjadi `4x4`; ubah `inch` / `inci` / `in` menjadi `"`; seragamkan unit panjang (`mm`, `cm`, `m`) ke huruf kecil; izinkan string kosong `""` untuk barang tanpa ukuran.
  - **Standarisasi `Unit`:** Trim dan ubah ke huruf kecil (mis. `Batang` → `batang`, `PCS` → `pcs`); izinkan string kosong `""` jika tidak diisi.
- **Auto-Kategori (keyword matching case-insensitive + fallback):**
  - `Pipa & Fitting` (pipa, pvc, rucika, elbow, knee, tee, sok, valve, kran)
  - `Semen & Material Dasar` (semen, pasir, batu, bata, hebel, mortar, gresik, tiga roda, holcim)
  - `Besi & Baja` (besi, baja, holo, hollow, kanal, siku, wiremesh, beton, cnp, spandek, bondek)
  - `Cat & Pelapis` (cat, dulux, nippon, avitex, aquaproof, no drop, vernis, thinner, kuas, rol)
  - `Paku, Baut & Mur` (paku, baut, mur, sekrup, skrup, fisher, dynabolt, angkur, ring)
  - `Kelistrikan` (kabel, saklar, stop kontak, mcb, lampu, fitting, pipa conduit, broco)
  - `Kayu & Triplek` (kayu, kaso, reng, balok, triplek, multiplek, papan, mdf, hpl)
  - `Alat Pertukangan` (palu, gergaji, obeng, tang, meteran, bor, gerinda, cangkul, sendok semen)
  - `Lain-lain` (fallback jika tidak ada keyword yang cocok)

### 2.3 Staging, Deduplikasi, & Aturan `SyncStatus`
- **Kunci unik deduplikasi:** Kombinasi `(normalized_name, normalized_size, normalized_unit)` pada tabel `staging_items`.
- **Eksekusi atomik:** Penyimpanan `transactions` dan upsert `staging_items` berjalan di dalam **satu database transaction** sehingga data transaksi dan staging selalu konsisten.
- **Aturan upsert & transisi `SyncStatus`:**
  - Jika kombinasi belum ada di `staging_items`: buat entry baru dengan `latest_price = Price` dan `sync_status = "pending"`.
  - Jika kombinasi sudah ada di `staging_items`: perbarui `name`, `size`, `unit` (jika perlu), `category`, `latest_price = Price`, dan `updated_at`.
    - Jika `Price` berubah dari `latest_price` sebelumnya **atau** status sebelumnya sudah `"pending"`, set `sync_status = "pending"` agar perubahan harga ikut terekspor pada ekspor CSV berikutnya.
    - Jika status sebelumnya `"synced"` dan `Price` tidak berubah, pertahankan `sync_status = "synced"`.
- **Halaman Manajemen Staging (`/staging`):**
  - Filter status (`Semua`, `Pending`, `Synced`), filter kategori, dan pencarian teks (nama/ukuran/satuan).
  - Edit manual item staging (koreksi nama, ukuran, satuan, kategori, atau harga terakhir — perubahan harga atau koreksi master dapat di-set kembali ke `pending`).
  - Hapus item staging duplikat/salah input (relasi pada `transactions.staging_item_id` otomatis menjadi `NULL` tanpa menghapus riwayat omzet).
  - Aksi reset status per item dari `synced` kembali ke `pending`.

### 2.4 Riwayat Transaksi & Koreksi (Edit / Void)
- Daftar transaksi hari ini di halaman utama (plus filter tanggal atau pencarian untuk melihat riwayat transaksi sebelumnya).
- Kasir dapat **mengedit** atau **menghapus (void)** transaksi jika terjadi salah ketik qty atau harga:
  - Omzet dashboard otomatis terhitung ulang dari `transactions` yang masih aktif.
  - Jika transaksi yang diubah atau dihapus adalah transaksi paling akhir untuk `staging_items` terkait, sistem menyinkronkan ulang `latest_price` pada `staging_items` berdasarkan transaksi aktif terbaru yang tersisa (atau mempertahankan harga terakhir jika tidak ada transaksi lain yang tersisa).

### 2.5 Dashboard Omzet Real-Time
- Seluruh kalkulasi periode waktu menggunakan timezone **`Asia/Jakarta` (WIB)**:
  - **Omzet Hari Ini:** Total `subtotal` transaksi mulai pukul `00:00:00` WIB hari ini s.d. sekarang, disertai jumlah transaksi hari ini.
  - **Omzet Minggu Ini:** Total `subtotal` transaksi mulai hari **Senin** pukul `00:00:00` WIB pada minggu berjalan s.d. sekarang.
  - **Omzet Bulan Ini:** Total `subtotal` transaksi mulai **tanggal 1** pukul `00:00:00` WIB pada bulan berjalan s.d. sekarang.
  - **Ringkasan Staging Pending:** Badge/kartu informasi jumlah item `staging_items` berstatus `"pending"` yang siap diekspor.

### 2.6 Ekspor CSV Siap Sistem Utama
- **Ekspor Pending (Utama):**
  - Mengambil semua `staging_items` dengan `sync_status = "pending"`.
  - Menghasilkan file CSV ber-encoding **UTF-8 dengan BOM (`\xEF\xBB\xBF`)** agar karakter dan kolom langsung terbaca rapi di Microsoft Excel maupun sistem manajemen utama.
  - Delimiter koma `,`, angka harga bulat tanpa pemisah ribuan (`15000`, bukan `15.000`), escaping standar RFC 4180 untuk teks yang mengandung koma atau tanda kutip.
  - **Header kolom:** `name,size,unit,category,latest_price,updated_at` (`updated_at` format ISO-8601 / `YYYY-MM-DD HH:MM:SS` WIB).
  - **Nama file:** `staging-toko-bangunan-YYYYMMDD-HHMMSS.csv`.
  - Setelah data CSV selesai disusun untuk diunduh, item yang diekspor otomatis ditandai `sync_status = "synced"` dan `last_exported_at = now` (dalam database transaction).
- **Recovery / Ekspor Ulang:**
  - Tombol **Ekspor Semua (Re-export All)** untuk mengunduh seluruh isi `staging_items` tanpa kehilangan riwayat jika file CSV sebelumnya gagal terunduh atau hilang (tidak merusak status `synced` item lain; item yang masih `pending` tetap bisa ikut ditandai atau disediakan mode read-only export all).
  - Opsi per-item di halaman staging untuk mengembalikan status ke `pending`.

---

## 3. Struktur Database (PostgreSQL & Models)

> **Catatan Tipe Data:**
> - Nilai uang Rupiah (`price`, `subtotal`, `latest_price`) menggunakan `BIGINT` (`int64`) agar bebas dari galat pembulatan floating-point.
> - Kuantitas (`qty`) menggunakan `DOUBLE PRECISION` / `NUMERIC(12,3)` (`float64`) agar mendukung pembelian pecahan (mis. `0.5` kg, `1.5` meter).

### Model `Transaction` (Tabel: `transactions`)
Log setiap penjualan cepat yang masuk.

- `ID`: `int64` (`BIGSERIAL PRIMARY KEY`)
- `StagingItemID`: `*int64` (`BIGINT NULL`, FK → `staging_items(id)` `ON DELETE SET NULL`, indexed)
- `Name`: `string` (`VARCHAR(255) NOT NULL`)
- `Size`: `string` (`VARCHAR(100) NOT NULL DEFAULT ''`)
- `Unit`: `string` (`VARCHAR(50) NOT NULL DEFAULT ''`)
- `Category`: `string` (`VARCHAR(100) NOT NULL`)
- `Qty`: `float64` (`NUMERIC(12,3) NOT NULL`)
- `Price`: `int64` (`BIGINT NOT NULL`)
- `Subtotal`: `int64` (`BIGINT NOT NULL`)
- `CreatedAt`: `time.Time` (`TIMESTAMPTZ NOT NULL`, indexed)
- `UpdatedAt`: `time.Time` (`TIMESTAMPTZ NOT NULL`)

### Model `StagingItem` (Tabel: `staging_items`)
Master produk bersih terdeduplikasi yang siap diekspor ke sistem utama.

- `ID`: `int64` (`BIGSERIAL PRIMARY KEY`)
- `Name`: `string` (`VARCHAR(255) NOT NULL`)
- `Size`: `string` (`VARCHAR(100) NOT NULL DEFAULT ''`)
- `Unit`: `string` (`VARCHAR(50) NOT NULL DEFAULT ''`)
- `NormalizedName`: `string` (`VARCHAR(255) NOT NULL`)
- `NormalizedSize`: `string` (`VARCHAR(100) NOT NULL DEFAULT ''`)
- `NormalizedUnit`: `string` (`VARCHAR(50) NOT NULL DEFAULT ''`)
- `Category`: `string` (`VARCHAR(100) NOT NULL`)
- `LatestPrice`: `int64` (`BIGINT NOT NULL`)
- `SyncStatus`: `string` (`VARCHAR(20) NOT NULL DEFAULT 'pending'`, indexed; nilai valid: `"pending"` | `"synced"`)
- `LastExportedAt`: `*time.Time` (`TIMESTAMPTZ NULL`)
- `CreatedAt`: `time.Time` (`TIMESTAMPTZ NOT NULL`)
- `UpdatedAt`: `time.Time` (`TIMESTAMPTZ NOT NULL`)

**Constraint & Index:**
- `UNIQUE INDEX idx_staging_unique_item ON staging_items (normalized_name, normalized_size, normalized_unit)`
- `INDEX idx_staging_sync_status ON staging_items (sync_status)`
- `INDEX idx_transactions_created_at ON transactions (created_at)`

---

## 4. Rancangan Route & Halaman (SPA Inertia)

| Method & Path | Fungsi | Keterangan |
|---|---|---|
| `GET /` | Halaman Kasir Cepat & Dashboard Omzet | Mengirim props omzet WIB (hari/minggu/bulan), transaksi terbaru, jumlah pending, daftar saran `staging_items` untuk autocomplete, dan daftar kategori. |
| `POST /transactions` | Simpan Transaksi Cepat | Validasi input, normalisasi, auto-kategori, simpan `Transaction` + upsert `StagingItem` secara atomik, redirect kembali dengan flash message. |
| `PUT /transactions/{transaction}` | Edit Transaksi | Update qty/harga/detail transaksi, hitung ulang subtotal, sinkronkan `latest_price` di `staging_items` jika relevan. |
| `DELETE /transactions/{transaction}` | Hapus (Void) Transaksi | Hapus transaksi, sinkronkan `latest_price` di `staging_items` dari transaksi aktif terakhir jika relevan. |
| `GET /staging` | Halaman Manajemen Staging | Daftar `staging_items` dengan filter status (`pending`/`synced`), kategori, pencarian, dan ringkasan statistik. |
| `PUT /staging/{item}` | Edit Item Staging | Koreksi nama/ukuran/satuan/kategori/harga pada master staging dengan validasi unik kombinasi ternormalisasi. |
| `DELETE /staging/{item}` | Hapus Item Staging | Hapus item staging duplikat atau salah input tanpa menghapus catatan transaksi historis. |
| `POST /staging/{item}/reset-status` | Reset Status ke `pending` | Menandai ulang item `synced` menjadi `pending` agar ikut pada ekspor berikutnya. |
| `POST /staging/export` | Unduh CSV Staging | Mendukung mode `pending` (default, sekaligus menandai item jadi `synced`) atau `all` (re-export semua). Dipicu via form submit non-Inertia agar browser mengunduh file CSV secara native. |

---

## 5. Vibe Coding Guidelines (Laravel Go Context)

> **Instruksi untuk AI Coding Assistant:** Gunakan referensi **Laravel Go (`go.laravel.com`)** di bawah ini, **BUKAN** Laravel PHP dan **BUKAN** framework Go lain seperti Gin/Fiber/Echo.

### A. Dependency, Runtime, & Database Lokal (Tanpa OrbStack)
- Aplikasi menggunakan module `go.laravel.com` dengan **Go 1.27+** dan **Node.js 24+** (untuk Vite + Vue 3).
- Gunakan `laravel dev` untuk menjalankan server Go + Vite secara bersamaan dan `laravel migrate` untuk migrasi database.
- **Database PostgreSQL:** Gunakan PostgreSQL native (misalnya instalasi lokal via Homebrew `postgresql@17` / Postgres.app, atau koneksi PostgreSQL melalui `.env`), **jangan menggunakan OrbStack atau Docker**.

### B. Routing & Handlers
- Routing didefinisikan di `routes/web.go` menggunakan `go.laravel.com/routing` dan `go.laravel.com/web`.
- Setiap handler menerima `*web.Request` dan me-return `*web.Response`.
- Manfaatkan route model binding dengan `model.FromRoute[T](r, "param")` untuk mengambil record atau otomatis mengembalikan `404`.

### C. Inertia.js (Vue 3) Integration & CSV Download
- Laravel Go memiliki Inertia bawaan melalui `go.laravel.com/inertia`; tidak perlu membuat endpoint REST/JSON terpisah untuk halaman UI. Props di-passing secara langsung via `inertia.Render("PageName", inertia.Props{...})`.
- Untuk unduhan file CSV (`POST /staging/export`), gunakan response download/header dari `go.laravel.com/web` (`web.Download` atau chaining `.WithHeader("Content-Type", "text/csv; charset=utf-8").WithHeader("Content-Disposition", ...)`), dan picu dari frontend dengan form HTML biasa / non-Inertia submission agar browser memproses unduhan file.

### D. ORM, Models, & Migrations
- Laravel Go menggunakan ORM generik (`go.laravel.com/model`), seperti `model.Query[T]()`, `model.Find[T]()`, `model.Create()`, serta schema builder (`go.laravel.com/schema`) untuk migrasi PostgreSQL.
- Gunakan database transaction untuk operasi gabungan `Transaction` + upsert `StagingItem` serta saat menandai item menjadi `synced` pada ekspor CSV.

### E. Request Validation (Input Form)
- Validasi di Laravel Go menggunakan paket `go.laravel.com/validation` dan `go.laravel.com/validation/rule` dengan mendefinisikan method `Rules() validation.Rules` pada struct form (`validation.For(f, rule.Field(...))`), lalu dipanggil di handler melalui `form, err := r.Validate[FormStruct]()`.
- Jangan menggunakan struct tags validator ala Gin/Echo atau `web.Validate`.

### F. Pengujian (Testing)
- Gunakan `go test` bawaan Go untuk menguji:
  1. Normalisasi `Name`, `Size` (`4X4` → `4x4`, `inch` → `"`), dan `Unit`.
  2. Aturan auto-kategori + fallback `Lain-lain`.
  3. Deduplikasi `(normalized_name, normalized_size, normalized_unit)` dan transisi `SyncStatus` (`pending` ↔ `synced`).
  4. Perhitungan subtotal bulat (`round(Qty * Price)`) serta agregasi omzet `Asia/Jakarta` (hari/minggu/bulan).
  5. Format output CSV (UTF-8 BOM, header kolom, nilai harga bulat, escaping koma/kutip) serta pembaruan `sync_status` menjadi `synced`.

---

## 6. Kriteria Selesai (Acceptance Criteria MVP)

- [ ] Kasir dapat mencatat transaksi dengan cepat (1 barang per submit) memakai autocomplete dari `staging_items` maupun barang baru, termasuk qty pecahan dan satuan opsional.
- [ ] Normalisasi ukuran/teks dan auto-kategori berjalan otomatis saat input, dan kasir tetap bisa mengubah kategori secara manual.
- [ ] Kombinasi `(normalized_name, normalized_size, normalized_unit)` yang sama tidak menghasilkan baris ganda di `staging_items`; harga baru mengupdate `latest_price` dan mengembalikan `sync_status` menjadi `"pending"`.
- [ ] Transaksi dapat diedit atau dihapus (void), dengan omzet dashboard dan `latest_price` staging tetap akurat.
- [ ] Dashboard menampilkan omzet Hari Ini, Minggu Ini, dan Bulan Ini secara akurat dalam zona waktu `Asia/Jakarta` (WIB).
- [ ] Ekspor CSV mengunduh file UTF-8 BOM yang valid untuk seluruh item `pending` lalu menandainya sebagai `synced`, serta tersedia fitur **Ekspor Semua** dan **Reset Status** untuk pemulihan jika unduhan bermasalah.
- [ ] Aplikasi terhubung ke PostgreSQL native (tanpa OrbStack) dan seluruh unit/feature test `go test` lulus.
