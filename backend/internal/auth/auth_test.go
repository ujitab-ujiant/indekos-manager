package auth

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
)

func TestPasswordArgon2idDanDummy(t *testing.T) {
	hash, err := HashPassword("SandiKuat#2026")
	if err != nil {
		t.Fatalf("HashPassword gagal: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") {
		t.Fatalf("format hash bukan argon2id: %q", hash)
	}
	if !VerifikasiPassword("SandiKuat#2026", hash) {
		t.Fatal("password benar seharusnya terverifikasi")
	}
	if VerifikasiPassword("salah-sekali", hash) {
		t.Fatal("password salah seharusnya ditolak")
	}
	if VerifikasiPassword("apapun", HashDummy()) {
		t.Fatal("HashDummy tidak boleh cocok dengan input uji")
	}
	if _, err := HashPassword("pendek"); err == nil {
		t.Fatal("password < 8 karakter seharusnya ditolak")
	}
}

func TestSandiKolomEnkripsiDekripsiDanHMACKTP(t *testing.T) {
	aesKey := strings.Repeat("ab", 32)
	hmacKey := strings.Repeat("rahasia-hmac-", 3)
	s, err := NewSandiKolom(aesKey, hmacKey)
	if err != nil {
		t.Fatalf("NewSandiKolom gagal: %v", err)
	}

	asal := []byte("3201010101900001")
	enc1, err := s.Enkripsi(asal)
	if err != nil {
		t.Fatalf("Enkripsi gagal: %v", err)
	}
	enc2, err := s.Enkripsi(asal)
	if err != nil {
		t.Fatalf("Enkripsi kedua gagal: %v", err)
	}
	if bytes.Equal(enc1, enc2) {
		t.Fatal("AES-GCM nonce acak harus menghasilkan ciphertext berbeda")
	}
	dec, err := s.Dekripsi(enc1)
	if err != nil {
		t.Fatalf("Dekripsi gagal: %v", err)
	}
	if !bytes.Equal(dec, asal) {
		t.Fatalf("dekripsi = %q, ingin %q", dec, asal)
	}

	h1 := s.HMACKTP("3201010101900001")
	h2 := s.HMACKTP(" 3201010101900001 ")
	h3 := s.HMACKTP("3201010101900002")
	if h1 == "" || h1 != h2 || h1 == h3 {
		t.Fatalf("HMACKTP tidak konsisten: %q %q %q", h1, h2, h3)
	}
}

func TestJWTAksesDanTantanganMFA(t *testing.T) {
	p, err := NewPembuatToken(strings.Repeat("jwt-secret-uji-", 3), "indekos-test")
	if err != nil {
		t.Fatalf("NewPembuatToken: %v", err)
	}
	now := time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)

	tok, exp, err := p.TerbitkanAkses("akun-1", "sesi-1", "dev_admin", true, now)
	if err != nil {
		t.Fatalf("TerbitkanAkses: %v", err)
	}
	if !exp.Equal(now.Add(15 * time.Minute)) {
		t.Fatalf("kedaluwarsa akses = %v, ingin +15m", exp)
	}
	k, err := p.Verifikasi(tok, JenisTokenAkses, now.Add(5*time.Minute))
	if err != nil {
		t.Fatalf("Verifikasi akses: %v", err)
	}
	if k.AkunID != "akun-1" || k.SesiID != "sesi-1" || k.PeranPlatform != "dev_admin" || !k.TOTPLolos {
		t.Fatalf("klaim akses tidak cocok: %+v", k)
	}
	if _, err := p.Verifikasi(tok, JenisTokenMFA, now); err == nil {
		t.Fatal("token akses tidak boleh lolos sebagai token MFA")
	}
	if _, err := p.Verifikasi(tok, JenisTokenAkses, now.Add(16*time.Minute)); err == nil {
		t.Fatal("token kedaluwarsa harus ditolak")
	}

	mfaTok, _, err := p.TerbitkanTantanganMFA("akun-2", "web", now)
	if err != nil {
		t.Fatalf("TerbitkanTantanganMFA: %v", err)
	}
	if _, err := p.Verifikasi(mfaTok, JenisTokenAkses, now); err == nil {
		t.Fatal("token MFA tidak boleh dipakai sebagai token akses")
	}
}

func TestTOTPDanNormalisasiTelepon(t *testing.T) {
	daftar, err := BuatPendaftaranTOTP("Indekos Uji", "pengelola@example.invalid")
	if err != nil {
		t.Fatalf("BuatPendaftaranTOTP: %v", err)
	}
	now := time.Now().UTC()
	kode, err := totp.GenerateCode(daftar.SecretBase32, now)
	if err != nil {
		t.Fatalf("totp.GenerateCode: %v", err)
	}
	if !ValidasiKodeTOTP(kode, daftar.SecretBase32, now) {
		t.Fatal("kode TOTP valid seharusnya diterima")
	}
	if ValidasiKodeTOTP("000000", daftar.SecretBase32, now) {
		// Sangat kecil kemungkinannya 000000 valid pada detik uji; cek secret lain bila kebetulan sama.
		if kode == "000000" {
			t.Skip("kebetulan kode aktif adalah 000000")
		}
		t.Fatal("kode TOTP salah seharusnya ditolak")
	}

	cad, err := BuatKodeCadangan(8)
	if err != nil || len(cad) != 8 {
		t.Fatalf("BuatKodeCadangan gagal: len=%d err=%v", len(cad), err)
	}

	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"081234567890", "+6281234567890", false},
		{"+62 812-3456-7890", "+6281234567890", false},
		{"6281234567890", "+6281234567890", false},
		{"08123", "", true},
		{"abc", "", true},
	}
	for _, tc := range cases {
		got, err := NormalisasiTelepon(tc.in)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("NormalisasiTelepon(%q) = (%q, %v), ingin (%q, err=%v)", tc.in, got, err, tc.want, tc.wantErr)
		}
	}
}
