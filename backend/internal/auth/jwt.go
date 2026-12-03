package auth

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	JenisTokenAkses = "akses"
	JenisTokenMFA   = "mfa"
)

// KlaimAkses menyimpan identitas terotentikasi pada JWT akses berumur pendek.
type KlaimAkses struct {
	AkunID        string `json:"sub"`
	SesiID        string `json:"sid,omitempty"`
	PeranPlatform string `json:"pp,omitempty"`
	TOTPLolos     bool   `json:"totp,omitempty"`
	Jenis         string `json:"jns"`
	jwt.RegisteredClaims
}

// PembuatToken menerbitkan dan memverifikasi JWT akses (15 menit) dan tantangan 2FA (5 menit).
type PembuatToken struct {
	secret []byte
	issuer string
}

func NewPembuatToken(secret, issuer string) (*PembuatToken, error) {
	if len(secret) < 32 {
		return nil, errors.New("secret JWT minimal 32 karakter")
	}
	if issuer == "" {
		issuer = "indekos"
	}
	return &PembuatToken{
		secret: []byte(secret),
		issuer: issuer,
	}, nil
}

// TerbitkanAkses membuat access token JWT berumur pendek (±15 menit).
func (p *PembuatToken) TerbitkanAkses(akunID, sesiID, peranPlatform string, totpLolos bool, sekarang time.Time) (string, time.Time, error) {
	exp := sekarang.UTC().Add(15 * time.Minute)
	return p.sign(KlaimAkses{
		AkunID:        akunID,
		SesiID:        sesiID,
		PeranPlatform: peranPlatform,
		TOTPLolos:     totpLolos,
		Jenis:         JenisTokenAkses,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   akunID,
			IssuedAt:  jwt.NewNumericDate(sekarang.UTC()),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}), exp, nil
}

// TerbitkanTantanganMFA membuat token tantangan sementara (±5 menit) khusus langkah /auth/masuk/2fa.
func (p *PembuatToken) TerbitkanTantanganMFA(akunID, sesiKandidatKanal string, sekarang time.Time) (string, time.Time, error) {
	exp := sekarang.UTC().Add(5 * time.Minute)
	return p.sign(KlaimAkses{
		AkunID: akunID,
		SesiID: sesiKandidatKanal, // membawa kanal ('web'|'mobile') untuk pembuatan sesi setelah 2FA
		Jenis:  JenisTokenMFA,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   akunID,
			IssuedAt:  jwt.NewNumericDate(sekarang.UTC()),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}), exp, nil
}

func (p *PembuatToken) sign(klaim KlaimAkses) string {
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, klaim)
	signed, err := tok.SignedString(p.secret)
	if err != nil {
		// HS256 dengan kunci slice []byte tidak gagal selama runtime normal.
		panic(fmt.Errorf("tandatangani jwt: %w", err))
	}
	return signed
}

// Verifikasi memeriksa tanda tangan, kedaluwarsa, dan jenis token ('akses' atau 'mfa').
func (p *PembuatToken) Verifikasi(tokenStr, jenisHarapan string, sekarang time.Time) (KlaimAkses, error) {
	if p == nil || tokenStr == "" {
		return KlaimAkses{}, errors.New("token kosong")
	}
	var klaim KlaimAkses
	parsed, err := jwt.ParseWithClaims(
		tokenStr,
		&klaim,
		func(t *jwt.Token) (any, error) {
			if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, fmt.Errorf("algoritma jwt tidak didukung: %v", t.Header["alg"])
			}
			return p.secret, nil
		},
		jwt.WithIssuer(p.issuer),
		jwt.WithTimeFunc(func() time.Time { return sekarang.UTC() }),
	)
	if err != nil || !parsed.Valid {
		return KlaimAkses{}, errors.New("token tidak valid atau kedaluwarsa")
	}
	if klaim.Jenis != jenisHarapan {
		return KlaimAkses{}, errors.New("jenis token tidak sesuai")
	}
	if klaim.AkunID == "" {
		return KlaimAkses{}, errors.New("subjek token kosong")
	}
	return klaim, nil
}
