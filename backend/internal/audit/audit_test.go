package audit_test

import (
	"context"
	"errors"
	"testing"

	"indekos/backend/internal/audit"
	"indekos/backend/internal/store"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
)

func TestAuditLogAtomikDanIsolasiRLS(t *testing.T) {
	db := testdb.Siapkan(t)
	wsA, wsB := testdb.BuatDuaWorkspace(t, db)
	ctx := context.Background()

	// Catat audit pada wsA -> commit
	_, err := audit.Catat(ctx, db, audit.Entri{
		WorkspaceID: wsA,
		Aksi:        "uji.aksi_a",
		ObjekTipe:   "properti",
		ObjekID:     "prop-1",
		Sesudah:     map[string]string{"nama": "Kos A"},
		RequestID:   "req-a",
	})
	if err != nil {
		t.Fatalf("audit.Catat wsA: %v", err)
	}

	// Catat audit lalu rollback -> harus batal
	_ = db.WithWorkspaceTx(ctx, wsA, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if _, err := audit.CatatTx(ctx, q, audit.Entri{
			WorkspaceID: wsA,
			Aksi:        "uji.harus_batal",
		}); err != nil {
			return err
		}
		return errors.New("paksa rollback")
	})

	// Cek di wsA hanya ada 1 entri (bukan yang di-rollback)
	var jumlahA int
	if err := db.WithWorkspaceTx(ctx, wsA, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarAuditWorkspace(ctx, 20)
		if err != nil {
			return err
		}
		jumlahA = len(rows)
		if jumlahA != 1 || rows[0].Aksi != "uji.aksi_a" {
			t.Fatalf("audit wsA tidak sesuai: %+v", rows)
		}
		return nil
	}); err != nil {
		t.Fatalf("baca audit wsA: %v", err)
	}

	// Cek di wsB tidak melihat audit wsA (RLS)
	if err := db.WithWorkspaceTx(ctx, wsB, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarAuditWorkspace(ctx, 20)
		if err != nil {
			return err
		}
		if len(rows) != 0 {
			t.Fatalf("wsB tidak boleh melihat audit wsA, dapat %d baris", len(rows))
		}
		return nil
	}); err != nil {
		t.Fatalf("baca audit wsB: %v", err)
	}
}
