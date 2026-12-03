# Laporan Tindak Lanjut Audit UI Anti-Slop #001

- **Tanggal:** 2026-12-03
- **Audit Acuan:** `anti-slop/audit-001-2026-12-03.md`
- **Arah Desain:** `DESIGN.md` (Editorial Hospitality Hangat)
- **Design Read (R-37 / Part 3):** Platform marketplace dan manajemen kos untuk pencari kos, penghuni, dan pemilik kos dalam bahasa visual Editorial Hospitality Hangat (`Dial: ENERGY 2 / RHYTHM 2 / MOTION 1` untuk publik/onboarding, `ENERGY 1 / RHYTHM 1 / MOTION 1` untuk konsol operasional).
- **Status Keseluruhan:** **PASS (14 dari 14 temuan diperbaiki dan diverifikasi)**

---

## Keputusan Desain Utama (R-31)

- **Warna (`#FAF8F5`, `#FFFFFF`, `#8C8275`, `#7C1D30`, `#855808`):** Kertas linen hangat menggantikan abu-abu dingin agar karakter hunian terasa ramah, sementara batas kontrol `#8C8275` mengangkat kontras non-teks input dan tombol menjadi `3.77:1` (`>= 3.0:1`).
- **Tipografi (`--font-display` serif editorial + `--font-sans` + skala `clamp()`):** Membedakan suara sambutan halaman publik dan autentikasi dari teks formulir/tabel keuangan tanpa memuat font eksternal yang memblokir render.
- **Tata Letak & Ritme (`RHYTHM 2`):** Hero publik memakai komposisi asimetris (judul + CTA berpasangan dengan panel direktori indeks bergaris horizontal), sedangkan seksi pemilik di bawah memakai daftar keunggulan bergaris tanpa tiga kartu seragam.
- **Navigasi 3-Tahap (`< 768px`, `768-1023px`, `>= 1024px`):** HP memakai bottom bar aktif, tablet memakai bilah navigasi horizontal + pemilih mode ringkas, desktop memakai sidebar, dan rute fase lanjutan ditandai non-klik `Segera hadir`.
- **Variasi Radius & Elevasi (R-11, R-12):** Kartu dan panel duduk datar di atas kanvas tanpa bayangan, tombol dan input `8px` dengan umpan balik tekan `:active`, sedangkan `Lencana` memakai `6px` (`rounded-md`) agar tidak semua elemen berbentuk pil.

---

## Status Perbaikan Temuan (#1 - #14)

| # | Aturan | Ringkasan Perbaikan | Status | Berkas Utama |
|---|---|---|---|---|
| 1 | R-25 | Ubah `--color-garis-tegas` menjadi `#8c8275` (`3.77:1` di `#FFFFFF`, `3.56:1` di `#FAF8F5`) | FIXED | `web/src/styles/tokens.css` |
| 2 | R-24, R-26, C-2 | Tandai rute fase lanjutan sebagai `segeraHadir` (non-klik di sidebar, tersembunyi dari bar aktif) | FIXED | `web/src/lib/menu.ts`, `web/src/components/layout/AppLayout.tsx` |
| 3 | R-17, R-26, R-36, R-38 | Hapus tabel dummy `DATA_RINGKASAN`, `Rp2.532.000`, dan tombol `Uji Dialog`; ganti status akun, onboarding, dan `/healthz` + `/readyz` nyata | FIXED | `web/src/features/beranda/HalamanBeranda.tsx` |
| 4 | R-23, R-38 | Ganti placeholder nama/kos fiktif (`Contoh: Nadia Pratama`, dll.) dengan placeholder deskriptif netral | FIXED | `web/src/features/auth/HalamanDaftar.tsx`, `web/src/features/onboarding/HalamanDaftarPemilik.tsx` |
| 5 | R-02 | Hapus seluruh karakter em dash di judul, kode mode, footer, dan `.txt` kode cadangan (sekalian baca merek dinamis di unduhan `.txt`) | FIXED | `web/index.html`, `usePlatformConfig.ts`, `authContext.tsx`, `BagianKeamanan2FA.tsx`, `HalamanAwal.tsx` |
| 6 | R-39 | Tambahkan `cursor: pointer`, `cursor: not-allowed`, dan umpan balik tekan `:active` di layer dasar & `Tombol` | FIXED | `web/src/index.css`, `web/src/components/ui/Tombol.tsx` |
| 7 | R-37, R-20 | Terapkan seluruh palet Editorial Hospitality Hangat dan `--font-display` sesuai `DESIGN.md` | FIXED | `web/src/styles/tokens.css`, `web/src/index.css` |
| 8 | R-09 | Hapus eyebrow badge kapsul di atas H1/H2 dan badge berulang di daftar Hero; pertahankan `Lencana` hanya untuk status nyata | FIXED | `web/src/features/publik/HalamanAwal.tsx` |
| 9 | R-14, R-05 | Ubah kolom kanan Hero dan daftar keunggulan pemilik menjadi daftar editorial bergaris horizontal bernomor indeks | FIXED | `web/src/features/publik/HalamanAwal.tsx` |
| 10 | R-06 | Terapkan `.font-display` dengan `clamp()` di judul utama dan ganti `uppercase tracking-wide` ke sentence case tenang | FIXED | `KerangkaAuth.tsx`, `TabelKartu.tsx`, `PemilihMode.tsx`, `AppLayout.tsx`, `HalamanProfil.tsx` |
| 11 | R-12 | Hapus `shadow-xs` dekoratif dari tautan merek pada `KerangkaAuth` | FIXED | `web/src/features/auth/KerangkaAuth.tsx` |
| 12 | R-11 | Ubah `Lencana` dari `rounded-full` menjadi `rounded-md` (6px) | FIXED | `web/src/components/ui/Lencana.tsx` |
| 13 | R-03, R-05 | Tambahkan tata letak navigasi tablet (`768px-1023px`) dengan nav horizontal + `PemilihMode ringkas` | FIXED | `web/src/components/layout/AppLayout.tsx` |
| 14 | C-1, R-15 | Ringkas catatan re-login 2FA menjadi satu instruksi langsung | FIXED | `web/src/features/profil/BagianKeamanan2FA.tsx` |

