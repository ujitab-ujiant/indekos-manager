# Indekos Manager SaaS — Spesifikasi Produk & Arsitektur (Netral Stack)

> **Versi 3 (stack dan domain inti diperbarui).** Stack final: backend **Go native** (`net/http`), web **React + Vite**, mobile **Kotlin native**, database **PostgreSQL**.
> Domain inti manajemen kos (okupansi, kontrak, tagihan, pembayaran, ledger, deposit, laporan) kini diatur oleh `SAAS-DOMAIN-MANAJEMEN.md` dan `skema_inti.sql`;
> keputusan arsitektur dan urutan fase oleh `SAAS-KEPUTUSAN-V3.md`. **Pada topik tersebut, dokumen-dokumen itu menggantikan bagian 4, 10, 13, 14, 16, dan 28 di sini.**
> Dokumen ini tetap berlaku untuk identitas, onboarding Owner, RBAC kustom, modul, jelajah/chat/survei, paket, dan infrastruktur.
>
> **Versi 2 (keputusan final dimasukkan).** Keputusan produk yang sudah ditetapkan ada di bagian 17; bagian 19 sampai 29 menambah
> model aplikasi gaya marketplace, chat, pengajuan survei, modul per properti, paket, dan infrastruktur.
> Bila ada pertentangan, **bagian 17 dan bagian 19 sampai 29 yang berlaku**.
>
> Dokumen ini adalah **spesifikasi to-be**. Fakta tentang aplikasi lama ada di `indekos-manager-analisis.md`
> (dokumen pendamping). Spesifikasi ini sengaja **tidak mengikat teknologi**: bagian 13 berisi
> *Stack Decision Block* yang diisi saat mulai membangun, lalu agent/pengembang mengikuti pemetaan stack di bagian 14.
> Data pribadi dari sumber tidak disalin ke sini.

---

## 0. Cara memakai dokumen ini bersama agent

1. Tempel kedua dokumen (`analisis` + `spesifikasi`).
2. Isi **Stack Decision Block** (bagian 13), misalnya: `backend=Laravel`, `mobile=Flutter`, `web=Inertia+Vue`.
3. Minta agent membangun **per fase** (bagian 16), bukan sekaligus. Tiap fase selesai kalau lulus *acceptance checklist* fase itu.
4. Semua keputusan produk di dokumen ini adalah **default yang diusulkan**; yang perlu keputusan pemilik produk
   ditandai ⚠ dan dirangkum di bagian 17.

---

## 1. Visi dan prinsip

Satu aplikasi (web + mobile) yang menampilkan **menu berbeda untuk tiap orang sesuai perannya**, dengan tujuan
memudahkan informasi bagi *semua pihak*: pengelola platform, pemilik, pegawai, dan penghuni.

Prinsip:
- **Satu akun, banyak konteks.** Orang yang sama bisa jadi owner di satu bisnis, penjaga di bisnis lain, dan penghuni
  di kost ketiga. Setelah login ia memilih konteks (bagian 5.4).
- **Aturan bisnis di server.** Klien (web/mobile) hanya menampilkan dan mengirim input. Aturan tagihan, kuota,
  aktivasi kontrak, cleaning, dan notifikasi dijalankan backend, sehingga semua klien konsisten.
- **Menu dan hak akses adalah data, bukan kode.** Owner mengatur sendiri lewat antarmuka (seperti memilih spesifikasi
  server di penyedia VPS: pilih paket, pilih komponen, langsung aktif).
- **Informasi mengalir ke penghuni.** Setiap kejadian penting (laundry dicatat, kuota hampir habis, tagihan terbit,
  pembayaran diterima) menghasilkan notifikasi ke pihak yang berkepentingan (bagian 9).
- **Privasi bawaan.** Pemilik hanya melihat data penghuni di gedungnya; riwayat ngekos di tempat lain hanya terlihat
  oleh penghuni itu sendiri (bagian 8.3).

### 1.1 Istilah (hindari bentrok kata "tenant")

Dalam SaaS, *tenant* berarti akun pelanggan. Dalam kos, *tenant* berarti penghuni. Agar tidak tertukar di kode dan UI:

| Konsep | Nama di dokumen/kode | Keterangan |
|---|---|---|
| Akun pelanggan SaaS (satu pemilik/usaha) | **Workspace** (`workspace`) | Menampung banyak properti |
| Bangunan kos | **Properti** (`properti`) | Dulu "gedung" |
| Penghuni | **Penghuni** (`penghuni`) | Jangan pakai kata tenant |
| Orang yang punya login | **Akun** (`akun`) | Identitas global |
| Akun yang belum punya peran manajemen | **Pengguna** | Mode bawaan semua akun: jelajah kost, chat, survei, dan portal "Kost Saya" (bagian 19) |

---

## 2. Peran

### 2.1 Penamaan peran (sudah diputuskan)

| Level | Nama (kode) | Keterangan |
|---|---|---|
| Dev Admin | **Dev Admin** (`dev_admin`) | Pengembang/pengelola platform. Sub-peran untuk tim: `dev_admin` (penuh), `dev_verifier` (hanya verifikasi dan moderasi), `dev_support` (hanya baca dan bantu) |
| Workspace | **Owner** (label "Pemilik") | Pemilik bisnis kos; boleh punya banyak properti |
| Staf (kustom) | Dibuat Owner sendiri | Template awal: **Admin**, **Penjaga**, **Bendahara**, **Petugas Kebersihan** |
| Semua akun | **Pengguna** | Bawaan setiap akun: jelajah kost, chat, ajukan survei |
| Penghuni | **Bukan peran terpisah** | Keadaan turunan: Pengguna yang punya kontrak di sebuah properti. Tampil sebagai tab "Kost Saya" (bagian 8 dan 19) |

### 2.2 Cakupan masing-masing

| Peran | Cakupan data | Utama yang dikerjakan |
|---|---|---|
| Dev Admin | Seluruh platform (tanpa akses rutin ke isi data penghuni) | Verifikasi dan ACC Owner, moderasi listing/chat, pengaturan platform, paket dan langganan, suspend, audit |
| Owner | Semua properti di workspace-nya | Daftarkan properti, atur modul, role, menu, aturan, pegawai; semua operasional dan laporan |
| Staf | Properti yang ditugaskan, menu sesuai role | Pekerjaan harian sesuai izin; Admin Properti boleh mengelola panel properti yang ditugaskan (bagian 23) |
| Pengguna / Penghuni | Hanya data dirinya | Jelajah kost, chat, ajukan survei, lihat kost saat ini, kontrak, tagihan, laundry, riwayat |

> **Akses Dev Admin:** tidak membaca data penghuni secara default. Akses ke isi workspace (dukungan teknis) lewat *impersonation terbatas waktu*
> yang tercatat di audit log dan, idealnya, disetujui Owner.

## 3. Onboarding Owner dan verifikasi

### 3.1 Alur status

```
draf ──kirim──▶ menunggu_review ──ambil──▶ sedang_ditinjau ──┬─▶ disetujui ─▶ aktif (trial/paket)
   ▲                                            │             ├─▶ ditolak (alasan)
   └──────────── perlu_revisi ◀─────────────────┘             └─▶ perlu_revisi (daftar item)
aktif ──▶ ditangguhkan (suspend) ──▶ aktif | ditutup
```

### 3.2 Langkah pendaftaran Owner

Pendaftaran dimulai dari akun Pengguna biasa (bagian 19): menu **"Daftar sebagai pemilik kos"**.

1. **Akun terverifikasi email.** Verifikasi email lewat SMTP (tautan/kode dikirim sistem). Nomor WhatsApp **tidak perlu diverifikasi**; nomor tetap
   diisi sebagai *data kontak* karena komunikasi memakai tautan `wa.me` (bagian 27).
2. **Profil pemilik**: nama sesuai KTP, jenis (perorangan / badan usaha), alamat domisili, nomor WhatsApp kontak.
3. **Data properti pertama**: nama kos, alamat lengkap, titik peta (opsional), jumlah kamar perkiraan, kontak.
4. **Dokumen verifikasi** (bagian 3.3).
5. **Kirim pengajuan** → status `menunggu_review`; Owner mendapat email dan notifikasi di aplikasi tiap perubahan status.

Selama belum disetujui, akun tetap berfungsi sebagai Pengguna biasa (mode Pemilik belum muncul; status pengajuan terlihat di profil).
Setelah disetujui, mode **Pemilik** muncul di pemilih mode (bagian 19.3).

### 3.3 Persyaratan verifikasi (sudah diputuskan, bisa diubah lewat konfigurasi)

| Level | Syarat | Hak |
|---|---|---|
| **L0 Terdaftar** | Email terverifikasi (SMTP) | Pengguna biasa; belum bisa jadi Owner |
| **L1 Terverifikasi** (syarat jadi Owner) | **Pas foto** + **foto KTP**; **foto tampak depan bangunan**; **bukti kepemilikan/penguasaan gedung** (surat apa pun yang relevan: unggah maksimal 5, **cukup 1**) | Mode Pemilik penuh, boleh menambah gedung kapan saja, boleh mempublikasikan listing |
| **L2 Resmi** (opsional) | NPWP, NIB/izin usaha, rekening | Lencana "terverifikasi", batas lebih tinggi (terkait paket) |

Keputusan terkait:
- **Tanpa selfie dan tanpa video.** Jenis dokumen dan jumlah minimal/maksimal disimpan sebagai **konfigurasi** di pengaturan platform (bagian 25),
  sehingga Dev Admin dapat mengubah syarat tanpa deploy.
- **OTP dan notifikasi memakai email** yang dikirim sistem (bukan SMS/WhatsApp).
- **Menambah gedung berikutnya bebas** (tanpa verifikasi ulang). Opsi konfigurasi `verifikasi_properti_tambahan`: `tidak` (default) atau `ringan` (foto depan + bukti), bila kelak ada penyalahgunaan.

Risiko yang disadari (tanpa selfie): kecocokan wajah pas foto dengan KTP hanya bisa dinilai manual oleh peninjau. Mitigasi yang diwajibkan:
satu KTP hanya boleh terhubung ke satu workspace (pencocokan lewat *hash* nomor KTP), deteksi duplikat alamat/properti, tombol "laporkan" pada listing,
dan kemampuan Dev Admin menangguhkan akun dan listing.

**Kebijakan dokumen:** dokumen disimpan di penyimpanan privat dan terenkripsi; **masa simpan** dikonfigurasi lewat kebijakan retensi (bagian 27.1).
Setelah retensi, berkas dapat dihapus dan hanya metadata/hash yang disimpan. Tinjau kebijakan privasi dan UU PDP dengan ahli hukum sebelum rilis publik.

### 3.4 Konsol Dev Admin (antrean ACC)

- Daftar pengajuan dengan filter status dan umur antrean (SLA, mis. target tinjau ≤2 hari kerja).
- Detail pengajuan: data, dokumen (tampil lewat URL sementara), checklist verifikasi per item
  (identitas cocok, lokasi valid, foto jelas, duplikat?), catatan internal.
- Aksi: **Setujui**, **Minta revisi** (pilih item + pesan), **Tolak** (kode alasan + pesan).
- Deteksi duplikat otomatis (nomor WA, KTP ter-hash, alamat serupa) untuk mencegah akun ganda dan penipuan.
- Semua aksi tercatat di `audit_log`; notifikasi otomatis ke Owner.
- Properti tambahan oleh Owner yang sudah L1: **verifikasi ringan** (alamat + foto bangunan + bukti lokasi), tanpa ulang KTP.

### 3.5 Setup setelah disetujui

Urutan pengalaman Owner (detail tutorial di bagian 24):

1. **Selamat datang** + tutorial sorot **"Kelola gedung pertamamu"** → menyorot tombol **Tambah Gedung**. Tutorial ini **hanya muncul selama workspace belum punya properti**; gedung berikutnya tanpa tutorial.
2. Setelah gedung pertama dibuat → **checklist setup** (bisa dilewati dan dilanjutkan nanti):
   1. **Kamar** — *bulk create* (lantai, rentang nomor, tipe, harga dasar, fasilitas) atau impor CSV.
   2. **Modul dan pengaturannya** — aktif/nonaktifkan modul, ubah parameter tiap modul (bagian 23).
   3. **Role dan akses** — mulai dari template atau dari nol; nama role bebas; atur matriks izin, kebijakan, dan menu; pratinjau "lihat sebagai role ini" (bagian 6 dan 7).
   4. **Undang pegawai** — tautan undangan lewat `wa.me` atau email; tetapkan role per properti.
   5. **Penghuni & kontrak** — impor dari backup aplikasi lama / CSV / input manual; kirim tautan aktivasi ke penghuni.
   6. **Publikasi listing** (opsional) — tampil di Jelajah (bagian 20).
