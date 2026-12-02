package main

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"indekos/backend/internal/config"
	"indekos/backend/internal/httpx"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/webembed"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	if err := run(logger); err != nil {
		logger.Error("server berhenti karena galat", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load(".env", "backend/.env")
	if err != nil {
		return err
	}
	logger.Info("konfigurasi dimuat", "config", cfg.String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Proses API selalu menggunakan peran non-pemilik (AppPool) agar RLS berlaku.
	db, err := store.NewDB(ctx, cfg.DatabaseURL, "")
	if err != nil {
		return err
	}
	defer db.Close()

	if _, err := storage.NewLokal(cfg.StorageLocalDir, cfg.BaseURL, cfg.StorageSigningSecret); err != nil {
		return err
	}

	workers := jobs.DaftarWorkerDasar(logger, nil)
	riverClient, err := jobs.NewClient(db.AppPool, workers, logger, cfg.RunWorkerInAPI)
	if err != nil {
		return err
	}
	if cfg.RunWorkerInAPI {
		if err := riverClient.Start(ctx); err != nil {
			return err
		}
		logger.Info("worker river aktif di dalam proses api")
	}

	webFS, err := pilihWebFS(cfg.WebDistDir)
	if err != nil {
		return err
	}

	handler := httpx.NewHandler(httpx.ServerOptions{
		Logger:         logger,
		Pinger:         db,
		WebFS:          webFS,
		RateLimitRPS:   cfg.RateLimitRPS,
		RateLimitBurst: cfg.RateLimitBurst,
	})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("server http mendengar", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("sinyal berhenti diterima, memulai graceful shutdown")
	case err := <-errCh:
		if err != nil {
			return err
		}
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutCtx); err != nil {
		logger.Error("gagal shutdown http secara halus", "err", err)
	}
	if cfg.RunWorkerInAPI {
		if err := riverClient.Stop(shutCtx); err != nil {
			logger.Error("gagal menghentikan worker river", "err", err)
		}
	}
	logger.Info("server api berhenti bersih")
	return nil
}

func pilihWebFS(dir string) (fs.FS, error) {
	if dir != "" {
		return os.DirFS(dir), nil
	}
	return webembed.DistFS()
}
