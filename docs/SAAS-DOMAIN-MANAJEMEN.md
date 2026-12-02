# Rancangan Domain Inti: Manajemen Kos (SaaS)

> Dokumen ini adalah **acuan utama** untuk inti manajemen kos: kamar, okupansi, kontrak, tagihan, pembayaran, pencatatan transaksi (ledger kas), deposit, dan laporan.
> Stack: backend **Go** + **PostgreSQL**, web **React + Vite**, mobile **Kotlin** (nanti). Keputusan arsitektur ada di `SAAS-KEPUTUSAN-V3.md`.
> Skema database yang menjalankan aturan di bawah ada di `skema_inti.sql` dan sudah diuji dengan `uji_skema.py` (49 kasus lulus pada PostgreSQL 16).
> Bila dokumen ini bertentangan dengan `indekos-saas-spesifikasi.md` pada topik inti manajemen, **dokumen ini yang berlaku**.

---

## 1. Tujuan dan ruang lingkup

**Tujuan:** pemilik dan pengelola kos mencatat semuanya di satu tempat dengan sedikit usaha, tanpa catatan manual: siapa menghuni kamar mana, kontrak, tagihan, pembayaran, pengeluaran, dan laporan.

**Temuan dari data nyata aplikasi lama yang menentukan rancangan:**

| Temuan | Konsekuensi rancangan |
|---|---|
| 165 tagihan belum lunas dan 132 telat, pemasukan sewa Rp0, padahal 30 kamar terisi | Pembayaran **hampir tidak pernah dicatat**. Pencatatan bayar harus **sekali ketuk**, bisa massal, dan ada pengingat (bagian 6) |
| Banyak kontrak aktif yang "rencana keluar"-nya sudah lewat, KPI "berakhir ≤14 hari" tetap 0 | Status `lewat_tempo` turunan, daftar kontrak yang perlu diperpanjang atau diakhiri (bagian 4.5) |
| Pindah kamar dikerjakan sebagai akhiri kontrak + buat kontrak baru | Satu kontrak, banyak penempatan (bagian 3) |
| Kontrak awal bertanggal 31 Mei 2026 (tanggal impor) | Tanggal masuk bisa ditandai perkiraan (bagian 17) |
| Total kontrak Rp109,4 juta di laporan adalah jumlah harga 44 kontrak, bukan pendapatan | Laporan memakai definisi baku (bagian 7.4) |

**Termasuk:** properti dan kamar, penghuni, okupansi kamar, booking, kontrak, tagihan (dengan komponen), pembayaran, kwitansi, ledger kas, rekening kas, kategori, tutup buku, deposit, laporan keuangan dan okupansi, dokumen (kontrak, kwitansi), pengingat.
**Modul penunjang** (laundry, kerusakan, cleaning, fasum, pengumuman) memiliki dokumen sendiri; di sini hanya titik integrasinya (bagian 9).
**Di luar fase awal:** pembayaran online dan rekonsiliasi bank otomatis, e-meterai/tanda tangan elektronik, akuntansi double-entry penuh.

---

## 2. Konsep dan istilah

```mermaid
erDiagram
  WORKSPACE ||--o{ PROPERTI : memiliki
  PROPERTI ||--o{ KAMAR : memiliki
  KAMAR ||--o{ KAMAR_OKUPANSI : "dipakai (hunian, hold, blokir)"
  PENGHUNI ||--o{ KONTRAK : menyewa
  KONTRAK ||--o{ KAMAR_OKUPANSI : "penempatan"
  BOOKING ||--o| KAMAR_OKUPANSI : "hold"
  KONTRAK ||--o{ TAGIHAN : menagih
  TAGIHAN ||--o{ TAGIHAN_ITEM : "komponen"
  PEMBAYARAN ||--o{ PEMBAYARAN_ALOKASI : "dialokasikan"
  TAGIHAN ||--o{ PEMBAYARAN_ALOKASI : "dilunasi"
  PEMBAYARAN ||--o| TRANSAKSI : "tercatat di ledger"
  REKENING_KAS ||--o{ TRANSAKSI : menampung
  KONTRAK ||--o{ DEPOSIT_MUTASI : "titipan"
```

| Istilah | Arti |
|---|---|
| **Okupansi** | Satu baris yang menyatakan "kamar X dipakai pada rentang tanggal [mulai, selesai) untuk keperluan tertentu": `hunian` (penghuni), `hold` (ditahan booking), `blokir` (perbaikan) |
| **Hunian** | Penempatan sebuah kontrak di sebuah kamar. Satu kontrak bisa punya beberapa hunian berurutan (pindah kamar) |
| **Kontrak** | Perjanjian sewa antara penghuni dan properti: harga, tanggal masuk, siklus tagihan, deposit |
| **Tagihan** | Permintaan pembayaran untuk satu periode, berisi beberapa **item** (sewa, listrik, laundry lewat kuota, denda, dst.) |
| **Pembayaran** | Uang yang diterima dari penghuni; dapat dialokasikan ke satu atau lebih tagihan. Sisa yang belum dialokasikan = **kredit penghuni** |
| **Transaksi (ledger)** | Satu catatan uang masuk atau keluar pada sebuah rekening kas; **tidak pernah diubah atau dihapus** |
| **Deposit** | Uang jaminan penghuni; **titipan**, bukan pendapatan, sampai dipotong |

**Aturan bentuk data:** uang = bilangan bulat rupiah (`bigint`); tanggal sewa = `date` (tanpa jam, hindari pergeseran zona waktu); zona waktu tiap properti (bawaan Asia/Jakarta); rentang tanggal **setengah-terbuka** `[mulai, selesai)`; tidak ada angka pecahan untuk uang di kode.

---

## 3. Okupansi kamar: satu sumber kebenaran

