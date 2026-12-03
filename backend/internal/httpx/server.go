package httpx

import (
	"io/fs"
	"log/slog"
	"net/http"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/storage"
)

// ServerOptions mengatur dependensi dan batas rate-limit router HTTP.
type ServerOptions struct {
	Logger         *slog.Logger
	Pinger         ReadinessPinger
	WebFS          fs.FS
	RateLimitRPS   float64
	RateLimitBurst int

	Tokens       *auth.PembuatToken
	Identitas    *identitas.Service
	Onboarding   *onboarding.Service
	DevAdmin     *devadmin.Service
	Storage      *storage.Lokal
	CookieSecure bool
}

// NewHandler menyusun ServeMux sesuai OpenAPI spec-first, fallback SPA, dan
// urutan middleware sesuai AGENTS.md (recover -> request-id -> logging -> rate-limit -> autentikasi).
func NewHandler(opts ServerOptions) http.Handler {
	mux := http.NewServeMux()

	api := NewAPIHandler(opts.Pinger, opts.Identitas, opts.Onboarding, opts.DevAdmin, opts.CookieSecure)
	HandlerFromMux(api, mux)

	if opts.Storage != nil {
		mux.Handle("GET /media/signed", NewSignedMediaHandler(opts.Storage))
	}

	// Rute non-API dilayani oleh SPA handler (Go ServeMux mencocokkan rute spesifik lebih dulu).
	mux.Handle("/", NewSPAHandler(opts.WebFS))

	return Chain(
		mux,
		Recover(opts.Logger),
		RequestID(),
		Logging(opts.Logger),
		RateLimit(opts.RateLimitRPS, opts.RateLimitBurst),
		Autentikasi(opts.Tokens),
	)
}
