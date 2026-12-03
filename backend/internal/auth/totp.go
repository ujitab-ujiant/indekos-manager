package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/pquerna/otp/totp"
)

// PendaftaranTOTP berisi secret base32 dan URL otpauth:// untuk dipindai aplikasi authenticator.
type PendaftaranTOTP struct {
	SecretBase32 string
	URLOTPAuth   string
}

// BuatPendaftaranTOTP membuat secret TOTP baru untuk akun pengguna.
func BuatPendaftaranTOTP(penerbit, namaAkun string) (PendaftaranTOTP, error) {
	if penerbit == "" {
		penerbit = "Indekos"
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      penerbit,
		AccountName: namaAkun,
	})
	if err != nil {
		return PendaftaranTOTP{}, fmt.Errorf("buat kunci totp: %w", err)
	}
	return PendaftaranTOTP{
		SecretBase32: key.Secret(),
		URLOTPAuth:   key.URL(),
	}, nil
}

// ValidasiKodeTOTP memeriksa kode 6 digit terhadap secret dengan toleransi ±1 langkah waktu (30 detik).
func ValidasiKodeTOTP(kode, secretBase32 string, sekarang time.Time) bool {
	bersih := strings.TrimSpace(kode)
	if len(bersih) != 6 {
		return false
	}
	ok, err := totp.ValidateCustom(bersih, secretBase32, sekarang.UTC(), totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    6,
	})
	return err == nil && ok
}

// BuatKodeCadangan membangkitkan sejumlah kode pemulihan 2FA sekali pakai berformat XXXX-XXXX.
func BuatKodeCadangan(jumlah int) ([]string, error) {
	if jumlah <= 0 {
		jumlah = 8
	}
	hasil := make([]string, 0, jumlah)
	for i := 0; i < jumlah; i++ {
		var b [4]byte
		if _, err := rand.Read(b[:]); err != nil {
			return nil, fmt.Errorf("acak kode cadangan: %w", err)
		}
		h := strings.ToUpper(hex.EncodeToString(b[:]))
		hasil = append(hasil, h[:4]+"-"+h[4:])
	}
	return hasil, nil
}
