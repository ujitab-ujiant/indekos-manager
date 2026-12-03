package mail

import (
	"context"
	"sync"
)

// Recorder merekam seluruh email keluar di memori untuk pengujian tanpa SMTP.
type Recorder struct {
	mu    sync.Mutex
	Pesan []Pesan
}

func (r *Recorder) Kirim(_ context.Context, p Pesan) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Pesan = append(r.Pesan, p)
	return nil
}

// Semua mengembalikan salinan daftar pesan yang terekam.
func (r *Recorder) Semua() []Pesan {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Pesan, len(r.Pesan))
	copy(out, r.Pesan)
	return out
}
