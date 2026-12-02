# Prompt Agent — Backend Go (SaaS Manajemen Kos)

Cara pakai: **satu fase per sesi.** Awali tiap sesi dengan **Prompt dasar**, lalu tempel prompt fase. Agent selalu membalas dengan **rencana** lebih dulu; kamu menyetujui; baru ia menulis kode.
Fase berikutnya hanya setelah kriteria selesai fase sebelumnya terpenuhi.

Berkas yang harus ada di repo: `AGENTS.md` (akar), `docs/SAAS-DOMAIN-MANAJEMEN.md`, `docs/SAAS-KEPUTUSAN-V3.md`, `docs/skema_inti.sql`, `docs/indekos-saas-spesifikasi.md`.

> **Hemat konteks:** jangan minta agent membaca seluruh dokumen. Tiap prompt menyebut bagian yang perlu dibaca.
> Lihat daftar bagian: `grep -n '^## \|^### ' docs/<berkas>`.

---

## Prompt dasar (awali setiap sesi)

```
Kamu pengembang senior Go dan PostgreSQL yang membangun backend "SaaS Manajemen Kos" (multi-workspace).
Baca AGENTS.md di akar repo dan patuhi seluruhnya. Dokumen acuan ada di docs/. Baca hanya bagian yang kusebut di prompt fase.

Stack tetap: Go dengan net/http native (ServeMux berpola method/path, tanpa framework web), pgx v5, sqlc, goose, river (antrean di PostgreSQL),
log/slog, oapi-codegen (OpenAPI spec-first), PostgreSQL 16. Web (React) dan Android (Kotlin) nanti memakai API yang sama.
Saya sedang belajar Go: beri alasan singkat (2-3 kalimat) untuk keputusan non-trivial, pilih cara yang idiomatik dan sederhana.

Aturan inti (ringkasan AGENTS.md):
- Uang int64 rupiah; tanggal sewa bertipe date; zona waktu per properti; rentang tanggal setengah-terbuka [mulai, selesai).
- Semua tabel domain membawa workspace_id; FK komposit; app.workspace_id disetel per transaksi; aplikasi memakai peran database non-pemilik (RLS berlaku).
- Status turunan dihitung, tidak disimpan. Ledger kas append-only. Operasi uang idempoten.
- Sinkronus untuk kebenaran data; river untuk tugas latar, di-enqueue dalam transaksi yang sama.
- Spec-first: ubah openapi.yaml dulu, bangkitkan kode, baru implementasi. Setiap endpoint baru punya tes kebocoran antar-workspace.
- Pemeriksaan izin di server. Jangan mencatat data sensitif di log. Data pribadi nyata dilarang di repo dan tes.
- Jangan menambah pustaka tanpa izinku. Jangan mengerjakan di luar ruang lingkup fase. Bila dokumen bertentangan atau berlubang, catat dan tanya.

Cara kerja sesi ini:
1) RENCANA dulu tanpa kode: ringkasan pemahaman (maks 12 baris), asumsi dan pertanyaan, daftar file/migrasi/endpoint, desain yang dipilih, daftar tes.
   Berhenti dan tunggu persetujuanku.
2) IMPLEMENTASI dalam commit kecil. Di akhir: cara menjalankan, hasil tes dan linter, dan hal yang perlu kuverifikasi manual.
```

---

## B0 — Fondasi

