-- +goose Up
-- (1) total tagihan = jumlah item
-- +goose StatementBegin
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
-- +goose StatementEnd
create trigger tagihan_item_total after insert or update or delete on tagihan_item
  for each row execute function trg_tagihan_total();

-- (2) total_dibayar mengikuti alokasi dari pembayaran berstatus posted
-- +goose StatementBegin
create function hitung_ulang_tagihan(p_ws uuid, p_tagihan uuid) returns void language plpgsql as $$
begin
  update tagihan t set total_dibayar = coalesce((
      select sum(a.jumlah) from pembayaran_alokasi a
      join pembayaran p on p.id = a.pembayaran_id and p.workspace_id = a.workspace_id
      where a.tagihan_id = t.id and a.workspace_id = t.workspace_id and p.status = 'posted'), 0)
   where t.id = p_tagihan and t.workspace_id = p_ws;
end $$;
-- +goose StatementEnd

-- +goose StatementBegin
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
-- +goose StatementEnd
create trigger alokasi_biz after insert or update or delete on pembayaran_alokasi
  for each row execute function trg_alokasi();

-- +goose StatementBegin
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
-- +goose StatementEnd
create trigger pembayaran_void after update on pembayaran
  for each row execute function trg_pembayaran_void();

-- (3) ledger append-only + validasi pembalik + penguncian bulan tutup buku
-- +goose StatementBegin
create function trg_transaksi_tulis() returns trigger language plpgsql as $$
begin
  raise exception 'Ledger kas bersifat append-only; gunakan entri pembalik' using errcode = '23514';
end $$;
-- +goose StatementEnd
create trigger transaksi_append_only before update or delete on transaksi
  for each row execute function trg_transaksi_tulis();

-- +goose StatementBegin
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
-- +goose StatementEnd
create trigger transaksi_sisip before insert on transaksi
  for each row execute function trg_transaksi_sisip();

-- (4) saldo deposit tidak boleh negatif
-- +goose StatementBegin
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
-- +goose StatementEnd
create trigger deposit_saldo before insert on deposit_mutasi
  for each row execute function trg_deposit_saldo();

-- view turunan (status tidak disimpan sebagai sumber kebenaran)
-- "Hari ini" mengikuti zona waktu properti (bukan zona server).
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

-- +goose Down
drop view if exists v_saldo_rekening;
drop view if exists v_deposit_saldo;
drop view if exists v_tagihan;
drop view if exists v_kamar_status;
drop trigger if exists deposit_saldo on deposit_mutasi;
drop function if exists trg_deposit_saldo();
drop trigger if exists transaksi_sisip on transaksi;
drop function if exists trg_transaksi_sisip();
drop trigger if exists transaksi_append_only on transaksi;
drop function if exists trg_transaksi_tulis();
drop trigger if exists pembayaran_void on pembayaran;
drop function if exists trg_pembayaran_void();
drop trigger if exists alokasi_biz on pembayaran_alokasi;
drop function if exists trg_alokasi();
drop function if exists hitung_ulang_tagihan(uuid, uuid);
drop trigger if exists tagihan_item_total on tagihan_item;
drop function if exists trg_tagihan_total();
