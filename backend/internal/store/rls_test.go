package store_test

import (
	"context"
	"strings"
	"testing"

	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestRLSIsolasiWorkspaceDanPool(t *testing.T) {
	db := testdb.Siapkan(t)
	wsA, wsB := testdb.BuatDuaWorkspace(t, db)
	ctx := context.Background()

	// Sisipkan 1 properti di WS A dan 1 properti di WS B lewat WithWorkspaceTx.
	if err := db.WithWorkspaceTx(ctx, wsA, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		_, err := q.BuatPropertiContoh(ctx, store.BuatPropertiContohParams{
			WorkspaceID: wsA,
			Nama:        "Kos A",
			Slug:        "kos-a-" + tenant.FormatUUID(wsA)[:8],
		})
		return err
	}); err != nil {
		t.Fatalf("buat properti wsA: %v", err)
	}

	if err := db.WithWorkspaceTx(ctx, wsB, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		_, err := q.BuatPropertiContoh(ctx, store.BuatPropertiContohParams{
			WorkspaceID: wsB,
			Nama:        "Kos B",
			Slug:        "kos-b-" + tenant.FormatUUID(wsB)[:8],
		})
		return err
	}); err != nil {
		t.Fatalf("buat properti wsB: %v", err)
	}

	// 1. Peran aplikasi (indekos_app) tanpa app.workspace_id -> melihat 0 baris.
	txTanpaWS, err := db.AppPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tanpa ws: %v", err)
	}
	var jmlTanpaWS int
	if err := txTanpaWS.QueryRow(ctx, "select count(*) from properti").Scan(&jmlTanpaWS); err != nil {
		_ = txTanpaWS.Rollback(ctx)
		t.Fatalf("query tanpa ws: %v", err)
	}
	_ = txTanpaWS.Rollback(ctx)
	if jmlTanpaWS != 0 {
		t.Fatalf("tanpa app.workspace_id harus melihat 0 baris, dapat %d", jmlTanpaWS)
	}

	// 2. WithWorkspaceTx(wsA) hanya melihat data WS A; WithWorkspaceTx(wsB) hanya WS B.
	for _, tc := range []struct {
		nama     string
		ws       pgtype.UUID
		wantNama string
	}{
		{nama: "workspace A", ws: wsA, wantNama: "Kos A"},
		{nama: "workspace B", ws: wsB, wantNama: "Kos B"},
	} {
		t.Run(tc.nama, func(t *testing.T) {
			if err := db.WithWorkspaceTx(ctx, tc.ws, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
				rows, err := q.DaftarPropertiContoh(ctx)
				if err != nil {
					return err
				}
				if len(rows) != 1 || rows[0].Nama != tc.wantNama {
					t.Fatalf("hasil=%+v, ingin 1 baris %q", rows, tc.wantNama)
				}
				return nil
			}); err != nil {
				t.Fatalf("WithWorkspaceTx: %v", err)
			}
		})
	}

	// 3. Tulis lintas workspace (menyisipkan workspace_id=wsB saat app.workspace_id=wsA) ditolak RLS.
	errSilang := db.WithWorkspaceTx(ctx, wsA, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		_, err := q.BuatPropertiContoh(ctx, store.BuatPropertiContohParams{
			WorkspaceID: wsB,
			Nama:        "Kos Silang",
			Slug:        "kos-silang",
		})
		return err
	})
	if errSilang == nil || !strings.Contains(errSilang.Error(), "row-level security") {
		t.Fatalf("tulis lintas workspace harus ditolak RLS, dapat: %v", errSilang)
	}

	// 4. WithWorkspaceTx menolak workspace_id tidak valid.
	if err := db.WithWorkspaceTx(ctx, pgtype.UUID{}, func(context.Context, *store.Queries, pgx.Tx) error {
		return nil
	}); err == nil {
		t.Fatal("WithWorkspaceTx harus menolak UUID tidak valid")
	}

	// 5. Koneksi pool yang dipakai ulang tidak boleh mewarisi app.workspace_id.
	for i := 0; i < 12; i++ {
		txCek, err := db.AppPool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin cek pool #%d: %v", i, err)
		}
		var n int
		err = txCek.QueryRow(ctx, "select count(*) from properti").Scan(&n)
		_ = txCek.Rollback(ctx)
		if err != nil {
			t.Fatalf("scan cek pool #%d: %v", i, err)
		}
		if n != 0 {
			t.Fatalf("kebocoran session setting pada koneksi pool #%d: count=%d", i, n)
		}
	}
}
