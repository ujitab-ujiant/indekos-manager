-- name: BuatAkun :one
insert into akun (nama, email, telepon, password_hash, status, peran_platform, email_terverifikasi_at)
values (
  $1,
  sqlc.narg('email')::text::citext,
  sqlc.narg('telepon'),
  sqlc.narg('password_hash'),
  $2,
  sqlc.narg('peran_platform'),
  sqlc.narg('email_terverifikasi_at')
)
returning id, nama, coalesce(email::text, '')::text as email, coalesce(telepon, '') as telepon,
  coalesce(password_hash, '') as password_hash, status, coalesce(peran_platform, '') as peran_platform,
  email_terverifikasi_at, created_at, updated_at;

-- name: AmbilAkunByID :one
select id, nama, coalesce(email::text, '')::text as email, coalesce(telepon, '') as telepon,
  coalesce(password_hash, '') as password_hash, status, coalesce(peran_platform, '') as peran_platform,
  email_terverifikasi_at, created_at, updated_at
from akun where id = $1;

-- name: AmbilAkunByEmail :one
select id, nama, coalesce(email::text, '')::text as email, coalesce(telepon, '') as telepon,
  coalesce(password_hash, '') as password_hash, status, coalesce(peran_platform, '') as peran_platform,
  email_terverifikasi_at, created_at, updated_at
from akun where email = $1::text::citext;

-- name: AmbilAkunByIdentitas :one
select a.id, a.nama, coalesce(a.email::text, '')::text as email, coalesce(a.telepon, '') as telepon,
  coalesce(a.password_hash, '') as password_hash, a.status, coalesce(a.peran_platform, '') as peran_platform,
  a.email_terverifikasi_at, a.created_at, a.updated_at
from akun_identitas ai
join akun a on a.id = ai.akun_id
where ai.jenis = sqlc.arg('jenis') and ai.nilai = sqlc.arg('nilai')::text::citext;

-- name: TandaiEmailTerverifikasi :exec
update akun
set email_terverifikasi_at = coalesce(email_terverifikasi_at, now()),
    updated_at = now()
where id = $1;

-- name: PerbaruiPasswordAkun :exec
update akun
set password_hash = $2,
    updated_at = now()
where id = $1;

-- name: TambahIdentitasAkun :one
insert into akun_identitas (akun_id, jenis, nilai, metode_verifikasi, terverifikasi_at)
values ($1, $2, $3::text::citext, $4, sqlc.narg('terverifikasi_at'))
on conflict (jenis, nilai) do update
set akun_id = excluded.akun_id
where false
returning id, akun_id, jenis, nilai::text as nilai, metode_verifikasi, terverifikasi_at, created_at;

-- name: SisipIdentitasAkun :exec
insert into akun_identitas (akun_id, jenis, nilai, metode_verifikasi, terverifikasi_at)
values (sqlc.arg('akun_id'), sqlc.arg('jenis'), sqlc.arg('nilai')::text::citext, sqlc.arg('metode_verifikasi'), sqlc.narg('terverifikasi_at'));

-- name: TandaiIdentitasEmailTerverifikasi :exec
update akun_identitas
set metode_verifikasi = 'email_smtp',
    terverifikasi_at = coalesce(terverifikasi_at, now())
where akun_id = $1 and jenis = 'email';

-- name: SisipTokenSekaliPakai :one
insert into token_sekali_pakai (akun_id, jenis, token_hash, kedaluwarsa_at)
values ($1, $2, $3, $4)
returning id, akun_id, jenis, token_hash, kedaluwarsa_at, dipakai_at, created_at;

-- name: AmbilTokenSekaliPakaiByHash :one
select id, akun_id, jenis, token_hash, kedaluwarsa_at, dipakai_at, created_at
from token_sekali_pakai
where token_hash = $1 and jenis = $2
for update;

-- name: TandaiTokenDipakai :execrows
update token_sekali_pakai
set dipakai_at = now()
where id = $1 and dipakai_at is null;

-- name: CabutTokenAktifJenis :exec
update token_sekali_pakai
set dipakai_at = now()
where akun_id = $1 and jenis = $2 and dipakai_at is null;

