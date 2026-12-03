package jobs

import (
	"context"
	"log/slog"

	"indekos/backend/internal/mail"

	"github.com/riverqueue/river"
)

// KirimEmailArgs adalah payload job pengiriman email transaksional.
// Token atau tautan hanya dibentuk saat enqueue oleh service; worker tidak mencatat isi pesan di log.
type KirimEmailArgs struct {
	Kepada    string `json:"kepada"`
	Subjek    string `json:"subjek"`
	TeksPolos string `json:"teks_polos"`
}

func (KirimEmailArgs) Kind() string { return "kirim_email" }

// KirimEmailWorker mengirim email melalui mail.Pengirim.
type KirimEmailWorker struct {
	river.WorkerDefaults[KirimEmailArgs]
	pengirim mail.Pengirim
	logger   *slog.Logger
}

func (w *KirimEmailWorker) Work(ctx context.Context, job *river.Job[KirimEmailArgs]) error {
	if w.pengirim == nil {
		if w.logger != nil {
			w.logger.WarnContext(ctx, "pengirim email belum dikonfigurasi, job dilewati", "job_id", job.ID)
		}
		return nil
	}
	if err := w.pengirim.Kirim(ctx, mail.Pesan{
		Kepada:    job.Args.Kepada,
		Subjek:    job.Args.Subjek,
		TeksPolos: job.Args.TeksPolos,
	}); err != nil {
		if w.logger != nil {
			w.logger.ErrorContext(ctx, "gagal mengirim email", "job_id", job.ID, "err", err)
		}
		return err
	}
	if w.logger != nil {
		w.logger.InfoContext(ctx, "email transaksional terkirim", "job_id", job.ID)
	}
	return nil
}
