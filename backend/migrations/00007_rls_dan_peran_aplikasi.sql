-- +goose Up
-- Row-Level Security: aplikasi menyetel select set_config('app.workspace_id', '<uuid>', true)
-- di awal tiap transaksi. Peran aplikasi (indekos_app, non-pemilik) tunduk pada kebijakan.

alter table media              enable row level security;
alter table properti           enable row level security;
alter table tipe_kamar         enable row level security;
alter table kamar              enable row level security;
alter table penghuni           enable row level security;
alter table kontrak            enable row level security;
alter table booking            enable row level security;
alter table kamar_okupansi     enable row level security;
alter table rekening_kas       enable row level security;
alter table kategori_transaksi enable row level security;
alter table tagihan            enable row level security;
alter table tagihan_item       enable row level security;
alter table pembayaran         enable row level security;
alter table pembayaran_alokasi enable row level security;
alter table transaksi          enable row level security;
alter table tutup_buku         enable row level security;
alter table deposit_mutasi     enable row level security;
alter table penomoran          enable row level security;
alter table langganan          enable row level security;
alter table entitlement_override enable row level security;
alter table audit_log          enable row level security;

create policy isolasi_workspace on media              using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on properti           using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on tipe_kamar         using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on kamar              using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on penghuni           using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on kontrak            using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on booking            using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on kamar_okupansi     using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on rekening_kas       using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on kategori_transaksi using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on tagihan            using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on tagihan_item       using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on pembayaran         using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on pembayaran_alokasi using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on transaksi          using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on tutup_buku         using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on deposit_mutasi     using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on penomoran          using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on langganan          using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on entitlement_override using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);
create policy isolasi_workspace on audit_log          using (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid) with check (workspace_id = nullif(current_setting('app.workspace_id', true), '')::uuid);

-- Peran aplikasi: non-pemilik, tanpa BYPASSRLS. Kata sandi disetel di luar migrasi (jangan di repo).
-- +goose StatementBegin
do $$
begin
  if not exists (select 1 from pg_roles where rolname = 'indekos_app') then
    create role indekos_app login nosuperuser nocreatedb nocreaterole nobypassrls;
  end if;
end $$;
-- +goose StatementEnd

grant usage on schema public to indekos_app;
grant select on workspace, akun, pengaturan_platform, paket, paket_fitur to indekos_app;
grant select, insert on audit_log, transaksi to indekos_app;
grant select, insert, update, delete on
  media, properti, tipe_kamar, kamar, penghuni, kontrak, booking, kamar_okupansi,
  rekening_kas, kategori_transaksi, tagihan, tagihan_item, pembayaran, pembayaran_alokasi,
  tutup_buku, deposit_mutasi, penomoran, langganan, entitlement_override
  to indekos_app;
grant select on v_kamar_status, v_tagihan, v_deposit_saldo, v_saldo_rekening to indekos_app;
grant execute on function nomor_berikut(uuid, text, int) to indekos_app;

-- +goose Down
revoke execute on function nomor_berikut(uuid, text, int) from indekos_app;
revoke all on v_kamar_status, v_tagihan, v_deposit_saldo, v_saldo_rekening from indekos_app;
revoke all on
  workspace, akun, pengaturan_platform, paket, paket_fitur, audit_log, transaksi,
  media, properti, tipe_kamar, kamar, penghuni, kontrak, booking, kamar_okupansi,
  rekening_kas, kategori_transaksi, tagihan, tagihan_item, pembayaran, pembayaran_alokasi,
  tutup_buku, deposit_mutasi, penomoran, langganan, entitlement_override
  from indekos_app;
revoke usage on schema public from indekos_app;

drop policy isolasi_workspace on audit_log;
drop policy isolasi_workspace on entitlement_override;
drop policy isolasi_workspace on langganan;
drop policy isolasi_workspace on penomoran;
drop policy isolasi_workspace on deposit_mutasi;
drop policy isolasi_workspace on tutup_buku;
drop policy isolasi_workspace on transaksi;
drop policy isolasi_workspace on pembayaran_alokasi;
drop policy isolasi_workspace on pembayaran;
drop policy isolasi_workspace on tagihan_item;
drop policy isolasi_workspace on tagihan;
drop policy isolasi_workspace on kategori_transaksi;
drop policy isolasi_workspace on rekening_kas;
drop policy isolasi_workspace on kamar_okupansi;
drop policy isolasi_workspace on booking;
drop policy isolasi_workspace on kontrak;
drop policy isolasi_workspace on penghuni;
drop policy isolasi_workspace on kamar;
drop policy isolasi_workspace on tipe_kamar;
drop policy isolasi_workspace on properti;
drop policy isolasi_workspace on media;

alter table audit_log          disable row level security;
alter table entitlement_override disable row level security;
alter table langganan          disable row level security;
alter table penomoran          disable row level security;
alter table deposit_mutasi     disable row level security;
alter table tutup_buku         disable row level security;
alter table transaksi          disable row level security;
alter table pembayaran_alokasi disable row level security;
alter table pembayaran         disable row level security;
alter table tagihan_item       disable row level security;
alter table tagihan            disable row level security;
alter table kategori_transaksi disable row level security;
alter table rekening_kas       disable row level security;
alter table kamar_okupansi     disable row level security;
alter table booking            disable row level security;
alter table kontrak            disable row level security;
alter table penghuni           disable row level security;
alter table kamar              disable row level security;
alter table tipe_kamar         disable row level security;
alter table properti           disable row level security;
alter table media              disable row level security;
