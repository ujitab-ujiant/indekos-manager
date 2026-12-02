# Keputusan Arsitektur dan Produk (Versi 3)

Dokumen ini mencatat keputusan terbaru: stack Go + React + Kotlin, fokus pada manajemen kos lebih dulu, hasil tinjauan atas catatan "Singgahin", dan urutan fase.
Bila bertentangan dengan `indekos-saas-spesifikasi.md`, **dokumen ini dan `SAAS-DOMAIN-MANAJEMEN.md` yang berlaku**.

---

## 1. Peta dokumen dan mana yang berlaku

| Dokumen | Isi | Status |
|---|---|---|
| `SAAS-DOMAIN-MANAJEMEN.md` | Inti manajemen kos: okupansi, kontrak, tagihan, pembayaran, ledger, deposit, laporan, uji penerimaan | **Utama** untuk domain inti |
| `skema_inti.sql` + `uji_skema.py` | Skema PostgreSQL inti dan 49 uji (lulus) | **Utama** untuk skema inti |
| `SAAS-PAKET-DAN-FITUR.md` | Model gratis dan berbayar, batas paket, entitlement, pengaturan jatuh tempo oleh Owner | **Utama** untuk paket (menggantikan bagian 26 spesifikasi) |
| `SAAS-KEPUTUSAN-V3.md` (ini) | Stack, arsitektur, keputusan produk, fase | **Utama** untuk keputusan |
| `indekos-saas-spesifikasi.md` | Identitas, onboarding Owner, RBAC kustom, modul, jelajah/chat/survei, paket, infrastruktur | Berlaku untuk topik yang **tidak** dibahas dua dokumen di atas |
| `indekos-manager-analisis.md` | Fakta aplikasi Android lama | Referensi migrasi |
| `AGENTS-SAAS.md`, `LANGKAH-MULAI-SAAS.md`, `PROMPT-SAAS-BACKEND.md`, `PROMPT-SAAS-WEB.md` | Panduan kerja dengan agent | Dipakai langsung |
| `PROMPT-FASE-0.md`, `PROMPT-FASE-1.md` | Prompt lama (chi, Vue) | **Digantikan** oleh `PROMPT-SAAS-BACKEND.md` dan `PROMPT-SAAS-WEB.md` |
| `RANCANGAN-LAUNDRY-WEB.md` dan file Laravel laundry | Aplikasi laundry internal terpisah | Proyek lain; tidak dipakai di SaaS ini |

---

## 2. Stack final

| Lapisan | Pilihan | Catatan |
|---|---|---|
| **Backend** | **Go native**: `net/http` + `ServeMux` (routing berpola method dan path sejak Go 1.22), tanpa framework web | Satu biner untuk API; dipakai web dan Android |
| Akses data | `pgx` v5 + `sqlc` (kueri SQL ditulis sendiri, kode Go dibangkitkan) | Tanpa ORM |
| Migrasi | `goose` | Fungsi PL/pgSQL memakai `-- +goose StatementBegin/End` |
| Antrean dan terjadwal | `river` (antrean di PostgreSQL) | Job dimasukkan dalam transaksi yang sama dengan datanya; tanpa Redis |
| Kontrak API | **OpenAPI spec-first** + `oapi-codegen` (server `net/http`) | Sumber kebenaran untuk web dan Android |
| Log, konfigurasi | `log/slog`, variabel lingkungan | Pustaka standar |
| Keamanan | `argon2id` (`x/crypto`), TOTP, token akses singkat + refresh berputar | Bagian 3 |
| **Database** | **PostgreSQL 16** | RLS, exclusion constraint, `river` |
| **Web** | **React + Vite + TypeScript**, dijalankan di peramban, **tanpa Node.js di produksi** | Klien API dibangkitkan dari OpenAPI (`openapi-typescript` + `openapi-fetch`) |
| Web: pustaka | React Router, TanStack Query, react-hook-form + zod, Tailwind CSS | Tambahan pustaka UI hanya dengan persetujuan; utamakan HTML/CSS bawaan peramban (bagian 5 `AGENTS-SAAS.md`) |
| **Mobile** | **Kotlin native** (Jetpack Compose) nanti, memakai API yang sama | Klien dibangkitkan dari OpenAPI |
| Penyimpanan berkas | Antarmuka S3-compatible, URL bertanda tangan | Lokal hanya untuk dev |
| Email | SMTP via relay transaksional | Mailpit untuk dev |

