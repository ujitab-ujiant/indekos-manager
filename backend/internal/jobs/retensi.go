package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
)

// PembersihanRetensiArgs memicu pembersihan berkas verifikasi/draf kedaluwarsa secara idempoten.
type PembersihanRetensiArgs struct{}

func (PembersihanRetensiArgs) Kind() string { return "pembersihan_retensi" }

// PembersihRetensi adalah callback idempoten yang dijalankan oleh worker retensi.
type PembersihRetensi func(ctx context.Context, sekarang time.Time) (int, error)

// PembersihanRetensiWorker menjalankan pembersihan retensi terjadwal.
type PembersihanRetensiWorker struct {
	river.WorkerDefaults[PembersihanRetensiArgs]
	jalankan PembersihRetensi
	logger   *slog.Logger
}

func (w *PembersihanRetensiWorker) Work(ctx context.Context, job *river.Job[PembersihanRetensiArgs]) error {
	if w.jalankan == nil {
		return nil
	}
	jumlah, err := w.jalankan(ctx, time.Now().UTC())
	if err != nil {
		if w.logger != nil {
			w.logger.ErrorContext(ctx, "job retensi berkas gagal", "job_id", job.ID, "err", err)
		}
		return err
	}
	if w.logger != nil {
		w.logger.InfoContext(ctx, "job retensi berkas selesai", "job_id", job.ID, "pengajuan_dibersihkan", jumlah)
	}
	return nil
}
