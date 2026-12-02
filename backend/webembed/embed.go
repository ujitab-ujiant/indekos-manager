// Package webembed menyematkan hasil build web (web/dist) ke dalam biner.
//
// Go melarang "../" pada //go:embed, jadi build produksi menyalin web/dist
// ke backend/webembed/dist sebelum "go build". Saat belum ada build web,
// folder hanya berisi .gitkeep dan server mengembalikan 503 yang aman.
package webembed

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// DistFS mengembalikan akar berkas web (isi folder dist).
func DistFS() (fs.FS, error) {
	return fs.Sub(dist, "dist")
}
