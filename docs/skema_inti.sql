-- =====================================================================
-- Skema inti manajemen kos SaaS (PostgreSQL 16)
-- Dipakai sebagai acuan migrasi goose. Sudah diuji pada PostgreSQL 16.2.
-- Prinsip:
--   * Semua tabel domain membawa workspace_id; relasi memakai FK komposit (workspace_id, id)
--     sehingga data tidak bisa menyilang antar-workspace.
--   * Row-Level Security (RLS) sebagai lapis kedua isolasi.
--   * Rentang tanggal setengah-terbuka [mulai, selesai): "pindah tgl D" = lama berakhir D, baru mulai D.
--   * Uang = bigint rupiah. Tanggal sewa = date. Cap waktu = timestamptz.
--   * Ledger kas append-only; koreksi lewat entri pembalik.
-- =====================================================================

create extension if not exists btree_gist;
create extension if not exists citext;

-- ---------------------------------------------------------------- dasar (rincian di dokumen identitas)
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

-- ---------------------------------------------------------------- properti dan kamar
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

-- ---------------------------------------------------------------- penghuni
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

-- ---------------------------------------------------------------- kontrak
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

-- ---------------------------------------------------------------- booking (pengajuan sewa dari pencari)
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

-- ---------------------------------------------------------------- okupansi kamar (satu kebenaran untuk "siapa di kamar kapan")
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

-- ---------------------------------------------------------------- penomoran per workspace
create table penomoran (
  workspace_id uuid not null references workspace(id),
  jenis        text not null,
  tahun        int  not null,
  terakhir     int  not null default 0,
  primary key (workspace_id, jenis, tahun)
);

create function nomor_berikut(p_ws uuid, p_jenis text, p_tahun int) returns int
language sql as $$
  insert into penomoran (workspace_id, jenis, tahun, terakhir) values (p_ws, p_jenis, p_tahun, 1)
  on conflict (workspace_id, jenis, tahun) do update set terakhir = penomoran.terakhir + 1
  returning terakhir
$$;

-- ---------------------------------------------------------------- rekening kas dan kategori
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

-- ---------------------------------------------------------------- tagihan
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

-- ---------------------------------------------------------------- pembayaran dan alokasi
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

-- ---------------------------------------------------------------- ledger kas (append-only)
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

-- ---------------------------------------------------------------- deposit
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

-- ---------------------------------------------------------------- trigger integritas
-- (1) total tagihan = jumlah item
create function trg_tagihan_total() returns trigger language plpgsql as $$
declare v_id uuid; v_ws uuid;
begin
  v_id := coalesce(new.tagihan_id, old.tagihan_id);
  v_ws := coalesce(new.workspace_id, old.workspace_id);
  update tagihan t set total = greatest(coalesce((select sum(jumlah) from tagihan_item i
                                                   where i.tagihan_id = v_id and i.workspace_id = v_ws), 0), 0)
   where t.id = v_id and t.workspace_id = v_ws;
  return null;
end $$;
create trigger tagihan_item_total after insert or update or delete on tagihan_item
  for each row execute function trg_tagihan_total();

-- (2) total_dibayar mengikuti alokasi dari pembayaran berstatus posted; alokasi tidak boleh melebihi pembayaran atau tagihan
create function hitung_ulang_tagihan(p_ws uuid, p_tagihan uuid) returns void language plpgsql as $$
begin
  update tagihan t set total_dibayar = coalesce((
      select sum(a.jumlah) from pembayaran_alokasi a
      join pembayaran p on p.id = a.pembayaran_id and p.workspace_id = a.workspace_id
      where a.tagihan_id = t.id and a.workspace_id = t.workspace_id and p.status = 'posted'), 0)
   where t.id = p_tagihan and t.workspace_id = p_ws;
end $$;

create function trg_alokasi() returns trigger language plpgsql as $$
declare v_pay record; v_terpakai bigint;
begin
  if tg_op = 'DELETE' then
    perform hitung_ulang_tagihan(old.workspace_id, old.tagihan_id);
    return null;
  end if;
  select * into v_pay from pembayaran where id = new.pembayaran_id and workspace_id = new.workspace_id;
  select coalesce(sum(jumlah),0) into v_terpakai from pembayaran_alokasi where pembayaran_id = new.pembayaran_id;
  if v_terpakai > v_pay.jumlah then
    raise exception 'Alokasi (%) melebihi jumlah pembayaran (%)', v_terpakai, v_pay.jumlah using errcode = '23514';
  end if;
  if v_pay.status = 'void' then
    raise exception 'Pembayaran sudah dibatalkan (void)' using errcode = '23514';
  end if;
  perform hitung_ulang_tagihan(new.workspace_id, new.tagihan_id);
  if tg_op = 'UPDATE' and old.tagihan_id <> new.tagihan_id then
    perform hitung_ulang_tagihan(old.workspace_id, old.tagihan_id);
  end if;
  return null;
end $$;
create trigger alokasi_biz after insert or update or delete on pembayaran_alokasi
  for each row execute function trg_alokasi();

create function trg_pembayaran_void() returns trigger language plpgsql as $$
declare r record;
begin
  if new.status = 'void' and old.status = 'posted' then
    for r in select distinct tagihan_id from pembayaran_alokasi where pembayaran_id = new.id loop
      perform hitung_ulang_tagihan(new.workspace_id, r.tagihan_id);
    end loop;
  elsif new.status = 'posted' and old.status = 'void' then
    raise exception 'Pembayaran void tidak dapat diaktifkan kembali' using errcode = '23514';
  end if;
  if new.jumlah <> old.jumlah and exists (select 1 from pembayaran_alokasi where pembayaran_id = new.id) then
    raise exception 'Jumlah pembayaran tidak boleh diubah setelah dialokasikan' using errcode = '23514';
  end if;
  return new;