```
Fase B0 (Fondasi). Baca: AGENTS.md; docs/SAAS-KEPUTUSAN-V3.md bagian 2 dan 3; docs/SAAS-DOMAIN-MANAJEMEN.md bagian 2, 12, 15;
docs/indekos-saas-spesifikasi.md bagian 12 (arsitektur lintas stack). Lihat juga docs/skema_inti.sql.

Kerjakan HANYA:
1. Struktur backend sesuai SAAS-KEPUTUSAN-V3 bagian 2.1 (cmd/api, cmd/worker, cmd/admin, internal/..., migrations, queries, openapi).
2. Konfigurasi dari variabel lingkungan (.env.example), slog terstruktur, graceful shutdown, endpoint /healthz dan /readyz.
3. Server net/http dengan ServeMux dan rantai middleware tulis sendiri: recover, request-id, logging, rate-limit dasar. Format galat seragam {kode, pesan, detail}.
4. openapi.yaml kerangka (info, servers, komponen galat, /healthz) + oapi-codegen (server net/http) dan skrip bangkit-ulang. Tunjukkan perintahnya di Makefile atau skrip.
5. Database: pgxpool; migrasi goose dari docs/skema_inti.sql (pecah menjadi beberapa berkas bermakna; fungsi PL/pgSQL dibungkus
   StatementBegin/End); sqlc.yaml dan satu kueri contoh. Buat peran non-pemilik "indekos_app" (hak DML saja) lewat migrasi dan pakai peran itu
   untuk lalu lintas aplikasi. Migrasi memakai peran pemilik.
6. Konteks workspace: fungsi helper untuk membuka transaksi yang MENYETEL set_config('app.workspace_id', <uuid>, true) di awal transaksi;
   semua akses data domain wajib lewat helper ini. Sediakan juga jalur terpisah (peran yang melewati RLS) hanya untuk migrasi dan konsol Dev Admin nanti.
7. Audit log (tabel dan helper pencatat aksi sensitif), media (antarmuka penyimpanan dengan driver lokal untuk dev).
8. river: klien, migrasi river, satu job contoh, dan contoh enqueue DALAM transaksi yang sama dengan perubahan data (InsertTx). Worker dapat berjalan di proses api pada tahap awal.
9. Kerangka entitlement sesuai docs/SAAS-PAKET-DAN-FITUR.md bagian 4: tabel paket/paket_fitur/langganan/entitlement_override, fungsi entitlement.Cek, plan_mode dari pengaturan_platform (bawaan gratis_penuh = semua terbuka), galat 402 (fitur_berbayar, batas_paket).
10. Penyajian berkas web: embed.FS dari web/dist dengan fallback index.html untuk rute SPA (aman bila web/dist belum ada), header cache sesuai SAAS-KEPUTUSAN-V3 bagian 2.2.
11. Kerangka tes: PostgreSQL sungguhan dari TEST_DATABASE_URL, helper untuk membuat dua workspace uji, Makefile/skrip: build, test, lint, migrate.

Tes wajib: RLS (peran aplikasi tanpa app.workspace_id tidak melihat apa pun; workspace A tidak melihat B; tulis lintas workspace ditolak);
setiap kueri domain contoh hanya lewat helper transaksi; middleware (recover, request-id, galat seragam); enqueue river bersifat atomik dengan transaksi (rollback membatalkan job);
/healthz dan /readyz.
Kriteria selesai: go build, go test, dan linter lulus; migrasi jalan dari database kosong; uji skema inti (49 kasus dari docs/uji_skema.py) tetap lulus terhadap hasil migrasi.
```

---

## B1 — Identitas dan onboarding

