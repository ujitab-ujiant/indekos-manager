-- name: AmbilPengajuanOwnerTerbaru :one
select id, akun_id, workspace_id, status, nama_ktp, jenis_pemilik, alamat_domisili,
  nomor_wa, ktp_terenkripsi, coalesce(ktp_hmac, '') as ktp_hmac,
  nama_properti, alamat_properti, perkiraan_kamar, kontak_properti,
  checklist, item_revisi, alasan_keputusan, dikirim_at, diputuskan_at,
  berkas_dibersihkan_at, created_at, updated_at
from pengajuan_owner
where akun_id = $1
order by created_at desc
limit 1;

-- name: BuatPengajuanOwnerDraf :one
insert into pengajuan_owner (
  akun_id, status, nama_ktp, jenis_pemilik, alamat_domisili, nomor_wa,
  ktp_terenkripsi, ktp_hmac, nama_properti, alamat_properti, perkiraan_kamar, kontak_properti
)
values ($1, 'draf', $2, $3, $4, $5, $6, sqlc.narg('ktp_hmac'), $7, $8, $9, $10)
returning id, akun_id, workspace_id, status, nama_ktp, jenis_pemilik, alamat_domisili,
  nomor_wa, ktp_terenkripsi, coalesce(ktp_hmac, '') as ktp_hmac,
  nama_properti, alamat_properti, perkiraan_kamar, kontak_properti,
  checklist, item_revisi, alasan_keputusan, dikirim_at, diputuskan_at,
  berkas_dibersihkan_at, created_at, updated_at;

-- name: PerbaruiPengajuanOwnerDraf :one
update pengajuan_owner
set nama_ktp = $2,
    jenis_pemilik = $3,
    alamat_domisili = $4,
    nomor_wa = $5,
    ktp_terenkripsi = coalesce(sqlc.narg('ktp_terenkripsi'), ktp_terenkripsi),
    ktp_hmac = coalesce(sqlc.narg('ktp_hmac'), ktp_hmac),
    nama_properti = $6,
    alamat_properti = $7,
    perkiraan_kamar = $8,
    kontak_properti = $9,
    updated_at = now()
where id = $1 and status in ('draf','perlu_revisi')
returning id, akun_id, workspace_id, status, nama_ktp, jenis_pemilik, alamat_domisili,
  nomor_wa, ktp_terenkripsi, coalesce(ktp_hmac, '') as ktp_hmac,
  nama_properti, alamat_properti, perkiraan_kamar, kontak_properti,
  checklist, item_revisi, alasan_keputusan, dikirim_at, diputuskan_at,
  berkas_dibersihkan_at, created_at, updated_at;

-- name: DaftarDokumenPengajuan :many
select id, pengajuan_id, jenis, path, mime, ukuran, sha256, dihapus_at, created_at
from pengajuan_dokumen
where pengajuan_id = $1 and dihapus_at is null
order by created_at asc;

-- name: TambahDokumenPengajuan :one
insert into pengajuan_dokumen (pengajuan_id, jenis, path, mime, ukuran, sha256)
values ($1, $2, $3, $4, $5, $6)
returning id, pengajuan_id, jenis, path, mime, ukuran, sha256, dihapus_at, created_at;

-- name: AmbilDokumenPengajuanByID :one
select d.id, d.pengajuan_id, d.jenis, d.path, d.mime, d.ukuran, d.sha256, d.dihapus_at, d.created_at
from pengajuan_dokumen d
join pengajuan_owner p on p.id = d.pengajuan_id
where d.id = $1 and p.akun_id = $2 and p.status in ('draf','perlu_revisi');

-- name: HapusDokumenPengajuan :execrows
delete from pengajuan_dokumen where id = $1;

-- name: CekKTPHMACDipakaiLain :one
select count(*)::int
from pengajuan_owner
where ktp_hmac = $1
  and id <> $2
  and status in ('menunggu_review','sedang_ditinjau','disetujui');

-- name: KirimPengajuanOwner :one
update pengajuan_owner
set status = 'menunggu_review',
    dikirim_at = now(),
    updated_at = now()
where id = $1 and akun_id = $2 and status in ('draf','perlu_revisi')
returning id, akun_id, workspace_id, status, nama_ktp, jenis_pemilik, alamat_domisili,
  nomor_wa, ktp_terenkripsi, coalesce(ktp_hmac, '') as ktp_hmac,
  nama_properti, alamat_properti, perkiraan_kamar, kontak_properti,
  checklist, item_revisi, alasan_keputusan, dikirim_at, diputuskan_at,
  berkas_dibersihkan_at, created_at, updated_at;
