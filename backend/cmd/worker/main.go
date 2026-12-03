package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"indekos/backend/internal/config"
	"indekos/backend/internal/domain/retensi"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/mail"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("worker berhenti karena galat", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load(".env", "backend/.env")
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.NewDB(ctx, cfg.DatabaseURL, cfg.DatabaseOwnerURL)
	if err != nil {
		return err
	}
	defer db.Close()

	storeMedia, err := storage.NewLokal(cfg.StorageLocalDir, cfg.BaseURL, cfg.StorageSigningSecret)
	if err != nil {
		return err
	}
	pengirimMail := mail.NewSMTP(cfg.SMTPAddr, cfg.SMTPFrom, cfg.SMTPUsername, cfg.SMTPPassword)
	retensiSvc := retensi.NewService(db, storeMedia)

	workers := jobs.DaftarWorker(logger, pengirimMail, retensiSvc.JalankanPembersihan, nil)
	riverClient, err := jobs.NewClientWithPeriodic(db.AppPool, workers, logger, true, jobs.JadwalRetensiHarian())
	if err != nil {
		return err
	}
	if err := riverClient.Start(ctx); err != nil {
		return err
	}
	logger.Info("worker river terpisah berjalan")

	<-ctx.Done()
	logger.Info("menghentikan worker river")

	shutCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return riverClient.Stop(shutCtx)
}