Pertanyaan "siapa di kamar ini pada tanggal itu, dan apakah kosong?" dijawab dari **satu tabel**, `kamar_okupansi`, yang dijaga langsung oleh database.

**Aturan yang dipaksakan database** (exclusion constraint):
1. **Satu kamar, satu penggunaan aktif pada satu waktu.** Dua `hunian`, `hold`, atau `blokir` aktif pada kamar yang sama tidak boleh tumpang tindih.
2. **Satu kontrak tidak boleh berada di dua kamar sekaligus.**
3. Rentang setengah-terbuka: berakhir pada tanggal D dan mulai pada tanggal D **berimpit dan diizinkan** (inilah yang membuat pindah kamar dan pergantian penghuni bersih).

**Status kamar tidak disimpan**, melainkan diturunkan (`v_kamar_status`): `nonaktif`, `maintenance` (ada blokir hari ini), `terisi` (ada hunian hari ini), `ditahan` (hold yang belum kedaluwarsa), `tersedia`. Dengan begitu status tidak pernah salah akibat lupa memperbarui.

**Semantik tanggal keluar:** `tanggal_keluar_aktual` = hari penghuni meninggalkan kamar; kamar **tersedia mulai hari itu**. Hunian terakhir ditutup dengan `selesai = tanggal_keluar_aktual`.

### 3.1 Pindah kamar (dalam satu kontrak)

Pada tanggal efektif D, dalam **satu transaksi database**:
1. Kunci baris kamar tujuan (`SELECT ... FOR UPDATE`) lalu cek tidak ada okupansi aktif yang tumpang tindih mulai D.
2. Tutup hunian lama: `selesai = D`.
3. Buat hunian baru: `kamar_id` baru, `mulai = D`, `harga_bulanan` baru, `sebab = 'pindah'`.
4. Terapkan kebijakan harga (bagian 5.5), catat audit, kirim event `pindah_kamar`.

Jika kamar tujuan sudah terisi, database menolak dengan galat exclusion constraint; aplikasi menerjemahkannya menjadi pesan yang jelas ("Kamar 310 terisi pada 11 Nov").
**Pembatalan pindah**: boleh selama belum ada tagihan atau pembayaran yang bergantung pada hunian baru; caranya menghapus hunian baru dan membuka kembali hunian lama (`selesai = null`).
**Konsekuensi untuk modul lain:** modul yang memakai kuota per penghuni (laundry) mengikuti **penghuni**, bukan kamar, sehingga pindah kamar tidak mereset kuota (spesifikasi SaaS bagian 4.1).

### 3.2 Booking dan penahanan kamar

Alur (status `booking`):

```
menunggu ──▶ dikonfirmasi ──▶ menjadi_kontrak
   │              │
   ├──▶ ditolak   └──▶ dibatalkan | kedaluwarsa
   ├──▶ kedaluwarsa (hold_sampai lewat)
   └──▶ dibatalkan (oleh pencari)
```

- Saat booking dibuat (**sinkronus, satu transaksi**): kunci kamar, cek ketersediaan, buat `booking` dan baris okupansi `hold` (`mulai = tanggal_masuk`, `selesai` = tanggal_masuk + durasi, `hold_sampai` = sekarang + lama tahan, bawaan **24 jam**, dapat diatur per properti).
- Dua orang yang memesan kamar yang sama pada rentang yang sama: yang kedua **ditolak oleh database**.
- Booking dikonfirmasi pemilik → `dikonfirmasi`; hold tetap aktif sampai kontrak dibuat atau dibatalkan.
- `menjadi_kontrak`: buat kontrak (`booking`), ubah hold menjadi hunian pada kamar yang sama (satu transaksi).
- Hold yang kedaluwarsa dibersihkan oleh **job terjadwal** (aktif = false, status booking `kedaluwarsa`, notifikasi) dan dapat memakai antrean (bagian 13). Karena `v_kamar_status` membaca `hold_sampai`, kamar langsung tampil tersedia walau job belum berjalan.

### 3.3 Blokir kamar (perbaikan)

Pemilik dapat memblokir kamar untuk rentang tanggal (mis. perbaikan AC). Blokir memakai tabel yang sama sehingga kamar tidak dapat dihuni atau dibooking pada rentang itu; konflik dengan hunian aktif ditolak dan harus diselesaikan dulu.

---

## 4. Kontrak

### 4.1 Data dan pilihan

| Field | Keterangan |
|---|---|
| `nomor` | Otomatis per workspace per tahun (`K-2026-0001`) lewat `nomor_berikut()` |
| `status` | `draf`, `booking`, `aktif`, `selesai`, `dibatalkan` |
| `tanggal_masuk`, `tanggal_keluar_rencana`, `tanggal_keluar_aktual` | Tanggal; keluar aktual eksklusif (bagian 3) |
| `durasi_bulan` | `null` = bergulir bulanan tanpa batas (paling umum); angka = kontrak berjangka |
| `harga_sewa` | Per bulan; harga per penempatan tersimpan di `kamar_okupansi.harga_bulanan` |
| `siklus_tagihan` | `kalender` (periode = bulan kalender) atau `anniversary` (periode mengikuti tanggal masuk) |
| `hari_jatuh_tempo` | 1 sampai 31; `0` = akhir bulan |
| `prorata_bulan_pertama` | Hitung proporsional untuk bulan masuk yang tidak penuh |
| `deposit_nominal` | Jaminan yang disepakati |
| `perpanjangan_dari` | Kontrak sebelumnya bila ini kontrak lanjutan |

### 4.2 Diagram status