---

## Verifikasi Kontras WCAG 2.1 Setelah Perbaikan (R-25)

Diuji menggunakan rumus luminans `.agents/skills/antislop-human/contrast-check.py` (dijalankan lewat Node):
- `#1c1917` di `#faf8f5` (`--color-teks`): **16.50:1** (PASS)
- `#57534e` di `#faf8f5` (`--color-teks-sekunder`): **7.20:1** (PASS)
- `#665f58` di `#faf8f5` / `#f3efe9` (`--color-teks-redup`): **5.93:1** / **5.48:1** (PASS)
- `#8c8275` di `#ffffff` / `#faf8f5` (`--color-garis-tegas` batas kontrol non-teks `>= 3.0:1`): **3.77:1** / **3.56:1** (PASS)
- `#ffffff` di `#7c1d30` (`Tombol` utama): **10.12:1** (PASS)
- `#7c1d30` di `#fdf2f4` (`Lencana` marun): **9.24:1** (PASS)
- `#855808` di `#fef7e6` / `#faf8f5` (`Lencana` & teks emas): **5.79:1** / **5.83:1** (PASS)
- `#15803d` di `#f0fdf4` (`Lencana` sukses): **4.79:1** (PASS)
- `#854d0e` di `#fefce8` (`Lencana` peringatan): **6.62:1** (PASS)
- `#b91c1c` di `#fef2f2` (`Lencana` bahaya): **5.91:1** (PASS)

---

## Bukti Click-Through & Uji Otomatis (R-35)

- **Vitest (`npm run test`):** 6/6 berkas uji, **26/26 tes PASS** (`client.test.ts`, `format.test.ts`, `komponen.test.tsx`, `RuteTerlindungi.test.tsx`, `authFlows.test.tsx`, `onboarding.test.tsx`).
- **Playwright pada Microsoft Edge (`npx playwright test --timeout=30000`):** 4/4 skenario PASS (`22.8s`):
  1. Publik `/` -> `Daftar Akun` -> `/daftar` (isi & kirim form -> konfirmasi non-enumeratif) -> `/verifikasi-email?token=...` -> `Masuk ke Akun` -> `/masuk` -> Beranda `Halo, Sari Pengelola` -> `Profil` -> `Keluar Sesi` -> `/masuk` -> klik merek kembali ke `/`.
  2. `/masuk` -> `/profil` -> `Aktifkan 2FA` (QR PNG ter-render) -> konfirmasi 6 digit -> 8 kode cadangan tampil -> cabut sesi perangkat lain -> `Keluar Sesi` -> `/masuk` dengan tantangan 2FA.
  3. `/masuk` -> `Daftar sebagai Pemilik Kos` -> `/daftar-pemilik` langkah 1-2 -> simpan draf -> langkah 3 unggah 4 dokumen PNG -> langkah 4 -> `<dialog>` konfirmasi -> kirim (`Menunggu Review`).
  4. Audit 3 viewport (`360x800`, `768x1024`, `1280x800`) x 4 skala zoom (`0.8`, `1.0`, `1.25`, `1.5`) pada `/`, `/masuk`, `/daftar`, `/profil`, `/daftar-pemilik`, plus verifikasi `"Navigasi tablet"` di `768px` dan label non-klik `"Segera hadir"` di `1280px`: **0 horizontal overflow**, semua target interaktif `>= 44px`, **0 galat JS/konsol tak terduga**.
