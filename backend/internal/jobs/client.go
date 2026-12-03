// Package jobs mengelola klien dan worker antrean River di atas PostgreSQL.
package jobs

import (
	"errors"
	"log/slog"
	"time"

	"indekos/backend/internal/mail"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
)

// NewClient membuat klien River. Jika runWorker true, antrean default diaktifkan;
// jika false, klien bertindak sebagai insert-only (cocok saat worker dipisah ke cmd/worker).
func NewClient(
	pool *pgxpool.Pool,
	workers *river.Workers,
	logger *slog.Logger,
	runWorker bool,
) (*river.Client[pgx.Tx], error) {
	return NewClientWithPeriodic(pool, workers, logger, runWorker, nil)
}

// NewClientWithPeriodic membuat klien River disertai jadwal periodic job bila worker aktif.
func NewClientWithPeriodic(
	pool *pgxpool.Pool,
	workers *river.Workers,
	logger *slog.Logger,
	runWorker bool,
	periodic []*river.PeriodicJob,
) (*river.Client[pgx.Tx], error) {
	if pool == nil {
		return nil, errors.New("pgxpool tidak boleh nil")
	}
	cfg := &river.Config{
		Logger:  logger,
		Workers: workers,
	}
	if runWorker {
		cfg.Queues = map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
		}
		if len(periodic) > 0 {
			cfg.PeriodicJobs = periodic
		}
	}
	return river.NewClient(riverpgxv5.New(pool), cfg)
}

// DaftarWorkerDasar mendaftarkan worker bawaan tahap B0.
func DaftarWorkerDasar(logger *slog.Logger, onContoh func(ContohAuditArgs)) *river.Workers {
	return DaftarWorker(logger, nil, nil, onContoh)
}

// DaftarWorker mendaftarkan seluruh worker latar belakang (contoh, email, retensi berkas).
func DaftarWorker(
	logger *slog.Logger,
	pengirim mail.Pengirim,
	pembersih PembersihRetensi,
	onContoh func(ContohAuditArgs),
) *river.Workers {
	workers := river.NewWorkers()
	river.AddWorker(workers, &ContohAuditWorker{
		logger: logger,
		onWork: onContoh,
	})
	river.AddWorker(workers, &KirimEmailWorker{
		pengirim: pengirim,
		logger:   logger,
	})
	river.AddWorker(workers, &PembersihanRetensiWorker{
		jalankan: pembersih,
		logger:   logger,
	})
	return workers
}

// JadwalRetensiHarian membuat jadwal harian pembersihan retensi dokumen verifikasi/draf.
func JadwalRetensiHarian() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(
			river.PeriodicInterval(24*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) {
				return PembersihanRetensiArgs{}, nil
			},
			&river.PeriodicJobOpts{RunOnStart: false},
		),
	}
}