3. **Panel Manajemen Properti** tersedia permanen untuk tiap gedung (bagian 23).
4. Paket: pada mode gratis tidak ada langkah pemilihan paket; pada mode berbayar langkah paket muncul (bagian 26).

## 4. Modul fungsional (mewarisi aplikasi lama + perbaikan)

Lihat dokumen analisis bagian 5 untuk aturan rinci. Ringkasan modul dan perbaikan:

| Modul | Perbaikan utama |
|---|---|
| Kamar | Bulk create, status tersedia/terisi/maintenance, foto, riwayat hunian |
| Penghuni | Terhubung ke Akun (bagian 8), data sensitif terproteksi |
| Survei/calon | Opsional halaman publik properti (`/kost/{slug}`: info, kamar kosong, formulir minat) → masuk ke Survei |
| Kontrak | Tambah **perpanjangan**, **pindah kamar dalam satu kontrak** (bagian 4.1), status `lewat_tempo` (turunan), `dibatalkan` untuk booking batal; tanggal bertipe DATE |
| Tagihan & pembayaran | Pencatatan sekali ketuk, bukti bayar, status `sebagian` (turunan), pembayaran online (fase lanjut) |
| Laundry | Tarif, minimum, toleransi, kuota **jadi pengaturan**; notifikasi real-time ke penghuni |
| Cleaning | Generate otomatis, bukti foto/video |
| Kerusakan | Penghuni bisa melapor dari portal; status terlihat penghuni |
| Operasional & laporan | Kategori terstruktur (bukan teks bebas), ekspor PDF/Excel |
| Pengumuman | **Diaktifkan** (di aplikasi lama tersembunyi): disiarkan ke penghuni per properti/lantai |
| Notifikasi | Pusat event terpadu (bagian 9) |
| Backup/ekspor | Ekspor data per workspace (hak data Owner) |

### 4.1 Pindah kamar dalam satu kontrak

**Masalah di aplikasi lama (terbukti dari kode dan data):** kuota laundry dikelompokkan per **kontrak** (cadangan: per kamar), sedangkan pindah kamar dikerjakan sebagai
"akhiri kontrak lama + buat kontrak baru" (terlihat di data nyata: satu penghuni selesai di kamar 307 pada 10 November dan mulai di kamar 310 pada 11 November).
Akibatnya kuota **terpecah/ter-reset** di tengah bulan, dan tagihan bulan itu rawan ganda atau terputus.

**Keputusan:** satu kontrak dapat memiliki **banyak penempatan kamar** berurutan.

```
kontrak ──< kontrak_penempatan (kamar_id, mulai, selesai, harga_bulanan)
```

Aksi **Pindah Kamar** di detail kontrak:

| Aturan | Isi |
|---|---|
| Tanggal efektif | Boleh hari ini atau dijadwalkan; harus setelah tanggal mulai penempatan sebelumnya |
| Kamar tujuan | Harus `tersedia` pada tanggal efektif (bukan terisi/maintenance); satu properti. Pindah lintas properti = kontrak baru, kuota mengikuti pengaturan properti baru |
| Harga | Pengaturan modul Kontrak `harga_setelah_pindah`: `tetap` (default) \| `ikut_kamar_baru_bulan_depan` \| `prorata` |
| Tagihan | Tetap satu kontrak, jadi kunci unik `(kontrak, jenis, tahun, bulan)` mencegah tagihan ganda; deposit tetap pada kontrak |
| Status kamar | Kamar lama → `tersedia` (opsi membuat tugas cleaning "pasca pindah"); kamar baru → `terisi` |
| Cleaning | Jadwal kamar lama setelah tanggal pindah dibatalkan; jadwal kamar baru dibuat |
| Notifikasi dan audit | Event `pindah_kamar` ke penghuni dan staf; tercatat di audit; permission `kontrak.pindah_kamar` |
| Pembatalan | Boleh dibatalkan selama belum ada transaksi turunan setelah tanggal pindah (mis. pembayaran harga baru) |

**Laundry dan kuota mengikuti penghuni, bukan kamar atau kontrak:**
- Kunci kuota = `penghuni_id` + bulan kalender (zona waktu properti). Pindah kamar di tengah bulan **tidak mereset** kuota; pemakaian di kamar lama dan baru dijumlahkan.
- Setiap catatan laundry menyimpan `kamar_id` **saat dicatat** (untuk laporan per kamar dan riwayat). Laporan per penghuni menampilkan jalur kamar (mis. "307→310").
- Contoh: 11,0 kg di kamar lama + 13,0 kg di kamar baru dalam bulan yang sama = 24,0 kg terhadap kuota 20 kg (lewat 4,0 kg).
- Prorata kuota untuk bulan masuk/keluar adalah opsi `kuota_prorata_bulan_masuk` (default mati; bagian 17.3).

**Kuota bukan keharusan.** Kos yang punya mesin cuci sendiri (bukan vendor luar) dapat memakai `mode_kuota = tidak_ada` sehingga laundry hanya dicatat. Semua parameter bersifat
**berversi dengan tanggal berlaku** (`berlaku_mulai`), sehingga mengubah tarif atau kuota tidak mengubah catatan lama.

---

## 5. Identitas, login, dan sesi

### 5.1 Halaman awal (bukan langsung login)

Layar pertama berisi pilihan: **Masuk**, **Aktivasi akun penghuni** ("Saya penghuni"), **Daftar sebagai pemilik kost**,
dan info singkat produk. Aplikasi mobile: layar sambutan sekali tampil + tombol yang sama.

### 5.2 Model identitas

- **Akun (`akun`)** adalah identitas global. Pengenal login: **email** (utama, wajib diverifikasi untuk menjadi Owner) atau **nomor telepon** (untuk penghuni yang masuk lewat undangan).
- Satu akun dapat punya banyak **keanggotaan**: workspace (owner/staf), properti, dan kontrak (penghuni).
- Nomor telepon dinormalisasi (`08…`, `62…`, `+62…` → `+62…`).
- **Tingkat kepercayaan identitas** (kolom `akun_identitas.metode_verifikasi`):

| Metode | Arti | Boleh dipakai untuk |
|---|---|---|
| `email_smtp` | Email terbukti lewat tautan/kode | Jadi Owner, reset password, OTP |
| `tautan_undangan` | Nomor terbukti karena penerima membuka tautan khusus nomor itu | Menghubungkan data penghuni/staf dari undangan |
| `belum` | Hanya dicatat | Kontak saja; **tidak boleh** untuk mencocokkan data |

**Aturan utama:** data penghuni **tidak pernah** dihubungkan ke akun hanya karena nomor teleponnya sama. Penghubungan hanya lewat
(a) tautan undangan, (b) alur pengajuan survei → kontrak (bagian 22), atau (c) pengakuan oleh Owner untuk akun yang sudah terverifikasi email.

### 5.3 Aktivasi akun penghuni (fleksibel, dipilih lewat konfigurasi)

Metode tersedia dan dapat diaktif/nonaktifkan oleh Dev Admin (`penghuni_verifikasi_metode`); aplikasi memakai pola *strategy* sehingga menambah metode tidak mengubah alur lain.

| Metode | Cara | Biaya | Status default |
|---|---|---|---|
| **A. Tautan undangan `wa.me`** | Owner/staf menekan "Undang penghuni" → WhatsApp terbuka dengan pesan berisi tautan sekali pakai → penghuni membuka tautan, mengatur password (cukup nomor telepon + password, tanpa formulir panjang) | Gratis (dikirim manual lewat WhatsApp Web atau aplikasi) | **Aktif** |
| **B. Dari pengajuan survei** | Pengguna yang sudah punya akun mengajukan survei lalu jadi kontrak; data terhubung otomatis (bagian 22) | Gratis | **Aktif** |
| **C. Kode email** | Bila penghuni punya email: kode/tautan dikirim sistem | Gratis (SMTP) | Aktif |
| **D. Verifikasi nomor via WhatsApp** | Kode dikirim lewat kanal WhatsApp (gateway tidak resmi atau Cloud API resmi) | Gratis (tidak resmi, berisiko diblokir) atau berbayar (resmi) | **Nonaktif di rilis awal**; dikerjakan di branch lanjutan setelah inti teruji (bagian 30) |

Alur pencocokan setelah bukti terkumpul: hubungkan `penghuni.akun_id`; tampilkan konfirmasi nama tersamar ("Halo **R*** ..., benar ini kamu?")
sebagai pengaman salah ketik; tampilkan tab "Kost Saya". Bila tidak ada data cocok: "belum ada kost yang mendaftarkan akun ini" + opsi Jelajah.

Kasus pinggir: nomor salah ketik oleh pemilik (tautan terkirim ke orang lain → tautan hanya berlaku sekali dan kedaluwarsa, Owner dapat mencabut);
penghuni ganti nomor; dua penghuni berbagi satu nomor; penghuni tanpa ponsel (dibantu staf).

### 5.4 Satu akun, banyak mode

Setelah login, akun memiliki satu atau lebih **mode**: **Pengguna** (selalu ada), **Pemilik** (setelah verifikasi), **Staf — nama properti** (satu per penugasan).
Pemilih mode ada di profil (mis. "Beralih ke: Pemilik — Nama Usaha"); mode terakhir diingat. Detail alur di bagian 19.

### 5.5 Sesi dan keamanan login

- Token akses berumur pendek + refresh token yang bisa dicabut; daftar perangkat aktif dan "keluar dari semua perangkat".
- **2FA (TOTP) wajib untuk Dev Admin dan Owner**, opsional untuk staf; penghuni cukup password + verifikasi nomor.
- Pembatasan percobaan login (rate limit + penguncian sementara), notifikasi login dari perangkat baru ke Owner.
- Lupa password lewat OTP WhatsApp/email. Password disimpan dengan hash modern (argon2id/bcrypt), tidak pernah disimpan atau dikembalikan polos
  (catatan: aplikasi lama menyimpan `password_hash` di data gedung; tidak dibawa).
- Undangan staf = tautan sekali pakai (bukan Owner membuatkan password), supaya password tidak diketahui orang lain.

---

## 6. Hak akses (RBAC) yang bisa dikustomisasi

### 6.1 Konsep

```
Permission (katalog tetap, dibuat developer)    : modul.aksi  → kamar.view, tagihan.record_payment, ...
Role (dibuat Owner per workspace)               : kumpulan permission + kebijakan (policy)
Penugasan (anggota ↔ properti ↔ role)           : satu orang bisa beda role di properti berbeda
Cakupan data (scope)                            : semua | hanya miliknya | lantai/kamar tertentu
Menu (turunan)                                  : menu tampil bila ada permission `*.view` yang relevan
```

### 6.2 Katalog permission awal

| Modul | Aksi |
|---|---|
| kamar | view, create, update, delete, set_status |
| penghuni | view, create, update, delete, view_sensitive (KTP, alamat, kontak darurat), invite |
| survei | view, create, update, delete |
| kontrak | view, create, update, activate, end, renew, delete |
| tagihan | view, generate, record_payment, edit_payment, void, send_reminder |
| laundry | view, create, update, delete, override_charge, send_bill |
| cleaning | view, generate, complete, archive |
| kerusakan | view, create, update, close |
| fasum | view, create, update, delete |
| operasional | view, create, update, delete |
| pengumuman | view, create, publish, delete |
| laporan | view_operational, view_financial, export |
| pegawai | view, invite, update_role, deactivate |
| role | view, manage |
| pengaturan | view, manage |
| properti | view, create, update |
| audit | view |
| data | export_workspace, import |

### 6.3 Kebijakan per role (⚠ "aturan-aturan yang diperlukan")

Pengaturan yang menyertai role, bukan hanya on/off menu:

