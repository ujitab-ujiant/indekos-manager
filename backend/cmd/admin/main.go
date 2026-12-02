package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"indekos/backend/internal/config"
	"indekos/backend/internal/store"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "galat:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		cetakBantuan()
		return errors.New("perintah wajib diisi")
	}

	cfg, err := config.Load(".env", "backend/.env")
	if err != nil {
		return err
	}
	if cfg.DatabaseOwnerURL == "" {
		return errors.New("DATABASE_OWNER_URL wajib diisi untuk perintah admin")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	switch args[0] {
	case "migrate":
		if len(args) < 2 {
			return errors.New("subperintah migrate wajib diisi: up | status")
		}
		dir := "migrations"
		if len(args) >= 3 && args[2] != "" {
			dir = args[2]
		}
		switch args[1] {
		case "up":
			if err := store.MigrateUp(ctx, cfg.DatabaseOwnerURL, dir); err != nil {
				return err
			}
			fmt.Println("Migrasi goose dan river selesai.")
			return nil
		case "status":
			out, err := store.MigrateStatus(ctx, cfg.DatabaseOwnerURL, dir)
			if out != "" {
				fmt.Print(out)
			}
			return err
		default:
			return fmt.Errorf("subperintah migrate tidak dikenal: %s", args[1])
		}
	default:
		cetakBantuan()
		return fmt.Errorf("perintah tidak dikenal: %s", args[0])
	}
}

func cetakBantuan() {
	fmt.Println("Pemakaian: admin <perintah>")
	fmt.Println("Perintah tersedia (B0):")
	fmt.Println("  migrate up [dir]      Jalankan migrasi skema inti (goose) dan river")
	fmt.Println("  migrate status [dir]  Tampilkan status migrasi goose")
}
