// Package testdb menyediakan helper koneksi dan migrasi PostgreSQL sungguhan untuk tes.
package testdb

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"indekos/backend/internal/config"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	migrateOnce sync.Once
	migrateErr  error
)

// Siapkan memigrasikan TEST_DATABASE_OWNER_URL sekali lalu mengembalikan *store.DB
// yang terhubung ke TEST_DATABASE_URL (peran non-pemilik) dan TEST_DATABASE_OWNER_URL.
func Siapkan(t *testing.T) *store.DB {
	t.Helper()

	backendRoot := cariBackendRoot(t)
	_, _ = config.Load(filepath.Join(backendRoot, ".env"))

	appURL := os.Getenv("TEST_DATABASE_URL")
	ownerURL := os.Getenv("TEST_DATABASE_OWNER_URL")
	if appURL == "" || ownerURL == "" {
		t.Fatalf("TEST_DATABASE_URL dan TEST_DATABASE_OWNER_URL wajib disetel (cek backend/.env)")
	}

	migrationsDir := filepath.Join(backendRoot, "migrations")
	migrateOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		migrateErr = store.MigrateUp(ctx, ownerURL, migrationsDir)
	})
	if migrateErr != nil {
		t.Fatalf("migrasi database uji gagal (pastikan PostgreSQL 16 berjalan): %v", migrateErr)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := store.NewDB(ctx, appURL, ownerURL)
	if err != nil {
		t.Fatalf("gagal terhubung ke PostgreSQL uji: %v", err)
	}
	t.Cleanup(db.Close)
	return db
}

// BuatDuaWorkspace membuat dua workspace uji fiktif yang terisolasi dan menghapusnya saat cleanup.
func BuatDuaWorkspace(t *testing.T, db *store.DB) (wsA, wsB pgtype.UUID) {
	t.Helper()
	wsA = tenant.NewUUID()
	wsB = tenant.NewUUID()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err := db.WithAdminTx(ctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			"insert into workspace (id, nama, status) values ($1, $2, 'aktif'), ($3, $4, 'aktif')",
			wsA, "WS Uji A", wsB, "WS Uji B",
		)
		return err
	})
	if err != nil {
		t.Fatalf("gagal membuat workspace uji: %v", err)
	}

	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer ccancel()
		_ = db.WithAdminTx(cctx, func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			for _, q := range []string{
				"delete from undangan where workspace_id = any($1)",
				"delete from keanggotaan_workspace where workspace_id = any($1)",
				"delete from audit_log where workspace_id = any($1)",
				"delete from entitlement_override where workspace_id = any($1)",
				"delete from langganan where workspace_id = any($1)",
				"delete from properti where workspace_id = any($1)",
				"delete from workspace where id = any($1)",
			} {
				if _, err := tx.Exec(ctx, q, []pgtype.UUID{wsA, wsB}); err != nil {
					return err
				}
			}
			return nil
		})
	})
	return wsA, wsB
}

func cariBackendRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("tidak menemukan go.mod dari %s", dir)
		}
		dir = parent
	}
}
