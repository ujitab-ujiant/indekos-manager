package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/config"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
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
	case "create-dev-admin":
		return jalankanCreateDevAdmin(ctx, cfg, args[1:])
	default:
		cetakBantuan()
		return fmt.Errorf("perintah tidak dikenal: %s", args[0])
	}
}

func jalankanCreateDevAdmin(ctx context.Context, cfg config.Config, args []string) error {
	fs := flag.NewFlagSet("create-dev-admin", flag.ContinueOnError)
	email := fs.String("email", "", "Alamat email Dev Admin")
	nama := fs.String("nama", "Dev Admin", "Nama akun Dev Admin")
	peran := fs.String("peran", identitas.PeranDevAdmin, "Peran platform (dev_admin|dev_verifier|dev_support)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(*email) == "" {
		return errors.New("--email wajib diisi")
	}

	db, err := store.NewDB(ctx, cfg.DatabaseURL, cfg.DatabaseOwnerURL)
	if err != nil {
		return err
	}
	defer db.Close()

	sandi, err := auth.NewSandiKolom(cfg.KTPEncryptionKey, cfg.KTPHMACKey)
	if err != nil {
		return err
	}
	toks, err := auth.NewPembuatToken(cfg.JWTSigningSecret, cfg.BrandName)
	if err != nil {
		return err
	}
	svc := identitas.NewService(db, nil, toks, sandi, cfg.BaseURL, cfg.BrandName)
	akunID, setupTok, err := svc.BuatDevAdminCLI(ctx, *email, *nama, *peran)
	if err != nil {
		return err
	}
	tautan := strings.TrimRight(cfg.BaseURL, "/") + "/setup-dev-admin?token=" + setupTok
	fmt.Printf("Akun Dev Admin dibuat (id=%s, peran=%s).\n", tenant.FormatUUID(akunID), *peran)
	fmt.Printf("Tautan setup sekali pakai (berlaku 24 jam, tampil 1x saja):\n%s\n", tautan)
	fmt.Printf("Token: %s\n", setupTok)
	return nil
}

func cetakBantuan() {
	fmt.Println("Pemakaian: admin <perintah>")
	fmt.Println("Perintah tersedia (B0 & B1):")
	fmt.Println("  migrate up [dir]                             Jalankan migrasi skema inti (goose) dan river")
	fmt.Println("  migrate status [dir]                         Tampilkan status migrasi goose")
	fmt.Println("  create-dev-admin --email <email> [--nama ..] [--peran dev_admin|dev_verifier|dev_support]")
}
