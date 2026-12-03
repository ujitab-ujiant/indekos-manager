// Package retensi menjalankan pembersihan berkas verifikasi dan draf yang melewati masa simpan.
package retensi

import "time"

type AturanKebijakan struct {
	Jenis          string
	MasaSimpanHari int32
	Aktif          bool
}

type BatasPembersihan struct {
	CutoffDisetujui time.Time
	CutoffDitolak   time.Time
	CutoffDraf      time.Time
}