### 2.1 Struktur repositori (monorepo)

```
repo/
  backend/
    cmd/api/            titik masuk API
    cmd/worker/         worker river (bisa digabung di api pada tahap awal)
    cmd/admin/          perintah CLI (mis. buat Dev Admin pertama)
    internal/
      domain/           per fitur: kamar/ okupansi/ kontrak/ tagihan/ pembayaran/ ledger/ deposit/ laporan/ ...
                        tiap paket: model.go (tipe), rules.go (aturan murni, tanpa DB/HTTP), service.go (transaksi + orkestrasi)
      store/            kode hasil sqlc + helper transaksi (set app.workspace_id)
      httpx/            handler tipis, routing, middleware, kode hasil oapi-codegen
      config/ auth/ tenant/ audit/ storage/ mail/ jobs/
    migrations/         goose
    queries/            *.sql untuk sqlc
    openapi/openapi.yaml
    sqlc.yaml
  web/                  React + Vite
  docs/                 dokumen rancangan
  deploy/               Caddyfile, docker-compose.yml, unit systemd
  AGENTS.md
```

### 2.2 Menyajikan web di produksi (tanpa Node.js)
`vite build` menghasilkan berkas statis di `web/dist`. Dua cara menyajikannya; **dipilih: Go menyajikan semuanya** lewat `embed`:

| Opsi | Kelebihan | Kekurangan |
|---|---|---|
| **A. Go menyajikan API + berkas web** (`embed.FS`, fallback `index.html` untuk rute SPA) dengan Caddy hanya untuk HTTPS (dipilih) | Satu biner, satu versi untuk API dan web, rollback sederhana, cocok VPS kecil | API dan web dirilis bersamaan |
| B. Caddy menyajikan `web/dist`, meneruskan `/api/*` ke Go | Web bisa dirilis terpisah; cache statis kuat | Dua komponen yang harus selaras |

Header cache: berkas ber-hash (`/assets/*`) `immutable` setahun; `index.html` tanpa cache.

### 2.3 Halaman publik dan SEO (penting untuk jelajah kos)
SPA murni **tidak** menghasilkan pratinjau tautan (judul, foto) saat dibagikan di WhatsApp dan tidak ramah mesin pencari, karena pratinjau membaca HTML tanpa menjalankan JavaScript.
Karena itu halaman publik (`/kos/{slug}`, daftar kota, beranda pemasaran) dibuat oleh **Go lewat `html/template`**: HTML berisi judul, deskripsi, Open Graph, JSON-LD, dan data awal; setelah dimuat, SPA mengambil alih. Konsol pengelola (di balik login) tetap SPA murni. Peta jalan: dikerjakan pada fase marketplace.

---

## 3. Autentikasi untuk web dan mobile

| Aspek | Web (React) | Mobile (Kotlin) |
|---|---|---|
| Token akses | Umur pendek (±15 menit), disimpan **di memori** (variabel), bukan `localStorage` | Disimpan terenkripsi (Android Keystore) |
| Refresh token | **Cookie `HttpOnly; Secure; SameSite=Strict`** dengan `Path=/api/v1/auth`; berputar dan dapat dicabut | Disimpan terenkripsi; dikirim di badan permintaan |
| Header | `Authorization: Bearer <akses>` | Sama |
| CSRF | `SameSite=Strict` + wajib header khusus (`X-Requested-With`) pada `/auth/refresh` dan `/auth/logout`; satu origin sehingga tidak perlu CORS | Tidak berlaku |
| 2FA | TOTP wajib untuk Dev Admin dan Owner | Sama |

---

## 4. Sinkronus dan asinkron: hibrida

- **Sinkronus (transaksional):** semua yang menjaga kebenaran data: booking/hold, aktivasi kontrak, pindah kamar, pembayaran dan alokasi, ledger.
- **Asinkron (`river`):** notifikasi/email/push, pembuatan PDF, pembersihan retensi, impor besar, kedaluwarsa hold, pengingat.
- **Transactional enqueue:** job dimasukkan dalam transaksi yang sama (`InsertTx`), sehingga tidak ada job yatim atau data tanpa job.
- Rincian jadwal dan kunci idempoten: `SAAS-DOMAIN-MANAJEMEN.md` bagian 12.

---

## 5. Tinjauan catatan "Singgahin Kos"