| Kebijakan | Contoh nilai | Fungsi |
|---|---|---|
| `scope_data` | semua / milik sendiri / kamar tertentu | Penjaga hanya melihat catatan buatannya |
| `edit_window_hours` | 0, 24, tanpa batas | Berapa lama boleh mengedit/menghapus catatan sendiri |
| `require_evidence` | cleaning: foto wajib; pembayaran: bukti wajib | Kontrol kualitas |
| `mask_sensitive` | true/false | Sembunyikan KTP, alamat, kontak darurat |
| `show_financial_totals` | true/false | Sembunyikan angka keuangan dari role tertentu |
| `can_export` | true/false | Cegah ekspor data massal |
| `allowed_hours` | 06:00–22:00 | Pembatasan jam akses (opsional) |
| `require_2fa` | true/false | Wajib 2FA |
| `approval_needed` | hapus kontrak, void pembayaran → perlu persetujuan Owner | Persetujuan untuk aksi berisiko |

### 6.4 Menu dinamis

- Tabel `menu_item` (kunci, label, ikon, grup, urutan, `permission_wajib`, `modul_paket`).
- Server mengembalikan **pohon menu** terfilter untuk konteks aktif; web dan mobile merender hasil yang sama.
- Owner bisa menyembunyikan atau mengurutkan menu per role. Bawaan sistem (tab Beranda/Hunian/Keuangan/Lainnya) dipertahankan sebagai default.
- Fitur paket (modul yang tidak termasuk paket) otomatis tersembunyi dan menampilkan ajakan upgrade untuk Owner.

### 6.5 Aturan yang dipertahankan dari aplikasi lama (sebagai template)

Penjaga: Kamar, Fasum, Laporan hanya-baca; hanya satu admin per properti (jadikan batas paket, bukan kode keras);
Pengaturan properti hanya Owner. Semua ini menjadi **konfigurasi template**, bukan if-else di kode.

### 6.6 Penegakan

Pemeriksaan izin dilakukan **di server pada setiap request** (menyembunyikan menu di klien bukan pengamanan).
Wajib: scoping `workspace_id` otomatis pada semua query (bagian 12.1), plus tes otomatis kebocoran antar-workspace.

---

## 7. Pratinjau menu saat setup role

Di layar pengaturan role, tampil panel "**Lihat sebagai role ini**" yang merender menu dan layar contoh dengan izin role tersebut,
agar Owner tahu persis hasil pengaturannya sebelum menugaskan orang. Ini perilaku "langsung custom" ala penyedia VPS yang kamu inginkan.

---

## 8. Portal Penghuni

> Catatan v2: portal ini adalah tab **"Kost Saya"** pada mode Pengguna (bagian 19), bukan peran atau aplikasi terpisah.

### 8.1 Menu

| Menu | Isi |
|---|---|
| **Beranda** | Kost saat ini (nama, kamar, alamat), status kontrak, masa sewa tersisa, tagihan berikutnya + jatuh tempo, ringkasan kuota laundry, pengumuman terbaru |
| **Tagihan** | Daftar tagihan (belum/lunas/telat/sebagian), rincian, riwayat pembayaran, unggah bukti, tombol bayar (fase lanjut) |
| **Laundry** | Riwayat catatan laundry (tanggal, berat, biaya), **meteran kuota bulan ini**, tagihan lewat kuota, item terpisah |
| **Kontrak** | Kontrak aktif (tanggal, harga, deposit), dokumen, tombol "ajukan perpanjangan/berhenti" |
| **Riwayat Kost** | Semua kost yang pernah/sedang dihuni (bagian 8.2) |
| **Kerusakan** | Lapor kerusakan kamar/fasum, pantau status |
| **Pengumuman** | Dari pengelola properti |
| **Notifikasi** | Pusat notifikasi (bagian 9) |
| **Profil** | Data diri, kontak darurat, ganti nomor/password, kontrol privasi |

### 8.2 Aturan "kost saat ini" dan riwayat

Penghuni bisa punya beberapa kontrak lintas properti/workspace sepanjang waktu. Beranda memilih **konteks utama** dengan aturan:

1. Kontrak `aktif` dengan tanggal masuk terbaru → **kost saat ini** (jika lebih dari satu aktif, tampilkan semuanya sebagai kartu; utama = terbaru).
2. Jika tidak ada yang aktif tetapi ada `booking` → tampilkan sebagai "akan masuk".
3. Jika tidak ada keduanya → tampilkan kontrak `selesai` terakhir sebagai "sebelumnya" + status "sudah tidak ngekos".
4. **Riwayat Kost**: seluruh kontrak (aktif, booking, selesai), diurutkan terbaru, masing-masing menampilkan nama kost, kamar,
   periode, dan status ("masih ngekos", "berakhir", "pindah ke kost baru").

Status "pindah ke kost baru" diturunkan dari: kontrak lama `selesai` dan ada kontrak baru `aktif`/`booking` di properti lain pada akun yang sama.

### 8.3 Privasi lintas kost

- Data riwayat dari workspace lain **hanya** tampil di portal penghuni itu sendiri (ringkasan: nama kost, periode, status).
- Owner/staf hanya melihat kontrak penghuni di properti mereka; **tidak** melihat riwayat di kost lain.
- Penghuni diberi persetujuan eksplisit (consent) saat aktivasi untuk penyatuan data lintas kost, dan bisa melihat siapa yang
  mengakses datanya. Kepatuhan UU PDP (dasar pemrosesan, penghapusan, retensi) harus dikonfirmasi dengan ahli hukum.

---

## 9. Notifikasi dan pengingat

### 9.1 Katalog event (sumber tunggal)

Setiap event memiliki: kunci, penerima (berdasarkan peran/relasi), kanal, templat, dan aturan pencegah duplikat (`dedupe_key`).

| Event | Pemicu | Penerima default | Kanal |
|---|---|---|---|
| `laundry_dicatat` | Staf mencatat laundry untuk penghuni | **Penghuni**, (opsional) Owner | In-app, push |
| `kuota_laundry_mendekati` | Total bulan ≥ ambang (default 75%) | Penghuni, staf berizin, Owner | In-app, push, WA |
| `kuota_laundry_lewat` | Total bulan > kuota + toleransi | Penghuni, Owner/Admin | In-app, push, WA |
| `tagihan_terbit` | Tagihan baru dibuat | Penghuni | In-app, push, WA |
| `tagihan_reminder` | N hari sebelum jatuh tempo (pengaturan) | Penghuni | Push, WA |
| `tagihan_telat` | Lewat jatuh tempo | Penghuni, Owner/Admin | Push, WA |
| `pembayaran_diterima` | Pembayaran dicatat | Penghuni, Owner/Bendahara | In-app, push |
| `kontrak_aktif` / `kontrak_berakhir_mendekati` / `kontrak_lewat_tempo` | Siklus kontrak | Penghuni, Owner/Admin | In-app, push |
| `cleaning_dijadwalkan` / `cleaning_selesai` | Jadwal/penyelesaian | Penghuni, staf | In-app |
| `kerusakan_diperbarui` | Status berubah | Pelapor, staf | In-app, push |
| `pengumuman_baru` | Dipublikasikan | Penghuni sasaran | In-app, push |
| `survei_baru` | Calon penghuni mengisi formulir | Staf berizin | In-app, push |
| `verifikasi_status` | Perubahan pengajuan Owner | Owner | In-app, WA, email |
| `login_perangkat_baru` | Login dari perangkat baru | Pemilik akun | Push, email |

### 9.2 Aturan

- **Preferensi** per pengguna (kanal per event) dan "jam tenang" untuk reminder.
- **Idempoten:** satu notifikasi per `dedupe_key` (contoh dari aplikasi lama: `tahun-bulan-kamar-penghuni-tingkat` untuk kuota laundry).
- Status baca/disembunyikan **per pengguna** (tabel relasi, bukan array di dokumen).
- Antrean pengiriman dengan percobaan ulang, log pengiriman (`terkirim/gagal`), dan biaya per kanal (WhatsApp resmi berbayar).
- Notifikasi real-time di aplikasi (WebSocket/SSE atau polling ringan) + push (FCM/APNs) + Web Push.

---

## 10. Model data (inti baru)

Tambahan terhadap ERD di dokumen analisis (bagian 7):

```mermaid
erDiagram
  AKUN ||--o{ AKUN_IDENTITAS : punya
  AKUN ||--o{ KEANGGOTAAN : memiliki
  WORKSPACE ||--o{ KEANGGOTAAN : memiliki
  WORKSPACE ||--o{ PROPERTI : memiliki
  WORKSPACE ||--o{ ROLE : mendefinisikan
  ROLE ||--o{ ROLE_PERMISSION : berisi
  ROLE ||--o{ ROLE_POLICY : diatur
  KEANGGOTAAN ||--o{ PENUGASAN_PROPERTI : ditugaskan
  PROPERTI ||--o{ PENUGASAN_PROPERTI : memiliki
  ROLE ||--o{ PENUGASAN_PROPERTI : berperan
  AKUN ||--o{ PENGHUNI : "terhubung (opsional)"
  PENGHUNI ||--o{ KONTRAK : menyewa
  WORKSPACE ||--o{ PENGAJUAN_VERIFIKASI : mengajukan
  PENGAJUAN_VERIFIKASI ||--o{ DOKUMEN_VERIFIKASI : berisi
  WORKSPACE ||--o{ UNDANGAN : mengirim
  WORKSPACE ||--o{ LANGGANAN : berlangganan
  AKUN ||--o{ NOTIFIKASI_PENERIMA : menerima
  NOTIFIKASI ||--o{ NOTIFIKASI_PENERIMA : dikirim
```

| Tabel | Kolom penting | Catatan |
|---|---|---|
| `akun` | id, nama, password_hash, status, tgl_verifikasi_hp, dibuat_pada | Identitas global |
| `akun_identitas` | akun_id, tipe (`telepon`/`email`), nilai_normal, terverifikasi_pada | **Unik** `(tipe, nilai_normal)`; telepon format E.164 |
| `dev_peran` | akun_id, peran (`dev_admin`/`dev_verifier`/`dev_support`) | Hanya staf platform |
| `workspace` | id, nama, jenis_pemilik, status (`draf…ditutup`), level_verifikasi, dibuat_oleh | |
| `keanggotaan` | id, workspace_id, akun_id, tipe (`owner`/`staf`), aktif | Owner/staf di workspace |
| `role` | id, workspace_id, nama, deskripsi, bawaan (bool), terkunci (bool) | Role `Owner` terkunci |
| `role_permission` | role_id, permission_kunci | Katalog permission di kode/seed |
| `role_policy` | role_id, kunci, nilai (JSON) | Kebijakan bagian 6.3 |
| `penugasan_properti` | keanggotaan_id, properti_id, role_id | Role beda per properti |
| `penghuni` | id, workspace_id, **akun_id (nullable)**, nama, no_wa_normal, … | Data CRM milik workspace; `akun_id` terisi saat aktivasi |
| `kontrak` | seperti analisis; `tgl_masuk`/`tgl_keluar_*` bertipe **DATE**; `status` ∈ booking/aktif/selesai/dibatalkan | |
| `pengajuan_verifikasi` | id, workspace_id, status, ditinjau_oleh, catatan_internal, alasan_penolakan, diajukan_pada, diputuskan_pada | |
| `dokumen_verifikasi` | id, pengajuan_id, jenis, media_id, status_item, catatan | Jenis dokumen = konfigurasi |
| `undangan` | id, workspace_id, tipe (`staf`/`penghuni`), tujuan_telepon, token_hash, role_id, properti_id, kedaluwarsa, dipakai_pada | Token sekali pakai |
| `menu_item` | kunci, label, ikon, grup, urutan, permission_wajib, modul_paket | |
| `menu_override` | role_id, menu_kunci, tersembunyi, urutan | Kustomisasi Owner |
| `paket` / `langganan` | batas (properti, kamar, staf), modul aktif, harga; status, periode | Fase lanjut |
| `notifikasi_event` | kunci, templat, kanal_default | Katalog bagian 9.1 |
| `notifikasi` | id, event_kunci, workspace_id, properti_id, dedupe_key, payload (JSON) | |
| `notifikasi_penerima` | notifikasi_id, akun_id, dibaca_pada, disembunyikan, status_kirim_per_kanal | |
| `preferensi_notifikasi` | akun_id, event_kunci, kanal, aktif | |
| `audit_log` | akun_id, workspace_id, aksi, objek, sebelum, sesudah, ip, waktu | Wajib untuk aksi sensitif dan aksi platform admin |

Semua tabel domain (kamar, kontrak, tagihan, dst.) membawa `workspace_id` (dan `properti_id` bila relevan) untuk *scoping* (bagian 12.1).

