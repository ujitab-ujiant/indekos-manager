// Package store menyediakan akses data PostgreSQL hasil sqlc, manajemen pool,
// helper transaksi workspace (RLS), serta utilitas migrasi.
package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DB memisahkan jalur aplikasi (peran non-pemilik, RLS berlaku) dan jalur admin
// (peran pemilik, khusus migrasi dan konsol Dev Admin).
type DB struct {
	AppPool   *pgxpool.Pool
	AdminPool *pgxpool.Pool
}

// NewDB membuka AppPool (wajib) dan AdminPool (opsional bila adminURL kosong).
func NewDB(ctx context.Context, appURL, adminURL string) (*DB, error) {
	if appURL == "" {
		return nil, errors.New("DATABASE_URL wajib diisi")
	}
	appPool, err := openPool(ctx, appURL)
	if err != nil {
		return nil, fmt.Errorf("koneksi app pool: %w", err)
	}
	db := &DB{AppPool: appPool}
	if adminURL != "" {
		adminPool, err := openPool(ctx, adminURL)
		if err != nil {
			appPool.Close()
			return nil, fmt.Errorf("koneksi admin pool: %w", err)
		}
		db.AdminPool = adminPool
	}
	return db, nil
}

func openPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("format URL database tidak valid")
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Ping memeriksa kesiapan koneksi aplikasi ke PostgreSQL.
func (db *DB) Ping(ctx context.Context) error {
	if db == nil || db.AppPool == nil {
		return errors.New("pool database belum diinisialisasi")
	}
	return db.AppPool.Ping(ctx)
}

// Close menutup seluruh pool koneksi secara aman.
func (db *DB) Close() {
	if db == nil {
		return
	}
	if db.AppPool != nil {
		db.AppPool.Close()
	}
	if db.AdminPool != nil {
		db.AdminPool.Close()
	}
}
