// Package storage mendefinisikan antarmuka penyimpanan berkas privat yang
// dapat ditukar antara driver lokal (dev) dan object storage S3-compatible (prod).
package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrTidakDitemukan      = errors.New("berkas tidak ditemukan")
	ErrKunciTidakValid     = errors.New("kunci berkas tidak valid")
	ErrTandaTanganTidakSah = errors.New("tanda tangan URL tidak sah atau kedaluwarsa")
)

// Penyimpanan adalah kontrak penyimpanan berkas privat.
type Penyimpanan interface {
	Simpan(ctx context.Context, kunci string, r io.Reader) (int64, error)
	Buka(ctx context.Context, kunci string) (io.ReadCloser, error)
	Hapus(ctx context.Context, kunci string) error
	URLBertandaTangan(ctx context.Context, kunci string, ttl time.Duration) (string, error)
	VerifikasiTandaTangan(kunci string, expUnix int64, sig string, sekarang time.Time) error
}