```mermaid
stateDiagram-v2
  [*] --> draf
  draf --> booking : simpan (tanggal masuk di masa depan)
  draf --> aktif : aktifkan (tanggal masuk hari ini/lampau)
  booking --> aktif : tanggal masuk tiba (otomatis) atau aktifkan manual
  booking --> dibatalkan : batal (hold dilepas)
  draf --> dibatalkan
  aktif --> selesai : akhiri kontrak (checkout)
  aktif --> aktif : pindah kamar / perpanjang
  selesai --> aktif : batalkan pengakhiran (bila kamar masih kosong)
  dibatalkan --> [*]
  selesai --> [*]
```

### 4.3 Transisi, syarat, dan efek

| Transisi | Syarat | Efek (satu transaksi) |
|---|---|---|
| Simpan sebagai `booking` | Kamar bebas pada rentang; penghuni terpilih | Buat kontrak + okupansi `hunian` (atau ubah hold) mulai tanggal masuk; deposit/biaya booking opsional menjadi tagihan |
| Aktifkan | Tanggal masuk ≤ hari ini; tidak ada kontrak aktif lain untuk kamar itu | Status `aktif`; buat tagihan pertama sesuai siklus (bagian 5); catat deposit jika diterima |
| Aktifkan otomatis | Job harian: kontrak `booking` dengan `tanggal_masuk` ≤ hari ini | Sama dengan aktifkan; kirim notifikasi |
| Akhiri kontrak | Tanggal keluar ≥ tanggal masuk; semua tagihan tertunggak ditampilkan | Tutup hunian terakhir (`selesai = tanggal keluar`); `tanggal_keluar_aktual`; status `selesai`; tagihan terakhir sesuai kebijakan (bagian 5.6); proses deposit (bagian 8); event `kontrak_selesai` |
| Batalkan pengakhiran | Kamar masih kosong sejak tanggal keluar | Buka kembali hunian; status `aktif`; tagihan yang sudah dibuat mengikuti |
| Batalkan | Hanya `draf` atau `booking`; alasan wajib | Hunian/hold dilepas (`aktif = false`); tagihan belum bayar dibatalkan; deposit dikembalikan bila sudah diterima |
| Pindah kamar | Bagian 3.1 | Hunian baru; kebijakan harga |

### 4.4 Perpanjangan dan kontrak lanjutan

- **Kontrak bergulir** (`durasi_bulan` null): tidak perlu perpanjangan; tagihan terus dibuat sampai diakhiri. `tanggal_keluar_rencana` hanya perkiraan.
- **Kontrak berjangka**: menjelang berakhir, pengelola memilih **Perpanjang** dengan dua cara: (a) *tanpa perubahan syarat*: geser `tanggal_keluar_rencana`; (b) *syarat berubah* (harga, durasi): buat **kontrak lanjutan** (`perpanjangan_dari`), kontrak lama diakhiri pada tanggal yang sama dan hunian bersambung di kamar yang sama (berimpit, tanpa celah).

### 4.5 Kontrak yang perlu tindakan (menjawab temuan KPI)

Daftar "Perlu tindakan" di Beranda, dihitung dari data (bukan disimpan):
- `lewat_tempo`: `aktif` dengan `tanggal_keluar_rencana` < hari ini (belum diakhiri atau diperpanjang),
- `segera_berakhir`: berakhir dalam N hari (bawaan 30, 14, 7),
- `booking_menunggu`: booking yang belum direspons dan hold-nya mendekati batas,
- `tanggal_masuk_perkiraan`: kontrak hasil impor yang tanggal masuknya masih perkiraan.

---

## 5. Penagihan

### 5.1 Prinsip
- **Tagihan dibuat oleh sistem** lewat job harian yang **idempoten**: kunci unik `(workspace, kunci_idempoten)` dengan pola `sewa:<kontrak_id>:<periode>`. Menjalankan job dua kali tidak membuat tagihan ganda.
- Tagihan terdiri dari **item** (`tagihan_item`); `total` dijaga trigger agar selalu sama dengan jumlah item.
- **Status pembayaran diturunkan** (`v_tagihan`): `belum`, `sebagian`, `lunas`, `telat`, `batal`, `draf`. Hanya `draf`, `terbit`, `batal` yang disimpan.

### 5.2 Siklus dan periode

| Siklus | Periode tagihan | Jatuh tempo | Cocok untuk |
|---|---|---|---|
| `kalender` | 1 sampai akhir bulan | `hari_jatuh_tempo` bulan itu (0 = akhir bulan) | Kompatibel dengan aplikasi lama (`sewa_TAHUN_BULAN`), pembukuan bulanan |
| `anniversary` | Tanggal masuk + n bulan; periode berikutnya mulai tepat sebulan kemudian | `hari_jatuh_tempo` relatif periode (bawaan = hari mulai periode) | Kos yang menagih tiap tanggal yang sama |

Aturan akhir bulan untuk `anniversary`: bila tanggal masuk 31 dan bulan berikutnya hanya 30 atau 28 hari, periode berikutnya mulai pada **hari terakhir bulan itu**, lalu kembali ke tanggal 31 pada bulan yang punya (aturan "sisip ke hari terakhir").
Bawaan untuk workspace baru: `kalender`; bisa diganti per kontrak.

### 5.3 Waktu penerbitan
Job harian menerbitkan tagihan periode berikutnya **N hari sebelum periode mulai** (`hari_terbit_sebelum`, bawaan 7), dan saat aktivasi menerbitkan tagihan periode berjalan. Pengelola dapat menerbitkan manual dan membuat tagihan tambahan (mis. perbaikan).

### 5.4 Prorata
Aktif bila `prorata_bulan_pertama = true`: `jumlah = round(harga × hari_terpakai / hari_dalam_periode)`, dibulatkan sesuai `pembulatan` properti (bawaan Rp1.000). Contoh kalender: masuk 21 Nov, harga Rp2.700.000 → 10 hari dari 30 → Rp900.000. Item diberi deskripsi "Sewa 21–30 Nov (10/30 hari)".

