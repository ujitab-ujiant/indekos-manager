package jobs

import (
	"context"
	"log/slog"

	"github.com/riverqueue/river"
)

// ContohAuditArgs adalah payload job contoh untuk memverifikasi transactional enqueue.
type ContohAuditArgs struct {
	WorkspaceID string `json:"workspace_id"`
	Pesan       string `json:"pesan"`
}

func (ContohAuditArgs) Kind() string { return "contoh_audit" }

// ContohAuditWorker memproses job contoh tanpa mencatat data sensitif.
type ContohAuditWorker struct {
	river.WorkerDefaults[ContohAuditArgs]
	logger *slog.Logger
	onWork func(ContohAuditArgs)
}

func (w *ContohAuditWorker) Work(ctx context.Context, job *river.Job[ContohAuditArgs]) error {
	if w.logger != nil {
		w.logger.InfoContext(ctx, "job contoh diproses",
			"job_id", job.ID,
			"workspace_id", job.Args.WorkspaceID,
		)
	}
	if w.onWork != nil {
		w.onWork(job.Args)
	}
	return nil
}
