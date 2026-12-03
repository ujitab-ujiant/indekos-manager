-- name: BuatUndangan :one
insert into undangan (
  workspace_id, jenis, tujuan_nama, tujuan_email, tujuan_telepon,
  peran_label, token_hash, dibuat_oleh, kedaluwarsa_at
)
values (
  $1, $2, $3, sqlc.narg('tujuan_email')::text::citext, sqlc.narg('tujuan_telepon'),
  $4, $5, $6, $7
)
returning id, workspace_id, jenis, tujuan_nama, coalesce(tujuan_email::text, '')::text as tujuan_email,
  coalesce(tujuan_telepon, '') as tujuan_telepon, peran_label, dibuat_oleh, diterima_oleh,
  kedaluwarsa_at, diterima_at, dicabut_at, created_at;

-- name: DaftarUndanganWorkspace :many
select id, workspace_id, jenis, tujuan_nama, coalesce(tujuan_email::text, '')::text as tujuan_email,
  coalesce(tujuan_telepon, '') as tujuan_telepon, peran_label, dibuat_oleh, diterima_oleh,
  kedaluwarsa_at, diterima_at, dicabut_at, created_at
from undangan
order by created_at desc
limit $1;

-- name: CabutUndangan :execrows
update undangan
set dicabut_at = now()
where id = $1 and dicabut_at is null and diterima_at is null;

-- name: AmbilUndanganByHashForUpdate :one
select u.id, u.workspace_id, w.nama as workspace_nama, u.jenis, u.tujuan_nama,
  coalesce(u.tujuan_email::text, '')::text as tujuan_email,
  coalesce(u.tujuan_telepon, '') as tujuan_telepon,
  u.peran_label, u.dibuat_oleh, u.diterima_oleh, u.kedaluwarsa_at, u.diterima_at, u.dicabut_at, u.created_at
from undangan u
join workspace w on w.id = u.workspace_id
where u.token_hash = $1
for update of u;

-- name: TandaiUndanganDiterima :execrows
update undangan
set diterima_oleh = $2,
    diterima_at = now()
where id = $1 and diterima_at is null and dicabut_at is null;

-- name: TambahKeanggotaanStafViaAdmin :exec
insert into keanggotaan_workspace (workspace_id, akun_id, peran_sistem, terkunci, status)
values ($1, $2, 'staf', false, 'aktif')
on conflict (workspace_id, akun_id) do update
set status = 'aktif';