**Tampilan turunan (view/query) untuk portal penghuni:** `riwayat_kost(akun_id)` = gabungan kontrak dari semua workspace
tempat `penghuni.akun_id = akun`, diurutkan sesuai aturan bagian 8.2.

---

## 11. Kontrak API (garis besar)

Gaya: REST + JSON, versi `/v1`, didokumentasikan **OpenAPI** sebagai satu sumber kebenaran (klien web/mobile dan generator
kode memakai dokumen yang sama). Format error seragam, paginasi cursor, *idempotency key* untuk operasi uang.

| Kelompok | Contoh endpoint |
|---|---|
| Auth | `POST /v1/auth/login`, `/refresh`, `/logout`, `/otp/request`, `/otp/verify`, `/password/forgot`, `/password/reset` |
| Aktivasi | `POST /v1/aktivasi/penghuni` (tautan/OTP + set password), `POST /v1/undangan/{token}/terima` |
| Konteks | `GET /v1/me`, `GET /v1/me/konteks`, `POST /v1/me/konteks/pilih`, `GET /v1/me/menu` |
| Onboarding | `POST /v1/workspace`, `PUT /v1/workspace/{id}/pengajuan`, `POST …/pengajuan/kirim`, `GET …/status` |
| Dev Admin | `GET /v1/dev/pengajuan`, `POST …/{id}/setujui`, `…/minta-revisi`, `…/tolak`, `GET /v1/dev/audit` |
| Properti & master | `/v1/properti`, `/kamar` (+ `/bulk`), `/fasum`, `/penghuni`, `/survei` |
| Kontrak & tagihan | `/kontrak` (+ `/{id}/aktifkan`, `/akhiri`, `/perpanjang`), `/tagihan`, `/tagihan/{id}/pembayaran` |
| Operasional | `/laundry`, `/cleaning` (+ `/generate`), `/kerusakan`, `/operasional`, `/pengumuman` |
| RBAC | `GET /v1/izin/katalog`, `/role`, `/role/{id}/izin`, `/role/{id}/kebijakan`, `/role/{id}/pratinjau-menu`, `/penugasan` |
| Portal penghuni | `GET /v1/penghuni/beranda`, `/tagihan`, `/laundry`, `/laundry/kuota`, `/kontrak`, `/riwayat-kost`, `POST /v1/penghuni/kerusakan` |
| Notifikasi | `GET /v1/notifikasi`, `POST /v1/notifikasi/{id}/baca`, `GET/PUT /v1/preferensi-notifikasi`, stream real-time |
| Laporan & data | `GET /v1/laporan/*`, `POST /v1/data/ekspor`, `POST /v1/data/impor` |

Semua endpoint: autentikasi → konteks aktif → cek izin → *scoping* workspace/properti → eksekusi → audit (untuk aksi sensitif).

---

## 12. Prinsip arsitektur lintas-stack

### 12.1 Multi-tenancy (workspace)
- **Satu database, skema bersama, kolom `workspace_id`** di setiap tabel domain, dengan *scoping* wajib di lapisan data
  (global scope / middleware / policy), bukan tergantung setiap pengembang ingat menambah `WHERE`.
- Tes otomatis: "akun workspace A tidak bisa membaca/mengubah data workspace B" untuk **setiap** endpoint (matriks tes).
- Kunci unik dibuat **per workspace/properti** (mis. nomor kamar unik per properti).
- Pertimbangkan lokasi data (data residency di Indonesia) dan enkripsi *at rest* untuk dokumen sensitif.

### 12.2 Waktu dan uang
- Tanggal sewa/jatuh tempo bertipe **DATE** (bukan timestamp); zona waktu properti disimpan (default Asia/Jakarta).
  Aplikasi lama menyimpan timestamp UTC dengan jam, sehingga "31 Mei" dan "1 Juni" rawan bergeser.
- Uang sebagai **integer rupiah** (tanpa desimal). Status/total tagihan diperbarui dalam **transaksi** dengan penguncian baris.

### 12.3 Pekerjaan terjadwal (idempoten)
Generate tagihan bulanan, aktivasi kontrak `booking`, tandai `lewat_tempo`, kirim reminder/ notifikasi kuota, generate cleaning,
bersihkan undangan kedaluwarsa. Semuanya aman dijalankan ulang (kunci unik + pemeriksaan keberadaan).

### 12.4 Berkas dan data sensitif
- Foto KTP, foto penghuni, bukti bayar: simpan di **penyimpanan privat**, akses lewat URL bertanda tangan berumur pendek.
  (Aplikasi lama menyimpan URL gambar publik; migrasi harus memindahkannya ke penyimpanan privat dan mencabut URL lama.)
- Nomor KTP: enkripsi kolom; tampil tersamar kecuali izin `penghuni.view_sensitive`.
- Pencatatan akses ke data sensitif di audit log.

### 12.5 Observabilitas dan operasi
Log terstruktur, pelacakan error, metrik antrean, cadangan database terjadwal + uji pemulihan, lingkungan *staging*,
*feature flag* per workspace/paket.

---

## 13. Stack Decision Block (diperbarui pada versi 3)

```yaml
backend: go                  # net/http native (ServeMux berpola), pgx v5, sqlc, goose, river, log/slog, oapi-codegen
database: postgresql         # FINAL (RLS, exclusion constraint, antrean river)
queue_cache: postgres        # river; tanpa Redis
web: react-vite              # React + Vite + TypeScript, build statis disajikan oleh Go (tanpa Node.js di produksi)
mobile: kotlin-compose       # native Android, memakai API yang sama (nanti)
api: openapi-spec-first      # klien TypeScript dan Kotlin dibangkitkan dari openapi.yaml
realtime: sse                # hanya bila dibutuhkan (chat)
storage: s3-compatible       # privat + URL bertanda tangan; lokal hanya untuk dev
email: smtp                  # relay transaksional; Mailpit di dev
wa_channel: wa.me            # tautan gratis; verifikasi nomor WhatsApp di branch lanjutan
maps: ""                     # diputuskan sebelum fase marketplace (SAAS-KEPUTUSAN-V3 bagian 7)
push: fcm
payment_gateway: paywuz      # modul pembayaran, dikendalikan lewat panel Dev Admin
hosting: vps
```

## 14. Pemetaan per stack (acuan agent)

### 14.1 Backend

| Kebutuhan | Laravel | Go |
|---|---|---|
| HTTP & routing | Laravel routes + controller, Form Request untuk validasi | `net/http` (ServeMux Go 1.22+, tanpa framework), validasi manual atau `validator` |
| Auth token | Sanctum (token personal/SPA) atau Passport | JWT + refresh token (mis. `golang-jwt`), penyimpanan refresh di DB |
| RBAC kustom | Spatie Permission (permission + role per tim) atau tabel sendiri sesuai bagian 10 | Casbin atau tabel sendiri sesuai bagian 10 + middleware |
| Multi-tenant scoping | Global Scope Eloquent + trait `BelongsToWorkspace` | Repository wajib menerima `workspaceID`; helper query; middleware konteks |
| ORM/DB | Eloquent + migrations | `sqlc` (disarankan) atau GORM + `goose`/`migrate` |
| Queue & scheduler | Queue + Horizon, `schedule:run` | `river` (antrean di PostgreSQL, tanpa Redis; dipilih) atau `asynq` (butuh Redis) + scheduler |
| Real-time | Reverb / Pusher / SSE | WebSocket (`nhooyr/websocket`) atau SSE |
| OpenAPI | Scribe / l5-swagger | `swaggo` / `oapi-codegen` (spec-first) |
| Berkas | Filesystem S3 + URL bertanda tangan | SDK S3 + presigned URL |
| Tes | Pest/PHPUnit + matriks tes kebocoran tenant | `testing` + `testify`, test DB per paket |
| Kecepatan awal | **Lebih cepat** untuk CRUD, admin panel, queue; cocok bila terbiasa PHP/Laravel | Performa dan satu biner lebih unggul; butuh lebih banyak kode dasar (auth, RBAC, queue) |

### 14.2 Mobile

> Keputusan versi 3: **Kotlin native** (Jetpack Compose). Kolom Flutter di bawah hanya untuk perbandingan.


| Kebutuhan | Flutter | Native Android (Kotlin + Compose) |
|---|---|---|
| Cakupan platform | Android + iOS satu kode | Android; iOS terpisah (Swift) |
| Menu dinamis dari server | Render dari JSON menu (widget generik) | Render dari JSON menu (composable generik) |
| Push | `firebase_messaging` | FCM native |
| Offline ringan | `drift`/`isar` + antrean sinkron | Room + WorkManager |
| Auth/penyimpanan token | `flutter_secure_storage` | EncryptedSharedPreferences / Keystore |
| Kamera/galeri | `image_picker` | Photo picker + CameraX |
| Kemiripan dengan app lama | Tampilan perlu dibuat ulang | Paling mudah mengadopsi arsitektur lama (Compose, Hilt, ViewModel) |

### 14.3 Web
Konsol Owner/Admin/Dev Admin dan portal penghuni (web responsif/PWA). Menu dan izin dari API yang sama (bagian 6.4 dan 11).

---

## 15. Migrasi dari backup aplikasi lama (format sudah diperiksa)

### 15.1 Format file
```
{ app: "indekosmanager", format_version: 1, exported_at, source_properti_id, notes,
  documents: [ { kind: "properti"|"global", relative_path, document_id, data } ] }
```
- `kind="properti"` = dokumen di bawah satu properti (path relatif); `kind="global"` = penghuni yang terhubung ke properti itu.
- Timestamp: `{"__type":"timestamp","seconds":…,"nanoseconds":…}`.
- **Nama field di penyimpanan memakai snake_case** (`no_kamar`, `harga_dasar`, `tgl_masuk`), berbeda dengan nama DTO Kotlin di analisis.
- Catatan: Firebase Auth, password, `staff_secrets`, dan **koleksi `users` tidak ikut backup** → akun Owner/staf dibuat ulang lewat undangan.

### 15.2 Isi backup sampel (1 properti, diekspor 12 Jun 2026) dan pemetaan

| Path relatif (jumlah) | → Tabel baru | Catatan |
|---|---|---|
| `__properti__` (1) | `properti` | `password_hash` kosong → **abaikan**; `slug`, `no_wa_admin` dipakai |
| `pengaturan/config` (1) | `pengaturan_properti` | Backup ini hanya punya `frekuensi_cleaning` dan `hari_reminder_tagihan`; kuota/tarif laundry ditambahkan belakangan di app → isi default (20 kg, Rp8.000, min 2 kg) |
| `penjaga_permissions/config` (1) | role "Penjaga" + `role_permission` | Flag `menu_*` → permission `*.view`; `menu_survei` **belum ada** di backup ini (ditambahkan belakangan) |
| `kamar/{id}` (32) | `kamar` | `tipe` ∈ Standard/Lux/Economy/Khusus; ada data uji (harga 111111, luas 2 dan 33) → tandai untuk dibersihkan |
| `fasum/{id}` (1) | `fasum` | |
| `kontrak/{id}` (23) | `kontrak` | `status` ∈ aktif/selesai; `jangka_waktu` **kosong = tidak tentu**, atau `bulanan`; `is_deleted` → soft delete; `deposit` 0 untuk sebagian besar |
| `…/tagihan/{id}` (41) | `tagihan` | ID dokumen acak (bukan `sewa_Y_M` di versi ini); **tidak ada `jenis_tagihan`** → default `sewa`; `status` ∈ belum/lunas |
| `…/pembayaran/{id}` (22) | `pembayaran` | `metode` ∈ **transfer/tunai** |
| `laundry/{id}` (45) | `laundry` | `jenis_pemilik` ∈ penghuni/tanpa_nama; belum ada `biaya_utama`/`biaya_lewat_kuota` → hitung ulang dengan aturan tarif |
| `cleaning/{id}` (50) | `cleaning` | `status` ∈ dijadwalkan/selesai; `periode_ke` 1–2; `archived` |
| `operasional/{id}` (2) | `operasional` | `jenis=pengeluaran`, `pakai_pcs` |
| `survei/{id}` (2) | `survei` | `jenis_kelamin` ∈ L/P; satu `is_deleted` |
| `notifications/{id}` (26) | `notifikasi` + `notifikasi_penerima` | `type` ∈ pembayaran/survei/operasional/profil; `target_roles` ∈ [owner]/[owner,penjaga]; `read_by`/`hidden_by` berupa UID → pecah ke tabel relasi |
| `penghuni/{id}` (23, `kind=global`) | `penghuni` | `properti_ids` → workspace; `foto_ktp` = URL gambar **publik** → unduh ke penyimpanan privat |

