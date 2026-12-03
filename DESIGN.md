# DESIGN.md: Arah Visual & Desain UI

Dokumen ini mendefinisikan identitas visual untuk platform web dan antarmuka manajemen kos. Nama merek dan slogan tetap diambil dari konfigurasi (`.env` / `pengaturan_platform`), tidak ditanam di kode sumber.

## 1. Identitas & Kepribadian Desain

- **Arah Visual:** Editorial Hospitality Hangat (katalog hunian Nusantara yang tertib, hangat, dan tepercaya, berpadu dengan ketenangan instrumen keuangan operasional).
- **Lawan dari:** Template SaaS netral dingin (`#f8f9fa` + `system-ui` seragam), halaman gelap bernuansa developer/neon, dan kartu penuh bayangan atau kapsul dekoratif.
- **Pertanyaan Karakter:** Bahkan tanpa logo, halaman publik dikenali dari bidang kertas linen hangat (`#FAF8F5`), tipografi judul serif editorial yang mengundang, garis pembatas tegas tanpa kilau dekoratif, dan aksen marun bata (`#7C1D30`) yang hanya muncul pada keputusan utama.

## 2. Dials (Anti-Slop Liveliness)

- **Halaman Publik & Onboarding (Landing, Masuk, Daftar, Daftar Pemilik):**
  `Dial: ENERGY 2 / RHYTHM 2 / MOTION 1`
  - Hero dan bagian bawah memiliki ritme komposisi yang berbeda (tidak seragam kartu kembar di semua bagian), gerak terbatas pada respons hover/fokus yang tegas dan tenang.
- **Konsol Operasional (Beranda Kerja, Profil, Modul Kamar, Keuangan, Laporan):**
  `Dial: ENERGY 1 / RHYTHM 1 / MOTION 1`
  - Prioritas penuh pada kejelasan angka (`tabular-nums`), kepadatan fungsional yang nyaman di HP 360 px, dan ketukan minimal.

## 3. Palet Warna (Maks. 2 Warna Inti + 1 Aksen + Netral)

Aturan komposisi: **90% netral hangat, 8% marun aksen utama, 2% kuningan aksen sekunder.**

| Peran Token | Nilai Hex | Pemakaian | Kontras Terukur |
|---|---|---|---|
| `--color-latar` | `#FAF8F5` | Latar kanvas kertas linen hangat | Dasar halaman |
| `--color-permukaan` | `#FFFFFF` | Permukaan kartu utama, dialog, header, sidebar | Dasar permukaan |
| `--color-permukaan-halus` | `#F3EFE9` | Permukaan sekunder, kepala tabel, hover netral | Dasar sekunder |
| `--color-garis` | `#E5DFD6` | Pemisah antar-seksi dan garis kartu struktural | Pembatas lembut |
| `--color-garis-kontrol` | `#8C8275` | Batas input, select, dan tombol sekunder (WCAG 1.4.11) | **3.77:1** di `#FFFFFF` / **3.56:1** di `#FAF8F5` (PASS >= 3.0:1) |
| `--color-teks` | `#1C1917` | Judul dan isi teks utama | **16.50:1** di `#FAF8F5` (PASS >= 4.5:1) |
| `--color-teks-sekunder` | `#57534E` | Label formulir, subjudul, keterangan pendukung | **7.20:1** di `#FAF8F5` (PASS >= 4.5:1) |
| `--color-teks-redup` | `#665F58` | Teks catatan kaki dan metadata pasif | **5.48:1** di `#F3EFE9` (PASS >= 4.5:1) |
| `--color-marun` | `#7C1D30` | Aksen utama: CTA primer, tautan aktif, cincin fokus | **10.12:1** dengan teks `#FFFFFF` (PASS >= 4.5:1) |
| `--color-marun-hover` | `#631525` | Status hover CTA primer marun | Turunan lebih gelap |
| `--color-marun-lembut` | `#FDF2F4` | Latar item navigasi aktif | **9.24:1** dengan teks `#7C1D30` (PASS >= 4.5:1) |
| `--color-marun-garis` | `#EFC2CB` | Batas penanda status marun | Batas lembut aksen |
| `--color-emas` | `#855808` | Aksen kuningan hangat pada penanda status khusus/slogan terpilih | **6.18:1** di `#FFFFFF` / **5.79:1** di `#FEF7E6` (PASS >= 4.5:1) |
| `--color-emas-lembut` | `#FEF7E6` | Latar status perhatian/kuningan | Latar status |
| `--color-emas-garis` | `#EBD294` | Garis status perhatian/kuningan | Batas status |
| `--color-sukses` | `#15803D` | Status terverifikasi, aktif, lunas | **4.79:1** di `#F0FDF4` (PASS >= 4.5:1) |
| `--color-peringatan` | `#854D0E` | Status revisi, wajib tindakan, sebagian | **6.62:1** di `#FEFCE8` (PASS >= 4.5:1) |
| `--color-bahaya` | `#B91C1C` | Galat validasi, ditolak, aksi penghapusan | **5.91:1** di `#FEF2F2` (PASS >= 4.5:1) |

