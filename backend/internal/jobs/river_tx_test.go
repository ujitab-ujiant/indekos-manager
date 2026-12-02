package jobs_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"indekos/backend/internal/domain/contoh"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
)

func TestRiverEnqueueAtomikDenganTransaksi(t *testing.T) {
	db := testdb.Siapkan(t)
	wsA, _ := testdb.BuatDuaWorkspace(t, db)
	ctx := context.Background()

	diproses := make(chan jobs.ContohAuditArgs, 4)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	workers := jobs.DaftarWorkerDasar(logger, func(a jobs.ContohAuditArgs) {
		diproses <- a
	})

	riverClient, err := jobs.NewClient(db.AppPool, workers, logger, true)
	if err != nil {
		t.Fatalf("jobs.NewClient: %v", err)
	}
	if err := riverClient.Start(ctx); err != nil {
		t.Fatalf("riverClient.Start: %v", err)
	}
	t.Cleanup(func() {
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = riverClient.Stop(shutCtx)
	})

	svc := contoh.NewService(db, riverClient)
	wsStr := tenant.FormatUUID(wsA)

	// 1. Transaksi di-rollback setelah InsertTx -> properti batal DAN tidak ada job masuk.
	slugBatal := "kos-batal-" + wsStr[:8]
	_, errRollback := svc.BuatPropertiDenganJob(ctx, contoh.InputBuatProperti{
		WorkspaceID: wsA,
		Nama:        "Kos Batal",
		Slug:        slugBatal,
	}, func() error {
		return errors.New("simulasi gagal setelah InsertTx")
	})
	if errRollback == nil {
		t.Fatal("transaksi rollback harus mengembalikan error")
	}

	var jumlahProp, jumlahJobBatal int
	if err := db.WithAdminTx(ctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, "select count(*) from properti where workspace_id = $1 and slug = $2", wsA, slugBatal).Scan(&jumlahProp); err != nil {
			return err
		}
		return tx.QueryRow(ctx, "select count(*) from river_job where kind = 'contoh_audit' and args->>'workspace_id' = $1 and args->>'pesan' like $2",
			wsStr, "%"+slugBatal+"%").Scan(&jumlahJobBatal)
	}); err != nil {
		t.Fatalf("verifikasi rollback: %v", err)
	}
	if jumlahProp != 0 || jumlahJobBatal != 0 {
		t.Fatalf("rollback gagal: properti=%d job=%d, ingin keduanya 0", jumlahProp, jumlahJobBatal)
	}

	// 2. Transaksi di-commit -> properti tersimpan DAN job dieksekusi worker.
	slugSukses := "kos-sukses-" + wsStr[:8]
	prop, err := svc.BuatPropertiDenganJob(ctx, contoh.InputBuatProperti{
		WorkspaceID: wsA,
		Nama:        "Kos Sukses",
		Slug:        slugSukses,
		RequestID:   "req-river-ok",
	}, nil)
	if err != nil {
		t.Fatalf("BuatPropertiDenganJob sukses: %v", err)
	}
	if prop.Slug != slugSukses {
		t.Fatalf("slug=%q, ingin %q", prop.Slug, slugSukses)
	}

	deadline := time.After(10 * time.Second)
	for {
		select {
		case got := <-diproses:
			if got.WorkspaceID == wsStr && got.Pesan == "properti dibuat: "+slugSukses {
				return
			}
		case <-deadline:
			t.Fatal("timeout menunggu worker River memproses ContohAuditArgs")
		}
	}
}
