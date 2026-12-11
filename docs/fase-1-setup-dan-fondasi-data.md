# Fase 1 — Setup Proyek & Fondasi Data

**Referensi PRD:** [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md) (Bagian 2.2, 3, & 5)

## Tujuan Fase 1
Menyiapkan kerangka aplikasi **Laravel Go + Vue 3 (Inertia)** yang terhubung ke **PostgreSQL 17 native** (`staging_toko_bangunan`), menyelesaikan skema migrasi dan model database, serta membangun logika domain inti (`normalizer` & `categorizer`) lengkap dengan unit test.

---

## Ruang Lingkup & Langkah Pengerjaan

### 1.1 Inisialisasi Proyek Laravel Go & Konfigurasi `.env`
- Inisialisasi aplikasi Laravel Go menggunakan CLI: `laravel new --go` dengan frontend **Vue.js 3 + Inertia** (Vite).
- Pastikan `go.mod` memakai module `go.laravel.com` dan runtime **Go 1.27+** serta **Node.js 24+**.
- Konfigurasikan `.env` untuk koneksi PostgreSQL native (tanpa OrbStack/Docker):
  - Host: `127.0.0.1`, Port: `5432`
  - Database: `staging_toko_bangunan`
  - User: `ibrahimbahaly` (atau sesuai environment lokal)
  - Timezone aplikasi/database: `Asia/Jakarta` (WIB).

### 1.2 Migrasi Skema PostgreSQL (`go.laravel.com/schema`)
Buat migrasi terurut di `database/migrations/` untuk dua tabel utama:
1. **`staging_items`:**
   - `id` (`BIGSERIAL PRIMARY KEY`)
   - `name` (`VARCHAR(255) NOT NULL`)
   - `size` (`VARCHAR(100) NOT NULL DEFAULT ''`)
   - `unit` (`VARCHAR(50) NOT NULL DEFAULT ''`)
   - `normalized_name` (`VARCHAR(255) NOT NULL`)
   - `normalized_size` (`VARCHAR(100) NOT NULL DEFAULT ''`)
   - `normalized_unit` (`VARCHAR(50) NOT NULL DEFAULT ''`)
   - `category` (`VARCHAR(100) NOT NULL`)
   - `latest_price` (`BIGINT NOT NULL`)
   - `sync_status` (`VARCHAR(20) NOT NULL DEFAULT 'pending'`)
   - `last_exported_at` (`TIMESTAMPTZ NULL`)
   - `created_at`, `updated_at` (`TIMESTAMPTZ NOT NULL`)
   - **Indexes:**
     - `UNIQUE INDEX idx_staging_unique_item` pada `(normalized_name, normalized_size, normalized_unit)`
     - `INDEX idx_staging_sync_status` pada `(sync_status)`
2. **`transactions`:**
   - `id` (`BIGSERIAL PRIMARY KEY`)
   - `staging_item_id` (`BIGINT NULL`, FK → `staging_items(id)` `ON DELETE SET NULL`, indexed)
   - `name` (`VARCHAR(255) NOT NULL`)
   - `size` (`VARCHAR(100) NOT NULL DEFAULT ''`)
   - `unit` (`VARCHAR(50) NOT NULL DEFAULT ''`)
   - `category` (`VARCHAR(100) NOT NULL`)
   - `qty` (`NUMERIC(12,3) NOT NULL`)
   - `price` (`BIGINT NOT NULL`)
   - `subtotal` (`BIGINT NOT NULL`)
   - `created_at`, `updated_at` (`TIMESTAMPTZ NOT NULL`)
   - **Index:** `INDEX idx_transactions_created_at` pada `(created_at)`

### 1.3 Definisi Models (`go.laravel.com/model`)
- Buat struct model Go di `models/staging_item.go` dan `models/transaction.go` dengan tipe presisi:
  - `Price`, `Subtotal`, `LatestPrice` bertipe `int64`.
  - `Qty` bertipe `float64`.
  - `StagingItemID` dan `LastExportedAt` bertipe pointer (`*int64`, `*time.Time`) untuk nilai nullable.