| # | Isi catatan | Keputusan | Alasan |
|---|---|---|---|
| 1 | Nama Singgahin dan slogan | **Tunda, ada risiko** | Bagian 6 |
| 2 | Posisi pasar: peta yang terhubung ke sistem manajemen pemilik | **Diterima sebagai nilai jual**, tetapi **manajemen dibangun lebih dulu** | Marketplace baru berguna bila ada kos terdaftar yang datanya terbarui; manajemen sudah punya pengguna nyata (kos sendiri) |
| 3 | Tamu bebas menelusuri, login hanya saat aksi | **Diterima** | Halaman publik dirender Go untuk SEO (bagian 2.3) |
| 4 | Satu akun banyak peran lewat relasi, bukan satu kolom | **Diterima** (sudah sesuai: keanggotaan workspace, penugasan properti, kontrak) | Pemilik = anggota Owner dengan ≥1 properti; penghuni = akun yang terhubung ke kontrak aktif |
| 5 | Properti → Kamar → Hunian; satu kamar satu hunian aktif | **Diterima dan sudah diimplementasikan** | Exclusion constraint `kamar_okupansi` (diuji) |
| 6 | Booking butuh konfirmasi pemilik; kamar ditahan sementara (±24 jam) | **Diterima** | Tabel `booking` + hold di `kamar_okupansi`; dua pemesan serentak ditolak database |
| 7 | Sinkronus untuk kunci kamar; asinkron untuk notifikasi, pengumuman, pembaruan peta/laporan | **Diterima** | Bagian 4 |
| 8 | Kos belum terdaftar dari Google Maps, lencana berbeda, klaim via OTP, tombol "Undang pemilik" | **Ditunda** (bukan MVP) | Bagian 7: aturan penyimpanan konten Google, biaya, akurasi, dan klaim butuh OTP berbayar (kita memilih email saja) |
| 9 | Aturan Google Maps Platform | **Diverifikasi sebagian** | Bagian 7 |
| 10 | Langkah berikut: cocokkan tabel dengan alur Properti → Kamar → Hunian; status klaim dan `place_id` | **Sebagian selesai** | Skema sudah sesuai; kolom `place_id` dan status klaim ditambahkan saat fase marketplace |

---

## 6. Nama produk: peringatan

Pencarian web menemukan **"Singgahsini"**, merek kos kelolaan di bawah **Mamikos**, pesaing terbesar di bidang yang sama. **"Singgahin"** hanya berbeda dua huruf dan bermakna hampir sama. Risiko: pengguna tertukar, keberatan merek, dan sulit dicari.

Saran:
1. **Jangan mengunci nama "Singgahin"** sebelum pemeriksaan merek (PDKI) dan konsultasi singkat dengan ahli hukum/konsultan HKI.
2. Pakai **nama teknis netral** untuk repositori, modul Go, dan database: `indekos` (nama proyek saat ini). Nama merek disimpan sebagai **konfigurasi** (nama, slogan, logo, warna) sehingga bisa diganti tanpa mengubah kode.
3. Kandidat lain untuk dicek: **KosBeres** (usulan sebelumnya; pencarian web tidak menemukan aplikasi dengan nama itu, bukan pemeriksaan merek), serta nama baru dengan kata yang tidak mirip pemain besar. Slogan dari catatan ("Singgah dulu, betah kemudian.") bergantung pada kata "singgah", jadi ikut ditunda.
4. Daftar periksa: Play Store dan App Store, domain `.id` dan `.com`, akun sosial, PDKI, dan pengucapan yang tidak mirip pesaing.

---

## 7. Google Maps Platform dan kos belum terdaftar

**Yang saya verifikasi dari Service Specific Terms yang terbaca:**
- Penyimpanan jangka panjang yang eksplisit diizinkan: **ID dari Google (`place_id`)** untuk API yang disebut ketentuan.
- Beberapa API membatasi *caching* koordinat (contoh pada tabel ketentuan: 30 hari untuk lintang/bujur pada API tertentu) dan beberapa **tidak boleh dipakai dengan peta selain Google**.
- Konten Google harus diberi atribusi dan jelas dibedakan dari data pihak lain.

**Belum saya verifikasi:** bagian khusus **Places API** (konten apa yang boleh disimpan dan ditampilkan di peta non-Google) dan **harga terbaru**. Catatan Singgahin menyebut hanya `place_id` yang aman disimpan; anggap itu hipotesis kerja sampai dibaca langsung pada versi ketentuan terbaru untuk wilayah Indonesia.

