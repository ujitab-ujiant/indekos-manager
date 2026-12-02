// Package jobs mengelola klien dan worker antrean River di atas PostgreSQL.
package jobs

import (
	"errors"
	"log/slog"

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
	}
	return river.NewClient(riverpgxv5.New(pool), cfg)
}

// DaftarWorkerDasar mendaftarkan worker bawaan tahap B0.
func DaftarWorkerDasar(logger *slog.Logger, onContoh func(ContohAuditArgs)) *river.Workers {
	workers := river.NewWorkers()
	river.AddWorker(workers, &ContohAuditWorker{
		logger: logger,
		onWork: onContoh,
	})
	return workers
}
