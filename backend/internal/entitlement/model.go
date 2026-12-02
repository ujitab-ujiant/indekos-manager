// Package entitlement memeriksa hak akses fitur dan batas paket workspace
// berdasarkan pengaturan_platform, langganan, paket_fitur, dan override.
package entitlement

import (
	"fmt"
	"net/http"
	"time"
)

const (
	ModeGratisPenuh = "gratis_penuh"
	ModeBerbayar    = "berbayar"

	KodeFiturBerbayar = "fitur_berbayar"
	KodeBatasPaket    = "batas_paket"
)

// Error merepresentasikan penolakan entitlement (HTTP 402 Payment Required).
type Error struct {
	Kode   string
	Pesan  string
	Detail map[string]any
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Kode, e.Pesan)
}

// StatusHTTP mengembalikan 402 sesuai spesifikasi SAAS-PAKET-DAN-FITUR.md.
func (e *Error) StatusHTTP() int {
	return http.StatusPaymentRequired
}

// FiturPaket menyimpan fitur yang termasuk di paket beserta batasnya (kosong = tanpa batas).
type FiturPaket struct {
	Batas map[string]int64
}

// Override menyimpan pembukaan fitur sementara atau permanen untuk satu workspace.
type Override struct {
	Sampai *time.Time
}

// SnapshotWorkspace adalah data mentah yang dipakai aturan murni untuk memutuskan akses.
type SnapshotWorkspace struct {
	PlanMode     string
	GratisSampai *time.Time
	PaketKunci   string
	FiturPaket   map[string]FiturPaket
	Overrides    map[string]Override
}