**Dampak keputusan:**
1. **Penyedia peta harus dipilih sebelum fase marketplace.** Menggabungkan konten Google (Places) dengan peta non-Google (mis. OpenStreetMap/MapLibre) berisiko melanggar ketentuan. Dua jalur: (a) **Google Maps** untuk seluruh peta jelajah (biaya per pemakaian), atau (b) **MapLibre/OSM** hanya untuk kos terdaftar (data milik pemilik, tanpa konten Google).
2. **Kos belum terdaftar dari Google Maps ditunda.** Syarat sebelum dikerjakan: pembacaan ketentuan Places terbaru, keputusan penyedia peta (jalur a), anggaran biaya API, dan mekanisme klaim. Klaim lewat OTP ke nomor yang tertera membutuhkan saluran OTP berbayar atau tidak resmi, bertentangan dengan keputusan "email saja"; alternatif: klaim lewat dokumen kepemilikan dan peninjauan Dev Admin (alur Owner yang sudah ada).
3. Cara mengatasi masalah ayam-telur tanpa Google: tautan **"Undang pemilik"** (`wa.me`) dan kos terdaftar pertama berasal dari pengguna manajemen sendiri; pencari dapat **"Sarankan kos"** (nama, alamat, foto buatan sendiri) tanpa menyalin data Google.
4. Skema: kolom `place_id`, status klaim, dan sumber listing ditambahkan hanya saat fase ini dikerjakan.

---

## 8. Urutan fase (manajemen dulu)

| Fase | Isi | Dokumen |
|---|---|---|
| **0 Fondasi** | Repo, konfigurasi, database dan migrasi, middleware, kerangka OpenAPI, konteks workspace + RLS, audit, river, kerangka web (Vite) | `PROMPT-SAAS-BACKEND.md` B0, `PROMPT-SAAS-WEB.md` W0 |
| **1 Identitas & onboarding** | Akun, login, 2FA, email, undangan, pendaftaran Owner + verifikasi, konsol Dev Admin | B1, W1, W7 |
| **2 Properti, kamar, RBAC** | Properti, kamar, rekening dan kategori awal, role dan izin, menu dinamis | B2, W2 |
| **3 Penghuni, okupansi, kontrak** | Domain bagian A–B | B3, W3 |
| **4 Tagihan, pembayaran, ledger, deposit** | Domain bagian C–E | B4, B5, W4, W6 |
| **5 Laporan, dokumen, migrasi** | Domain bagian F–G; **mulai dipakai untuk kos sendiri** | B6, B7, W5 |
| **6 Portal penghuni** | Kost saya, tagihan, pengumuman | (dokumen berikutnya) |
| **7 Android (Kotlin)** | Klien dari OpenAPI | (dokumen berikutnya) |
| **8 Marketplace** | Jelajah, peta, survei, booking publik, chat, halaman publik SEO | (dokumen berikutnya) |
| **9 Paket berbayar** | Entitlement, langganan, gateway | (dokumen berikutnya) |

---

## 9. Keputusan terbuka

| # | Pertanyaan | Default |
|---|---|---|
| 1 | Nama produk final | Nama teknis `indekos`; merek ditunda (bagian 6) |
| 2 | Opsi penyajian web (A atau B) | A (Go menyajikan semuanya) |
| 3 | Penyedia peta untuk marketplace | Diputuskan sebelum fase 8 (bagian 7) |
| 4 | Pustaka UI React (headless) selain HTML bawaan | Tanya agent di rencana; bawaan tanpa pustaka |
| 5 | Pustaka PDF server | Diputuskan di fase dokumen |
| 6 | Pilihan pada `SAAS-DOMAIN-MANAJEMEN.md` bagian 20 | Default tertulis |

---

## 10. Perubahan terhadap dokumen lama (daftar periksa)

- Web: **Vue → React + Vite**. Router HTTP: **chi → `net/http` native**. Antrean: `river`. Database: PostgreSQL saja.
- Mobile: **Kotlin native**, bukan Flutter, bukan PWA.
- Model okupansi, kontrak, tagihan, pembayaran, dan ledger pada spesifikasi SaaS (bagian 4, 10, 28) **digantikan** oleh `SAAS-DOMAIN-MANAJEMEN.md` dan `skema_inti.sql`.
- Nama produk: bagian 31 spesifikasi digantikan oleh bagian 6 di sini.
- Prompt lama `PROMPT-FASE-0.md` dan `PROMPT-FASE-1.md` tidak lagi dipakai.
