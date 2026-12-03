package retensi

import (
	"testing"
	"time"
)

func TestHitungBatasWaktu(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	b := HitungBatasWaktu([]AturanKebijakan{
		{Jenis: "verifikasi_disetujui", MasaSimpanHari: 30, Aktif: true},
		{Jenis: "verifikasi_ditolak", MasaSimpanHari: 14, Aktif: true},
		{Jenis: "draf_pengajuan", MasaSimpanHari: 30, Aktif: false},
	}, now)

	if !b.CutoffDisetujui.Equal(now.Add(-30 * 24 * time.Hour)) {
		t.Fatalf("cutoff disetujui salah: %v", b.CutoffDisetujui)
	}
	if !b.CutoffDitolak.Equal(now.Add(-14 * 24 * time.Hour)) {
		t.Fatalf("cutoff ditolak salah: %v", b.CutoffDitolak)
	}
	if b.CutoffDraf.Year() != 1970 {
		t.Fatalf("kebijakan nonaktif harus mengembalikan tahun 1970, dapat %v", b.CutoffDraf)
	}
}
