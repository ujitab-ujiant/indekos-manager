package httpx

import (
	"io/fs"
	"log/slog"
	"net/http"
)

// ServerOptions mengatur dependensi dan batas rate-limit router HTTP.
type ServerOptions struct {
	Logger         *slog.Logger
	Pinger         ReadinessPinger
	WebFS          fs.FS
	RateLimitRPS   float64
	RateLimitBurst int
}

// NewHandler menyusun ServeMux sesuai OpenAPI spec-first, fallback SPA, dan
// urutan middleware sesuai AGENTS.md (recover -> request-id -> logging -> rate-limit).
func NewHandler(opts ServerOptions) http.Handler {
	mux := http.NewServeMux()

	health := NewHealthHandler(opts.Pinger)
	HandlerFromMux(health, mux)

	// Rute non-API dilayani oleh SPA handler (Go ServeMux mencocokkan rute spesifik lebih dulu).
	mux.Handle("/", NewSPAHandler(opts.WebFS))

	return Chain(
		mux,
		Recover(opts.Logger),
		RequestID(),
		Logging(opts.Logger),
		RateLimit(opts.RateLimitRPS, opts.RateLimitBurst),
	)
}
