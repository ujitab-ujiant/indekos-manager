// Package contoh menunjukkan pola fitur sesuai AGENTS.md:
// model.go (tipe), rules.go (aturan murni tanpa store/HTTP), service.go (transaksi + enqueue).
package contoh

import "github.com/jackc/pgx/v5/pgtype"

// InputBuatProperti adalah masukan pembuatan properti contoh di dalam transaksi workspace.
type InputBuatProperti struct {
	WorkspaceID pgtype.UUID
	Nama        string
	Slug        string
	RequestID   string
}
