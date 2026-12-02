-- +goose Up
create table rekening_kas (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  properti_id  uuid,
  nama         text not null,
  jenis        text not null check (jenis in ('kas','bank','qris','ewallet')),
  saldo_awal   bigint not null default 0,
  aktif        boolean not null default true,
  foreign key (workspace_id, properti_id) references properti (workspace_id, id),
  unique (workspace_id, id)
);

create table kategori_transaksi (
  id               uuid primary key default gen_random_uuid(),
  workspace_id     uuid not null references workspace(id),
  nama             text not null,
  arah             text not null check (arah in ('masuk','keluar')),
  induk_id         uuid,
  bukan_pendapatan boolean not null default false,   -- mis. deposit (titipan)
  sistem           boolean not null default false,
  aktif            boolean not null default true,
  unique (workspace_id, id),
  unique (workspace_id, arah, nama),
  foreign key (workspace_id, induk_id) references kategori_transaksi (workspace_id, id)
);

create table tagihan (
  id              uuid primary key default gen_random_uuid(),
  workspace_id    uuid not null,
  properti_id     uuid not null,
  kontrak_id      uuid not null,
  penghuni_id     uuid not null,
  nomor           text not null,
  kunci_idempoten text not null,           -- mis. 'sewa:<kontrak>:2026-11'
  periode_mulai   date not null,
  periode_selesai date not null,           -- inklusif
  tanggal_terbit  date not null,
  jatuh_tempo     date not null,
  total           bigint not null default 0 check (total >= 0),
  total_dibayar   bigint not null default 0 check (total_dibayar >= 0),
  status          text not null default 'terbit' check (status in ('draf','terbit','batal')),
  catatan         text,
  created_at      timestamptz not null default now(),
  foreign key (workspace_id, properti_id) references properti (workspace_id, id),
  foreign key (workspace_id, kontrak_id)  references kontrak (workspace_id, id),
  foreign key (workspace_id, penghuni_id) references penghuni (workspace_id, id),
  unique (workspace_id, id),
  unique (workspace_id, nomor),
  unique (workspace_id, kunci_idempoten),
  check (periode_selesai >= periode_mulai),
  check (total_dibayar <= total)
);
create index tagihan_kontrak_idx on tagihan (workspace_id, kontrak_id, periode_mulai);
create index tagihan_jt_idx      on tagihan (workspace_id, properti_id, jatuh_tempo) where status = 'terbit';

create table tagihan_item (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  tagihan_id   uuid not null,
  jenis        text not null check (jenis in ('sewa','deposit','booking_fee','listrik','air','internet','parkir',
                                              'laundry_lewat_kuota','laundry_terpisah','denda','penyesuaian','lainnya')),
  deskripsi    text not null,
  kuantitas    numeric(12,2) not null default 1 check (kuantitas <> 0),
  harga_satuan bigint not null,
  jumlah       bigint generated always as (round(kuantitas * harga_satuan)::bigint) stored,
  sumber_tipe  text,
  sumber_id    uuid,
  foreign key (workspace_id, tagihan_id) references tagihan (workspace_id, id) on delete cascade
);
create index tagihan_item_idx on tagihan_item (workspace_id, tagihan_id);

create table pembayaran (
  id             uuid primary key default gen_random_uuid(),
  workspace_id   uuid not null,
  properti_id    uuid not null,
  penghuni_id    uuid not null,
  kontrak_id     uuid,
  nomor_kwitansi text not null,
  tanggal        date not null,
  jumlah         bigint not null check (jumlah > 0),
  metode         text not null check (metode in ('tunai','transfer','qris','ewallet','lainnya')),
  rekening_id    uuid not null,
  referensi      text,
  bukti_media_id uuid,
  catatan        text,
  status         text not null default 'posted' check (status in ('posted','void')),
  void_alasan    text,
  void_pada      timestamptz,
  void_oleh      uuid references akun(id),
  dicatat_oleh   uuid references akun(id),
  created_at     timestamptz not null default now(),
  foreign key (workspace_id, properti_id)    references properti (workspace_id, id),
  foreign key (workspace_id, penghuni_id)    references penghuni (workspace_id, id),
  foreign key (workspace_id, kontrak_id)     references kontrak (workspace_id, id),
  foreign key (workspace_id, rekening_id)    references rekening_kas (workspace_id, id),
  foreign key (workspace_id, bukti_media_id) references media (workspace_id, id),
  unique (workspace_id, id),
  unique (workspace_id, nomor_kwitansi),
  check (status <> 'void' or void_alasan is not null)
);