-- name: SisipSesiRefresh :one
insert into sesi_refresh (akun_id, keluarga_id, token_hash, user_agent, ip, kanal, kedaluwarsa_at, terakhir_dipakai_at)
values ($1, $2, $3, $4, sqlc.narg('ip'), $5, $6, now())
returning id, akun_id, keluarga_id, token_hash, digantikan_oleh, user_agent, ip, kanal, kedaluwarsa_at, dicabut_at, terakhir_dipakai_at, created_at;

-- name: AmbilSesiRefreshByHashForUpdate :one
select id, akun_id, keluarga_id, token_hash, digantikan_oleh, user_agent, ip, kanal, kedaluwarsa_at, dicabut_at, terakhir_dipakai_at, created_at
from sesi_refresh
where token_hash = $1
for update;

-- name: TandaiSesiDiganti :exec
update sesi_refresh
set digantikan_oleh = $2,
    dicabut_at = coalesce(dicabut_at, now()),
    terakhir_dipakai_at = now()
where id = $1;

-- name: CabutKeluargaSesi :exec
update sesi_refresh
set dicabut_at = coalesce(dicabut_at, now())
where keluarga_id = $1 and dicabut_at is null;

-- name: CabutSemuaSesiAkun :exec
update sesi_refresh
set dicabut_at = coalesce(dicabut_at, now())
where akun_id = $1 and dicabut_at is null;

-- name: CabutSatuSesiMilikAkun :execrows
update sesi_refresh
set dicabut_at = coalesce(dicabut_at, now())
where id = $1 and akun_id = $2 and dicabut_at is null;

-- name: DaftarSesiAktifAkun :many
select id, akun_id, keluarga_id, user_agent, ip, kanal, kedaluwarsa_at, terakhir_dipakai_at, created_at
from sesi_refresh
where akun_id = $1 and dicabut_at is null and kedaluwarsa_at > now()
order by coalesce(terakhir_dipakai_at, created_at) desc;

-- name: AmbilAkunTOTP :one
select akun_id, secret_terenkripsi, aktif, aktif_sejak, created_at
from akun_totp
where akun_id = $1;

-- name: SimpanAkunTOTP :exec
insert into akun_totp (akun_id, secret_terenkripsi, aktif, aktif_sejak)
values ($1, $2, false, null)
on conflict (akun_id) do update
set secret_terenkripsi = excluded.secret_terenkripsi,
    aktif = false,
    aktif_sejak = null;

-- name: AktifkanAkunTOTP :exec
update akun_totp
set aktif = true,
    aktif_sejak = coalesce(aktif_sejak, now())
where akun_id = $1;

-- name: HapusKodeCadanganAkun :exec
delete from akun_totp_cadangan where akun_id = $1;

-- name: SisipKodeCadangan :exec
insert into akun_totp_cadangan (akun_id, kode_hash) values ($1, $2);

-- name: PakaiKodeCadangan :execrows
update akun_totp_cadangan
set dipakai_at = now()
where akun_id = $1 and kode_hash = $2 and dipakai_at is null;

-- name: AmbilPercobaanLoginForUpdate :one
select id, kunci, gagal_berturut, terkunci_sampai, terakhir_coba_at
from percobaan_login
where kunci = $1
for update;

-- name: CatatGagalLogin :one
insert into percobaan_login (kunci, gagal_berturut, terkunci_sampai, terakhir_coba_at)
values ($1, 1, null, now())
on conflict (kunci) do update
set gagal_berturut = percobaan_login.gagal_berturut + 1,
    terakhir_coba_at = now(),
    terkunci_sampai = case
      when percobaan_login.gagal_berturut + 1 >= $2 then $3
      else percobaan_login.terkunci_sampai
    end
returning gagal_berturut, terkunci_sampai;

-- name: ResetGagalLogin :exec
delete from percobaan_login where kunci = $1;

-- name: DaftarKeanggotaanAkun :many
select kw.id, kw.workspace_id, w.nama as workspace_nama, w.status as workspace_status,
  kw.peran_sistem, kw.terkunci, kw.status
from keanggotaan_workspace kw
join workspace w on w.id = kw.workspace_id
where kw.akun_id = $1 and kw.status = 'aktif'
order by kw.created_at asc;

-- name: AmbilKeanggotaanWorkspace :one
select kw.id, kw.workspace_id, kw.akun_id, kw.peran_sistem, kw.terkunci, kw.status
from keanggotaan_workspace kw
where kw.workspace_id = $1 and kw.akun_id = $2;
