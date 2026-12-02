# Prompt Agent — Web React + Vite (SaaS Manajemen Kos)

Cara pakai: **satu fase per sesi**, dikerjakan **setelah fase backend pasangannya selesai** dan `backend/openapi/openapi.yaml` terbaru ada.
Awali tiap sesi dengan **Prompt dasar**, lalu tempel prompt fase. Agent membalas dengan **rencana** dulu; kamu menyetujui; baru ia menulis kode.

| Sesi web | Syarat (backend selesai) | Isi |
|---|---|---|
| W0 | B0 | Kerangka web, klien API, layout mobile-first |
| W1 | B1 | Masuk, daftar, 2FA, daftar sebagai pemilik |
| W2 | B2 | Properti, kamar, role dan akses, menu dinamis |
| W3 | B3 | Penghuni, kontrak, okupansi, booking |
| W4 | B4 + B5 | Tagihan dan **pembayaran cepat** |
| W5 | B6 | Keuangan dan laporan |
| W6 | B5 | Deposit dan checkout |
| W7 | B1 | Konsol Dev Admin |

> **Hemat konteks:** agent hanya membaca bagian dokumen yang disebut. Lihat daftar bagian: `grep -n '^## \|^### ' docs/<berkas>`.

---

## Prompt dasar (awali setiap sesi)

```
Kamu pengembang front-end senior (React, TypeScript) yang membangun web "SaaS Manajemen Kos". Baca AGENTS.md di akar repo dan patuhi seluruhnya.
Backend Go sudah menyediakan API sesuai backend/openapi/openapi.yaml. Dokumen acuan ada di docs/; baca hanya bagian yang kusebut.

Stack tetap: React + Vite + TypeScript (build statis, tanpa Node.js di produksi; Go menyajikan berkas hasil build), React Router, TanStack Query,
react-hook-form + zod, Tailwind CSS (ikuti versi di package.json; token tema di CSS), klien API DIBANGKITKAN dari openapi.yaml
(openapi-typescript + openapi-fetch). Jangan menulis tipe API secara manual dan jangan menambah pustaka tanpa izinku.

UI wajib MOBILE-FIRST dan adaptif: mulai dari 360 px, breakpoint min-width, bottom bar di HP dan sidebar di layar lebar, target sentuh >= 44 px,
tanpa gulir horizontal halaman, form satu kolom (inputmode="decimal" untuk uang, type="tel" untuk nomor), tombol utama sticky di HP, daftar berupa kartu di HP,
dvh dan safe-area, container queries untuk komponen. Format uang Intl.NumberFormat('id-ID'); tanggal pada zona waktu properti; seluruh teks Indonesia.
Utamakan HTML/CSS bawaan peramban (<dialog>, Popover, <details>, :user-invalid, field-sizing, container queries); komponen headless tambahan hanya bila platform tidak cukup dan dengan izinku.
SEBELUM menulis HTML/CSS/JS UI, gunakan skill Modern Web Guidance:
  npx modern-web-guidance@latest search "<kebutuhan>"   lalu   npx modern-web-guidance@latest retrieve "<id>"
Target Baseline ada di AGENTS.md.

Aturan:
- Menu, peran, dan izin datang dari API (GET /me/menu, /me/mode); jangan menulis kondisi peran kaku. Menyembunyikan menu bukan pengamanan.
- Token akses disimpan di memori (bukan localStorage); refresh lewat cookie HttpOnly (SAAS-KEPUTUSAN-V3 bagian 3). Jangan menaruh data sensitif di URL atau log konsol.
- Setiap layar menangani keadaan memuat, kosong, dan galat (pesan dari API ditampilkan apa adanya yang aman). Tombol simpan mencegah klik ganda dan mengirim Idempotency-Key untuk operasi uang.
- Aksesibilitas dasar: label form, fokus terlihat, urutan tab, kontras WCAG AA, pengumuman galat (aria-live).
- Jangan mengerjakan di luar ruang lingkup fase. Bila API kurang atau dokumen bertentangan, catat dan tanya; jangan menebak bentuk respons.

Cara kerja sesi ini:
1) RENCANA dulu tanpa kode: ringkasan pemahaman (maks 10 baris), daftar rute dan layar, komponen yang dibuat/dipakai ulang, rencana state/data (query dan mutasi),
   penanganan galat dan izin, daftar tes. Berhenti dan tunggu persetujuanku.
2) IMPLEMENTASI dalam commit kecil. Di akhir: cara menjalankan, hasil tes/lint/build, hasil uji di 360x800, 768x1024, 1280x800, dan Lighthouse mobile (Performance dan Accessibility).
```

