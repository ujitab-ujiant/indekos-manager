package onboarding

import (
	"slices"
	"strings"
)

// ValidasiDraf memeriksa bentuk dasar input draf onboarding Owner.
func ValidasiDraf(in InputSimpanDraf) error {
	if in.JenisPemilik != "perorangan" && in.JenisPemilik != "badan_usaha" {
		return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "Jenis pemilik harus perorangan atau badan_usaha"}
	}
	if in.PerkiraanKamar < 0 {
		return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "Perkiraan jumlah kamar tidak boleh negatif"}
	}
	if strings.TrimSpace(in.NomorKTP) != "" {
		if err := ValidasiNomorKTP(in.NomorKTP); err != nil {
			return err
		}
	}
	return nil
}

// ValidasiNomorKTP memastikan nomor NIK terdiri dari tepat 16 digit angka.
func ValidasiNomorKTP(raw string) error {
	bersih := strings.TrimSpace(raw)
	if len(bersih) != 16 {
		return &GalatDomain{Status: 400, Kode: "ktp_tidak_valid", Pesan: "Nomor KTP harus 16 digit"}
	}
	for i := 0; i < len(bersih); i++ {
		if bersih[i] < '0' || bersih[i] > '9' {
			return &GalatDomain{Status: 400, Kode: "ktp_tidak_valid", Pesan: "Nomor KTP hanya boleh berisi angka"}
		}
	}
	return nil
}

// JenisDokumenSah memvalidasi kategori dokumen verifikasi.
func JenisDokumenSah(jenis string) bool {
	return jenis == DokPasFoto || jenis == DokKTP || jenis == DokFotoDepan || jenis == DokBuktiKepemilikan
}

// ValidasiBerkas memeriksa ukuran dan tipe MIME riil berkas sebelum disimpan.
func ValidasiBerkas(jenis, detectedMIME string, ukuran int64, aturan AturanDokumenVerifikasi) (string, error) {
	if !JenisDokumenSah(jenis) {
		return "", &GalatDomain{Status: 400, Kode: "jenis_dokumen_salah", Pesan: "Jenis dokumen tidak dikenali"}
	}
	if ukuran <= 0 {
		return "", &GalatDomain{Status: 400, Kode: "berkas_kosong", Pesan: "Berkas unggahan kosong"}
	}
	maks := aturan.UkuranMaksBytes
	if maks <= 0 {
		maks = MaksUploadDefaultBytes
	}
	if ukuran > maks {
		return "", &GalatDomain{Status: 400, Kode: "berkas_terlalu_besar", Pesan: "Ukuran berkas melebihi batas maksimal 5 MB"}
	}

	normMIME := strings.TrimSpace(strings.ToLower(strings.Split(detectedMIME, ";")[0]))
	diizinkan := aturan.MIMETerizinkan
	if len(diizinkan) == 0 {
		diizinkan = AturanDefault().MIMETerizinkan
	}
	if !slices.Contains(diizinkan, normMIME) {
		return "", &GalatDomain{Status: 400, Kode: "tipe_berkas_ditolak", Pesan: "Format berkas harus JPEG, PNG, atau PDF"}
	}
	switch normMIME {
	case "image/jpeg":
		return ".jpg", nil
	case "image/png":
		return ".png", nil
	case "application/pdf":
		return ".pdf", nil
	default:
		return ".bin", nil
	}
}

// ValidasiSiapKirim memverifikasi kelengkapan profil, properti, KTP, dan jumlah dokumen wajib sebelum masuk antrean review.
func ValidasiSiapKirim(p Pengajuan, docs []Dokumen, aturan AturanDokumenVerifikasi) error {
	if p.Status != StatusDraf && p.Status != StatusPerluRevisi {
		return &GalatDomain{Status: 409, Kode: "transisi_tidak_sah", Pesan: "Pengajuan dengan status saat ini tidak dapat dikirim"}
	}
	if strings.TrimSpace(p.NamaKTP) == "" ||
		strings.TrimSpace(p.AlamatDomisili) == "" ||
		strings.TrimSpace(p.NomorWA) == "" ||
		!p.KTPTerisi ||
		strings.TrimSpace(p.NamaProperti) == "" ||
		strings.TrimSpace(p.AlamatProperti) == "" ||
		p.PerkiraanKamar <= 0 {
		return &GalatDomain{Status: 400, Kode: "data_belum_lengkap", Pesan: "Lengkapi profil pemilik, nomor KTP, dan data properti sebelum mengirim"}
	}

	hitungan := make(map[string]int)
	for _, d := range docs {
		hitungan[d.Jenis]++
	}
	for _, w := range aturan.Wajib {
		if hitungan[w] == 0 {
			return &GalatDomain{
				Status: 400,
				Kode:   "dokumen_belum_lengkap",
				Pesan:  "Dokumen verifikasi wajib (" + w + ") belum diunggah",
			}
		}
	}
	minBukti := aturan.BuktiKepemilikanMin
	if minBukti <= 0 {
		minBukti = 1
	}
	maksBukti := aturan.BuktiKepemilikanMaks
	if maksBukti <= 0 {
		maksBukti = 5
	}
	jmlBukti := hitungan[DokBuktiKepemilikan]
	if jmlBukti < minBukti {
		return &GalatDomain{Status: 400, Kode: "dokumen_belum_lengkap", Pesan: "Unggah minimal 1 bukti kepemilikan properti"}
	}
	if jmlBukti > maksBukti {
		return &GalatDomain{Status: 400, Kode: "dokumen_berlebih", Pesan: "Jumlah bukti kepemilikan melebihi batas maksimal"}
	}
	return nil
}