### 15.3 Keanehan data yang harus ditangani
1. **Tanggal:** semua kontrak awal bertanggal masuk **31 Mei 2026** dengan jam ±16.45 WIB — itu tanggal pengisian awal, bukan tanggal masuk sebenarnya. Tandai `tgl_masuk_perkiraan = true` dan minta Owner mengoreksi saat verifikasi data.
2. **Timestamp UTC dengan jam** → konversi ke DATE zona Asia/Jakarta (hati-hati sekitar tengah malam).
3. **Tagihan lama tanpa jenis dan tanpa ID idempoten** → kunci unik baru `(kontrak, jenis, tahun, bulan)` bisa bentrok bila ada duplikat; deteksi dan gabungkan.
4. **Denormalisasi** (`penghuni_nama`, `kamar_no`, `kontrak_aktif_penghuni_nama`, `properti_id_cache`) → buang; ganti dengan relasi.
5. **Data uji dan data yatim:** kamar uji, penghuni tanpa kontrak, kontrak `is_deleted`, nomor WA berformat tidak valid, email "n/a" → laporan pra-migrasi + keputusan Owner.
6. **Penghuni → Akun:** setelah migrasi, buat `undangan` aktivasi (bagian 5.3) untuk penghuni yang nomornya valid; jangan membuat akun otomatis tanpa bukti kepemilikan nomor.
7. **Data produksi vs backup:** backup sampel berasal dari Juni 2026; versi produksi (Nov 2026) sudah memiliki lebih banyak data
   dan field baru (mis. `jenis_tagihan`, `biaya_utama`, `kuota_laundry_kg`, `menu_survei`). Skrip impor harus **toleran terhadap field yang belum ada**
   dan diuji ulang dengan ekspor terbaru.
8. **Pindah kamar yang tercatat sebagai dua kontrak:** deteksi pasangan kontrak penghuni yang sama, properti yang sama, kontrak lama `selesai` dan kontrak baru dimulai pada hari yang sama atau sehari sesudahnya.
   Usulkan penggabungan menjadi satu kontrak dengan dua penempatan (bagian 4.1) dan minta konfirmasi Owner; kuota laundry bulan itu dihitung ulang per penghuni.

### 15.4 Alat impor
Skrip impor idempoten (bisa diulang), mode *dry-run* yang menghasilkan laporan (jumlah per tabel, anomali), pemetaan ID lama→baru disimpan
(`id_lama` di tiap tabel) untuk penelusuran.

### 15.5 Sumber data tambahan: pencatat laundry sementara (`kos_laundry.py`)

Sebelum aplikasi baru jadi, laundry dicatat lewat agent Hermes memakai `kos_laundry.py` (SQLite). Perintah `ekspor` menghasilkan JSON (`penghuni`, `penempatan`, `laundry`, `tagihan_lewat`, `pengaturan`)
yang dapat diimpor ke skema baru: `penghuni` → `penghuni`, `penempatan` → `kontrak_penempatan`, `laundry` → `laundry` (dengan `penghuni_id` dan `kamar_id` saat dicatat),
`pengaturan` → pengaturan modul Laundry (berversi).

---

## 16. Fase pembangunan dan kriteria selesai

| Fase | Isi | Kriteria selesai (contoh) |
|---|---|---|
| **0 Fondasi** | Repo, CI, OpenAPI, skema inti (`akun`, `workspace`, `dev_peran`, `pengaturan_platform`, `audit_log`), scoping workspace, kerangka entitlement | Tes kebocoran antar-workspace lulus; migrasi jalan dari nol |
| **1 Identitas & onboarding** | Login, 2FA (TOTP untuk Dev Admin/Owner), verifikasi email SMTP, undangan, pendaftaran Owner, pengajuan verifikasi, konsol Dev Admin | Pengguna → Daftar pemilik → di-ACC → mode Pemilik muncul; semua aksi tercatat |
| **2 Properti, modul & RBAC** | Properti multi, kamar bulk, role/izin/kebijakan, menu dinamis, modul + pengaturan per properti, Panel Manajemen, pratinjau role, tutorial "Kelola gedung pertamamu" | Owner membuat role dan mengubah pengaturan modul tanpa deploy |
| **3 Inti hunian & uang** | Penghuni, kontrak, tagihan (job bulanan), pembayaran manual, laporan keuangan | Tagihan idempoten; lunas/sebagian benar; transaksi aman |
| **4 Layanan** | Laundry (kuota + notifikasi), cleaning, kerusakan, fasum, operasional, pengumuman | Aturan laundry cocok dengan laporan lama |
| **5 Migrasi** | Impor backup, pembersihan, undangan aktivasi massal | Dry-run bersih; data diverifikasi Owner → **mulai pakai versi baru untuk gedung sendiri** |
| **6 Mode Pengguna & portal penghuni** | Pemilih mode, Kost Saya, riwayat, notifikasi | Penghuni melihat laundry baru dalam hitungan detik |
| **7 Jelajah, peta & pengajuan survei** | Listing publik, kost terdekat, pengajuan survei otomatis | Survei diterima → data tercatat otomatis di menu Survei |
| **8 Chat** | Chat pengguna ↔ tim properti, moderasi dasar | Pesan masuk real-time + push; laporan/blokir berfungsi |
| **9 Paket berbayar** | Entitlement aktif, langganan, gateway (Paywuz), batas paket | `plan_mode=paid` bekerja tanpa mengubah kode fitur |

Catatan urutan: Fase 5 (migrasi) sengaja sebelum fitur marketplace, supaya versi baru sudah dipakai di gedung sendiri sebelum fitur publik dibuka.

### 16.1 Prioritas platform: web dulu, mobile menyusul

Keputusan: **backend dan web dibangun lebih dulu**; aplikasi mobile dimulai setelah API dan alur inti stabil.

| Tahap | Platform | Alasan |
|---|---|---|
| Fase 0 sampai 5 | **Backend + web responsif** (bisa dipasang sebagai PWA di ponsel) | Konsol Owner/Admin (form panjang, matriks izin, laporan) paling cocok di web; satu hal yang diuji, deploy cepat tanpa antre review toko; penjaga dan penghuni sementara memakai web responsif/PWA |
| Fase 6 sampai 7 | **Mobile mulai dibangun** (mode Pengguna, Kost Saya, Jelajah, survei) | API sudah stabil dan teruji dari web; kebutuhan kamera, GPS, dan push baru benar-benar terasa |
| Sebelum rilis Play Store | Kebijakan privasi, formulir Data Safety, fitur hapus akun di aplikasi, moderasi konten (listing/chat) | Syarat toko; periksa dokumentasi resmi saat mendekati rilis karena aturan berubah |

Prinsip pendukung: API-first (OpenAPI), tidak ada logika bisnis di klien, dan layar web dibuat responsif sejak awal sehingga tetap berguna di HP selama mobile belum ada.

## 17. Keputusan produk (final dan yang masih terbuka)

### 17.1 Sudah diputuskan

| # | Topik | Keputusan |
|---|---|---|
| 1 | Nama peran platform | `dev_admin` (label "Dev Admin"); sub-peran `dev_verifier`, `dev_support` |
| 2 | Verifikasi Owner | Email terverifikasi SMTP (tanpa verifikasi nomor); pas foto + foto KTP; foto tampak depan; 1 bukti kepemilikan (maks 5 unggahan); tanpa selfie/video; menambah gedung bebas (bagian 3.3) |
| 3 | Bukti nomor penghuni | Fleksibel: metode dipilih lewat konfigurasi; default tautan undangan `wa.me` + alur dari survei (bagian 5.3) |
| 4 | Model bisnis | Awal gratis penuh; paket berbayar disiapkan lewat entitlement dan bisa diaktifkan saat deploy (bagian 26) |
| 5 | Kanal WhatsApp | Tautan `wa.me` gratis (tanpa API berbayar) |
| 6 | Data lintas kost | Hanya tampil di akun masing-masing; model mode Pengguna/Pemilik/Staf ala marketplace (bagian 19) |
| 7 | Co-owner | Tidak ada fitur khusus sekarang; skema tidak mengunci "satu owner" (bagian 23.5) |
| 8 | Infrastruktur | VPS sendiri; penyimpanan S3-compatible/API; database **PostgreSQL** (final); gateway Paywuz hanya aktif pada mode berbayar |
| 9 | Fitur baru | Jelajah + peta kost terdekat, chat pengguna ↔ pemilik, pengajuan survei otomatis, modul dan panel manajemen per properti, tutorial onboarding |

### 17.2 Keputusan lanjutan (sudah ditetapkan)

| # | Topik | Keputusan |
|---|---|---|
| a | Database | **PostgreSQL**, final |
| b | Masa simpan berkas | Wajib ada **retensi berbasis konfigurasi** dan pekerjaan pembersih terjadwal, agar penyimpanan tidak penuh (bagian 27.1) |
| c | Listing publik | Cukup **Owner terverifikasi (L1)**; tanpa bukti kepemilikan tambahan per properti |
| d | Alamat di listing | Pemilik memilih; default alamat sampai tingkat kelurahan + titik peta perkiraan |
| e | Chat | **Fase 8** (setelah migrasi dan survei) |
| f | Verifikasi akun | **Email saja** di rilis utama. Verifikasi nomor via WhatsApp dikerjakan di **branch terpisah setelah inti teruji** (bagian 30) |
| g | Paket/fitur berbayar | **Satu basis kode**; dihidupkan/dimatikan lewat **GUI panel Dev Admin** (termasuk gratis sementara, bagian 26) |
| h | Nama produk | Usulan di bagian 31; menunggu pilihan final |
| i | Backend | **Go**; web SPA; mobile ditunda sampai web stabil (bagian 13 dan 16.1) |

### 17.3 Masih terbuka (⚠ tetapkan atau biarkan memakai default)

| # | Pertanyaan | Default yang dipakai bila tidak diputuskan |
|---|---|---|
| 1 | Nama produk final dan ketersediaannya (domain, Play Store, merek) | Nama kerja **KosBeres** (bagian 31) |
| 2 | Angka retensi tiap jenis berkas | Usulan di bagian 27.1, dapat diubah lewat pengaturan platform |
| 3 | Kebijakan privasi dan ketentuan layanan | Perlu dibuat sebelum rilis publik dan Play Store; tinjau dengan ahli hukum |
| 4 | Kapan branch verifikasi nomor WhatsApp dikerjakan, dan apakah risikonya diterima | Setelah Fase 5, dengan keputusan penerimaan risiko tertulis (bagian 30) |
| 5 | Layanan penyimpanan objek, relay email, dan penyedia tile peta yang dipakai | Dipilih saat Fase 0 sampai 2 (antarmuka sudah netral) |
| 6 | Prorata kuota laundry untuk bulan masuk/keluar | Tidak (kuota penuh), opsi `kuota_prorata_bulan_masuk` |

## 18. Risiko utama

| Risiko | Mitigasi |
|---|---|
| Pengambilalihan akun penghuni lewat nomor telepon | Wajib bukti penguasaan nomor (bagian 5.3), konfirmasi nama tersamar, pencabutan akses oleh Owner |
| Kebocoran data antar workspace | *Scoping* wajib di lapisan data + tes matriks otomatis + audit |
| Penyalahgunaan sebagai Owner palsu (penipuan) | Verifikasi bertingkat, deteksi duplikat, batasan sebelum disetujui, suspend |
| Data sensitif (KTP) | Penyimpanan privat, enkripsi, tersamar, audit akses, retensi dan penghapusan |
| Beban peninjauan manual | Antrean dengan SLA, otomasi pengecekan awal, sub-peran verifier |
| Biaya WhatsApp/OTP membengkak | Preferensi kanal, batas kirim, tautan undangan menggantikan OTP bila memungkinkan |
| Aturan bisnis berbeda tiap kost | Parameter (tarif, kuota, toleransi, reminder) sebagai pengaturan, bukan kode |
| Migrasi data kotor | Dry-run, laporan anomali, konfirmasi Owner sebelum go-live |
| Listing palsu atau penipuan lewat listing publik | Hanya Owner L1 yang bisa publikasi, tombol laporkan, Dev Admin dapat menurunkan listing dan menangguhkan akun |
| Spam/pelecehan di chat | Batas kirim, blokir dan laporan, moderasi, retensi pesan (bagian 21) |
| Privasi lokasi pengguna (GPS) | Koordinat hanya dipakai untuk query, tidak disimpan kecuali pengguna menyimpan area favorit; izin lokasi opsional |
| Verifikasi tanpa selfie (pas foto vs KTP) | Peninjauan manual, hash KTP satu-workspace, deteksi duplikat, kemampuan tangguhkan (bagian 3.3) |
| Email verifikasi masuk spam | Layanan relay transaksional + SPF/DKIM/DMARC (bagian 27) |
| Dua cabang kode (gratis vs berbayar) saling menyimpang | Satu basis kode + entitlement/feature flag; kode berbayar modular di balik interface (bagian 26) |
| Salah pasang tautan undangan ke nomor yang salah | Tautan sekali pakai, kedaluwarsa, bisa dicabut Owner, konfirmasi nama tersamar |
| Eskalasi hak akses oleh Admin Properti | Aturan anti-eskalasi: hanya boleh memberi izin yang dimiliki sendiri; role Owner terkunci (bagian 23.4) |

