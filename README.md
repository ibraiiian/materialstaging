# Sistem Staging Data & Kasir Cepat Toko Bangunan

Aplikasi kasir cepat (*single-page application*) untuk mencatat transaksi penjualan toko bangunan secara instan, menghitung omzet real-time dalam zona waktu **WIB (`Asia/Jakarta`)**, menstandarkan nama/ukuran/satuan & kategori barang secara otomatis, mendeduplikasi master barang staging, serta mengekspor data siap impor ke format **CSV UTF-8 BOM**.

## Stack Teknologi

- **Backend:** [Laravel Go](https://go.laravel.com) (`Go 1.27+`)
- **Frontend:** Vue 3 + Inertia.js v3 + Tailwind CSS v4 + Three.js + Phosphor Icons
- **Database:** PostgreSQL 17 native (tanpa OrbStack/Docker)

---

## 1. Persiapan Database PostgreSQL (macOS Homebrew)

Pastikan PostgreSQL native berjalan di port `5432` (tanpa OrbStack/Docker):

```sh
# Install jika belum ada
brew install postgresql@17

# Jalankan service PostgreSQL
brew services start postgresql@17

# Buat database proyek (cukup sekali)
createdb staging_toko_bangunan
```

Salin `.env.example` menjadi `.env` (jika belum ada) dan pastikan `DATABASE_URL` serta `TZ=Asia/Jakarta` sesuai dengan user PostgreSQL lokal Anda:

```env
TZ=Asia/Jakarta
DATABASE_URL=postgres://<username>@127.0.0.1:5432/staging_toko_bangunan?sslmode=disable
```

Lalu jalankan migrasi tabel:

```sh
go run . migrate
```

---

## 2. Menjalankan Aplikasi

### Mode Development
```sh
npm install
laravel dev
```
Atau jika ingin menjalankan manual tanpa CLI wrapper:
```sh
npm run dev
```
Aplikasi dapat diakses melalui `http://localhost:8000` (atau port yang tertera pada terminal).

### Mode Produksi (Binary Tunggal)
```sh
npm run build
go build -o app .
./app serve
```

---

## 3. Pengujian & Verifikasi Kode

```sh
go test -count=1 ./...
go vet ./...
npm run types:check
npm run build
```

---

## 4. Backup & Restore Database Harian

### Backup Harian (`pg_dump`)
```sh
pg_dump -h 127.0.0.1 -U <username> -Fc staging_toko_bangunan > backup-$(date +%Y%m%d).dump
```

### Restore Database (`pg_restore`)
```sh
createdb staging_toko_bangunan
pg_restore -h 127.0.0.1 -U <username> -d staging_toko_bangunan backup-YYYYMMDD.dump
```

---

## 5. Troubleshooting Singkat

- **Gagal koneksi ke PostgreSQL (`connection refused` di port `5432`):**
  Jalankan `brew services start postgresql@17` lalu pastikan siap dengan `pg_isready -h 127.0.0.1 -p 5432`.
- **File CSV ekspor gagal terunduh / hilang setelah status berubah menjadi `Synced`:**
  Buka halaman **Master Staging** (`/staging`), lalu gunakan tombol **Ekspor Semua (Backup)** untuk mengunduh ulang seluruh data staging, atau klik **Reset Pending** pada baris barang tertentu.
- **Tampilan aset lama masih muncul:**
  Jalankan `npm run build` lalu hard-refresh browser (`Cmd+Shift+R`).