### 5.5 Pindah kamar dan harga
Pengaturan kontrak `harga_setelah_pindah`:
- `tetap` (bawaan): harga kontrak tidak berubah.
- `ikut_kamar_baru_periode_berikutnya`: harga baru berlaku mulai tagihan periode berikutnya.
- `prorata`: tagihan periode berjalan mendapat item **penyesuaian** (selisih harga × hari / hari periode, positif atau negatif).

### 5.6 Keluar di tengah periode
Pengaturan properti `keluar_tengah_periode`:
- `periode_penuh` (bawaan, umum di kos): periode yang sudah ditagih tetap penuh.
- `prorata`: tagihan periode terakhir dikoreksi dengan item penyesuaian negatif; jika sudah dibayar, selisih menjadi kredit penghuni atau dikembalikan.

### 5.7 Komponen tagihan

| Jenis item | Sumber |
|---|---|
| `sewa`, `booking_fee`, `deposit` | Kontrak |
| `listrik`, `air`, `internet`, `parkir` | Tarif tetap per kontrak atau input meteran per periode |
| `laundry_lewat_kuota`, `laundry_terpisah` | Modul laundry (sumber tercatat di `sumber_tipe/sumber_id`) |
| `denda` | Aturan keterlambatan (bagian 5.8) |
| `penyesuaian`, `lainnya` | Manual dengan alasan wajib |

Item boleh bernilai negatif (diskon, penyesuaian). Item yang berasal dari modul lain dibuat **idempoten** lewat `sumber_tipe + sumber_id`.

### 5.8 Denda keterlambatan (opsional)
Per properti: `denda_aktif`, `denda_tipe` (`tetap_per_hari`, `persen_sekali`), `denda_nominal`, `denda_masa_tenggang_hari`, `denda_maks`. Job harian menambah item `denda` pada tagihan telat (satu item per hari atau satu kali, idempoten per tagihan per hari). Pemilik dapat **menghapus denda** (item negatif dengan alasan) tanpa mengubah riwayat.

### 5.9 Pembatalan dan koreksi tagihan
- Tagihan **belum dibayar sama sekali** dapat dibatalkan (`status = batal`, alasan wajib).
- Tagihan yang sudah menerima pembayaran **tidak dapat dibatalkan**; koreksi lewat item `penyesuaian` atau dengan membatalkan pembayarannya (void) terlebih dulu.
- Tagihan yang sudah terbit tidak diedit isinya; koreksi selalu berupa item baru agar ada jejak.

### 5.10 Piutang dan aging
Piutang = jumlah `sisa` seluruh tagihan `terbit`. Aging per umur keterlambatan: **belum jatuh tempo**, **1–7**, **8–30**, **31–60**, **>60 hari**. Ditampilkan per penghuni, per kamar, dan per properti.

---

## 6. Pembayaran

### 6.1 Prinsip: secepat mungkin dicatat
Karena data nyata menunjukkan pembayaran tidak tercatat, antarmukanya dirancang agar mencatat hanya butuh beberapa ketukan:

1. **Bayar cepat** dari Beranda atau daftar tunggakan: pilih penghuni → sistem menampilkan tagihan tertunggak **terlama dulu** → isi jumlah dan metode → alokasi otomatis berurutan (FIFO) → simpan.
2. Tombol **"Tandai lunas"** pada satu tagihan: membuat pembayaran sebesar sisa dengan metode terakhir dipakai.
3. **Bayar massal**: pilih beberapa penghuni/tagihan yang dibayar tunai hari ini.
4. Bukti bayar (foto) **opsional**; kamera langsung di HP.
5. Pesan pengingat dan konfirmasi lewat tautan `wa.me` (bagian 11).

### 6.2 Alokasi, sebagian, dan kelebihan
- Satu pembayaran dapat dialokasikan ke banyak tagihan; satu tagihan dapat dilunasi beberapa pembayaran (cicilan).
- Database menjamin: jumlah alokasi ≤ jumlah pembayaran; `total_dibayar` ≤ `total` tagihan; pembayaran void tidak dapat menerima alokasi.
- **Kelebihan atau pembayaran di muka** = bagian pembayaran yang belum dialokasikan = **kredit penghuni**. Pengaturan `terapkan_kredit_otomatis` (bawaan **ya**): saat tagihan baru terbit, kredit dialokasikan otomatis (FIFO). Kredit dapat dikembalikan sebagai transaksi keluar.

### 6.3 Membatalkan pembayaran (void)
- Status `posted` → `void` dengan alasan wajib; **tidak bisa diaktifkan kembali**.
- Efek: alokasinya tidak lagi dihitung (`total_dibayar` dihitung ulang oleh trigger), dan ledger menerima **entri pembalik** (bagian 7.2).
- Kesalahan input jumlah diperbaiki dengan void lalu catat ulang. Nomor kwitansi yang di-void tetap tersimpan.

### 6.4 Kwitansi
Nomor `KW/<kode properti>/<tahun>/<urut>` dari `nomor_berikut()`; urutan tidak melompat pada pencatatan normal. Kwitansi PDF dibuat dari template (bagian 10) dan dapat dikirim lewat `wa.me`.

### 6.5 Idempotensi
Endpoint pembayaran menerima header `Idempotency-Key`; permintaan yang sama dalam 24 jam mengembalikan hasil sebelumnya (mencegah pembayaran ganda saat sinyal buruk atau klik ganda).

---

## 7. Pencatatan transaksi: ledger kas