---

## W0 — Kerangka web

```
Fase W0 (Kerangka web). Backend B0 selesai. Baca: AGENTS.md; docs/SAAS-KEPUTUSAN-V3.md bagian 2 dan 3; docs/indekos-saas-spesifikasi.md bagian 8.1 (token warna, abaikan contoh Tailwind 3 bila versinya 4)
dan bagian 19.3 (pemilih mode). Warna tema mengikuti token di docs/indekos-saas-spesifikasi.md (palet marun dan emas) kecuali kuubah.

Kerjakan HANYA:
1. Proyek web/ (Vite + React + TS strict, ESLint, Prettier), alias import, struktur folder per fitur (features/, components/, lib/).
2. Tema Tailwind dengan token warna, font lokal, skala ukuran; komponen dasar: Tombol, KolomIsian (label + galat), Kartu, Lencana, Tabel-menjadi-Kartu responsif, Dialog (elemen <dialog>), Toast, TampilanKosong, Memuat, GalatBatas (error boundary).
3. Layout aplikasi mobile-first: header, bottom bar (HP) dan sidebar (layar lebar) yang DIRENDER dari data menu (sementara dari data tiruan bertipe sama dengan respons API), pemilih mode di profil.
4. Klien API dibangkitkan dari openapi.yaml (skrip npm "api:gen"), pembungkus openapi-fetch dengan penanganan galat seragam {kode,pesan,detail}, Idempotency-Key helper, TanStack Query terpasang.
5. Kerangka autentikasi sisi klien: penyimpanan token akses di memori, penyegaran senyap lewat cookie refresh, pengalihan ke /masuk, rute terlindungi. (Layar login lengkap di W1; sementara halaman sederhana.)
6. Utilitas: format uang/tanggal/terbilang ringan, zona waktu properti, hook izin (can('kontrak.activate')) yang membaca izin dari API.
7. Skrip build menghasilkan web/dist; periksa bahwa Go menyajikannya (fallback index.html untuk rute SPA).
Tes: komponen dasar (Vitest + Testing Library), format uang/tanggal, pelindung rute, penanganan galat API.
Kriteria selesai: lint, tes, build lulus; di 360 px bottom bar tampil dan tidak ada gulir horizontal; di 1280 px sidebar tampil; Lighthouse mobile Accessibility >= 90 pada halaman kerangka.
```

---

## W1 — Masuk, daftar, 2FA, daftar sebagai pemilik

```
Fase W1 (Identitas). Backend B1 selesai. Baca: docs/indekos-saas-spesifikasi.md bagian 3 (3.2, 3.3), 5.1, 5.4, 19.1 sampai 19.3; openapi.yaml kelompok Auth/Onboarding.

Kerjakan HANYA: halaman awal (Masuk, Daftar akun, info singkat); daftar akun; verifikasi email (tautan); masuk; lupa/reset password; masuk dengan 2FA (TOTP dan kode cadangan);
pengaturan 2FA (pendaftaran, kode cadangan); daftar perangkat dan "keluar dari semua perangkat"; pemilih mode (Pengguna, Pemilik, Staf);
"Daftar sebagai pemilik kos": wizard bertahap yang dapat disimpan sebagai draf (profil pemilik -> data properti -> unggah dokumen: pas foto, KTP, foto depan bangunan, 1-5 bukti kepemilikan; pratinjau, ganti/hapus, progres) -> kirim;
halaman status pengajuan (menunggu, perlu revisi dengan daftar item, ditolak dengan alasan, disetujui).
Di HP: unggah dari kamera atau galeri (accept dan capture), kompresi gambar sisi klien sebelum unggah (sebutkan pendekatan di rencana). Pesan galat tidak membocorkan keberadaan email.
Tes: alur daftar-verifikasi-masuk (e2e dengan Playwright atau setara pada API tiruan/sungguhan), validasi form, wizard menyimpan draf, 2FA, penanganan 401 dan penyegaran token.
```