---

## 19. Model aplikasi: satu akun, tiga mode (gaya marketplace)

Keputusan: aplikasi bekerja seperti marketplace. Semua orang mulai sebagai **Pengguna**; **Owner** dan **Staf** adalah mode tambahan
yang diperoleh lewat verifikasi atau undangan. Penghuni bukan mode tersendiri, melainkan bagian dari mode Pengguna.

### 19.1 Alur besar

```
Daftar akun (email, verifikasi SMTP)
        │
        ▼
   MODE PENGGUNA (semua akun)
   ├─ Jelajah   : peta + daftar kost terdekat (bagian 20)
   ├─ Kost Saya : tampil bila punya kontrak (portal penghuni, bagian 8)
   ├─ Survei    : ajukan dan pantau survei (bagian 22)
   ├─ Chat      : hubungi pemilik (bagian 21)
   ├─ Riwayat   : semua kost yang pernah/sedang dihuni
   └─ "Daftar sebagai pemilik kos" ──▶ pengajuan verifikasi (bagian 3) ──▶ ACC Dev Admin
                                                                              │
        ┌─────────────────────────────────────────────────────────────────────┘
        ▼
   MODE PEMILIK  (konsol manajemen semua properti di workspace)
        │  mengundang
        ▼
   MODE STAF — nama properti  (Admin, Penjaga, Bendahara, … sesuai role buatan Owner)
```

### 19.2 Isi mode Pengguna

| Tab | Isi |
|---|---|
| **Jelajah** | Peta dan daftar kost terdekat dari GPS (atau cari area), filter harga/tipe/fasilitas/kamar kosong, halaman detail listing |
| **Kost Saya** | Muncul hanya jika punya kontrak aktif/booking: kartu kost saat ini, tagihan, laundry dan kuota, kontrak, pengumuman, lapor kerusakan |
| **Survei** | Pengajuan survei milik pengguna dan statusnya |
| **Chat** | Percakapan dengan properti |
| **Riwayat** | Semua kost yang pernah/sedang dihuni (aturan bagian 8.2) |
| **Notifikasi & Profil** | Pusat notifikasi, data diri, ganti email/password, privasi |

Pengguna yang belum pernah ngekos hanya melihat **Jelajah, Survei, Chat, Riwayat (kosong), dan tombol "Daftar sebagai pemilik kos"**.
Pengguna yang punya kontrak melihat **Kost Saya** di posisi pertama.

### 19.3 Pemilih mode

- Tersedia di profil dan di kepala beranda. Isi: **Pengguna** (selalu), **Pemilik — nama usaha** (jika ada), **Staf — nama properti** (satu entri per penugasan).
- Mode terakhir diingat; login langsung masuk ke sana. Berpindah mode tidak perlu logout.
- Tiap mode memuat menu dan data sesuai konteks; menu dihitung server (bagian 6.4).

### 19.4 Bagaimana tiap peran didapat

| Peran | Cara mendapat | Dibuat oleh |
|---|---|---|
| Pengguna | Daftar sendiri (email) | Diri sendiri |
| Penghuni | Punya kontrak di properti (lewat undangan, survei → kontrak, atau impor) | Owner/staf berizin |
| Owner | "Daftar sebagai pemilik kos" + verifikasi (bagian 3) | ACC Dev Admin |
| Staf (Admin, Penjaga, …) | Undangan dari Owner/Admin dengan role tertentu | Owner/Admin Properti |
| Dev Admin | Dibuat langsung oleh tim pengembang | Dev Admin |

Satu orang boleh sekaligus: Pengguna + Penghuni di kost A + Staf di kost B + Owner di usaha sendiri.
Admin dan Penjaga **tidak mendaftar sendiri**; mereka hanya punya mode Staf lewat undangan, dan tetap memiliki mode Pengguna biasa.

### 19.5 Alasan memilih model ini
- Menghindari tiga aplikasi/portal terpisah; satu aplikasi dengan menu yang berubah menurut konteks.
- Pencari kost, penghuni, dan mantan penghuni tetap satu identitas, sehingga riwayat dan penghubungan survei → kontrak otomatis.
- Memisahkan beban kerja berat (konsol Owner/Staf) dari pengalaman ringan Pengguna tanpa memecah akun.

---

## 20. Jelajah kost (listing publik, peta, pencarian terdekat)

### 20.1 Publikasi listing (opt-in oleh Owner)
- Properti **tidak publik secara default**. Owner (L1) mengaktifkan **Listing Publik** di Panel Manajemen (bagian 23).
- Isi listing: judul, deskripsi, foto, alamat (tingkat detail dipilih Owner, bagian 17.2 d), titik koordinat, rentang harga (dari kamar),
  tipe dan fasilitas, **jumlah kamar kosong** (dihitung otomatis dari status kamar), aturan kost, cara dihubungi (chat dan/atau tautan `wa.me`).
- Tombol **laporkan listing**; Dev Admin dapat menurunkan listing dan menangguhkan akun (bagian 25).

### 20.2 Pencarian dan peta
- Lokasi pengguna dari GPS (izin opsional); tanpa izin, pengguna mencari berdasarkan kota/area.
- **Radius dan batas hasil diatur Dev Admin** (`radius_default_km`, `radius_maks_km`, `batas_hasil`), bukan oleh pengguna melebihi batas.
- Filter: harga, tipe kamar, fasilitas, hanya yang punya kamar kosong. Urut: jarak, harga, terbaru.
- **Privasi:** koordinat pengguna hanya dipakai untuk query dan tidak disimpan, kecuali pengguna menyimpan "area favorit" secara sadar.
- Teknologi peta (konfigurasi `maps`): berbasis OpenStreetMap (gratis; patuhi kebijakan penggunaan tile atau pakai penyedia tile) atau Google Maps (berbayar di atas kuota gratis).
- Kueri spasial: **PostGIS** (PostgreSQL); simpan `lat`, `lng` dan kolom geografi dengan indeks spasial pada `properti_listing`.
- Batasi laju pencarian per pengguna/IP untuk mencegah *scraping*.

---

## 21. Chat: hubungi pemilik kos

### 21.1 Konsep
- Percakapan terikat pada **properti** (dan opsional kamar), antara **pengguna** dan **tim properti** (Owner + staf yang punya izin `chat.reply`).
  Bukan percakapan ke satu staf pribadi, sehingga tidak putus saat pergantian jaga.
- Dimulai dari halaman listing ("Hubungi pemilik") atau dari tab "Kost Saya" (penghuni ke pengelola).
- Isi: teks, foto opsional; status terkirim/dibaca; push notification saat pihak lain offline.
- Pengguna **tidak otomatis membuka nomor teleponnya**; tombol "bagikan nomor WhatsApp" bersifat pilihan. Tautan `wa.me` tetap jalur alternatif.

### 21.2 Aturan dan moderasi
- Batas pesan per menit/hari, panjang maksimum, ukuran foto; pemblokiran, pelaporan, dan Owner dapat menutup percakapan.
- Laporan masuk antrean moderasi Dev Admin (`dev_verifier`); retensi pesan dikonfigurasi (`retensi_pesan_hari`).
- Pesan milik workspace (untuk percakapan properti) sehingga ikut aturan *scoping*; percakapan dihapus/diarsipkan saat akun ditutup sesuai kebijakan privasi.

### 21.3 Teknis
- Real-time lewat WebSocket atau SSE di VPS; cadangan polling ringan; push FCM untuk offline.
- Tabel: `percakapan`, `percakapan_peserta`, `pesan` (bagian 28). Notifikasi chat memakai katalog event (bagian 9).
- Kompleksitas tinggi; dikerjakan di **Fase 8** setelah inti dan survei stabil. MVP: teks saja.

---

## 22. Pengajuan survei (otomatis, terhubung ke menu Survei)

### 22.1 Alur

```
Pengguna: Listing ─▶ "Ajukan survei" (kamar opsional, tanggal/jam usulan, pesan, setuju berbagi kontak)
        │  status: diajukan
        ▼
Owner/staf (izin survei.respond) ─ notifikasi ─▶  Terima │ Tolak (alasan) │ Usulkan jadwal lain
        │
        └─ TERIMA ─▶ otomatis dibuat record di menu Survei (status "survei", sumber=aplikasi,
                     akun_id & pengajuan_id terhubung) + notifikasi/pengingat ke pengguna
        ▼
Setelah survei, staf ubah status: waiting list │ jadi ambil │ batal │ tidak hadir
        │
        └─ JADI AMBIL ─▶ "Buat kontrak" (form terisi dari data survei) ─▶ penghuni dibuat/dihubungkan ke akun_id otomatis
                         (tanpa undangan aktivasi) ─▶ pengguna melihat "Kost Saya"
```

### 22.2 Aturan
- **Ketersediaan** diatur Owner per properti di modul Survei (bagian 23): jam survei, kuota per hari, hari libur; atau mode persetujuan bebas.
- **Data yang dibagikan** ke pengelola hanya yang disetujui pengguna saat mengajukan (nama dan kontak pilihan), bukan seluruh profil.
- **Status pengajuan:** `diajukan` → `diterima` | `ditolak` | `dijadwal_ulang` → `selesai` | `tidak_hadir` | `dibatalkan`.
- Pengguna dapat membatalkan/mengubah jadwal; batas pengajuan aktif per pengguna dikonfigurasi Dev Admin; pembatalan/tidak hadir berulang memberi peringatan.
- **Menu Survei lama tetap**: untuk catatan *walk-in* manual (sumber=`manual`); daftar menampilkan kedua sumber dengan penanda.
- Event notifikasi baru: `survei_diajukan`, `survei_diterima`, `survei_ditolak`, `survei_dijadwal_ulang`, `survei_pengingat`.

---

## 23. Modul dan Panel Manajemen per properti

### 23.1 Konsep Modul
Setiap fitur adalah **modul** terdaftar: kamar, penghuni, survei, kontrak, tagihan, laundry, cleaning, kerusakan, fasum, operasional, pengumuman,
chat, listing, laporan. Satu modul memiliki:
- `kunci`, `nama`, `paket_minimal` (untuk entitlement, bagian 26);
- **skema pengaturan** (JSON Schema: field, tipe, nilai bawaan, batas, label);
- daftar permission dan menu yang dibawanya.

### 23.2 Pengaturan per properti
Setiap properti memiliki: **modul aktif/nonaktif** dan **nilai pengaturan tiap modul**, misalnya:

| Modul | Contoh pengaturan yang bisa diubah Owner |
|---|---|
| Laundry | `mode_kuota` (`penghuni` \| `tidak_ada`), tarif per kg, minimum kg, kuota bulanan, toleransi, ambang "mendekati" (%), pembulatan, daftar item/layanan terpisah; semua berversi dengan tanggal berlaku |
| Tagihan | Tanggal jatuh tempo, hari reminder, template pesan WhatsApp, metode pembayaran tersedia |
| Cleaning | Frekuensi per bulan, bukti foto/video wajib atau tidak |
| Kontrak | Jangka waktu yang tersedia, deposit bawaan, aturan perpanjangan |
| Survei | Jam survei, kuota per hari, hari libur, persetujuan otomatis atau manual |
| Kerusakan | Kategori, status |
| Listing | Visibilitas, tingkat detail alamat, kontak yang tampil |