### 7.1 Rekening kas dan kategori
- **Rekening kas** per workspace atau per properti: `kas`, `bank`, `qris`, `ewallet`, dengan saldo awal.
- **Kategori** terstruktur (bukan teks bebas), bercabang: pemasukan (Sewa, Laundry, Denda, Lain-lain), pengeluaran (Listrik, Air, Internet, Gaji, Perbaikan, Kebersihan, Pajak, dst.). Kategori sistem tidak dapat dihapus; kategori `bukan_pendapatan` (mis. Titipan Deposit) tidak dihitung sebagai pendapatan.

### 7.2 Ledger append-only
Setiap uang masuk atau keluar = satu baris `transaksi`. Aturan yang dipaksakan database:
- **Tidak boleh diubah atau dihapus** (trigger menolak UPDATE/DELETE).
- **Koreksi = entri pembalik**: arah berlawanan, jumlah dan rekening sama, `reversal_dari` menunjuk transaksi asal; **satu transaksi hanya boleh dibalik sekali**.
- **Tutup buku**: setelah bulan ditutup, transaksi bertanggal bulan itu ditolak.
- Saldo rekening dihitung dari ledger (`v_saldo_rekening`), bukan disimpan.

### 7.3 Sumber transaksi

| Sumber | Terjadi saat | Arah | Catatan |
|---|---|---|---|
| `pembayaran` | Pembayaran dicatat | masuk | Satu transaksi per pembayaran; void menambah pembalik |
| `deposit` | Deposit diterima atau dikembalikan | masuk / keluar | Kategori `bukan_pendapatan` |
| `operasional` | Pengeluaran dan pemasukan non-sewa dicatat | keluar / masuk | `meta` menyimpan rincian (mis. `pcs` dan `harga_per_pcs` untuk galon) |
| `transfer` | Pindah dana antar rekening | keluar + masuk | Dua baris, `sumber_id` sama |
| `koreksi` | Entri pembalik atau selisih kas | sesuai | Alasan wajib |
| `saldo_awal` | Pengaturan awal rekening | masuk | Sekali |

Pencatatan pengeluaran dibuat secepat pembayaran: formulir singkat (kategori, jumlah, rekening, tanggal, foto nota), dengan "pengeluaran berulang" opsional (mis. internet bulanan) yang menghasilkan draf tiap periode untuk dikonfirmasi.

### 7.4 Definisi laporan

| Laporan | Definisi |
|---|---|
| **Arus kas** | Jumlah `transaksi` masuk dan keluar per rekening dan per kategori pada periode, termasuk pembalik |
| **Pendapatan (akrual)** | Jumlah item tagihan berstatus `terbit` (bukan batal) yang **periodenya** jatuh pada bulan itu, dikelompokkan per jenis item, dikurangi tagihan batal |
| **Pendapatan (basis kas)** | Transaksi masuk non-`bukan_pendapatan` pada bulan itu |
| **Laba-rugi sederhana** | Pendapatan (basis dapat dipilih; bawaan basis kas) dikurangi pengeluaran; potongan deposit dihitung pendapatan lain pada tanggal potong |
| **Piutang dan aging** | Bagian 5.10 |
| **Tingkat penagihan** | Dibayar ÷ ditagih untuk tagihan yang jatuh tempo pada bulan itu |
| **Okupansi** | Hari kamar terhuni ÷ (jumlah kamar aktif × hari periode); juga okupansi pada tanggal tertentu |
| **MRR (pendapatan sewa bulanan berulang)** | Jumlah `harga_bulanan` hunian aktif pada tanggal tertentu |
| **Ringkasan per penghuni** | Tagihan, dibayar, sisa, kredit, deposit |
| **Daftar kontrak** | Dengan jumlah per status; "total harga" **tidak** ditampilkan sebagai pendapatan |

Semua laporan dapat difilter properti dan periode, diekspor PDF/Excel/CSV, dan menampilkan semua properti sekaligus untuk Owner.

### 7.5 Tutup buku
Pengelola menutup bulan setelah rekonsiliasi (saldo kas cocok dengan uang sebenarnya). Bulan tertutup mengunci transaksi baru; koreksi atas bulan tertutup dilakukan sebagai transaksi pada bulan berjalan dengan keterangan yang menunjuk bulan asal. Membuka kembali bulan butuh izin khusus dan tercatat di audit.

---

## 8. Deposit

Mutasi bertipe `terima`, `potong`, `kembalikan`; **saldo = terima − potong − kembalikan** dan tidak boleh negatif (dijaga trigger).

- **Terima**: membuat transaksi masuk berkategori `bukan_pendapatan` (titipan).
- **Potong**: wajib beralasan (mis. "kerusakan AC", tunggakan); **tidak ada uang bergerak**, tetapi menjadi pendapatan lain pada laporan.
- **Kembalikan**: transaksi keluar (titipan) sebesar saldo yang dikembalikan.
- **Proses checkout** (saat mengakhiri kontrak): layar ringkas menampilkan deposit, tunggakan, tagihan akhir, biaya kerusakan (dari modul kerusakan); pengelola memotong tunggakan lalu mengembalikan sisa dalam satu langkah. **Serah terima** memakai daftar periksa kondisi kamar dengan foto.
- Saldo deposit tersisa pada kontrak `selesai` ditandai sebagai "perlu diselesaikan".

---

## 9. Integrasi dengan modul penunjang

| Modul | Titik integrasi |
|---|---|
| **Laundry** | Kuota dihitung per **penghuni** per bulan; hasil bulanan (lewat kuota, bayar terpisah) menjadi **item tagihan** idempoten (`sumber_tipe = 'laundry_bulanan'`). Pengaturan laundry (tarif, kuota, toleransi, mode kuota) berversi dengan tanggal berlaku |
| **Kerusakan** | Biaya perbaikan yang menjadi tanggungan penghuni dapat menjadi item tagihan atau pemotongan deposit |
| **Cleaning** | Jadwal mengikuti okupansi; kamar yang baru ditinggalkan mendapat tugas cleaning |
| **Pengumuman dan notifikasi** | Event dari bagian 12 |
| **Survei dan booking** | Survei diterima → catatan survei; booking → bagian 3.2 |

