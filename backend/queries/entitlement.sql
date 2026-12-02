-- name: AmbilPengaturanPlatform :one
select nilai from pengaturan_platform where kunci = $1;

-- name: AmbilLanggananAktifWorkspace :one
select * from langganan
where status = 'aktif' and (sampai is null or sampai > now())
order by mulai desc
limit 1;

-- name: AmbilFiturPaket :many
select fitur_kunci, batas from paket_fitur where paket_kunci = $1;

-- name: AmbilOverrideAktifWorkspace :many
select fitur_kunci, sampai from entitlement_override
where sampai is null or sampai > now();
