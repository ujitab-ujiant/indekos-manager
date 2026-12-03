-- name: DaftarKebijakanRetensi :many
select jenis, masa_simpan_hari, keterangan, aktif, updated_at
from kebijakan_retensi
order by jenis asc;

-- name: UbahKebijakanRetensi :one
update kebijakan_retensi
set masa_simpan_hari = $2,
    aktif = $3,
    updated_at = now()
where jenis = $1
returning jenis, masa_simpan_hari, keterangan, aktif, updated_at;

-- name: DaftarPengajuanSiapRetensi :many
select id, status, diputuskan_at, updated_at
from pengajuan_owner
where berkas_dibersihkan_at is null
  and (
    (status = 'disetujui' and diputuskan_at is not null and diputuskan_at <= $1)
    or (status = 'ditolak' and diputuskan_at is not null and diputuskan_at <= $2)
    or (status = 'draf' and updated_at <= $3)
  )
order by created_at asc
limit $4;

-- name: TandaiDokumenDihapusRetensi :exec
update pengajuan_dokumen
set dihapus_at = now()
where id = $1 and dihapus_at is null;

-- name: TandaiPengajuanDibersihkan :exec
update pengajuan_owner
set berkas_dibersihkan_at = now(),
    updated_at = now()
where id = $1 and berkas_dibersihkan_at is null;
