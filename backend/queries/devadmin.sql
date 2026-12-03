-- name: DaftarPengajuanDev :many
select p.id, p.akun_id, a.nama as pemohon_nama, coalesce(a.email::text, '')::text as pemohon_email,
  p.status, p.nama_ktp, p.jenis_pemilik, p.nomor_wa, p.nama_properti, p.alamat_properti,
  p.perkiraan_kamar, p.dikirim_at, p.diputuskan_at, p.created_at, p.updated_at
from pengajuan_owner p
join akun a on a.id = p.akun_id
where ($1::text = '' or p.status = $1)
  and p.status <> 'draf'
order by coalesce(p.dikirim_at, p.created_at) asc
limit $2;

-- name: AmbilPengajuanDevByID :one
select p.id, p.akun_id, a.nama as pemohon_nama, coalesce(a.email::text, '')::text as pemohon_email,
  p.workspace_id, p.status, p.nama_ktp, p.jenis_pemilik, p.alamat_domisili, p.nomor_wa,
  coalesce(p.ktp_hmac, '') as ktp_hmac, p.nama_properti, p.alamat_properti,
  p.perkiraan_kamar, p.kontak_properti, p.checklist, p.item_revisi, p.alasan_keputusan,
  p.catatan_internal, p.ditinjau_oleh, p.dikirim_at, p.diputuskan_at, p.berkas_dibersihkan_at,
  p.created_at, p.updated_at
from pengajuan_owner p
join akun a on a.id = p.akun_id
where p.id = $1
for update of p;

-- name: DaftarDokumenPengajuanAdmin :many
select id, pengajuan_id, jenis, path, mime, ukuran, sha256, dihapus_at, created_at
from pengajuan_dokumen
where pengajuan_id = $1 and dihapus_at is null
order by created_at asc;

-- name: CariDuplikatPengajuan :many
select id, status, nama_properti, alamat_properti, nomor_wa,
  (ktp_hmac = sqlc.narg('ktp_hmac'))::bool as ktp_sama,
  (nomor_wa <> '' and nomor_wa = sqlc.narg('nomor_wa'))::bool as wa_sama,
  (alamat_properti <> '' and lower(alamat_properti) = lower(sqlc.narg('alamat_properti')))::bool as alamat_sama
from pengajuan_owner
where id <> $1
  and status <> 'ditolak'
  and (
    (sqlc.narg('ktp_hmac')::text is not null and ktp_hmac = sqlc.narg('ktp_hmac'))
    or (sqlc.narg('nomor_wa')::text is not null and sqlc.narg('nomor_wa') <> '' and nomor_wa = sqlc.narg('nomor_wa'))
    or (sqlc.narg('alamat_properti')::text is not null and sqlc.narg('alamat_properti') <> '' and lower(alamat_properti) = lower(sqlc.narg('alamat_properti')))
  );

-- name: MulaiTinjauPengajuan :one
update pengajuan_owner
set status = 'sedang_ditinjau',
    ditinjau_oleh = $2,
    updated_at = now()
where id = $1 and status in ('menunggu_review','sedang_ditinjau')
returning id, status, ditinjau_oleh, updated_at;

-- name: PerbaruiChecklistPengajuan :execrows
update pengajuan_owner
set checklist = $2,
    catatan_internal = $3,
    updated_at = now()
where id = $1 and status in ('menunggu_review','sedang_ditinjau');

-- name: BuatWorkspaceAktif :one
insert into workspace (nama, status)
values ($1, 'aktif')
returning id, nama, status, created_at;

-- name: TambahOwnerWorkspace :exec
insert into keanggotaan_workspace (workspace_id, akun_id, peran_sistem, terkunci, status)
values ($1, $2, 'owner', true, 'aktif')
on conflict (workspace_id, akun_id) do update
set peran_sistem = 'owner',
    terkunci = true,
    status = 'aktif';

-- name: PutuskanPengajuanOwner :one
update pengajuan_owner
set status = $2,
    workspace_id = coalesce(sqlc.narg('workspace_id'), workspace_id),
    item_revisi = $3,
    alasan_keputusan = $4,
    catatan_internal = $5,
    ditinjau_oleh = $6,
    diputuskan_at = now(),
    updated_at = now()
where id = $1
returning id, akun_id, workspace_id, status, item_revisi, alasan_keputusan, diputuskan_at;

-- name: DaftarSemuaPengaturanPlatform :many
select kunci, nilai, diubah_oleh, updated_at
from pengaturan_platform
order by kunci asc;

-- name: SimpanPengaturanPlatform :one
insert into pengaturan_platform (kunci, nilai, diubah_oleh, updated_at)
values ($1, $2, $3, now())
on conflict (kunci) do update
set nilai = excluded.nilai,
    diubah_oleh = excluded.diubah_oleh,
    updated_at = now()
returning kunci, nilai, diubah_oleh, updated_at;
