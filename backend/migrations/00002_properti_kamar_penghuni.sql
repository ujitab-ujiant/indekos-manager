-- +goose Up
create table properti (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspace(id),
  nama         text not null,
  slug         text not null,
  alamat       text,
  kota         text,
  zona_waktu   text not null default 'Asia/Jakarta',
  lat          double precision check (lat between -90 and 90),
  lng          double precision check (lng between -180 and 180),
  aktif        boolean not null default true,
  pengaturan   jsonb not null default '{}',
  created_at   timestamptz not null default now(),
  unique (workspace_id, id),
  unique (workspace_id, slug)
);

create table tipe_kamar (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  properti_id  uuid not null,
  nama         text not null,
  harga_dasar  bigint not null check (harga_dasar >= 0),
  luas_m2      numeric(6,1),
  fasilitas    text[] not null default '{}',
  foreign key (workspace_id, properti_id) references properti (workspace_id, id),
  unique (workspace_id, id),
  unique (properti_id, nama)
);

create table kamar (
  id            uuid primary key default gen_random_uuid(),
  workspace_id  uuid not null,
  properti_id   uuid not null,
  tipe_kamar_id uuid,
  nomor         text not null,
  lantai        smallint,
  harga_dasar   bigint not null check (harga_dasar >= 0),
  status        text not null default 'aktif' check (status in ('aktif','nonaktif')),
  catatan       text,
  foreign key (workspace_id, properti_id)   references properti (workspace_id, id),
  foreign key (workspace_id, tipe_kamar_id) references tipe_kamar (workspace_id, id),
  unique (workspace_id, id),
  unique (properti_id, nomor)
);

create table penghuni (
  id                  uuid primary key default gen_random_uuid(),
  workspace_id        uuid not null references workspace(id),
  akun_id             uuid references akun(id),
  nama                text not null,
  alias               text,
  no_wa               text,
  email               citext,
  no_ktp_enc          bytea,      -- dienkripsi di aplikasi (AES-GCM)
  no_ktp_hmac         bytea,      -- HMAC dengan kunci server, untuk pencarian dan keunikan
  pekerjaan           text,
  alamat_asal         text,
  kontak_darurat_nama text,
  kontak_darurat_wa   text,
  foto_ktp_media_id   uuid,
  catatan             text,
  deleted_at          timestamptz,
  created_at          timestamptz not null default now(),
  foreign key (workspace_id, foto_ktp_media_id) references media (workspace_id, id),
  unique (workspace_id, id)
);
create index penghuni_wa_idx on penghuni (workspace_id, no_wa) where deleted_at is null;
create unique index penghuni_ktp_uq on penghuni (workspace_id, no_ktp_hmac)
  where no_ktp_hmac is not null and deleted_at is null;

-- +goose Down
drop table if exists penghuni;
drop table if exists kamar;
drop table if exists tipe_kamar;
drop table if exists properti;
