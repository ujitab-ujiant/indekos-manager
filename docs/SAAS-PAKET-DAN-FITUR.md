# Paket Gratis dan Berbayar (Ringkas)

Analogi: **Owner = penjual, Properti = toko/produk, Kamar = varian.** Mendaftar dan memasang listing gratis; fitur pengelolaan lanjutan berbayar.
Pada topik paket, dokumen ini menggantikan bagian 26 `indekos-saas-spesifikasi.md`. Mekanisme teknis tetap: satu basis kode + entitlement (bagian 26 di sana).

## 1. Pembagian fitur

| Modul | Gratis | Berbayar |
|---|---|---|
| Daftar sebagai Owner + verifikasi | ✅ | |
| Properti dan kamar (listing, foto, harga) | ✅ (ada batas, bagian 2) | batas lebih besar |
| **Booking** (ajukan, konfirmasi, tahan kamar) | ✅ | |
| **Kontrak kamar** (buat, aktifkan, akhiri, pindah kamar, perpanjang) | ✅ | |
| Penghuni | ✅ | |
| Tagihan sewa + catat pembayaran + kwitansi sederhana | ✅ ⚠ | Denda otomatis, komponen tambahan (listrik, air, dst.) |
| Laporan dasar (tunggakan, okupansi) | ✅ | Laporan keuangan lengkap, ekspor Excel/PDF, tutup buku |
| Pengaturan jatuh tempo, siklus, kebijakan | ✅ (Owner mengatur sendiri) | |
| **Kelola karyawan** (pegawai, role dan izin kustom, penugasan per properti) | | ✅ |
| **Laundry** (kuota, tagihan lewat kuota) | | ✅ |
| Kerusakan, cleaning, fasum, pengumuman massal | | ✅ |
| Keuangan lengkap (banyak rekening, pengeluaran, ledger) | | ✅ |
| **Menu/modul sendiri** (atur modul, menu dan pengaturan per properti) | | ✅ |
| Chat dengan calon penghuni, branding | | ✅ |
| Dokumen kontrak PDF dengan template sendiri | | ✅ |

⚠ Baris bertanda perlu keputusanmu: apakah tagihan dan pembayaran dasar ikut gratis (disarankan, karena inti dari kontrak) atau berbayar.

## 2. Batas paket gratis (bawaan, bisa diubah Dev Admin lewat panel)

| Batas | Nilai awal |
|---|---|
| Jumlah properti | 2 |
| Jumlah kamar total | 30 |
| Pengguna per workspace | 1 (hanya Owner; menambah pegawai = berbayar) |
| Penyimpanan berkas | Sesuai retensi (bagian 27.1 spesifikasi) |

## 3. Fleksibilitas yang diatur Owner (semua gratis)

| Pengaturan | Level | Keterangan |
|---|---|---|
| Tanggal jatuh tempo (`hari_jatuh_tempo`, 0 = akhir bulan) | Bawaan properti, bisa diubah per kontrak | Owner bebas menentukan |
| Siklus tagihan (`kalender` atau `anniversary`) | Bawaan properti, per kontrak | |
| Hari penerbitan sebelum periode, pengingat | Properti | |
| Keluar di tengah periode, prorata, kredit otomatis | Properti | |
| Lama tahan booking | Properti | Bawaan 24 jam |

## 4. Cara kerja teknis

- **Katalog fitur**: setiap modul punya `kunci` dan `paket_minimal`. Tabel: `paket`, `paket_fitur (paket_id, fitur_kunci, batas jsonb)`, `langganan (workspace_id, paket_id, status, periode)`, `entitlement_override (workspace_id, fitur_kunci, sampai)`.
- **Satu fungsi pusat** `entitlement.Cek(workspace, fitur)` dipakai server dan menu dinamis.
- **Penegakan di server**: endpoint modul berbayar menolak dengan HTTP `402` dan kode `fitur_berbayar` (bukan sekadar menyembunyikan menu). Menu dinamis menyembunyikan atau menampilkan ajakan upgrade.
- **Batas** (properti, kamar, pengguna) dicek saat membuat data; melebihi batas → `402` dengan kode `batas_paket`.
- **Turun paket tidak menghapus data**: modul berbayar menjadi **hanya-baca**; pembuatan baru ditolak.
- **Panel Dev Admin (GUI)**: `plan_mode` (`gratis_penuh` untuk promo, `berbayar`), `gratis_sampai`, definisi paket dan batas, penimpaan per workspace (coba gratis modul tertentu, mis. 14 hari).
- **Awal rilis**: `plan_mode = gratis_penuh` (semua terbuka). Penagihan langganan (Paywuz) dikerjakan di fase 9; kerangka entitlement sudah ada sejak fase 0.
- Tagihan langganan SaaS terpisah dari tagihan sewa kos.

## 5. Dampak pada fase

| Fase | Tambahan |
|---|---|
| B0 | Kerangka entitlement dan tabel paket; `plan_mode` dari tabel `pengaturan_platform` |
| B2 | Katalog fitur, penegakan `402`, batas properti/kamar/pengguna, menu terfilter paket |
| W2 | Tampilan ajakan upgrade pada modul terkunci |
| Fase 9 | Langganan, gateway pembayaran, trial modul |