---

## 10. Dokumen

| Dokumen | Isi | Cara |
|---|---|---|
| **Perjanjian sewa** | Template per workspace dengan variabel (`{nama}`, `{kamar}`, `{harga}`, `{tanggal_masuk}`, `{deposit}`, `{aturan}`), versi dan riwayat | Dibuat dari kontrak; PDF disimpan sebagai media privat |
| **Kwitansi** | Nomor, tanggal, penerima, jumlah (angka dan terbilang), rincian tagihan, tanda tangan/stempel opsional | Dibuat saat pembayaran |
| **Tagihan/invoice** | Rincian item, jatuh tempo, rekening tujuan/QRIS | Dibuat saat terbit; dikirim lewat `wa.me` |
| **Laporan** | Bagian 7.4 | Layar, cetak, ekspor |

Pembuatan PDF di server berjalan sebagai **tugas latar** (antrean) bila memakai peramban tanpa kepala; versi cetak langsung dari peramban tetap tersedia. Pilihan teknis (peramban tanpa kepala atau pustaka PDF Go) diputuskan pada fase dokumen.

---

## 11. Pengingat dan komunikasi

Seluruh pesan ke penghuni lewat tautan `wa.me` (gratis, dikirim manual), dengan template yang dapat diedit. Jenis pesan: tagihan baru, pengingat (H-3, H, H+3, H+7; dapat diatur), konfirmasi pembayaran + kwitansi, pemberitahuan kontrak akan berakhir, penagihan tunggakan. Setiap pengingat menyiapkan tautan siap-kirim (nama, jumlah, tautan pembayaran), bukan pengiriman otomatis.

---

## 12. Event, pekerjaan terjadwal, dan sinkronus/asinkron

**Prinsip hibrida:**
- **Sinkronus, transaksional:** apa pun yang menjaga kebenaran data: booking/hold, aktivasi kontrak, pindah kamar, pencatatan pembayaran dan alokasi, ledger. Selesai dalam satu transaksi dan hasilnya langsung terlihat.
- **Asinkron (antrean di PostgreSQL, `river`):** pengiriman notifikasi/email/push, pembuatan PDF, pembersihan retensi, impor besar, hold kedaluwarsa. Job dimasukkan **dalam transaksi yang sama** dengan perubahan datanya (transactional enqueue), sehingga tidak ada job tanpa data atau data tanpa job.

| Pekerjaan | Jadwal | Sifat |
|---|---|---|
| Terbitkan tagihan periode berikutnya | Harian | Idempoten (`kunci_idempoten`) |
| Aktifkan kontrak `booking` yang tanggal masuknya tiba | Harian | Idempoten |
| Tandai hold/booking kedaluwarsa | Tiap beberapa menit | Idempoten |
| Tambah denda keterlambatan | Harian | Idempoten per tagihan per hari |
| Terapkan kredit penghuni ke tagihan baru | Saat tagihan terbit | Dalam transaksi penerbitan |
| Pengingat jatuh tempo dan kontrak berakhir | Harian | Menyiapkan notifikasi, dedupe per kunci |
| Pembersih media sesuai retensi | Harian | Idempoten |
| Laporan bulanan ke pemilik | Bulanan | Opsional |

**Event domain** (untuk notifikasi dan audit): `kontrak_dibuat`, `kontrak_aktif`, `kontrak_selesai`, `kontrak_lewat_tempo`, `pindah_kamar`, `booking_diajukan`, `booking_dikonfirmasi`, `booking_kedaluwarsa`, `tagihan_terbit`, `tagihan_telat`, `pembayaran_dicatat`, `pembayaran_void`, `deposit_diterima`, `deposit_dipotong`, `deposit_dikembalikan`, `bulan_ditutup`.

---

## 13. Hak akses

Penambahan katalog permission (bentuk `modul.aksi`, bagian 6 spesifikasi SaaS):

| Modul | Aksi |
|---|---|
| kamar | view, create, update, nonaktifkan, blokir |
| okupansi | view |
| booking | view, respond (terima/tolak) |
| kontrak | view, create, activate, end, cancel, renew, move_room, edit_dates |
| tagihan | view, generate, adjust, void, send_reminder |
| pembayaran | view, record, void, view_receipt |
| deposit | view, receive, deduct, refund |
| keuangan | transaksi.view, transaksi.create, transaksi.reverse, rekening.manage, kategori.manage, tutup_buku, buka_buku |
| laporan | view_operational, view_financial, export |
| dokumen | view, generate, template.manage |

Kebijakan per role yang relevan: `edit_window_hours` (batas waktu mengubah catatan sendiri), `show_financial_totals` (sembunyikan angka keuangan), `require_evidence` (bukti bayar wajib), `approval_needed` (void pembayaran dan buka buku butuh persetujuan Owner), `scope_data` (properti tertentu).

---

## 14. API inti (garis besar, `/api/v1`)

