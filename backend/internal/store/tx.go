package store

import (
	"context"
	"errors"
	"fmt"

	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithWorkspaceTx membuka transaksi pada AppPool (peran non-pemilik) dan wajib
// menyetel app.workspace_id dengan is_local=true di awal transaksi agar RLS aktif
// hanya selama transaksi berlangsung dan tidak pernah bocor ke koneksi pool.
func (db *DB) WithWorkspaceTx(
	ctx context.Context,
	workspaceID pgtype.UUID,
	fn func(ctx context.Context, q *Queries, tx pgx.Tx) error,
) error {
	if db == nil || db.AppPool == nil {
		return errors.New("app pool database belum tersedia")
	}
	if !workspaceID.Valid {
		return errors.New("workspace_id wajib valid sebelum membuka transaksi")
	}
	return runInTx(ctx, db.AppPool, func(tx pgx.Tx) error {
		wsStr := tenant.FormatUUID(workspaceID)
		if _, err := tx.Exec(ctx, "select set_config('app.workspace_id', $1, true)", wsStr); err != nil {
			return fmt.Errorf("set app.workspace_id: %w", err)
		}
		return fn(ctx, New(tx), tx)
	})
}

// WithAppTx membuka transaksi pada AppPool (peran non-pemilik) tanpa menyetel
// app.workspace_id. Dipakai hanya untuk tabel identitas global dan onboarding
// pra-workspace; seluruh tabel domain ber-RLS tetap tersembunyi.
func (db *DB) WithAppTx(
	ctx context.Context,
	fn func(ctx context.Context, q *Queries, tx pgx.Tx) error,
) error {
	if db == nil || db.AppPool == nil {
		return errors.New("app pool database belum tersedia")
	}
	return runInTx(ctx, db.AppPool, func(tx pgx.Tx) error {
		return fn(ctx, New(tx), tx)
	})
}

// WithAdminTx membuka transaksi pada AdminPool (peran pemilik yang melewati RLS).
// Hanya digunakan untuk migrasi dan konsol Dev Admin.
func (db *DB) WithAdminTx(
	ctx context.Context,
	fn func(ctx context.Context, q *Queries, tx pgx.Tx) error,
) error {
	if db == nil || db.AdminPool == nil {
		return errors.New("admin pool tidak dikonfigurasi")
	}
	return runInTx(ctx, db.AdminPool, func(tx pgx.Tx) error {
		return fn(ctx, New(tx), tx)
	})
}

func runInTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) (err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.Background())
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(context.Background())
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaksi: %w", err)
	}
	return nil
}
