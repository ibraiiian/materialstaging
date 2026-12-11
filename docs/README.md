# Roadmap Pengembangan per Fase — Sistem Staging Data & Kasir Cepat Toko Bangunan

Dokumen ini membagi pembangunan aplikasi menjadi **4 fase terstruktur** hingga siap pakai (MVP), berdasarkan [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md) (versi `2.0.0`).

---

## Ringkasan Fase

| Fase | Dokumen | Fokus Utama | Output Utama | Status |
|---|---|---|---|---|
| **Fase 1** | [fase-1-setup-dan-fondasi-data.md](./fase-1-setup-dan-fondasi-data.md) | Setup proyek & fondasi data | Project Laravel Go + Vue 3 (Inertia), migrasi & model PostgreSQL, domain `normalizer` & `categorizer` + unit test | `[x]` Selesai |
| **Fase 2** | [fase-2-kasir-cepat-dan-staging-engine.md](./fase-2-kasir-cepat-dan-staging-engine.md) | Kasir cepat, staging atomik & omzet | Halaman Kasir (`/`), autocomplete staging, upsert/deduplikasi atomik, dashboard omzet WIB, riwayat & edit/void transaksi | `[ ]` Belum mulai |
| **Fase 3** | [fase-3-manajemen-staging-dan-ekspor-csv.md](./fase-3-manajemen-staging-dan-ekspor-csv.md) | Manajemen master & ekspor CSV | Halaman Staging (`/staging`), filter/edit/hapus/reset status, ekspor CSV UTF-8 BOM + mode Re-export All | `[ ]` Belum mulai |
| **Fase 4** | [fase-4-polish-ux-testing-dan-kesiapan-pakai.md](./fase-4-polish-ux-testing-dan-kesiapan-pakai.md) | Polish UX, uji E2E & operasional | Optimasi keyboard & performa, uji batas waktu WIB & file CSV di spreadsheet, panduan operasional toko (`README.md`) | `[ ]` Belum mulai |

---

## Ringkasan Stack & Konvensi Teknis

- **Backend Framework:** Laravel Go (`go.laravel.com`, Go `1.27+`) — bukan Laravel PHP dan bukan Gin/Fiber/Echo.
- **Frontend:** Vue.js 3 + Inertia.js bawaan Laravel Go + Vite (Node.js `24+`).
- **Database:** PostgreSQL `17` native via Homebrew (tanpa OrbStack/Docker), database `staging_toko_bangunan` di `127.0.0.1:5432`.
- **Timezone:** `Asia/Jakarta` (WIB) untuk seluruh perhitungan omzet harian, mingguan, bulanan, dan timestamp ekspor.
- **Tipe Data Kritis:**
  - Rupiah (`price`, `subtotal`, `latest_price`): `int64` (`BIGINT`) — tanpa pembulatan float.
  - Kuantitas (`qty`): `float64` (`NUMERIC(12,3)`) — mendukung pecahan (`0.5` kg, `1.5` meter).
- **Autentikasi MVP:** Tanpa login (single-store kasir lokal/internal).

---

## Aturan Eksekusi Antar Fase

1. Kerjakan setiap fase secara berurutan dari **Fase 1 → Fase 4**.
2. Jangan lanjut ke fase berikutnya sebelum seluruh checklist **Definition of Done (DoD)** dan verifikasi (`go test`, migrasi, atau build) pada fase berjalan dinyatakan lulus.
3. Setiap perubahan skema atau aturan bisnis harus tetap sinkron dengan [PRD - Sistem Staging Toko Bangunan.md](../PRD%20-%20Sistem%20Staging%20Toko%20Bangunan.md).