- **Backend Go & Lint:** `scripts/dev.ps1 sync-web`, `go build`, `golangci-lint` (`0 issues.`), dan `go test -count=1 ./...` (**14/14 paket Go PASS**).
- **Lighthouse Mobile (server sementara `:8089`):**
  - `/`: Performance **98**, Accessibility **100**, Best Practices **100**, SEO **92**.
  - `/masuk`: Performance **98**, Accessibility **100**, Best Practices **100**, SEO **92**.

---

## Delivery Gate (PASS/FAIL)

### Block 1: Hard Gate
- R-02: **PASS** (0 kemunculan em dash di kode UI `web/index.html` & `web/src/` non-test)
- R-03: **PASS** (0 horizontal overflow pada `360x800`, `768x1024`, `1280x800` x zoom `80%-150%`, target sentuh `>= 44px`)
- R-17 / R-18 / R-36 / R-38: **PASS** (tidak ada angka statistik/testimoni/tabel dummy di Beranda produksi; daftar jelajah diberi label `Segera hadir`)
- R-23: **PASS** (tidak ada placeholder nama/properti fiktif; aset merek memakai `/brand/logo-mark.png` yang sudah disetujui)
- R-24: **PASS** (setiap link aktif mengarah ke rute yang tersedia; rute W2-W4 tidak disajikan sebagai tautan mati)
- R-25: **PASS** (semua pasangan teks `>= 4.79:1` dan batas kontrol `#8c8275` `>= 3.56:1`)
- R-26: **PASS** (setiap tombol/link/form/dialog terverifikasi beraksi nyata di Vitest dan Playwright)
- R-27: **PASS** (status memuat, kosong, dan galat ditangani di `HalamanBeranda`, `HalamanProfil`, `BagianPerangkatSesi`, `HalamanDaftarPemilik`, dan `HalamanUndangan`)
- R-28: **PASS** (tidak ada FAQ template)
- R-32 / R-39: **PASS** (`<html lang="id">`, `<title>` dinamis unik, landmark `<header>`/`<nav>`/`<main>`/`<footer>`, focus outline marun 2px, `cursor: pointer` pada kontrol aktif & `cursor: not-allowed` pada disabled, states hover/active/disabled lengkap)
- R-33: **PASS** (seluruh perubahan ditulis langsung di berkas sumber)
- R-34: **PASS** (tema terang tetap bekerja konsisten di semua rute)
- R-35: **PASS** (build, unit test, Playwright click-through di Edge, dan Lighthouse dijalankan setelah edit terakhir)
- R-37: **PASS** (dibangun dari `DESIGN.md` Editorial Hospitality Hangat dengan dial eksplisit)
- R-40: **PASS** (gambar berdimensi eksplisit, zero render-blocking third-party script, skor Lighthouse terukur langsung)

### Block 2: Purpose-Gate
- R-01: **PASS** (palet linen hangat + marun `#7c1d30` tanpa gradien AI)
- R-04 / R-08: **PASS** (hanya 5 ikon navigasi SVG yang relevan di `AppLayout`; tombol CTA bebas panah dekoratif)
- R-06: **PASS** (`--font-display` serif editorial khusus judul + `--font-sans` untuk formulir & tabel, tanpa `uppercase tracking-wide` dekoratif)
- R-07 / R-10 / R-13: **PASS** (zero background grid, zero glow, blur hanya pada backdrop `<dialog>`)
- R-09: **PASS** (zero eyebrow badge kapsul di atas H1/H2; `Lencana` khusus status nyata)
- R-12 / R-14: **PASS** (kartu duduk datar tanpa shadow dekoratif; Hero & seksi pemilik tidak mengulang kartu fitur identik)
- R-19 / R-22: **PASS** (`MOTION 1` hanya hover/active halus dengan guard `prefers-reduced-motion`; zero ilustrasi stok)

### Block 3: Liveliness
- Dials `ENERGY 2 / RHYTHM 2 / MOTION 1` (publik) & `ENERGY 1 / RHYTHM 1 / MOTION 1` (operasional): **PASS**
- Focal point tunggal per layar, whitespace terstruktur, aksen marun terarah, motif indeks editorial bergaris, dan Design Read dideklarasikan: **PASS**

### Block 4: Craftsmanship & Quality Locks
- C-1..C-5, R-05, R-11, R-15, R-16, R-20, R-21, R-29, R-30, R-31: **PASS** (radius terbedakan `8px` kontrol / `12px` kartu / `6px` lencana, CTA spesifik tindakan, zero buzzword, <= 2 warna aksen + netral hangat).
