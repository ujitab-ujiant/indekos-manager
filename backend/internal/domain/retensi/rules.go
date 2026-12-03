package retensi

import "time"

// HitungBatasWaktu menghitung tanggal potong untuk masing-masing kategori retensi.
// Jika suatu kategori dinonaktifkan, batas waktunya disetel sangat lampau agar tidak dipilih.
func HitungBatasWaktu(aturan []AturanKebijakan, sekarang time.Time) BatasPembersihan {
	jauh := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	b := BatasPembersihan{
		CutoffDisetujui: jauh,
		CutoffDitolak:   jauh,
		CutoffDraf:      jauh,
	}
	for _, a := range aturan {
		if !a.Aktif || a.MasaSimpanHari <= 0 {
			continue
		}
		cutoff := sekarang.UTC().Add(-time.Duration(a.MasaSimpanHari) * 24 * time.Hour)
		switch a.Jenis {
		case "verifikasi_disetujui":
			b.CutoffDisetujui = cutoff
		case "verifikasi_ditolak":
			b.CutoffDitolak = cutoff
		case "draf_pengajuan":
			b.CutoffDraf = cutoff
		}
	}
	return b
}