- **Tema Terang Tetap:** Aplikasi menggunakan tema terang hangat secara konsisten untuk keterbacaan dokumen/tagihan siang hari (sesuai karakter hunian dan pencatatan kas).

## 4. Tipografi & Skala

- **Font Judul Editorial (`--font-display`):** `"Iowan Old Style", "Palatino Linotype", "Book Antiqua", Georgia, serif`
  - **Alasan:** Memberikan suara katalog hunian yang hangat, matang, dan manusiawi pada `<h1>` / `<h2>` halaman publik dan autentikasi, tanpa memuat font eksternal yang memblokir render.
- **Font UI & Angka (`--font-sans`):** `"Segoe UI Variable Text", "Segoe UI", system-ui, -apple-system, sans-serif`
  - **Alasan:** Keterbacaan tinggi pada formulir satu kolom, label, tabel keuangan (`tabular-nums`), dan aman saat OS/peramban menskalakan teks hingga 200% (`<meta name="text-scale" content="scale" />`).
- **Skala Fluida:** Judul hero dan judul halaman memakai `clamp()` (mis. `clamp(1.625rem, 1.25rem + 1.8vw, 2.5rem)` pada hero) agar nyaman di 360 px dan proporsional di 1280 px.
- **Tanda Baca:** Dilarang memakai karakter em dash (`—` / `&mdash;`) dalam teks antarmuka; gunakan tanda titik, koma, titik dua, tanda kurung, atau titik tengah (`·`) / tanda hubung biasa (`-`).

## 5. Bentuk, Elevasi, Motif & Interaksi

- **Variasi Radius (Anti-Slop R-11):**
  - Input & tombol: `8px` (`rounded-lg`) untuk keterbacaan batas kontrol.
  - Kartu, dialog, dan panel: `12px` (`rounded-xl`).
  - Penanda status (`Lencana`): `6px` (`rounded-md`) bergaya label katalog alih-alih kapsul pil berulang pada seluruh komponen.
- **Elevasi Terbatas (Anti-Slop R-12):**
  - Kartu biasa duduk datar (`border` tanpa `shadow`) di atas `--color-latar`.
  - Bayangan (`shadow`) hanya diizinkan pada elemen yang secara fungsional melayang: `<dialog>` modal, toast notifikasi, dan bilah aksi sticky mobile.
- **Motif Identitas:**
  - Garis pembatas horizontal tipis berjeda rapi + indeks nomor terstruktur tanpa ikon stok dekoratif atau status dot tanpa arti.
- **Interaksi & Aksesibilitas Dasar (Anti-Slop R-25, R-32, R-39):**
  - Semua elemen interaktif aktif (`a[href]`, `button`, `select`, `summary`, `label[for]`, `[role="button"]`) mendapat `cursor: pointer` di layer CSS dasar; kontrol `disabled` mendapat `cursor: not-allowed`.
  - Fokus keyboard memakai cincin tegas `outline: 2px solid var(--color-marun); outline-offset: 2px;`.
  - Target sentuh minimum `44px x 44px`, seluruh tombol/tautan memiliki status `:hover`, `:active`, dan `disabled` yang jelas (tidak hanya bergantung pada warna).