### 1.4 Domain Service: Normalizer (`services/normalizer`)
Implementasikan fungsi murni (*pure functions*) untuk menstandarkan input sebelum disimpan dan dideduplikasi:
- **Normalisasi teks umum:** trim whitespace di awal/akhir dan gabungkan spasi ganda menjadi satu spasi.
- **Standarisasi `Size`:**
  - Ubah pemisah dimensi `4X4`, `4 X 4`, `4 x 4`, `4×4` → `4x4`.
  - Ubah `inch`, `inci`, `in` (sebagai satuan ukuran, mis. `3/4 inch` / `1 in`) → `"`.
  - Seragamkan satuan panjang (`mm`, `cm`, `m`) ke huruf kecil tanpa spasi berlebih.
  - Izinkan string kosong `""` jika barang tidak memiliki ukuran.
- **Standarisasi `Unit`:** trim dan lowercase (mis. `Batang` → `batang`, `PCS` → `pcs`); izinkan string kosong `""`.
- **Kunci deduplikasi:** hasilkan `NormalizedName`, `NormalizedSize`, `NormalizedUnit` (lowercase + rapi spasi) untuk unique key `(normalized_name, normalized_size, normalized_unit)`.

### 1.5 Domain Service: Auto-Categorizer (`services/categorizer`)
Implementasikan fungsi penentuan kategori otomatis (case-insensitive keyword matching) untuk 8 kategori utama + fallback:
1. `Pipa & Fitting`
2. `Semen & Material Dasar`
3. `Besi & Baja`
4. `Cat & Pelapis`
5. `Paku, Baut & Mur`
6. `Kelistrikan`
7. `Kayu & Triplek`
8. `Alat Pertukangan`
9. `Lain-lain` *(fallback)*

Sediakan juga daftar konstanta kategori agar backend dan dropdown frontend memakai daftar yang konsisten.

### 1.6 Unit Test Fase 1
- Tulis unit test menggunakan `go test` untuk:
  - Berbagai variasi ukuran (`4X4`, `4 X 4`, `4×4`, `3/4 inch`, `1.5 in`, `50 KG`, string kosong `""`).
  - Normalisasi nama & satuan dengan spasi berlebih atau huruf campuran.
  - Pencocokan keyword semua 8 kategori dan kasus fallback `Lain-lain`.

---

## Target File Fase 1

- `.env` / `.env.example`
- `database/migrations/*_create_staging_items_table.go`
- `database/migrations/*_create_transactions_table.go`
- `models/staging_item.go`
- `models/transaction.go`
- `services/normalizer/normalizer.go` & `services/normalizer/normalizer_test.go`
- `services/categorizer/categorizer.go` & `services/categorizer/categorizer_test.go`

---

## Verifikasi Teknis Fase 1

1. `laravel migrate` berhasil membuat tabel `staging_items` dan `transactions` beserta index & foreign key di database `staging_toko_bangunan`.
2. `go test ./services/...` lulus 100%.
3. `laravel dev` dapat menjalankan server Laravel Go dan Vite tanpa error dan halaman starter Inertia bisa dibuka di browser.

---

## Definition of Done (DoD) Fase 1

- [x] Proyek Laravel Go + Vue 3 + Inertia terinisialisasi dan berjalan via `laravel dev`.
- [x] Koneksi PostgreSQL native (`127.0.0.1:5432`, DB `staging_toko_bangunan`) aktif tanpa OrbStack/Docker.
- [x] Tabel `staging_items` dan `transactions` termigrasi bersih dengan unique index dan constraint yang tepat.
- [x] Model Go (`Transaction` dan `StagingItem`) memakai `int64` untuk Rupiah dan `float64` untuk `Qty`.
- [x] Package `normalizer` dan `categorizer` terimplementasi dan seluruh unit test `go test` lulus.