end $$;
create trigger pembayaran_void after update on pembayaran
  for each row execute function trg_pembayaran_void();

-- (3) ledger append-only + validasi pembalik + penguncian bulan tutup buku
create function trg_transaksi_tulis() returns trigger language plpgsql as $$
begin
  raise exception 'Ledger kas bersifat append-only; gunakan entri pembalik' using errcode = '23514';
end $$;
create trigger transaksi_append_only before update or delete on transaksi
  for each row execute function trg_transaksi_tulis();

create function trg_transaksi_sisip() returns trigger language plpgsql as $$
declare v_asal record;
begin
  if exists (select 1 from tutup_buku b where b.properti_id = new.properti_id
              and b.bulan = date_trunc('month', new.tanggal)::date) then
    raise exception 'Bulan % sudah ditutup buku', to_char(new.tanggal, 'YYYY-MM') using errcode = '23514';
  end if;
  if new.reversal_dari is not null then
    select * into v_asal from transaksi where id = new.reversal_dari and workspace_id = new.workspace_id;
    if v_asal.arah = new.arah or v_asal.jumlah <> new.jumlah or v_asal.rekening_id <> new.rekening_id then
      raise exception 'Entri pembalik harus berlawanan arah, sama jumlah, dan sama rekening' using errcode = '23514';
    end if;
  end if;
  return new;
end $$;
create trigger transaksi_sisip before insert on transaksi
  for each row execute function trg_transaksi_sisip();

-- (4) saldo deposit tidak boleh negatif
create function trg_deposit_saldo() returns trigger language plpgsql as $$
declare v_saldo bigint;
begin
  select coalesce(sum(case jenis when 'terima' then jumlah else -jumlah end), 0) into v_saldo
    from deposit_mutasi where kontrak_id = new.kontrak_id and workspace_id = new.workspace_id;
  v_saldo := v_saldo + case new.jenis when 'terima' then new.jumlah else -new.jumlah end;
  if v_saldo < 0 then
    raise exception 'Saldo deposit tidak mencukupi' using errcode = '23514';
  end if;
  return new;
end $$;
create trigger deposit_saldo before insert on deposit_mutasi
  for each row execute function trg_deposit_saldo();

-- ---------------------------------------------------------------- view turunan (status tidak disimpan sebagai sumber kebenaran)
create view v_kamar_status with (security_invoker = true) as
select k.workspace_id, k.properti_id, k.id as kamar_id, k.nomor,
  case
    when k.status = 'nonaktif' then 'nonaktif'
    when exists (select 1 from kamar_okupansi o where o.kamar_id = k.id and o.aktif and o.jenis = 'blokir'
                  and o.periode @> (now() at time zone p.zona_waktu)::date) then 'maintenance'
    when exists (select 1 from kamar_okupansi o where o.kamar_id = k.id and o.aktif and o.jenis = 'hunian'
                  and o.periode @> (now() at time zone p.zona_waktu)::date) then 'terisi'
    when exists (select 1 from kamar_okupansi o where o.kamar_id = k.id and o.aktif and o.jenis = 'hold'
                  and o.hold_sampai > now()) then 'ditahan'
    else 'tersedia'
  end as status
from kamar k
join properti p on p.workspace_id = k.workspace_id and p.id = k.properti_id;

-- "Hari ini" mengikuti zona waktu properti (bukan zona server).
create view v_tagihan with (security_invoker = true) as
select t.*,
  (t.total - t.total_dibayar) as sisa,
  case
    when t.status = 'batal' then 'batal'
    when t.status = 'draf'  then 'draf'
    when t.total > 0 and t.total_dibayar >= t.total then 'lunas'
    when t.jatuh_tempo < (now() at time zone p.zona_waktu)::date then 'telat'
    when t.total_dibayar > 0 then 'sebagian'
    else 'belum'
  end as status_bayar
from tagihan t
join properti p on p.workspace_id = t.workspace_id and p.id = t.properti_id;

create view v_deposit_saldo with (security_invoker = true) as
select workspace_id, kontrak_id,
  coalesce(sum(case jenis when 'terima' then jumlah else -jumlah end), 0) as saldo
from deposit_mutasi group by workspace_id, kontrak_id;

create view v_saldo_rekening with (security_invoker = true) as
select r.workspace_id, r.id as rekening_id, r.nama,
  r.saldo_awal + coalesce(sum(case t.arah when 'masuk' then t.jumlah else -t.jumlah end), 0) as saldo
from rekening_kas r left join transaksi t on t.rekening_id = r.id and t.workspace_id = r.workspace_id
group by r.workspace_id, r.id, r.nama, r.saldo_awal;

-- ---------------------------------------------------------------- Row-Level Security
-- Aplikasi menyetel:  select set_config('app.workspace_id', '<uuid>', true);  di awal tiap transaksi.
-- Peran aplikasi (non-pemilik tabel) tunduk pada kebijakan; peran migrasi/pemilik tidak.
do $$
declare t text;
begin
  foreach t in array array['media','properti','tipe_kamar','kamar','penghuni','kontrak','booking','kamar_okupansi',
      'rekening_kas','kategori_transaksi','tagihan','tagihan_item','pembayaran','pembayaran_alokasi','transaksi',
      'tutup_buku','deposit_mutasi','penomoran']
  loop
    execute format('alter table %I enable row level security', t);
    execute format($p$create policy isolasi_workspace on %I
      using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid)
      with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid)$p$, t);
  end loop;
end $$;