---

## W2 — Properti, kamar, role dan akses

```
Fase W2 (Properti, kamar, RBAC). Backend B2 selesai. Baca: docs/indekos-saas-spesifikasi.md bagian 6, 7, 23, 24; docs/SAAS-DOMAIN-MANAJEMEN.md bagian 3.3, 7.1, 13.

Kerjakan HANYA: tutorial "Kelola gedung pertamamu" yang hanya tampil selama workspace belum punya properti, lalu checklist setup; daftar/tambah/ubah properti (banyak gedung);
kamar: daftar kartu dengan status turunan, tambah, ubah, pembuatan massal (lantai, rentang nomor, tipe, harga), blokir rentang tanggal; rekening kas dan kategori transaksi;
Panel Manajemen Properti (tab Umum, Role dan Akses, Pegawai, Template); role: daftar, buat dari template atau dari nol, matriks izin (modul x aksi) yang nyaman di HP, kebijakan per role,
pratinjau "lihat sebagai role ini", penugasan pegawai per properti, undang pegawai (tautan wa.me).
Tes: pembuatan massal, matriks izin (menyimpan perubahan), pratinjau menu, penanganan anti-eskalasi (pesan galat dari API), keadaan kosong.
```

---

## W3 — Penghuni, kontrak, okupansi, booking

```
Fase W3 (Penghuni dan kontrak). Backend B3 selesai. Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 3, 4, 16 (skenario 1-4, 15-17).

Kerjakan HANYA: daftar penghuni (cari, tombol wa.me, tersamar untuk data sensitif sesuai izin) dan detail (kontrak, riwayat kamar, tunggakan ringkas);
form kontrak (pilih kamar yang tersedia pada tanggal itu, penghuni baru/lama, harga, siklus tagihan, jatuh tempo, deposit, status awal);
detail kontrak dengan aksi bergantung status: Aktifkan, Akhiri (menuju checkout di W6), Batalkan, Batalkan pengakhiran, Perpanjang, PINDAH KAMAR (pilih kamar tujuan dari yang kosong pada tanggal efektif, pratinjau dampak harga, pesan galat jelas bila kamar terisi);
"Perlu tindakan" di Beranda (lewat tempo, segera berakhir, booking menunggu, tanggal masuk perkiraan);
tampilan LINIMASA OKUPANSI per properti (baris = kamar, sumbu = tanggal; hunian, hold, blokir; dapat digulir horizontal di dalam wadahnya, bukan halaman) agar pengelola melihat kamar kosong ke depan;
daftar booking dan terima/tolak.
Tes: aksi muncul sesuai status dan izin; pindah kamar (sukses dan konflik); linimasa tidak membuat halaman bergulir horizontal; form kontrak validasi.
```

---

## W4 — Tagihan dan pembayaran cepat

```
Fase W4 (Tagihan dan pembayaran). Backend B4 dan B5 selesai. Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 5, 6 (terutama 6.1), 11, 16 (skenario 5-12, 22).

Prioritas utama: mencatat pembayaran harus butuh BEBERAPA KETUKAN, karena data nyata menunjukkan pembayaran jarang tercatat.
Kerjakan HANYA:
1. Daftar tagihan (filter status, properti, periode; kartu di HP) dan detail tagihan dengan item, riwayat pembayaran, status turunan, aging.
2. "Bayar cepat": dari Beranda atau daftar tunggakan pilih penghuni -> tagihan tertunggak terlama dulu -> isi jumlah dan metode (ingat metode terakhir) -> alokasi otomatis FIFO yang dapat diubah -> simpan. Tombol "Tandai lunas" pada satu tagihan. Bayar massal untuk beberapa penghuni (tunai hari ini).
3. Foto bukti opsional (kamera langsung di HP). Idempotency-Key tiap simpan; cegah klik ganda; tampilkan hasil (sisa, kredit) segera.
4. Void pembayaran (alasan wajib, konfirmasi dengan <dialog>), kwitansi (lihat/unduh/kirim lewat wa.me).
5. Tombol pengingat: menyiapkan pesan wa.me dari template yang dapat diedit (tagihan baru, pengingat, tunggakan).
6. Tagihan manual dan item penyesuaian (alasan wajib).
Tes: alur bayar cepat (sebagian, lunas, kelebihan jadi kredit), alokasi FIFO dan penggantian manual, tidak ada pengiriman ganda saat klik dua kali, void, galat dari API ditampilkan jelas. Ukur jumlah ketukan untuk alur "tandai lunas" dan catat di laporan sesi.
```