```
Fase B1 (Identitas dan onboarding). Fase B0 sudah selesai; baca kodenya dulu.
Baca: docs/indekos-saas-spesifikasi.md bagian 1, 1.1, 2, 3 (3.1 sampai 3.4), 5 (5.1 sampai 5.5), 9.2, 25, 27.1; docs/SAAS-KEPUTUSAN-V3.md bagian 3.

Kerjakan HANYA (backend; semua endpoint lewat openapi.yaml lebih dulu):
1. Akun dan login: registrasi (nama, email, password), verifikasi email lewat tautan/kode sekali pakai (token disimpan sebagai hash, berumur pendek)
   via SMTP (antarmuka pengirim yang bisa ditukar; Mailpit di dev), login email/telepon + password, lupa dan reset password.
   Token akses ±15 menit; refresh token berputar, disimpan sebagai hash, dapat dicabut; dukungan web (cookie HttpOnly SameSite=Strict, Path /api/v1/auth,
   wajib header X-Requested-With pada refresh/logout) dan mobile (refresh di badan permintaan). Daftar sesi/perangkat dan logout semua perangkat.
2. Keamanan login: argon2id, rate limit per IP dan per identitas, penguncian sementara, respons yang TIDAK membocorkan apakah email terdaftar.
3. 2FA TOTP dengan kode cadangan; WAJIB untuk dev_admin/dev_verifier/dev_support dan Owner.
4. CLI cmd/admin: create-dev-admin --email ... yang membuat akun dan tautan setup sekali pakai (tanpa password bawaan).
5. Undangan (staf/penghuni): buat, cek, terima, cabut; token sekali pakai (hash), kedaluwarsa.
6. Pendaftaran Owner dan verifikasi (spesifikasi bagian 3): pengajuan dengan status draf, menunggu_review, sedang_ditinjau, disetujui, ditolak, perlu_revisi;
   dokumen sesuai konfigurasi (pas foto, KTP, foto tampak depan, 1 sampai 5 bukti kepemilikan; tanpa selfie dan video); unggahan dengan validasi tipe dan ukuran,
   nama acak, penyimpanan privat, URL bertanda tangan; HMAC nomor KTP agar satu KTP hanya untuk satu workspace; deteksi duplikat dasar.
   Saat disetujui: workspace aktif dan pemohon menjadi anggota Owner (role sistem terkunci). Email status lewat river.
7. Konsol Dev Admin (API /api/v1/dev/*): antrean dengan filter, detail dokumen, checklist, setujui/minta revisi/tolak; hanya peran dev_* yang sudah menyelesaikan 2FA; semua aksi diaudit.
8. Retensi berkas: kebijakan_retensi dan job pembersih terjadwal (river, idempoten) untuk dokumen verifikasi dan draf tak terkirim.

Di luar ruang lingkup: UI web, properti/kamar, RBAC kustom, kontrak dan keuangan, verifikasi nomor WhatsApp, notifikasi dalam aplikasi.
Tes wajib: alur daftar -> verifikasi email -> login; token kedaluwarsa dan sekali pakai; rate limit dan penguncian; 2FA wajib; unggahan menolak tipe/ukuran salah;
satu KTP satu workspace; transisi status pengajuan tidak sah ditolak; /api/v1/dev/* hanya untuk dev_* ber-2FA; kebocoran antar-workspace; job retensi idempoten.
Asumsi yang boleh dipakai (sebut di rencana): login diizinkan setelah email terverifikasi; unggahan maks ±5 MB; refresh ±30 hari dengan rotasi.
```

---

## B2 — Properti, kamar, RBAC

```
Fase B2 (Properti, kamar, RBAC). B0 dan B1 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 2, 3 (3.3), 7.1, 13, 15; docs/SAAS-PAKET-DAN-FITUR.md; docs/indekos-saas-spesifikasi.md bagian 6 (RBAC), 7, 23, 24.

Kerjakan HANYA:
1. Properti (CRUD, banyak properti per workspace, zona waktu, pengaturan jsonb) dan tipe kamar; kamar (CRUD, pembuatan massal: lantai, rentang nomor, tipe, harga; nonaktifkan; blokir rentang tanggal lewat kamar_okupansi jenis 'blokir'). Status kamar dari v_kamar_status.
2. Rekening kas dan kategori transaksi awal (seed kategori sistem; kategori bukan_pendapatan untuk deposit), penomoran (nomor_berikut).
3. RBAC: katalog permission (bentuk modul.aksi; sertakan yang di SAAS-DOMAIN-MANAJEMEN bagian 13), role per workspace (Owner terkunci; template Admin, Penjaga, Bendahara), kebijakan per role,
   penugasan per properti (satu orang beda role di properti berbeda), cakupan data per properti. Aturan anti-eskalasi (hanya boleh memberi izin yang dimiliki; role Owner tidak dapat diubah; Owner terakhir tak bisa dihapus).
4. Menu dinamis: GET /me/menu mengembalikan pohon menu terfilter menurut izin dan mode (Pengguna/Pemilik/Staf) + pratinjau role ("lihat sebagai role ini").
5. Middleware otorisasi: pemeriksaan izin + cakupan properti di server untuk SEMUA endpoint domain.
6. Katalog fitur per modul (paket_minimal) dan PENEGAKAN di server (402) + batas properti/kamar/pengguna sesuai docs/SAAS-PAKET-DAN-FITUR.md; menu terfilter paket.
7. Onboarding Owner pasca-persetujuan: status langkah setup (tutorial gedung pertama hanya selama workspace belum punya properti) lewat tabel progres onboarding.

Tes wajib: pembuatan kamar massal (nomor unik per properti); status kamar turunan; blokir menolak konflik dengan hunian aktif; izin per aksi ditegakkan server;
cakupan properti; anti-eskalasi; Owner terakhir; menu terfilter; kebocoran antar-workspace untuk semua endpoint baru.
```