| Kelompok | Endpoint |
|---|---|
| Kamar | `GET/POST /properti/{id}/kamar`, `PATCH /kamar/{id}`, `GET /properti/{id}/kamar/status?tanggal=`, `POST /kamar/{id}/blokir` |
| Penghuni | `GET/POST /penghuni`, `PATCH /penghuni/{id}`, `GET /penghuni/{id}/ringkasan` |
| Booking | `POST /booking` (publik/pencari), `POST /booking/{id}/terima|tolak|batal`, `GET /properti/{id}/booking` |
| Kontrak | `GET/POST /kontrak`, `GET /kontrak/{id}`, `POST /kontrak/{id}/aktifkan|akhiri|batal|pindah-kamar|perpanjang`, `GET /kontrak/perlu-tindakan` |
| Tagihan | `GET /tagihan?status=&properti=&periode=`, `GET /tagihan/{id}`, `POST /tagihan` (manual), `POST /tagihan/{id}/item`, `POST /tagihan/{id}/batal` |
| Pembayaran | `POST /pembayaran` (dengan `alokasi[]`, `Idempotency-Key`), `POST /pembayaran/{id}/void`, `POST /tagihan/{id}/lunasi`, `GET /penghuni/{id}/tunggakan` |
| Ledger | `GET /transaksi`, `POST /transaksi`, `POST /transaksi/{id}/balik`, `GET/POST /rekening`, `GET/POST /kategori`, `POST /tutup-buku`, `DELETE /tutup-buku/{bulan}` |
| Deposit | `GET /kontrak/{id}/deposit`, `POST /kontrak/{id}/deposit/terima|potong|kembalikan` |
| Laporan | `GET /laporan/arus-kas|pendapatan|laba-rugi|piutang|okupansi|mrr?...`, ekspor `?format=pdf|xlsx|csv` |
| Dokumen | `POST /kontrak/{id}/dokumen`, `GET /pembayaran/{id}/kwitansi` |

Konvensi: JSON, galat seragam (`kode`, `pesan`, `detail`), paginasi kursor, filter `properti_id`, optimistic concurrency lewat `ETag`/`If-Match` pada perubahan data utama, semua operasi uang idempoten.
Kontrak OpenAPI adalah sumber kebenaran untuk klien web (TypeScript) dan Android (Kotlin).

---

## 15. Database

- Skema lengkap dan dapat dijalankan: **`skema_inti.sql`** (20 tabel, trigger, view, RLS). Bukan pengganti rincian identitas/RBAC pada spesifikasi SaaS; tabel `workspace`, `akun`, `media` di sana hanya kerangka agar relasi berfungsi.
- **Integritas dipaksakan database**, bukan hanya aplikasi: exclusion constraint okupansi, FK komposit `(workspace_id, id)` (data tidak bisa menyilang antar-workspace), trigger total tagihan dan alokasi, ledger append-only, tutup buku, saldo deposit tidak negatif, Row-Level Security.
- **Hasil uji** (`uji_skema.py`, PostgreSQL 16.2): 49 kasus lulus, mencakup pindah kamar berimpit, kontrak tidak di dua kamar, hold dan booking, kamar penuh menolak penghuni lain, kunci idempoten ganda, pembayaran sebagian/lebih bayar/void, ledger append-only dan pembalik, tutup buku, deposit, FK silang workspace, dan RLS baca/tulis.
- Aplikasi Go menyetel `set_config('app.workspace_id', <uuid>, true)` di awal setiap transaksi (RLS), memakai peran database **non-pemilik** untuk lalu lintas aplikasi, dan peran terpisah yang melewati RLS hanya untuk migrasi dan konsol Dev Admin.
- Migrasi dikelola `goose`; kueri dibuat dengan `sqlc`. Indeks tambahan ditentukan saat ada ukuran data nyata.

---

## 16. Skenario uji penerimaan (Given/When/Then)

| # | Skenario | Hasil yang diharapkan |
|---|---|---|
| 1 | Kamar 310 terisi dari 11 Nov; penghuni lain mencoba masuk 20 Nov | Ditolak: kamar terisi |
| 2 | Penghuni pindah 307 ke 310 pada 11 Nov | Hunian 307 berakhir 11 Nov, hunian 310 mulai 11 Nov; kamar 307 tersedia mulai 11 Nov; satu kontrak, tagihan Nov tidak ganda |
| 3 | Dua pencari memesan kamar yang sama bersamaan | Satu berhasil, satu ditolak oleh database |
| 4 | Booking tidak direspons 24 jam | Hold kedaluwarsa, kamar tampil tersedia, pencari diberi tahu |
| 5 | Job penerbitan tagihan dijalankan dua kali | Satu tagihan per kontrak per periode |
| 6 | Kontrak kalender masuk 21 Nov, prorata aktif, harga 2.700.000 | Item sewa Rp900.000 (10/30 hari) |
| 7 | Kontrak anniversary masuk 31 Jan | Periode berikutnya mulai 28 Feb, lalu 31 Mar |
| 8 | Tagihan Rp2.500.000 dibayar 1.000.000 lalu 1.500.000 | Status `sebagian` lalu `lunas`; dua baris di ledger |
| 9 | Penghuni membayar 3.000.000 untuk tagihan 2.500.000 | Lunas; Rp500.000 menjadi kredit dan otomatis dialokasikan ke tagihan berikutnya |
| 10 | Pembayaran dibatalkan (void) | Tagihan kembali belum lunas; ledger menerima pembalik; kwitansi tetap tersimpan |
| 11 | Mencoba mengubah atau menghapus transaksi ledger | Ditolak |
| 12 | Mencatat transaksi pada bulan yang sudah ditutup | Ditolak |
| 13 | Deposit 1.500.000, dipotong 300.000 (kerusakan AC), dikembalikan 1.200.000 | Saldo 0; potongan terhitung pendapatan lain; pengembalian tercatat keluar |
| 14 | Mengembalikan deposit melebihi saldo | Ditolak |
| 15 | Kontrak aktif dengan rencana keluar sudah lewat | Muncul di "Perlu tindakan: lewat tempo" |
| 16 | Akhiri kontrak dengan tunggakan | Layar checkout menampilkan tunggakan; deposit dapat dipotong; kamar tersedia mulai tanggal keluar |
| 17 | Batalkan pengakhiran saat kamar sudah diisi orang lain | Ditolak |
| 18 | Akun workspace A mencoba membaca data workspace B (API, SQL langsung) | Tidak terlihat (RLS dan scoping) |
| 19 | Penjaga tanpa izin `kontrak.move_room` mencoba pindah kamar | Ditolak server, tercatat di audit |
| 20 | Laporan piutang | Aging 0–7, 8–30, 31–60, >60 jumlahnya cocok dengan jumlah sisa tagihan |
| 21 | Laporan okupansi bulan dengan satu pindah kamar | Hari kamar dihitung benar tanpa tumpang tindih |
| 22 | Pembayaran dikirim dua kali (klik ganda) dengan `Idempotency-Key` sama | Satu pembayaran |

