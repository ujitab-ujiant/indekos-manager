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

	"indekos/backend/internal/auth"
	"indekos/backend/internal/config"
	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/domain/retensi"
	"indekos/backend/internal/httpx"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/mail"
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

	// AppPool memakai peran non-pemilik (RLS berlaku); AdminPool hanya untuk konsol Dev Admin & undangan/retensi.
	db, err := store.NewDB(ctx, cfg.DatabaseURL, cfg.DatabaseOwnerURL)
	if err != nil {
		return err
	}
	defer db.Close()

	storeMedia, err := storage.NewLokal(cfg.StorageLocalDir, cfg.BaseURL, cfg.StorageSigningSecret)
	if err != nil {
		return err
	}
	sandi, err := auth.NewSandiKolom(cfg.KTPEncryptionKey, cfg.KTPHMACKey)
	if err != nil {
		return err
	}
	tokens, err := auth.NewPembuatToken(cfg.JWTSigningSecret, cfg.BrandName)
	if err != nil {
		return err
	}
	pengirimMail := mail.NewSMTP(cfg.SMTPAddr, cfg.SMTPFrom, cfg.SMTPUsername, cfg.SMTPPassword)
	retensiSvc := retensi.NewService(db, storeMedia)

	workers := jobs.DaftarWorker(logger, pengirimMail, retensiSvc.JalankanPembersihan, nil)
	riverClient, err := jobs.NewClientWithPeriodic(db.AppPool, workers, logger, cfg.RunWorkerInAPI, jobs.JadwalRetensiHarian())
	if err != nil {
		return err
	}
	if cfg.RunWorkerInAPI {
		if err := riverClient.Start(ctx); err != nil {
			return err
		}
		logger.Info("worker river aktif di dalam proses api")
	}

	identitasSvc := identitas.NewService(db, riverClient, tokens, sandi, cfg.BaseURL, cfg.BrandName)
	onboardingSvc := onboarding.NewService(db, storeMedia, sandi)
	devadminSvc := devadmin.NewService(db, riverClient, storeMedia, cfg.BrandName, "/brand/logo-mark.png")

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
		Tokens:         tokens,
		Identitas:      identitasSvc,
		Onboarding:     onboardingSvc,
		DevAdmin:       devadminSvc,
		Storage:        storeMedia,
		CookieSecure:   cfg.CookieSecure,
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