---

## B3 — Penghuni, okupansi, kontrak, booking

```
Fase B3 (Penghuni, okupansi, kontrak, booking). B0 sampai B2 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 2, 3 (semua), 4 (semua), 12, 14 (kelompok Penghuni/Booking/Kontrak), 16 (skenario 1-4, 15-19), 18.
Lihat tabel penghuni, kontrak, booking, kamar_okupansi di docs/skema_inti.sql.

Kerjakan HANYA:
1. Penghuni: CRUD, nomor KTP dienkripsi (AES-GCM, kunci dari lingkungan) + HMAC, tersamar kecuali izin penghuni.view_sensitive, foto KTP lewat media privat,
   normalisasi nomor WhatsApp (62...), pencarian, riwayat.
2. Kontrak: pembuatan (draf/booking/aktif), nomor otomatis, aktifkan, akhiri (checkout dasar: tanggal keluar, tutup hunian), batalkan, batalkan pengakhiran, perpanjang
   (geser rencana keluar atau kontrak lanjutan dengan perpanjangan_dari), daftar "Perlu tindakan" (lewat_tempo, segera_berakhir, booking_menunggu, tanggal_masuk_perkiraan).
   Aturan transisi dan efek persis seperti SAAS-DOMAIN-MANAJEMEN bagian 4.3; semuanya satu transaksi.
3. Okupansi: pembuatan hunian, PINDAH KAMAR (bagian 3.1: kunci baris kamar tujuan, tutup hunian lama pada tanggal D, buka hunian baru mulai D, kebijakan harga),
   pembatalan pindah. Terjemahkan galat exclusion constraint menjadi pesan jelas ("Kamar 310 terisi pada 11 Nov").
4. Booking: pembuatan sinkronus dengan hold (bawaan 24 jam, dapat diatur per properti), terima/tolak/batal, menjadi_kontrak (hold -> hunian), job river kedaluwarsa hold (idempoten).
5. Job harian: aktifkan otomatis kontrak booking yang tanggal masuknya tiba.
6. Event domain dicatat (outbox/river) untuk notifikasi di fase lain: kontrak_*, pindah_kamar, booking_*.
7. Ekspor "Daftar Penghuni & Masa Sewa" (CSV) dengan kolom yang dapat diatur (bagian 18).

Tes wajib = skenario penerimaan 1, 2, 3, 4, 15, 16, 17, 18, 19 dari bagian 16, ditambah: dua booking serentak pada kamar sama (uji konkurensi dengan goroutine): satu berhasil;
pindah kamar bukan menggandakan kontrak; kontrak tidak bisa berada di dua kamar; tanggal berimpit diizinkan; zona waktu properti dipakai untuk "hari ini".
```

---

## B4 — Tagihan

