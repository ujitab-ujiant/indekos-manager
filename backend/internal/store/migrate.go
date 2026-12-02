package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
)

const kunciMigrasiAdvisory int64 = 7843920145

// MigrateUp menjalankan migrasi goose (skema inti), migrasi tabel river, lalu
// memastikan peran non-pemilik indekos_app memperoleh hak DML pada tabel river.
// Advisory lock menjaga agar eksekusi paralel (mis. go test ./...) tetap aman.
func MigrateUp(ctx context.Context, ownerURL, migrationsDir string) error {
	if ownerURL == "" {
		return errors.New("DATABASE_OWNER_URL wajib diisi untuk migrasi")
	}
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}

	lockConn, err := pgx.Connect(ctx, ownerURL)
	if err != nil {
		return fmt.Errorf("koneksi kunci migrasi: %w", err)
	}
	defer func() {
		_, _ = lockConn.Exec(context.Background(), "select pg_advisory_unlock($1)", kunciMigrasiAdvisory)
		_ = lockConn.Close(context.Background())
	}()
	if _, err := lockConn.Exec(ctx, "select pg_advisory_lock($1)", kunciMigrasiAdvisory); err != nil {
		return fmt.Errorf("peroleh advisory lock migrasi: %w", err)
	}

	if err := runGoose(ctx, migrationsDir, ownerURL, "up"); err != nil {
		return err
	}

	pool, err := pgxpool.New(ctx, ownerURL)
	if err != nil {
		return fmt.Errorf("koneksi migrasi river: %w", err)
	}
	defer pool.Close()

	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return fmt.Errorf("inisialisasi migrator river: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("migrasi river: %w", err)
	}

	const grantRiverSQL = `
do $$
declare
  r record;
begin
  for r in
    select tablename from pg_tables
    where schemaname = 'public' and tablename like 'river\_%' escape '\'
  loop
    execute format('grant select, insert, update, delete on table public.%I to indekos_app', r.tablename);
  end loop;

  for r in
    select sequence_name from information_schema.sequences
    where sequence_schema = 'public' and sequence_name like 'river\_%' escape '\'
  loop
    execute format('grant usage, select on sequence public.%I to indekos_app', r.sequence_name);
  end loop;
end $$;`
	if _, err := pool.Exec(ctx, grantRiverSQL); err != nil {
		return fmt.Errorf("grant hak river ke indekos_app: %w", err)
	}
	return nil
}

// MigrateStatus menampilkan status migrasi goose tanpa membocorkan kredensial DB.
func MigrateStatus(ctx context.Context, ownerURL, migrationsDir string) (string, error) {
	if ownerURL == "" {
		return "", errors.New("DATABASE_OWNER_URL wajib diisi untuk cek status migrasi")
	}
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	cmd := exec.CommandContext(ctx, "goose", "-dir", migrationsDir, "postgres", ownerURL, "status")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), fmt.Errorf("goose status gagal: %w", err)
	}
	return out.String(), nil
}

func runGoose(ctx context.Context, migrationsDir, ownerURL, subcmd string) error {
	cmd := exec.CommandContext(ctx, "goose", "-dir", migrationsDir, "postgres", ownerURL, subcmd)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("goose %s gagal: %w (%s)", subcmd, err, out.String())
	}
	return nil
}
