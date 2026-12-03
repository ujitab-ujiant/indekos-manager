-- +goose Up
-- Identitas global, verifikasi email, sesi refresh berputar, 2FA TOTP,
-- penguncian login, dan keanggotaan workspace untuk Fase B1.

alter table akun
  add column if not exists password_hash text,
  add column if not exists status text not null default 'aktif'
    check (status in ('aktif','ditangguhkan','nonaktif')),
  add column if not exists peran_platform text
    check (peran_platform in ('dev_admin','dev_verifier','dev_support')),
  add column if not exists email_terverifikasi_at timestamptz,
  add column if not exists updated_at timestamptz not null default now();

create table akun_identitas (
  id                uuid primary key default gen_random_uuid(),
  akun_id           uuid not null references akun(id) on delete cascade,
  jenis             text not null check (jenis in ('email','telepon')),
  nilai             citext not null,
  metode_verifikasi text not null default 'belum'
                    check (metode_verifikasi in ('belum','email_smtp','tautan_undangan')),
  terverifikasi_at  timestamptz,
  created_at        timestamptz not null default now(),
  unique (jenis, nilai)
);
create index akun_identitas_akun_idx on akun_identitas (akun_id);

create table token_sekali_pakai (
  id             uuid primary key default gen_random_uuid(),
  akun_id        uuid not null references akun(id) on delete cascade,
  jenis          text not null check (jenis in ('verifikasi_email','reset_password','setup_dev_admin')),
  token_hash     text not null unique,
  kedaluwarsa_at timestamptz not null,
  dipakai_at     timestamptz,
  created_at     timestamptz not null default now()
);
create index token_sekali_pakai_akun_idx on token_sekali_pakai (akun_id, jenis);

create table sesi_refresh (
  id                  uuid primary key default gen_random_uuid(),
  akun_id             uuid not null references akun(id) on delete cascade,
  keluarga_id         uuid not null,
  token_hash          text not null unique,
  digantikan_oleh     uuid references sesi_refresh(id),
  user_agent          text not null default '',
  ip                  inet,
  kanal               text not null default 'web' check (kanal in ('web','mobile')),
  kedaluwarsa_at      timestamptz not null,
  dicabut_at          timestamptz,
  terakhir_dipakai_at timestamptz,
  created_at          timestamptz not null default now()
);
create index sesi_refresh_akun_idx on sesi_refresh (akun_id, dicabut_at);
create index sesi_refresh_keluarga_idx on sesi_refresh (keluarga_id);

create table akun_totp (
  akun_id            uuid primary key references akun(id) on delete cascade,
  secret_terenkripsi bytea not null,
  aktif              boolean not null default false,
  aktif_sejak        timestamptz,
  created_at         timestamptz not null default now()
);

create table akun_totp_cadangan (
  id         uuid primary key default gen_random_uuid(),
  akun_id    uuid not null references akun(id) on delete cascade,
  kode_hash  text not null,
  dipakai_at timestamptz,
  created_at timestamptz not null default now(),
  unique (akun_id, kode_hash)
);

create table percobaan_login (
  id               uuid primary key default gen_random_uuid(),
  kunci            text not null unique,
  gagal_berturut   int not null default 0 check (gagal_berturut >= 0),
  terkunci_sampai  timestamptz,
  terakhir_coba_at timestamptz not null default now()
);

create table keanggotaan_workspace (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspace(id),
  akun_id      uuid not null references akun(id),
  peran_sistem text not null check (peran_sistem in ('owner','staf')),
  terkunci     boolean not null default false,
  status       text not null default 'aktif' check (status in ('aktif','nonaktif')),
  created_at   timestamptz not null default now(),
  unique (workspace_id, akun_id),
  unique (workspace_id, id)
);
create index keanggotaan_akun_idx on keanggotaan_workspace (akun_id, status);

-- Hak akses peran non-pemilik (indekos_app): boleh tulis tabel identitas/sesi,
-- tetapi keanggotaan_workspace hanya SELECT agar eskalasi hak lewat peran aplikasi mustahil.
grant select, insert, update on akun to indekos_app;
grant select, insert, update, delete on
  akun_identitas, token_sekali_pakai, sesi_refresh, akun_totp, akun_totp_cadangan, percobaan_login
  to indekos_app;
grant select on keanggotaan_workspace to indekos_app;

-- +goose Down
revoke select on keanggotaan_workspace from indekos_app;
revoke all on
  akun_identitas, token_sekali_pakai, sesi_refresh, akun_totp, akun_totp_cadangan, percobaan_login
  from indekos_app;
revoke insert, update on akun from indekos_app;

drop table if exists keanggotaan_workspace;
drop table if exists percobaan_login;
drop table if exists akun_totp_cadangan;
drop table if exists akun_totp;
drop table if exists sesi_refresh;
drop table if exists token_sekali_pakai;
drop table if exists akun_identitas;

alter table akun
  drop column if exists updated_at,
  drop column if exists email_terverifikasi_at,
  drop column if exists peran_platform,
  drop column if exists status,
  drop column if exists password_hash;
