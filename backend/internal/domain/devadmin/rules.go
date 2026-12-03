package devadmin

import "strings"

func BolehBacaDev(peran string) bool {
	return peran == "dev_admin" || peran == "dev_verifier" || peran == "dev_support"
}

func BolehTinjauDev(peran string) bool {
	return peran == "dev_admin" || peran == "dev_verifier"
}

func BolehUbahPengaturan(peran string) bool {
	return peran == "dev_admin"
}

// ValidasiKeputusan memeriksa transisi status pengajuan Owner dan kelengkapan alasan/revisi.
func ValidasiKeputusan(statusSekarang, keputusan string, itemRevisi []string, alasan string) (string, error) {
	if statusSekarang != "menunggu_review" && statusSekarang != "sedang_ditinjau" {
		return "", &GalatDomain{
			Status: 409,
			Kode:   "transisi_tidak_sah",
			Pesan:  "Pengajuan dengan status " + statusSekarang + " tidak dapat diputuskan",
		}
	}
	switch keputusan {
	case KeputusanSetujui:
		return "disetujui", nil
	case KeputusanMintaRevisi:
		if len(itemRevisi) == 0 || strings.TrimSpace(alasan) == "" {
			return "", &GalatDomain{
				Status: 400,
				Kode:   "validasi_gagal",
				Pesan:  "Minta revisi wajib menyertakan daftar item dan pesan perbaikan",
			}
		}
		return "perlu_revisi", nil
	case KeputusanTolak:
		if strings.TrimSpace(alasan) == "" {
			return "", &GalatDomain{
				Status: 400,
				Kode:   "validasi_gagal",
				Pesan:  "Penolakan wajib menyertakan alasan",
			}
		}
		return "ditolak", nil
	default:
		return "", &GalatDomain{
			Status: 400,
			Kode:   "validasi_gagal",
			Pesan:  "Keputusan harus setujui, minta_revisi, atau tolak",
		}
	}
}

// ValidasiPengaturan memvalidasi kunci pengaturan_platform yang boleh diubah lewat konsol Dev Admin.
func ValidasiPengaturan(kunci string, nilai map[string]any) error {
	if nilai == nil {
		return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "Nilai pengaturan tidak boleh kosong"}
	}
	switch kunci {
	case "branding":
		for _, k := range []string{"nama", "slogan", "logo_url"} {
			if v, ok := nilai[k]; ok {
				if _, isStr := v.(string); !isStr {
					return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "Field " + k + " pada branding harus berupa teks"}
				}
			}
		}
	case "halaman_awal":
		if j, ok := nilai["judul"]; ok {
			if s, okStr := j.(string); !okStr || strings.TrimSpace(s) == "" {
				return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "Judul halaman awal harus berupa teks tidak kosong"}
			}
		}
	case "dokumen_verifikasi":
		if u, ok := nilai["ukuran_maks_bytes"]; ok {
			if f, okNum := u.(float64); !okNum || f <= 0 {
				return &GalatDomain{Status: 400, Kode: "validasi_gagal", Pesan: "ukuran_maks_bytes harus > 0"}
			}
		}
	case "plan_mode", "gratis_sampai":
		// Diperbolehkan untuk konfigurasi paket platform.
	default:
		return &GalatDomain{Status: 400, Kode: "kunci_tidak_dikenal", Pesan: "Kunci pengaturan platform tidak dikenali"}
	}
	return nil
}
