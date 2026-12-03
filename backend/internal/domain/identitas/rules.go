package identitas

import (
	"net/mail"
	"strings"
	"time"
)

const (
	statusBadRequest = 400
)

// ValidasiEmail memeriksa format dasar email dan menormalkannya ke huruf kecil.
func ValidasiEmail(raw string) (string, error) {
	bersih := strings.TrimSpace(strings.ToLower(raw))
	if bersih == "" {
		return "", &GalatDomain{
			Status: statusBadRequest,
			Kode:   "validasi_gagal",
			Pesan:  "Alamat email wajib diisi",
		}
	}
	parsed, err := mail.ParseAddress(bersih)
	if err != nil || parsed.Address != bersih || !strings.Contains(bersih, ".") {
		return "", &GalatDomain{
			Status: statusBadRequest,
			Kode:   "validasi_gagal",
			Pesan:  "Format alamat email tidak valid",
		}
	}
	return bersih, nil
}

// ValidasiPassword memastikan kata sandi memenuhi panjang minimum.
func ValidasiPassword(password string) error {
	if len(password) < 8 || len(password) > 128 {
		return &GalatDomain{
			Status: statusBadRequest,
			Kode:   "validasi_gagal",
			Pesan:  "Kata sandi harus 8 sampai 128 karakter",
		}
	}
	return nil
}

// NormalisasiKanal menyaring kanal sesi yang diizinkan (default web).
func NormalisasiKanal(raw string) (string, error) {
	k := strings.TrimSpace(strings.ToLower(raw))
	if k == "" {
		return KanalWeb, nil
	}
	if k != KanalWeb && k != KanalMobile {
		return "", &GalatDomain{
			Status: statusBadRequest,
			Kode:   "validasi_gagal",
			Pesan:  "Kanal sesi harus web atau mobile",
		}
	}
	return k, nil
}

// PeranPlatformSah memvalidasi sub-peran Dev Admin yang diizinkan.
func PeranPlatformSah(peran string) bool {
	return peran == PeranDevAdmin || peran == PeranDevVerifier || peran == PeranDevSupport
}

// ApakahTerkunci memeriksa apakah akun/IP sedang berada di masa penguncian sementara.
func ApakahTerkunci(terkunciSampai *time.Time, sekarang time.Time) bool {
	if terkunciSampai == nil {
		return false
	}
	return terkunciSampai.After(sekarang)
}

// Wajib2FA menentukan apakah akun wajib menggunakan 2FA berdasarkan peran platform atau keanggotaan Owner.
func Wajib2FA(peranPlatform string, adalahOwner bool) bool {
	return peranPlatform != "" || adalahOwner
}

// HitungStatusUndangan menurunkan status undangan dari timestamp penerimaan, pencabutan, dan kedaluwarsa.
func HitungStatusUndangan(diterimaAt, dicabutAt *time.Time, kedaluwarsaAt, sekarang time.Time) string {
	switch {
	case dicabutAt != nil:
		return "dicabut"
	case diterimaAt != nil:
		return "diterima"
	case !kedaluwarsaAt.After(sekarang):
		return "kedaluwarsa"
	default:
		return "menunggu"
	}
}