create table pembayaran_alokasi (
  id            uuid primary key default gen_random_uuid(),
  workspace_id  uuid not null,
  pembayaran_id uuid not null,
  tagihan_id    uuid not null,
  jumlah        bigint not null check (jumlah > 0),
  foreign key (workspace_id, pembayaran_id) references pembayaran (workspace_id, id),
  foreign key (workspace_id, tagihan_id)    references tagihan (workspace_id, id),
  unique (pembayaran_id, tagihan_id)
);

-- ledger kas (append-only)
create table transaksi (
  id            uuid primary key default gen_random_uuid(),
  workspace_id  uuid not null,
  properti_id   uuid not null,
  rekening_id   uuid not null,
  tanggal       date not null,
  arah          text not null check (arah in ('masuk','keluar')),
  jumlah        bigint not null check (jumlah > 0),
  kategori_id   uuid,
  sumber_tipe   text not null check (sumber_tipe in ('pembayaran','deposit','operasional','transfer','koreksi','saldo_awal')),
  sumber_id     uuid,
  deskripsi     text,
  meta          jsonb not null default '{}',
  bukti_media_id uuid,
  reversal_dari uuid,
  dicatat_oleh  uuid references akun(id),
  created_at    timestamptz not null default now(),
  foreign key (workspace_id, properti_id)    references properti (workspace_id, id),
  foreign key (workspace_id, rekening_id)    references rekening_kas (workspace_id, id),
  foreign key (workspace_id, kategori_id)    references kategori_transaksi (workspace_id, id),
  foreign key (workspace_id, bukti_media_id) references media (workspace_id, id),
  foreign key (workspace_id, reversal_dari)  references transaksi (workspace_id, id),
  unique (workspace_id, id)
);
create unique index transaksi_satu_pembalik on transaksi (reversal_dari) where reversal_dari is not null;
create index transaksi_lap_idx on transaksi (workspace_id, properti_id, tanggal);
create index transaksi_sumber_idx on transaksi (workspace_id, sumber_tipe, sumber_id);

create table tutup_buku (
  workspace_id uuid not null,
  properti_id  uuid not null,
  bulan        date not null check (bulan = date_trunc('month', bulan)::date),
  ditutup_pada timestamptz not null default now(),
  ditutup_oleh uuid references akun(id),
  primary key (properti_id, bulan),
  foreign key (workspace_id, properti_id) references properti (workspace_id, id)
);

create table deposit_mutasi (
  id           uuid primary key default gen_random_uuid(),
  workspace_id uuid not null,
  kontrak_id   uuid not null,
  jenis        text not null check (jenis in ('terima','potong','kembalikan')),
  jumlah       bigint not null check (jumlah > 0),
  tanggal      date not null,
  alasan       text,
  transaksi_id uuid,
  dicatat_oleh uuid references akun(id),
  created_at   timestamptz not null default now(),
  foreign key (workspace_id, kontrak_id)   references kontrak (workspace_id, id),
  foreign key (workspace_id, transaksi_id) references transaksi (workspace_id, id),
  check (jenis <> 'potong' or alasan is not null)
);
create index deposit_mutasi_idx on deposit_mutasi (workspace_id, kontrak_id);

-- +goose Down
drop table if exists deposit_mutasi;
drop table if exists tutup_buku;
drop table if exists transaksi;
drop table if exists pembayaran_alokasi;
drop table if exists pembayaran;
drop table if exists tagihan_item;
drop table if exists tagihan;
drop table if exists kategori_transaksi;
drop table if exists rekening_kas;
