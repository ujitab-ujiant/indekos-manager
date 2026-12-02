package storage

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Lokal mengimplementasikan Penyimpanan menggunakan sistem berkas lokal untuk dev.
type Lokal struct {
	baseDir string
	baseURL string
	secret  []byte
}

// NewLokal membuat driver penyimpanan lokal di dalam baseDir dengan secret HMAC.
func NewLokal(baseDir, baseURL, secret string) (*Lokal, error) {
	if baseDir == "" {
		return nil, errors.New("direktori penyimpanan lokal wajib diisi")
	}
	if len(secret) < 32 {
		return nil, errors.New("secret tanda tangan penyimpanan minimal 32 karakter")
	}
	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, fmt.Errorf("buat direktori penyimpanan: %w", err)
	}
	return &Lokal{
		baseDir: absDir,
		baseURL: strings.TrimRight(baseURL, "/"),
		secret:  []byte(secret),
	}, nil
}

func (l *Lokal) Simpan(_ context.Context, kunci string, r io.Reader) (int64, error) {
	target, err := l.resolvePath(kunci)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return 0, err
	}
	f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(target)
		return 0, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(target)
		return 0, closeErr
	}
	return n, nil
}

func (l *Lokal) Buka(_ context.Context, kunci string) (io.ReadCloser, error) {
	target, err := l.resolvePath(kunci)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(target)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrTidakDitemukan
	}
	return f, err
}

func (l *Lokal) Hapus(_ context.Context, kunci string) error {
	target, err := l.resolvePath(kunci)
	if err != nil {
		return err
	}
	err = os.Remove(target)
	if errors.Is(err, os.ErrNotExist) {
		return ErrTidakDitemukan
	}
	return err
}

func (l *Lokal) URLBertandaTangan(_ context.Context, kunci string, ttl time.Duration) (string, error) {
	bersih, err := validasiKunci(kunci)
	if err != nil {
		return "", err
	}
	if ttl <= 0 {
		return "", errors.New("ttl URL harus > 0")
	}
	exp := time.Now().UTC().Add(ttl).Unix()
	sig := l.sign(bersih, exp)

	q := url.Values{}
	q.Set("kunci", bersih)
	q.Set("exp", strconv.FormatInt(exp, 10))
	q.Set("sig", sig)
	return l.baseURL + "/media/signed?" + q.Encode(), nil
}

func (l *Lokal) VerifikasiTandaTangan(kunci string, expUnix int64, sig string, sekarang time.Time) error {
	bersih, err := validasiKunci(kunci)
	if err != nil {
		return ErrTandaTanganTidakSah
	}
	if sekarang.UTC().Unix() > expUnix {
		return ErrTandaTanganTidakSah
	}
	diharapkan := l.sign(bersih, expUnix)
	gotBytes, err := hex.DecodeString(sig)
	if err != nil {
		return ErrTandaTanganTidakSah
	}
	expBytes, _ := hex.DecodeString(diharapkan)
	if !hmac.Equal(gotBytes, expBytes) {
		return ErrTandaTanganTidakSah
	}
	return nil
}

func (l *Lokal) sign(kunci string, expUnix int64) string {
	mac := hmac.New(sha256.New, l.secret)
	_, _ = fmt.Fprintf(mac, "%s\n%d", kunci, expUnix)
	return hex.EncodeToString(mac.Sum(nil))
}

func (l *Lokal) resolvePath(kunci string) (string, error) {
	bersih, err := validasiKunci(kunci)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(l.baseDir, filepath.FromSlash(bersih))
	rel, err := filepath.Rel(l.baseDir, joined)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", ErrKunciTidakValid
	}
	return joined, nil
}

func validasiKunci(kunci string) (string, error) {
	if kunci == "" || strings.ContainsRune(kunci, 0) || strings.Contains(kunci, "\\") {
		return "", ErrKunciTidakValid
	}
	if strings.HasPrefix(kunci, "/") || filepath.IsAbs(kunci) {
		return "", ErrKunciTidakValid
	}
	// Tolak segmen "." atau ".." di mana pun sebelum dibersihkan.
	for _, seg := range strings.Split(kunci, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", ErrKunciTidakValid
		}
	}
	bersih := path.Clean(kunci)
	if bersih == "." || bersih == ".." || strings.HasPrefix(bersih, "../") {
		return "", ErrKunciTidakValid
	}
	return bersih, nil
}