Form pengaturan **dirender otomatis dari skema** (web dan mobile), validasi di server berdasarkan skema yang sama. Menambah pengaturan baru
cukup menambah skema, tanpa membangun layar baru.

> Batas "mengubah fungsi menu": Owner mengubah **parameter dan perilaku yang disediakan modul**. Membuat logika bebas/skrip kustom
> di luar lingkup (risiko keamanan); bisa dipertimbangkan jauh ke depan.

### 23.3 Panel Manajemen Properti
Tiap gedung memiliki panel sendiri, diakses Owner dan Admin Properti yang diberi izin:

| Tab | Isi |
|---|---|
| Umum | Profil properti, foto, koordinat, status aktif, Listing Publik |
| Modul | Aktif/nonaktif modul dan pengaturannya (bagian 23.2) |
| Role & Akses | Nama role, matriks izin, kebijakan (bagian 6.3), menu aktif/nonaktif per role, pratinjau "lihat sebagai role ini" (bagian 7) |
| Pegawai | Daftar, undangan, role per orang, nonaktifkan |
| Template | Pesan WhatsApp (`{nama}`, `{kamar}`, `{gedung}`, `{rincian}`, `{total}`), isi notifikasi |
| Aturan | Kebijakan umum properti (jam akses, persetujuan aksi berisiko) |
| Audit | Riwayat aktivitas properti |

### 23.4 Delegasi dan pencegahan eskalasi hak
- Seperti aplikasi lama (admin per gedung boleh mengubah data menu gedungnya): izin `pengaturan.manage` dan `role.manage` **bercakupan properti** — Admin Properti hanya mengelola properti yang ditugaskan.
- **Anti-eskalasi:** seseorang hanya boleh memberikan izin yang ia sendiri miliki; tidak boleh mengubah/menghapus role Owner atau role setara/lebih tinggi; Owner terakhir tidak bisa dihapus.
- Batas "maksimal 1 admin per gedung" menjadi **pengaturan opsional**, bukan aturan keras.

### 23.5 Tentang "co-owner"
*Co-owner* = dua orang atau lebih berstatus pemilik dalam satu workspace (mis. suami-istri atau patungan), dengan hak sama. **Belum dibuat sekarang.**
Syarat desain: skema `keanggotaan` tidak mengunci "satu owner per workspace" dan pemeriksaan "Owner terakhir" memakai hitungan, sehingga fitur ini bisa ditambahkan nanti tanpa mengubah struktur.

---

## 24. Onboarding dan tutorial (Owner)

- **Setelah disetujui:** layar selamat datang → **tutorial sorot "Kelola gedung pertamamu"** menunjuk tombol **Tambah Gedung**.
- **Aturan tampil:** tutorial hanya muncul selama workspace belum punya properti. Setelah gedung pertama ada, gedung berikutnya dibuat tanpa tutorial.
- Lalu **checklist setup** (bagian 3.5): kamar, modul & pengaturan, role & akses, pegawai, penghuni, listing. Tiap langkah punya panduan ringan opsional, tombol **Lewati**, dan **Ulangi panduan** di menu Bantuan.
- **Implementasi:** definisi langkah berupa data (bukan kode keras), progres disimpan di `onboarding_progress` (workspace, kunci langkah, status, waktu selesai).
  Panduan dirender sama di web dan mobile.
- Pengguna biasa mendapat tur singkat sendiri (Jelajah, Survei, Chat) saat pertama kali masuk.

---

## 25. Konsol Dev Admin dan pengaturan platform

### 25.1 Fungsi
Antrean verifikasi (bagian 3.4), moderasi listing dan laporan chat, kelola workspace (tangguhkan/aktifkan), pengaturan platform (bagian 25.2),
kelola paket dan entitlement (bagian 26), template email, audit lintas platform, statistik agregat, impersonation terbatas waktu dengan persetujuan dan audit.
2FA (TOTP) **wajib**. Email, kode, dan notifikasi platform dikirim dari sistem lewat SMTP.

### 25.2 Pengaturan platform (tabel `pengaturan_platform`, berskema seperti modul)

| Kelompok | Contoh kunci |
|---|---|
| Verifikasi | `dokumen_verifikasi` (jenis, minimal, maksimal), `retensi_dokumen_hari`, `verifikasi_properti_tambahan` |
| Jelajah | `radius_default_km`, `radius_maks_km`, `batas_hasil`, `maps_provider` |
| Survei | `batas_pengajuan_aktif_per_pengguna` |
| Chat | `batas_pesan_per_menit`, `retensi_pesan_hari`, `ukuran_foto_maks` |
| Penghuni | `penghuni_verifikasi_metode[]` (bagian 5.3) |
| Paket | `plan_mode` (`free`/`paid`), `gratis_sampai` (tanggal), definisi paket, tombol aktif/nonaktif penagihan (bagian 26) |
| Operasional | `mode_pemeliharaan`, `rate_limit_*`, template email |

Perubahan pengaturan platform dicatat di audit dan berlaku tanpa deploy.

---

## 26. Paket, entitlement, dan strategi gratis vs berbayar

### 26.1 Tujuan
Awal rilis (GitHub) **semua gratis**. Paket berbayar disiapkan sehingga bisa **diaktifkan saat deploy** tanpa menulis ulang fitur.

### 26.2 Rekomendasi: satu basis kode + entitlement yang dikendalikan lewat GUI

Keputusan: tidak dipisah per branch. Semua fitur, termasuk pembayaran, ada di satu basis kode dan **dihidupkan atau dimatikan dari panel Dev Admin**.

- `plan_mode` adalah **pengaturan di database** (`pengaturan_platform`), diubah lewat GUI dengan dialog konfirmasi dan tercatat di audit log. Variabel lingkungan hanya mengisi nilai awal saat pertama kali dijalankan.
- `free`: semua entitlement terbuka (atau batas longgar yang kamu tentukan). `paid`: entitlement dibaca dari `paket` dan `langganan`.
- Satu fungsi pusat `entitlement.cek(workspace, kunci)` dipakai di server dan oleh menu dinamis (menyembunyikan modul di luar paket).
- Kode pembayaran/langganan berupa **modul terpisah** di balik interface `PaymentGateway`; modul dimuat/aktif hanya saat mode `paid` dan gateway sudah dikonfigurasi. Titik integrasi stabil (interface + event).
- Karena semuanya satu kode, perbaikan bug cukup dilakukan sekali dan tidak ada risiko dua cabang saling menyimpang.

### 26.3 Model entitlement
`paket` (batas properti, kamar, staf, modul termasuk, fitur) → `langganan` (workspace, paket, status, periode) → `entitlement` (hasil turunan). Batas dicek di server saat membuat properti/kamar/staf; pelanggaran menampilkan ajakan upgrade (hanya untuk Owner).

### 26.4 Gateway pembayaran (Paywuz)
Gateway ini dipakai hanya pada mode berbayar. Saya **tidak memiliki informasi terverifikasi tentang dokumentasi/API Paywuz**,
jadi integrasinya dibuat setelah dokumentasi resminya tersedia dan disembunyikan di balik interface:
`buatTagihan`, `cekStatus`, `terimaWebhook` (verifikasi tanda tangan, idempoten), `refund`. Jangan menyimpan data kartu; simpan hanya referensi transaksi.

### 26.5 Yang tidak sama: tagihan langganan SaaS vs sewa kos
Pembayaran **langganan** (Owner ke platform) berbeda dari **sewa kos** (penghuni ke Owner). Pada tahap awal, sewa tetap **dicatat manual** oleh pengelola.
Pembayaran sewa online (dana milik pihak ketiga) adalah fase lanjut dan butuh peninjauan hukum/regulasi.

### 26.6 Gratis sementara (promo) dan peralihan ke berbayar

Contoh kebutuhanmu: "gratiskan semua fitur selama sebulan, setelah itu cukup satu tombol."

| Pengaturan | Fungsi |
|---|---|
| `plan_mode` | `free` = semua gratis; `paid` = berlaku batas paket |
| `gratis_sampai` | Tanggal akhir periode gratis; otomatis kembali ke `paid` setelahnya (opsional) |
| `masa_tenggang_hari` | Waktu sebelum fitur dibatasi setelah periode gratis berakhir |
| `pengumuman_peralihan` | Pesan yang tampil ke Owner sebelum peralihan |
| Jejak | Semua perubahan tercatat di audit log |

Aturan keselamatan peralihan ke `paid`: tidak ada data yang dihapus; yang melebihi batas paket menjadi **hanya-baca** (bukan hilang), Owner mendapat pemberitahuan lebih dulu,
dan perubahan perlu konfirmasi dua langkah di panel Dev Admin (2FA aktif). Cara kerja ini diuji di staging sebelum dipakai di produksi.

---

## 27. Infrastruktur (VPS, penyimpanan, email, peta, database)

| Komponen | Rekomendasi |
|---|---|
| **VPS** | Pisahkan proses: web/API, *queue worker*, *scheduler*, (idealnya database di instance terpisah bila anggaran memungkinkan). HTTPS, firewall, pembaruan rutin, pemantauan, **cadangan harian ke luar VPS** dan uji pemulihan berkala |
| **Penyimpanan berkas** | Antarmuka `storage` S3-compatible: lokal di VPS hanya untuk dev; produksi di object storage/API (konfigurasi). **Bucket privat + URL bertanda tangan** untuk KTP, pas foto, bukti bayar; bucket/akses terpisah dan ketat untuk dokumen verifikasi; foto listing publik boleh melalui CDN. Unggahan mobile **langsung ke storage** lewat URL bertanda tangan agar hemat bandwidth VPS; validasi tipe dan ukuran |
| **Email** | SMTP melalui **layanan relay transaksional** (jangan kirim langsung dari IP VPS agar tidak masuk spam), pasang SPF/DKIM/DMARC, antrean + percobaan ulang, templat terkelola. Dipakai untuk verifikasi email, reset password, status verifikasi, dan kode |
| **WhatsApp** | Tautan `wa.me` (WhatsApp Web di web, buka aplikasi langsung di mobile); pesan terisi otomatis dari templat, **dikirim manual** oleh pengguna |
| **Database** | **PostgreSQL (final)**: Row-Level Security sebagai lapis pengaman isolasi workspace (selain *scoping* di aplikasi), PostGIS untuk kost terdekat, JSONB untuk pengaturan modul, dan antrean `river` tanpa Redis |
| **Peta** | Lihat bagian 20.2; konfigurasi `maps` |
| **Push** | FCM untuk Android; Web Push untuk web |
| **Real-time** | SSE/WebSocket di VPS untuk chat dan notifikasi |

### 27.1 Retensi berkas dan kapasitas VPS

**Spesifikasi saat ini:** 2 vCPU (1 core fisik, 2 thread), RAM 8 GB, ±75 GB disk. Angka "128-core" pada informasi CPU adalah prosesor induk server fisik;
yang tersedia untuk VPS hanya bagian kecil itu. Untuk tahap awal (satu sampai beberapa properti) ini mencukupi, dengan syarat:

- **Foto dan video tidak disimpan di disk VPS** (pakai object storage S3-compatible); disk VPS hanya untuk sistem, database, log, dan cadangan lokal sementara.
- **Build dan kompilasi dilakukan di CI**, bukan di VPS, supaya CPU kecil tidak terbebani.
- Satu `docker compose` (reverse proxy + API Go + worker river + PostgreSQL), dikonfigurasi agar mudah dipindahkan ke server lebih besar kelak
  (tanpa ketergantungan pada jalur file lokal; semua konfigurasi lewat variabel lingkungan).
- **Cadangan harian PostgreSQL ke luar VPS** dan uji pemulihan berkala. Tanpa ini, produksi tidak boleh dibuka untuk umum.
- Batasi sumber daya (memori kontainer, jumlah koneksi database) dan pasang pemantauan disk/RAM dengan peringatan.

**Retensi berkas (tabel `kebijakan_retensi`, bisa diubah Dev Admin; Owner boleh memperpendek untuk datanya sendiri):**

