-- Kueri contoh fondasi (B0): membuktikan RLS + helper transaksi workspace.
-- workspace_id selalu diisi eksplisit; RLS (with check) menolak nilai yang
-- berbeda dari app.workspace_id transaksi.

-- name: BuatPropertiContoh :one
insert into properti (workspace_id, nama, slug)
values ($1, $2, $3)
returning *;

-- name: DaftarPropertiContoh :many
select * from properti order by nama;

-- name: HitungKamar :one
select count(*) from kamar;
