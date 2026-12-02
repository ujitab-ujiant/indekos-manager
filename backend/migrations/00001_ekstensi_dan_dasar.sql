-- +goose Up
create extension if not exists btree_gist;
create extension if not exists citext;

create table workspace (
  id         uuid primary key default gen_random_uuid(),
  nama       text not null,
  status     text not null default 'draf'
             check (status in ('draf','menunggu_review','aktif','ditangguhkan','ditutup')),
  created_at timestamptz not null default now()
);

create table akun (
  id         uuid primary key default gen_random_uuid(),
  nama       text not null,
  email      citext unique,
  telepon    text,
  created_at timestamptz not null default now()
);

create table media (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null references workspace(id),
  path         text not null,
  mime         text not null,
  ukuran       bigint not null check (ukuran >= 0),
  privat       boolean not null default true,
  created_at   timestamptz not null default now(),
  unique (workspace_id, id)
);

-- penomoran per workspace
create table penomoran (
  workspace_id uuid not null references workspace(id),
  jenis        text not null,
  tahun        int  not null,
  terakhir     int  not null default 0,
  primary key (workspace_id, jenis, tahun)
);

-- +goose StatementBegin
create function nomor_berikut(p_ws uuid, p_jenis text, p_tahun int) returns int
language sql as $$
  insert into penomoran (workspace_id, jenis, tahun, terakhir) values (p_ws, p_jenis, p_tahun, 1)
  on conflict (workspace_id, jenis, tahun) do update set terakhir = penomoran.terakhir + 1
  returning terakhir
$$;
-- +goose StatementEnd

-- +goose Down
drop function if exists nomor_berikut(uuid, text, int);
drop table if exists penomoran;
drop table if exists media;
drop table if exists akun;
drop table if exists workspace;