| Jenis berkas | Usulan masa simpan | Perilaku setelahnya |
|---|---|---|
| Dokumen verifikasi disetujui (KTP, pas foto, bukti kepemilikan) | 30 hari sejak disetujui | Berkas dihapus; simpan hash KTP, metadata, status, dan catatan peninjau |
| Dokumen verifikasi ditolak | 14 hari sejak keputusan | Dihapus (kecuali ada banding) |
| Draf pengajuan yang tidak dikirim | 30 hari | Dihapus bersama pengingat |
| Foto KTP/foto penghuni (data Owner) | Sampai kontrak selesai + N hari (dikonfigurasi Owner; usulan 90) | Dihapus atau diarsipkan ke penyimpanan dingin |
| Bukti pembayaran, foto cleaning/kerusakan | 12 bulan (usulan) | Dihapus atau diarsipkan; metadata tetap |
| Media chat | 90 hari (usulan) | Dihapus; teks mengikuti `retensi_pesan_hari` |
| Cadangan database | 7 harian + 4 mingguan (usulan) | Rotasi otomatis |

Pelaksanaan: **job pembersih terjadwal** (idempoten) menandai lalu menghapus berkas; hasilnya masuk audit log (jumlah berkas, ukuran). Pengguna dan Owner diberi pemberitahuan sebelum penghapusan
bila berkasnya bisa diunduh. Tinjau ketentuan retensi dan UU PDP dengan ahli hukum.

---

## 28. Model data tambahan

| Tabel | Kolom penting | Catatan |
|---|---|---|
| `properti_listing` | properti_id (PK), publik, judul, deskripsi, lat, lng, tingkat_alamat, kontak_mode, diperbarui | Indeks spasial; dihitung: kamar kosong |
| `percakapan` | id, properti_id, kamar_id?, dibuat_oleh_akun_id, status | |
| `percakapan_peserta` | percakapan_id, akun_id, peran (`pengguna`/`tim`), terakhir_baca | |
| `pesan` | id, percakapan_id, pengirim_akun_id, isi, media_id?, dikirim_pada | Retensi dikonfigurasi |
| `laporan_moderasi` | id, objek_tipe, objek_id, pelapor_akun_id, alasan, status | Listing/chat |
| `pengajuan_survei` | id, properti_id, kamar_id?, akun_id, jadwal_usulan, jadwal_final, pesan, status, survei_id?, kontak_dibagikan (JSON) | `survei_id` terisi saat diterima |
| `survei` (tambahan kolom) | sumber (`manual`/`aplikasi`), akun_id?, pengajuan_id? | Menu lama tetap |
| `modul` | kunci, nama, skema_pengaturan (JSON), paket_minimal | Registry |
| `modul_properti` | properti_id, modul_kunci, aktif, nilai (JSON) | Pengaturan per properti |
| `pengaturan_platform` | kunci, nilai (JSON), diubah_oleh | Dev Admin |
| `onboarding_progress` | workspace_id, kunci_langkah, status, selesai_pada | |
| `paket` / `langganan` / `entitlement` | lihat bagian 26.3 | Mode berbayar |
| `penghuni` (tambahan) | akun_id (nullable, terisi lewat undangan atau survei) | Penghubungan bagian 5.2 |
| `kontrak_penempatan` | id, kontrak_id, kamar_id, mulai (DATE), selesai (DATE, null = sekarang), harga_bulanan | Satu kontrak banyak penempatan (bagian 4.1); `kontrak.kamar_id` diturunkan dari penempatan terakhir |
| `laundry` (penegasan) | penghuni_id (kunci kuota), kamar_id (saat dicatat), tanggal (DATE) | Kuota = jumlah per `penghuni_id` per bulan kalender |
| `akun_identitas` (tambahan) | metode_verifikasi (`email_smtp`/`tautan_undangan`/`belum`) | Bagian 5.2 |
| `verifikasi` (dokumen) | jenis dikonfigurasi; hash KTP unik per workspace | Bagian 3.3 |

---

## 29. Endpoint dan event tambahan

| Kelompok | Contoh endpoint |
|---|---|
| Mode & konteks | `GET /v1/me/mode`, `POST /v1/me/mode/pilih`, `GET /v1/me/menu` |
| Jelajah | `GET /v1/jelajah/properti?lat=&lng=&radius=&filter…`, `GET /v1/jelajah/properti/{slug}` |
| Listing (Owner) | `PUT /v1/properti/{id}/listing`, `POST …/listing/publikasi`, `POST /v1/listing/{id}/laporkan` |
| Survei | `POST /v1/survei/pengajuan`, `GET /v1/survei/pengajuan`, `POST …/{id}/terima|tolak|jadwal-ulang|batal`, `POST /v1/survei/{id}/buat-kontrak` |
| Chat | `GET/POST /v1/percakapan`, `GET/POST /v1/percakapan/{id}/pesan`, stream real-time, `POST …/blokir`, `POST …/laporkan` |
| Modul | `GET /v1/properti/{id}/modul`, `PUT /v1/properti/{id}/modul/{kunci}` (aktif + nilai berskema) |
| Onboarding | `GET /v1/onboarding`, `POST /v1/onboarding/{langkah}/selesai` |
| Dev Admin | `GET/PUT /v1/dev/pengaturan`, `GET /v1/dev/listing`, `POST /v1/dev/listing/{id}/turunkan`, `GET /v1/dev/moderasi` |
| Paket (mode paid) | `GET /v1/paket`, `POST /v1/langganan`, `POST /v1/webhook/pembayaran` |
| Pindah kamar | `POST /v1/kontrak/{id}/pindah-kamar` (tanggal, kamar_id, harga opsional), `GET /v1/kontrak/{id}/penempatan`, `POST …/pindah-kamar/{pid}/batal` |

Event notifikasi baru (tambahan bagian 9.1): `pindah_kamar`, `survei_diajukan`, `survei_diterima`, `survei_ditolak`, `survei_dijadwal_ulang`, `survei_pengingat`,
`chat_pesan_baru`, `listing_diturunkan`, `verifikasi_perlu_revisi`, `batas_paket_hampir`.

---

## 30. Verifikasi nomor via WhatsApp (fitur lanjutan, branch terpisah)

### 30.1 Status
Rilis utama memakai **verifikasi email saja** (bagian 5.2). Verifikasi nomor lewat WhatsApp dikerjakan di **branch terpisah** setelah inti selesai dan teruji (setelah Fase 5),
dan diaktifkan lewat konfigurasi (`penghuni_verifikasi_metode`, `kanal_wa`) di panel Dev Admin.

### 30.2 Arsitektur: kanal yang bisa ditukar
Antarmuka `KanalPesan` (`kirimTeks`, `cekStatus`) dengan beberapa implementasi:

| Implementasi | Sifat |
|---|---|
| `WaMeLink` | Tautan `wa.me`, pesan dikirim manual oleh pengguna. **Default, gratis, tanpa risiko blokir** |
| `WaGateway` (sidecar HTTP) | Memakai layanan lokal yang terhubung ke WhatsApp lewat perangkat tertaut, misalnya **GOWA** (Go, berbasis *whatsmeow*, REST, berlisensi MIT) atau pustaka **Baileys** (TypeScript). Tidak resmi |
| `WaCloudApi` | WhatsApp Business Platform resmi dari Meta. Berbayar, perlu akun bisnis dan persetujuan templat |

Sidecar berjalan **terpisah** dari aplikasi utama, dengan antrean pengiriman (batas laju, jeda acak, idempotensi) dan *circuit breaker*:
bila sidecar mati atau nomor diblokir, sistem otomatis kembali ke email dan tautan `wa.me`.

### 30.3 Risiko yang perlu diterima dengan sadar (hasil pengecekan)
- Pustaka seperti Baileys dan whatsmeow/GOWA **merekayasa protokol WhatsApp Web**. Penggunaannya **melanggar ketentuan layanan WhatsApp**, dan nomor yang terhubung dapat
  **diblokir permanen tanpa peringatan**. Penelusuran sumber teknis memperlihatkan konsensus yang sama.
- **Jeda acak membantu menurunkan risiko dari sisi perilaku, tetapi tidak membuat nomor kebal.** Pendeteksian juga bisa terjadi di tingkat protokol, jadi tidak ada jaminan
  bahwa suatu pustaka "aman dari banned", sekalipun open source dan banyak dipakai.
- **Rantai pasok:** terdapat beberapa fork Baileys di npm yang terbukti berisi kode berbahaya (memaksa akun WhatsApp mengikuti kanal pilihan penulisnya).
  Pakai hanya paket resmi, kunci versi, dan periksa dependensi. GOWA mempunyai citra Docker dan rilis biner resmi; verifikasi sumbernya.
- Meta dapat mengubah pendeteksian kapan saja; ketersediaan jangka panjang tidak terjamin.

### 30.4 Pagar pengaman bila tetap dipakai
Nomor **khusus** (bukan nomor pribadi atau nomor utama usaha); kirim hanya ke penerima yang memang meminta kode; volume rendah dan jeda acak; tanpa pesan massal/promosi;
pesan pendek berisi kode; pantau tingkat gagal; sesi sidecar disimpan terenkripsi; **jangan jadikan satu-satunya jalur** (selalu ada email dan tautan); catat penggunaan WhatsApp di kebijakan privasi.

### 30.5 Alternatif resmi
Bila kelak volume dan pendapatan sudah ada, jalur yang disarankan untuk produksi adalah **WhatsApp Business Platform (Cloud API)**. Karena kanal berupa antarmuka, peralihan hanya mengganti implementasi.

### 30.6 Syarat sebelum dikerjakan
Fase 0 sampai 5 selesai dan stabil, kebijakan privasi tersedia, dan **keputusan penerimaan risiko dicatat secara tertulis** oleh pemilik produk.

---

## 31. Identitas produk (nama dan motto)

> **Peringatan (versi 3):** nama "Singgahin" sangat mirip dengan "Singgahsini", merek kos kelolaan Mamikos. Jangan mengunci nama sebelum pemeriksaan merek; lihat `SAAS-KEPUTUSAN-V3.md` bagian 6. Nama merek disimpan sebagai konfigurasi.


### 31.1 Tujuan produk (dasar penamaan)
Banyak aplikasi kos hanya membantu **mencari dan menyewa** kamar. Pengelolaan internal tiap properti umumnya masih **catatan manual**.
Produk ini menyediakan **aplikasi pengelolaan untuk setiap kos**, sambil tetap membuka jalur pencarian dan survei. Posisi: *manajemen dulu, etalase kemudian.*

### 31.2 Kandidat nama

| Nama | Kelebihan | Kekurangan |
|---|---|---|
| **KosBeres** (rekomendasi) | Singkat, berbahasa Indonesia, "beres" = rapi dan selesai: langsung menyampaikan manfaat pengelolaan; mudah diucapkan dan diingat | Perlu dicek ketersediaannya; terdengar kasual |
| **Your Indekos** (usulanmu) | Menekankan "kos milikmu punya aplikasi sendiri"; jelas | Campuran Inggris–Indonesia, "Indekos" formal dan panjang, kata "Your" generik sehingga sulit dicari/dilindungi |
| **Kosta** | Pendek dan modern | Maknanya tidak jelas; mudah tertukar dengan nama lain |

Pencarian web yang dilakukan tidak menemukan aplikasi komersial dengan nama "Your Indekos" atau "KosBeres" (hasilnya karya ilmiah), tetapi itu **bukan pemeriksaan merek maupun ketersediaan di Play Store**.

### 31.3 Pemeriksaan sebelum nama dikunci
Cek ketersediaan nama di Play Store dan App Store, domain (`.id`, `.com`), akun media sosial, dan pencarian merek di basis data DJKI; hindari nama yang mirip pemain besar di bidang pencarian kos.

### 31.4 Motto untuk layar sambutan (splash)
Pilihan (maksimal ±6 kata, mudah dibaca di layar sambutan):

| Motto | Pesan |
|---|---|
| **"Satu aplikasi untuk setiap kos."** (rekomendasi) | Menegaskan tujuan: tiap kos punya aplikasinya sendiri |
| "Kelola kos tanpa catatan manual." | Menjawab masalah utama pemilik |
| "Kos tertata, urusan beres." | Pas dengan nama KosBeres |
| "Kosmu, aplikasinya milikmu." | Nada personal, cocok untuk Your Indekos |

### 31.5 Spesifikasi splash
Logo + nama + motto di tengah, durasi singkat (±1,5–2 detik) dan tidak menahan proses pemuatan; mode terang/gelap; teks motto kontras tinggi.
Splash dan nama aplikasi disimpan sebagai **konfigurasi merek** (nama, motto, warna, logo) agar mudah diganti tanpa mengubah logika, termasuk bila kelak dijual dengan merek kos masing-masing (*white-label*).