```
Fase B4 (Tagihan). B0 sampai B3 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 5 (semua), 9, 11, 12, 14 (kelompok Tagihan), 16 (skenario 5-7, 20). Lihat tabel tagihan dan tagihan_item beserta trigger total di docs/skema_inti.sql.

Kerjakan HANYA:
1. Pustaka domain murni untuk periode: siklus 'kalender' dan 'anniversary' (aturan akhir bulan: sisip ke hari terakhir), prorata (pembulatan sesuai pengaturan), jatuh tempo. Tes tabel-driven yang luas
   (tahun kabisat, 31 Jan, 31 Mar, masuk di akhir bulan, durasi pendek).
2. Generator tagihan idempoten (kunci_idempoten pola sewa:<kontrak>:<periode>); penerbitan N hari sebelum periode mulai (bawaan 7) dan saat aktivasi; job harian river.
3. Item tagihan: sewa, booking_fee, deposit, listrik/air/internet/parkir (tarif tetap atau input meteran), denda, penyesuaian, lainnya; item negatif; item dari modul lain idempoten lewat sumber_tipe+sumber_id.
4. Kebijakan: harga setelah pindah kamar (tetap/ikut kamar baru periode berikutnya/prorata), keluar di tengah periode (periode penuh/prorata), denda keterlambatan (opsional, idempoten per tagihan per hari).
5. Tagihan manual, pembatalan tagihan (hanya yang belum dibayar sama sekali, alasan wajib), koreksi lewat item penyesuaian.
6. Kueri v_tagihan (status turunan), daftar tunggakan per penghuni/kamar/properti, aging (belum jatuh tempo, 1-7, 8-30, 31-60, >60).
7. Pengingat jatuh tempo: job harian yang menyiapkan data pesan wa.me (H-3, H, H+3, H+7; dapat diatur) tanpa mengirim otomatis; template teks dapat diedit.

Tes wajib: skenario 5, 6, 7, 20; job dijalankan dua kali tidak menggandakan; total tagihan selalu sama dengan jumlah item (trigger); tagihan yang sudah menerima pembayaran tidak bisa dibatalkan;
status turunan (belum/sebagian/lunas/telat) benar di sekitar tanggal jatuh tempo pada zona properti.
```

---

## B5 — Pembayaran, ledger, deposit

```
Fase B5 (Pembayaran, ledger kas, deposit). B0 sampai B4 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 6, 7, 8, 14 (kelompok Pembayaran/Ledger/Deposit), 16 (skenario 8-14, 16, 22). Lihat pembayaran, pembayaran_alokasi, transaksi, tutup_buku, deposit_mutasi dan trigger-nya di docs/skema_inti.sql.

Kerjakan HANYA:
1. Pembayaran: POST /pembayaran dengan alokasi[] (atau alokasi otomatis FIFO tagihan terlama), Idempotency-Key (24 jam), cicilan, kelebihan menjadi kredit,
   penerapan kredit otomatis saat tagihan terbit (pengaturan, bawaan ya), lunasi satu tagihan ("Tandai lunas"), bayar massal, bukti foto opsional, nomor kwitansi dari nomor_berikut.
   Setiap pembayaran posted membuat transaksi masuk di ledger DALAM transaksi yang sama.
2. Void pembayaran: alasan wajib, pembalik di ledger, tagihan dihitung ulang (oleh trigger), tidak bisa diaktifkan kembali.
3. Ledger: GET/POST transaksi (pengeluaran dan pemasukan non-sewa dengan kategori terstruktur, meta jsonb untuk rincian seperti pcs dan harga per pcs), pembalik, transfer antar rekening (dua baris), saldo rekening dari v_saldo_rekening,
   pengeluaran berulang (draf tiap periode untuk dikonfirmasi), tutup buku dan buka buku (izin khusus + audit).
4. Deposit: terima (transaksi masuk berkategori bukan_pendapatan), potong (alasan wajib, tanpa uang bergerak), kembalikan (transaksi keluar), saldo dari v_deposit_saldo, layar data checkout:
   deposit + tunggakan + tagihan akhir -> potong tunggakan lalu kembalikan sisa dalam satu langkah.
5. Penerjemahan galat trigger/constraint menjadi pesan yang jelas (alokasi melebihi pembayaran, bulan sudah ditutup, saldo deposit tidak cukup).

Tes wajib: skenario 8, 9, 10, 11, 12, 13, 14, 16, 22; uji konkurensi: dua pembayaran serentak ke tagihan yang sama tidak menyebabkan total_dibayar melebihi total;
ledger tidak dapat diubah lewat endpoint maupun SQL langsung; semua operasi uang idempoten; kebocoran antar-workspace.
```

