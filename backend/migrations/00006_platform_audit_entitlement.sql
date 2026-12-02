-- +goose Up
-- Kerangka entitlement dan platform: docs/SAAS-PAKET-DAN-FITUR.md bagian 4.

create table pengaturan_platform (
  kunci        text primary key,
  nilai        jsonb not null,
  diubah_oleh  uuid references akun(id),
  updated_at   timestamptz not null default now()
);
-- plan_mode bawaan: gratis_penuh (semua fitur terbuka). Nilai lain: berbayar.
insert into pengaturan_platform (kunci, nilai) values
  ('plan_mode', '"gratis_penuh"'::jsonb),
  ('gratis_sampai', 'null'::jsonb);

create table paket (
  kunci text primary key,
  nama  text not null,
  aktif boolean not null default true
);

-- batas jsonb: mis. {"properti": 2, "kamar": 30, "pengguna": 1}; {} = tanpa batas.
create table paket_fitur (
  paket_kunci text not null references paket(kunci),
  fitur_kunci text not null,
  batas       jsonb not null default '{}',
  primary key (paket_kunci, fitur_kunci)
);

insert into paket (kunci, nama) values ('gratis', 'Gratis'), ('berbayar', 'Berbayar');
insert into paket_fitur (paket_kunci, fitur_kunci, batas) values
  ('gratis',   'properti_kamar',  '{"properti": 2, "kamar": 30, "pengguna": 1}'),
  ('gratis',   'booking',         '{}'),
  ('gratis',   'kontrak',         '{}'),
  ('gratis',   'penghuni',        '{}'),
  ('gratis',   'tagihan_dasar',   '{}'),
  ('gratis',   'laporan_dasar',   '{}'),
  ('berbayar', 'properti_kamar',  '{}'),
  ('berbayar', 'booking',         '{}'),
  ('berbayar', 'kontrak',         '{}'),
  ('berbayar', 'penghuni',        '{}'),
  ('berbayar', 'tagihan_dasar',   '{}'),
  ('berbayar', 'laporan_dasar',   '{}'),
  ('berbayar', 'karyawan',        '{}'),
  ('berbayar', 'laundry',         '{}'),
  ('berbayar', 'keuangan_lengkap','{}'),
  ('berbayar', 'dokumen_template','{}');

create table langganan (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspace(id),
  paket_kunci  text not null references paket(kunci),
  status       text not null default 'aktif' check (status in ('aktif','dibatalkan','berakhir')),
  mulai        timestamptz not null default now(),
  sampai       timestamptz,
  created_at   timestamptz not null default now(),
  unique (workspace_id, id)
);
create index langganan_ws_idx on langganan (workspace_id, status);

create table entitlement_override (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspace(id),
  fitur_kunci  text not null,
  sampai       timestamptz,          -- null = tanpa batas waktu
  created_at   timestamptz not null default now(),
  unique (workspace_id, fitur_kunci)
);

-- Audit log aksi sensitif. workspace_id boleh null untuk aksi tingkat platform
-- (baris itu tak terlihat oleh peran aplikasi karena RLS).
create table audit_log (
  id          uuid primary key default gen_random_uuid(),
  workspace_id uuid references workspace(id),
  akun_id     uuid references akun(id),
  aksi        text not null,
  objek_tipe  text,
  objek_id    text,
  sebelum     jsonb,
  sesudah     jsonb,
  ip          inet,
  request_id  text,
  created_at  timestamptz not null default now()
);
create index audit_log_ws_idx on audit_log (workspace_id, created_at desc);

-- +goose Down
drop table if exists audit_log;
drop table if exists entitlement_override;
drop table if exists langganan;
drop table if exists paket_fitur;
drop table if exists paket;
drop table if exists pengaturan_platform;
