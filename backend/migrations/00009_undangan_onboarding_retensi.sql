-- +goose Up
-- Undangan staf/penghuni (ber-RLS), onboarding pendaftaran Owner,
-- kebijakan retensi berkas, dan seed pengaturan_platform untuk Fase B1.

create table undangan (
  id             uuid primary key default gen_random_uuid(),
  workspace_id   uuid not null references workspace(id),
  jenis          text not null check (jenis in ('staf','penghuni')),
  tujuan_nama    text not null,
  tujuan_email   citext,
  tujuan_telepon text,
  peran_label    text not null default '',
  token_hash     text not null unique,
  dibuat_oleh    uuid not null references akun(id),
  diterima_oleh  uuid references akun(id),
  kedaluwarsa_at timestamptz not null,
  diterima_at    timestamptz,
  dicabut_at     timestamptz,
  created_at     timestamptz not null default now(),
  unique (workspace_id, id)
);
create index undangan_ws_idx on undangan (workspace_id, created_at desc);

alter table undangan enable row level security;
create policy isolasi_workspace on undangan
  using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid)
  with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);

create table pengajuan_owner (
  id                    uuid primary key default gen_random_uuid(),
  akun_id               uuid not null references akun(id),
  workspace_id          uuid references workspace(id),
  status                text not null default 'draf'
                        check (status in ('draf','menunggu_review','sedang_ditinjau','disetujui','ditolak','perlu_revisi')),
  nama_ktp              text not null default '',
  jenis_pemilik         text not null default 'perorangan'
                        check (jenis_pemilik in ('perorangan','badan_usaha')),
  alamat_domisili       text not null default '',
  nomor_wa              text not null default '',
  ktp_terenkripsi       bytea,
  ktp_hmac              text,
  nama_properti         text not null default '',
  alamat_properti       text not null default '',
  perkiraan_kamar       int not null default 0 check (perkiraan_kamar >= 0),
  kontak_properti       text not null default '',
  checklist             jsonb not null default '{}',
  item_revisi           jsonb not null default '[]',
  alasan_keputusan      text not null default '',
  catatan_internal      text not null default '',
  ditinjau_oleh         uuid references akun(id),
  dikirim_at            timestamptz,
  diputuskan_at         timestamptz,
  berkas_dibersihkan_at timestamptz,
  created_at            timestamptz not null default now(),
  updated_at            timestamptz not null default now()
);
create index pengajuan_owner_akun_idx on pengajuan_owner (akun_id, created_at desc);
create index pengajuan_owner_status_idx on pengajuan_owner (status, dikirim_at);
create index pengajuan_owner_wa_idx on pengajuan_owner (nomor_wa) where nomor_wa <> '';
-- Satu nomor KTP hanya boleh dipakai oleh satu pengajuan aktif / workspace disetujui.
create unique index pengajuan_owner_ktp_hmac_unik on pengajuan_owner (ktp_hmac)
  where ktp_hmac is not null and status in ('menunggu_review','sedang_ditinjau','disetujui');

create table pengajuan_dokumen (
  id           uuid primary key default gen_random_uuid(),
  pengajuan_id uuid not null references pengajuan_owner(id) on delete cascade,
  jenis        text not null check (jenis in ('pas_foto','ktp','foto_depan','bukti_kepemilikan')),
  path         text not null,
  mime         text not null,
  ukuran       bigint not null check (ukuran > 0),
  sha256       text not null,
  dihapus_at   timestamptz,
  created_at   timestamptz not null default now()
);
create index pengajuan_dokumen_pengajuan_idx on pengajuan_dokumen (pengajuan_id, jenis);

create table kebijakan_retensi (
  jenis            text primary key,
  masa_simpan_hari int not null check (masa_simpan_hari > 0),
  keterangan       text not null default '',
  aktif            boolean not null default true,
  updated_at       timestamptz not null default now()
);

insert into kebijakan_retensi (jenis, masa_simpan_hari, keterangan) values
  ('verifikasi_disetujui', 30, 'Dokumen KTP, pas foto, dan kepemilikan setelah pengajuan disetujui'),
  ('verifikasi_ditolak',   14, 'Dokumen verifikasi setelah pengajuan ditolak'),
  ('draf_pengajuan',       30, 'Draf pengajuan Owner yang tidak dikirimkan')
on conflict (jenis) do nothing;

insert into pengaturan_platform (kunci, nilai) values
  (
    'dokumen_verifikasi',
    '{"wajib":["pas_foto","ktp","foto_depan"],"bukti_kepemilikan_min":1,"bukti_kepemilikan_maks":5,"ukuran_maks_bytes":5242880,"mime_diizinkan":["image/jpeg","image/png","application/pdf"],"verifikasi_properti_tambahan":"tidak"}'::jsonb
  ),
  (
    'branding',
    '{"nama":"","slogan":"Manajemen kos terpadu dari kamar hingga laporan kas","logo_url":""}'::jsonb
  ),
  (
    'halaman_awal',
    '{"judul":"Kelola operasional kos lebih tertib","subjudul":"Pantau kamar, kontrak, tagihan, pembayaran cepat, dan laporan kas dalam satu workspace.","daftar_keunggulan":["Status kamar dan okupansi dihitung otomatis","Catat pembayaran dalam beberapa ketukan","Laporan kas append-only dan deposit terpantau"],"tampil_tombol_daftar_pemilik":true,"tampil_tombol_aktivasi_penghuni":true}'::jsonb
  )
on conflict (kunci) do nothing;

grant select, insert, update, delete on undangan, pengajuan_owner, pengajuan_dokumen to indekos_app;
grant select on kebijakan_retensi to indekos_app;

-- +goose Down
revoke select on kebijakan_retensi from indekos_app;
revoke all on pengajuan_dokumen, pengajuan_owner, undangan from indekos_app;

delete from pengaturan_platform where kunci in ('dokumen_verifikasi','branding','halaman_awal');
drop table if exists kebijakan_retensi;
drop table if exists pengajuan_dokumen;
drop table if exists pengajuan_owner;
drop policy if exists isolasi_workspace on undangan;
alter table if exists undangan disable row level security;
drop table if exists undangan;
