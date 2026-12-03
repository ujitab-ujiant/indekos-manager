package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// SandiKolom mengenkripsi dan mendekripsi kolom sensitif (nomor KTP, secret TOTP) dengan AES-256-GCM.
type SandiKolom struct {
	aead    cipher.AEAD
	hmacKey []byte
}

// NewSandiKolom memvalidasi kunci AES-256 (64 char hex = 32 byte) dan kunci HMAC KTP (min 32 char).
func NewSandiKolom(aesHexKey, hmacSecret string) (*SandiKolom, error) {
	raw, err := hex.DecodeString(strings.TrimSpace(aesHexKey))
	if err != nil || len(raw) != 32 {
		return nil, errors.New("kunci enkripsi kolom harus hex 64 karakter (32 byte)")
	}
	if len(hmacSecret) < 32 {
		return nil, errors.New("kunci HMAC KTP minimal 32 karakter")
	}
	blk, err := aes.NewCipher(raw)
	if err != nil {
		return nil, fmt.Errorf("aes cipher: %w", err)
	}
	aead, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, fmt.Errorf("aes gcm: %w", err)
	}
	return &SandiKolom{
		aead:    aead,
		hmacKey: []byte(hmacSecret),
	}, nil
}

// Enkripsi menghasilkan nonce || ciphertext AES-GCM.
func (s *SandiKolom) Enkripsi(plaintext []byte) ([]byte, error) {
	if s == nil {
		return nil, errors.New("sandi kolom belum siap")
	}
	nonce := make([]byte, s.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("acak nonce gcm: %w", err)
	}
	return s.aead.Seal(nonce, nonce, plaintext, nil), nil
}

// Dekripsi membuka ciphertext format nonce || payload.
func (s *SandiKolom) Dekripsi(ciphertext []byte) ([]byte, error) {
	if s == nil {
		return nil, errors.New("sandi kolom belum siap")
	}
	ns := s.aead.NonceSize()
	if len(ciphertext) < ns {
		return nil, errors.New("ciphertext terlalu pendek")
	}
	return s.aead.Open(nil, ciphertext[:ns], ciphertext[ns:], nil)
}

// HMACKTP menghitung sidik jari deterministik nomor KTP untuk keunikan & deteksi duplikat
// tanpa menyimpan nomor KTP polos atau dapat dicari secara langsung.
func (s *SandiKolom) HMACKTP(nomorKTP string) string {
	mac := hmac.New(sha256.New, s.hmacKey)
	_, _ = mac.Write([]byte("ktp:v1:" + strings.TrimSpace(nomorKTP)))
	return hex.EncodeToString(mac.Sum(nil))
}

// HashToken menghitung SHA-256 hex untuk menyimpan token sekali pakai, refresh token, dan kode cadangan.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// TokenAcak membangkitkan token acak kriptografis berformat base64url tanpa padding.
func TokenAcak(nBytes int) (string, error) {
	if nBytes < 16 {
		nBytes = 32
	}
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("token acak: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// NormalisasiTelepon menyeragamkan nomor Indonesia (08..., 62..., +62...) menjadi +62...
// Mengembalikan error bila formatnya bukan angka telepon yang valid.
func NormalisasiTelepon(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("nomor telepon kosong")
	}
	var digits strings.Builder
	for i, r := range s {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		} else if r == '+' && i == 0 {
			continue
		} else if r == ' ' || r == '-' || r == '(' || r == ')' {
			continue
		} else {
			return "", errors.New("nomor telepon mengandung karakter tidak valid")
		}
	}
	num := digits.String()
	switch {
	case strings.HasPrefix(num, "0"):
		num = "62" + num[1:]
	case strings.HasPrefix(num, "62"):
	case strings.HasPrefix(num, "8"):
		num = "62" + num
	default:
		return "", errors.New("nomor telepon harus berawalan +62, 62, atau 08")
	}
	if len(num) < 10 || len(num) > 15 {
		return "", errors.New("panjang nomor telepon tidak valid")
	}
	return "+" + num, nil
}