---

## W5 — Keuangan dan laporan

```
Fase W5 (Keuangan dan laporan). Backend B6 selesai. Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 7 (7.1 sampai 7.5), 16 (skenario 11, 12, 20, 21).

Kerjakan HANYA: halaman Keuangan (saldo per rekening, daftar transaksi dengan filter, catat pengeluaran/pemasukan cepat dengan foto nota, pembalik, transfer antar rekening, pengeluaran berulang yang menunggu konfirmasi),
tutup buku (konfirmasi jelas tentang efeknya), laporan: arus kas, pendapatan, laba-rugi sederhana (pilih basis), piutang dan aging, okupansi, MRR, tingkat penagihan, ringkasan per penghuni;
filter properti dan periode (semua properti untuk Owner); grafik ringan yang dapat dibaca di HP (utamakan tabel/kartu dan grafik sederhana); ekspor CSV/Excel/PDF; versi cetak dengan CSS cetak.
Tes: filter, ekspor memicu unduhan, angka yang ditampilkan sama dengan respons API, tampilan 360 px tanpa gulir horizontal halaman.
```

---

## W6 — Deposit dan checkout

```
Fase W6 (Deposit dan checkout). Backend B5 selesai. Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 8, 4.3 (Akhiri kontrak), 16 (skenario 13, 14, 16).

Kerjakan HANYA: layar checkout bertahap saat mengakhiri kontrak: tanggal keluar -> ringkasan (deposit, tunggakan, tagihan akhir, biaya kerusakan) -> daftar periksa serah terima dengan foto -> potong tunggakan/kerusakan (alasan wajib)
-> kembalikan sisa -> selesai; riwayat mutasi deposit pada kontrak; penanda "deposit perlu diselesaikan" pada kontrak selesai. Pesan galat jelas untuk saldo tidak cukup.
Tes: alur lengkap, penolakan melebihi saldo, perhitungan tampilan sama dengan API.
```

---

## W7 — Konsol Dev Admin

```
Fase W7 (Konsol Dev Admin). Backend B1 selesai. Baca: docs/indekos-saas-spesifikasi.md bagian 3.4, 25.

Kerjakan HANYA: area /dev yang hanya tampil untuk peran dev_* yang sudah menyelesaikan 2FA: antrean pengajuan (filter status dan umur), detail dengan penampil dokumen (URL bertanda tangan, tidak disimpan di cache peramban),
peringatan duplikat, checklist, tombol setujui/minta revisi/tolak dengan formulir alasan; pengaturan platform (jenis dokumen verifikasi, retensi); daftar workspace dan tangguhkan.
Tes: akses ditolak tanpa 2FA/peran, aksi persetujuan, dokumen tidak ikut di cache.
```

---

## Catatan sebelum mulai

| Hal | Saran |
|---|---|
| Bangkitkan klien | Setelah `openapi.yaml` berubah, jalankan `npm run api:gen`; jangan mengedit berkas hasil bangkitan |
| Urutan | W0 setelah B0; fase web lain setelah fase backend pasangannya |
| Cek manual tiap fase | Bandingkan di HP sungguhan: kecepatan, ukuran target sentuh, tombol sticky, kamera |
| Marketplace | Halaman publik jelajah (SEO) dikerjakan Go (`html/template`) pada fase 8; belum termasuk di sini |