---

## 17. Migrasi dari aplikasi lama

| Sumber | Tujuan | Catatan |
|---|---|---|
| `properti`, `kamar` | `properti`, `kamar`; status lama tidak dibawa | Status kamar diturunkan; kamar uji dinonaktifkan |
| `penghuni` | `penghuni`; nomor KTP dienkripsi, HMAC dihitung | URL foto KTP publik diunduh ke penyimpanan privat |
| `kontrak` | `kontrak` + `kamar_okupansi` (`hunian`) | Tanggal 31 Mei 2026 ditandai **tanggal masuk perkiraan** |
| Pasangan kontrak penghuni sama: lama `selesai`, baru dimulai pada hari yang sama atau sehari sesudahnya | Satu kontrak + dua hunian | Diusulkan dan perlu **konfirmasi Owner** |
| `tagihan` (`jenis_tagihan` kosong di backup lama → `sewa`) | `tagihan` + satu `tagihan_item` | `kunci_idempoten` dibangun dari kontrak dan periode; duplikat digabung |
| `pembayaran` (`transfer`/`tunai`) | `pembayaran` + `pembayaran_alokasi` + `transaksi` | Rekening awal "Kas" dan "Bank" dibuat; saldo awal diatur Owner |
| `operasional` | `transaksi` (`operasional`) | Kategori teks bebas dipetakan ke kategori terstruktur (ejaan ganda digabung) |
| Deposit kontrak | `deposit_nominal` + mutasi `terima` | ⚠ konfirmasi: apakah deposit sudah benar-benar diterima |
| `laundry` | Modul laundry | Mengikuti dokumen modul |

Impor idempoten, mode `--dry-run` dengan laporan anomali, dan **pencocokan total** (jumlah tagihan, jumlah dibayar, jumlah kontrak) sebelum go-live.

---

## 18. Kepatuhan dan privasi

- **Pelaporan data penghuni ke lingkungan/pemda.** Ada pemda yang mewajibkan pemilik kos melaporkan data penyewa dan masa sewa dalam batas waktu tertentu (contoh pemberitaan: Surabaya, melalui aplikasi pemerintah kota). Aturan berbeda tiap daerah dan perlu diverifikasi. Fitur yang disiapkan: **ekspor "Daftar Penghuni & Masa Sewa"** (CSV/PDF) per properti dengan kolom yang dapat diatur, serta pengingat batas waktu lapor sejak penghuni baru masuk. Integrasi langsung ke aplikasi pemerintah tidak termasuk.
- **Data sensitif** (KTP, kontak darurat): enkripsi kolom, tersamar kecuali `penghuni.view_sensitive`, akses dicatat, retensi berkas sesuai kebijakan; tinjau UU PDP dengan ahli hukum sebelum rilis publik.
- **Uang:** semua perubahan tercatat di audit log; ledger tidak dapat diubah.

---

## 19. Fase pembangunan inti manajemen

| Fase | Isi | Selesai bila |
|---|---|---|
| **A. Properti & kamar** | Properti, tipe kamar, kamar, rekening dan kategori awal, penomoran | Kamar dapat dibuat massal; status kamar turunan benar |
| **B. Penghuni, okupansi, kontrak** | Penghuni, kontrak, hunian, booking dan hold, pindah kamar, akhiri, perpanjang, "Perlu tindakan" | Skenario 1–4, 15–17 lulus |
| **C. Tagihan** | Generator idempoten, siklus, prorata, item, denda, aging | Skenario 5–7, 20 lulus |
| **D. Pembayaran & ledger** | Pembayaran cepat, alokasi, kredit, void, kwitansi, transaksi, rekening, tutup buku | Skenario 8–12, 22 lulus |
| **E. Deposit & checkout** | Mutasi deposit, layar checkout, serah terima | Skenario 13–14, 16 lulus |
| **F. Laporan & dokumen** | Laporan 7.4, ekspor, PDF kontrak dan kwitansi, ekspor daftar penghuni | Skenario 20–21; angka laporan cocok dengan data uji |
| **G. Migrasi** | Impor dari aplikasi lama, pencocokan total, pembersihan | Dry-run bersih; total cocok; Owner mengkonfirmasi |

---

## 20. Keputusan terbuka (⚠, default berlaku bila tidak diputuskan)

| # | Pertanyaan | Default |
|---|---|---|
| 1 | Siklus tagihan bawaan: kalender atau anniversary | `kalender` |
| 2 | Keluar di tengah periode: periode penuh atau prorata | `periode_penuh` |
| 3 | Prorata bulan pertama aktif secara bawaan | Tidak |
| 4 | Kredit penghuni diterapkan otomatis | Ya |
| 5 | Denda keterlambatan aktif secara bawaan | Tidak |
| 6 | Lama tahan booking | 24 jam |
| 7 | Laporan laba-rugi bawaan: basis kas atau akrual | Basis kas |
| 8 | Deposit pada data lama sudah diterima semuanya | Perlu konfirmasi |
| 9 | Pembuatan PDF server: peramban tanpa kepala atau pustaka Go | Diputuskan di fase F |
