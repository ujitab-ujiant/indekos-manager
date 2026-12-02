package httpx

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/http"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"indekos/backend/internal/tenant"
)

// Middleware adalah dekorator standar net/http.
type Middleware func(http.Handler) http.Handler

// Chain membungkus h dengan mws secara berurutan (mws[0] paling luar).
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] != nil {
			h = mws[i](h)
		}
	}
	return h
}

// Recover menangkap panic agar proses server tidak mati dan membalas JSON seragam.
func Recover(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if logger != nil {
						logger.ErrorContext(r.Context(), "panic tertangkap pada handler HTTP",
							"request_id", tenant.RequestIDFromContext(r.Context()),
							"method", r.Method,
							"path", r.URL.Path,
							"stack", string(debug.Stack()),
						)
					}
					TulisGalat(w, &AppError{
						Status: http.StatusInternalServerError,
						Kode:   "galat_internal",
						Pesan:  "Terjadi kesalahan pada server",
					})
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// RequestID meneruskan atau membangkitkan X-Request-Id pada konteks dan header respons.
func RequestID() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get("X-Request-Id")
			if !requestIDSah(id) {
				id = buatRequestID()
			}
			w.Header().Set("X-Request-Id", id)
			ctx := tenant.WithRequestID(r.Context(), id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func requestIDSah(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		sah := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_'
		if !sah {
			return false
		}
	}
	return true
}

func buatRequestID() string {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "req-fallback"
	}
	return hex.EncodeToString(b[:])
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

func (sr *statusRecorder) Write(p []byte) (int, error) {
	if sr.status == 0 {
		sr.status = http.StatusOK
	}
	return sr.ResponseWriter.Write(p)
}

func (sr *statusRecorder) Unwrap() http.ResponseWriter {
	return sr.ResponseWriter
}

// Logging mencatat metadata permintaan HTTP secara terstruktur tanpa data sensitif.
func Logging(logger *slog.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if logger == nil {
				next.ServeHTTP(w, r)
				return
			}
			mulai := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			logger.InfoContext(r.Context(), "permintaan http",
				"request_id", tenant.RequestIDFromContext(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status", rec.status,
				"durasi_ms", time.Since(mulai).Milliseconds(),
			)
		})
	}
}

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

// RateLimit menerapkan pembatasan laju token-bucket per alamat IP memakai stdlib.
func RateLimit(rps float64, burst int) Middleware {
	var (
		mu      sync.Mutex
		buckets = make(map[string]*bucket)
		hits    int
	)
	if rps <= 0 {
		rps = 20
	}
	if burst <= 0 {
		burst = 40
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := ambilIP(r)
			sekarang := time.Now()

			mu.Lock()
			hits++
			if hits%500 == 0 {
				for k, b := range buckets {
					if sekarang.Sub(b.lastSeen) > 5*time.Minute {
						delete(buckets, k)
					}
				}
			}

			b, ok := buckets[ip]
			if !ok {
				b = &bucket{tokens: float64(burst), lastSeen: sekarang}
				buckets[ip] = b
			} else {
				elapsed := sekarang.Sub(b.lastSeen).Seconds()
				b.tokens += elapsed * rps
				if b.tokens > float64(burst) {
					b.tokens = float64(burst)
				}
				b.lastSeen = sekarang
			}

			diizinkan := b.tokens >= 1
			if diizinkan {
				b.tokens -= 1
			}
			mu.Unlock()

			if !diizinkan {
				w.Header().Set("Retry-After", "1")
				TulisGalat(w, &AppError{
					Status: http.StatusTooManyRequests,
					Kode:   "terlalu_banyak_permintaan",
					Pesan:  "Terlalu banyak permintaan, silakan coba beberapa saat lagi",
				})
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func ambilIP(r *http.Request) string {
	// Pakai RemoteAddr sebagai dasar; X-Forwarded-For hanya bila di belakang proxy tepercaya.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		if parsed := net.ParseIP(strings.TrimSpace(first)); parsed != nil {
			return parsed.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}
