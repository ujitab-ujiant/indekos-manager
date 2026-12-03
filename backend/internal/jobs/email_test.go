package jobs

import (
	"context"
	"testing"
	"time"

	"indekos/backend/internal/mail"

	"github.com/riverqueue/river"
)

func TestKirimEmailDanRetensiWorker(t *testing.T) {
	rec := &mail.Recorder{}
	ew := &KirimEmailWorker{pengirim: rec}
	err := ew.Work(context.Background(), &river.Job[KirimEmailArgs]{
		Args: KirimEmailArgs{
			Kepada:    "uji@example.invalid",
			Subjek:    "Tes Subjek",
			TeksPolos: "Isi tes",
		},
	})
	if err != nil {
		t.Fatalf("KirimEmailWorker.Work gagal: %v", err)
	}
	if len(rec.Semua()) != 1 || rec.Semua()[0].Kepada != "uji@example.invalid" {
		t.Fatalf("email tidak terkirim ke recorder: %+v", rec.Semua())
	}

	dipanggil := false
	rw := &PembersihanRetensiWorker{
		jalankan: func(_ context.Context, _ time.Time) (int, error) {
			dipanggil = true
			return 2, nil
		},
	}
	if err := rw.Work(context.Background(), &river.Job[PembersihanRetensiArgs]{}); err != nil || !dipanggil {
		t.Fatalf("PembersihanRetensiWorker.Work gagal: dipanggil=%v err=%v", dipanggil, err)
	}
}
