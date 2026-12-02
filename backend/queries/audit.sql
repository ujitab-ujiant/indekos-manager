-- name: CatatAudit :one
insert into audit_log (workspace_id, akun_id, aksi, objek_tipe, objek_id, sebelum, sesudah, ip, request_id)
values (
  $1,
  sqlc.narg('akun_id'),
  $2,
  sqlc.narg('objek_tipe'),
  sqlc.narg('objek_id'),
  sqlc.narg('sebelum'),
  sqlc.narg('sesudah'),
  sqlc.narg('ip'),
  sqlc.narg('request_id')
)
returning id;

-- name: DaftarAuditWorkspace :many
select * from audit_log order by created_at desc limit $1;