---

## B6 — Laporan dan dokumen

```
Fase B6 (Laporan dan dokumen). B0 sampai B5 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 7.4, 10, 11, 14 (Laporan, Dokumen), 16 (skenario 20, 21), 18.

Kerjakan HANYA:
1. Laporan sesuai definisi bagian 7.4: arus kas, pendapatan (akrual dan basis kas), laba-rugi sederhana (basis dapat dipilih), piutang dan aging, tingkat penagihan, okupansi (periode dan pada tanggal),
   MRR, ringkasan per penghuni, daftar kontrak. Filter properti dan periode; tampilan semua properti sekaligus untuk Owner. Kueri efisien (tanpa N+1), diukur dengan data uji besar.
2. Ekspor CSV dan Excel; PDF laporan lewat job (pilih pendekatan dan jelaskan alasan di rencana: peramban tanpa kepala atau pustaka PDF Go).
3. Dokumen: template per workspace dengan variabel dan versi; perjanjian sewa PDF dari kontrak; kwitansi PDF (angka dan terbilang rupiah); invoice; semuanya disimpan sebagai media privat.
4. Laporan bulanan ke pemilik (opsional) dan ekspor daftar penghuni untuk pelaporan lokal (kolom dapat diatur).

Tes wajib: angka laporan cocok dengan hitungan manual pada set data uji (tagihan, pembayaran sebagian, void, deposit, pindah kamar); okupansi bulan dengan satu pindah kamar tanpa tumpang tindih;
terbilang rupiah benar pada kasus tepi; kebocoran antar-workspace; izin laporan keuangan (show_financial_totals) ditegakkan.
```

---

## B7 — Migrasi dari aplikasi lama

```
Fase B7 (Migrasi). B0 sampai B6 selesai; baca kodenya dulu.
Baca: docs/SAAS-DOMAIN-MANAJEMEN.md bagian 17; docs/indekos-manager-analisis.md bagian 6 (skema data asli); docs/indekos-saas-spesifikasi.md bagian 15 (format backup dan keanehan data).

Kerjakan HANYA: perintah cmd/admin impor-backup <berkas.json> --workspace <id> [--dry-run] yang membaca format backup Firestore (documents[], kind, relative_path, data bertipe timestamp, field snake_case)
dan memetakan ke skema baru sesuai tabel bagian 17: properti, kamar, penghuni (KTP dienkripsi, HMAC, foto diunduh ke media privat), kontrak + hunian, deteksi pasangan kontrak yang sebenarnya pindah kamar
(usulkan penggabungan, jangan otomatis), tagihan (jenis kosong -> sewa; kunci_idempoten dibangun; duplikat digabung), pembayaran + alokasi + ledger (rekening awal), operasional -> transaksi (kategori dipetakan),
tanggal 31 Mei 2026 ditandai tanggal masuk perkiraan. Idempoten, dengan --dry-run yang menghasilkan laporan anomali dan PENCOCOKAN TOTAL (jumlah kontrak, jumlah tagihan, jumlah dibayar) terhadap sumber.
Tes memakai berkas backup FIKTIF buatan sendiri (jangan memakai data pribadi nyata). Hal yang perlu konfirmasi saya (deposit sudah diterima? kategori operasional?) ditandai, jangan ditebak.
```

---

## Catatan sebelum mulai

| Hal | Saran |
|---|---|
| Urutan | B0 -> B1 -> B2 -> B3 -> B4 -> B5 -> B6 -> B7; sesi web W0..W7 menyusul tiap fase backend (lihat `PROMPT-SAAS-WEB.md`) |
| Kriteria selesai | Semua tes dan linter lulus, skenario penerimaan yang disebut lulus, dan hal manual diverifikasi |
| Hemat konteks | Jangan lampirkan dokumen penuh; tunjukkan bagian yang disebut prompt |
| Perubahan dokumen | Bila agent menemukan celah, putuskan bersama, perbarui dokumen sendiri, baru lanjut |
| Uji skema | `python docs/uji_skema.py` (database kosong khusus uji) bila skema diubah |
