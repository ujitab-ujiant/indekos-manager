-- +goose Up
create table kontrak (
  id                     uuid primary key default gen_random_uuid(),
  workspace_id           uuid not null,
  properti_id            uuid not null,
  penghuni_id            uuid not null,
  nomor                  text not null,
  status                 text not null
                         check (status in ('draf','booking','aktif','selesai','dibatalkan')),
  tanggal_masuk          date not null,
  tanggal_keluar_rencana date,
  tanggal_keluar_aktual  date,            -- hari pertama TIDAK menghuni lagi (eksklusif)
  durasi_bulan           smallint check (durasi_bulan is null or durasi_bulan > 0),
  harga_sewa             bigint not null check (harga_sewa >= 0),
  siklus_tagihan         text not null default 'kalender' check (siklus_tagihan in ('kalender','anniversary')),
  hari_jatuh_tempo       smallint not null default 0 check (hari_jatuh_tempo between 0 and 31), -- 0 = akhir bulan
  prorata_bulan_pertama  boolean not null default false,
  deposit_nominal        bigint not null default 0 check (deposit_nominal >= 0),
  perpanjangan_dari      uuid,
  alasan_batal           text,
  alasan_keluar          text,
  catatan                text,
  dibuat_oleh            uuid references akun(id),
  created_at             timestamptz not null default now(),
  updated_at             timestamptz not null default now(),
  foreign key (workspace_id, properti_id)       references properti (workspace_id, id),
  foreign key (workspace_id, penghuni_id)       references penghuni (workspace_id, id),
  foreign key (workspace_id, perpanjangan_dari) references kontrak (workspace_id, id),
  unique (workspace_id, id),
  unique (workspace_id, nomor),
  check (tanggal_keluar_rencana is null or tanggal_keluar_rencana > tanggal_masuk),
  check (tanggal_keluar_aktual  is null or tanggal_keluar_aktual  > tanggal_masuk),
  check (status <> 'selesai'    or tanggal_keluar_aktual is not null),
  check (status <> 'dibatalkan' or alasan_batal is not null)
);
create index kontrak_penghuni_idx on kontrak (workspace_id, penghuni_id);
create index kontrak_status_idx   on kontrak (workspace_id, properti_id, status);

create table booking (
  id             uuid primary key default gen_random_uuid(),
  workspace_id   uuid not null,
  properti_id    uuid not null,
  kamar_id       uuid not null,
  akun_id        uuid not null references akun(id),
  tanggal_masuk  date not null,
  durasi_bulan   smallint check (durasi_bulan is null or durasi_bulan > 0),
  status         text not null default 'menunggu'
                 check (status in ('menunggu','dikonfirmasi','ditolak','kedaluwarsa','dibatalkan','menjadi_kontrak')),
  hold_sampai    timestamptz not null,
  kontrak_id     uuid,
  pesan          text,
  alasan_tolak   text,
  created_at     timestamptz not null default now(),
  updated_at     timestamptz not null default now(),
  foreign key (workspace_id, properti_id) references properti (workspace_id, id),
  foreign key (workspace_id, kamar_id)    references kamar (workspace_id, id),
  foreign key (workspace_id, kontrak_id)  references kontrak (workspace_id, id),
  unique (workspace_id, id),
  check (status <> 'menjadi_kontrak' or kontrak_id is not null)
);

-- hunian = penempatan kontrak; hold = tahanan booking; blokir = kamar tidak dapat dipakai (perbaikan).
create table kamar_okupansi (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  kamar_id     uuid not null,
  jenis        text not null check (jenis in ('hunian','hold','blokir')),
  mulai        date not null,
  selesai      date,                                     -- eksklusif; null = tanpa batas
  periode      daterange generated always as (daterange(mulai, selesai, '[)')) stored,
  kontrak_id   uuid,
  booking_id   uuid,
  harga_bulanan bigint check (harga_bulanan is null or harga_bulanan >= 0),
  sebab        text check (sebab in ('masuk','pindah','perpanjangan')),
  hold_sampai  timestamptz,
  alasan       text,
  aktif        boolean not null default true,            -- false = dibatalkan/dilepas
  created_at   timestamptz not null default now(),
  foreign key (workspace_id, kamar_id)   references kamar (workspace_id, id),
  foreign key (workspace_id, kontrak_id) references kontrak (workspace_id, id),
  foreign key (workspace_id, booking_id) references booking (workspace_id, id),
  unique (workspace_id, id),
  check (selesai is null or selesai > mulai),
  check (jenis <> 'hunian' or (kontrak_id is not null and harga_bulanan is not null)),
  check (jenis <> 'hold'   or (booking_id is not null and hold_sampai is not null)),
  -- satu kamar hanya boleh punya satu penggunaan aktif pada satu waktu
  constraint okupansi_kamar_tak_tumpang_tindih
    exclude using gist (kamar_id with =, periode with &&) where (aktif),
  -- satu kontrak tidak boleh berada di dua kamar sekaligus
  constraint okupansi_kontrak_tak_tumpang_tindih
    exclude using gist (kontrak_id with =, periode with &&) where (aktif and jenis = 'hunian')
);
create index okupansi_kontrak_idx on kamar_okupansi (workspace_id, kontrak_id);

-- +goose Down
drop table if exists kamar_okupansi;
drop table if exists booking;
drop table if exists kontrak;
