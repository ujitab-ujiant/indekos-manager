package httpx

import (
	"context"
	"net/http"
	"time"
)

// ReadinessPinger diabstraksikan sebagai antarmuka kecil agar mudah diuji unit
// maupun dengan *store.DB PostgreSQL sungguhan.
type ReadinessPinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler mengimplementasikan endpoint OpenAPI tahap B0.
type HealthHandler struct {
	pinger ReadinessPinger
}

func NewHealthHandler(pinger ReadinessPinger) *HealthHandler {
	return &HealthHandler{pinger: pinger}
}

func (h *HealthHandler) GetHealthz(w http.ResponseWriter, _ *http.Request) {
	TulisJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}

func (h *HealthHandler) GetReadyz(w http.ResponseWriter, r *http.Request) {
	if h.pinger == nil {
		TulisGalat(w, &AppError{
			Status: http.StatusServiceUnavailable,
			Kode:   "database_tidak_siap",
			Pesan:  "Koneksi database belum tersedia",
		})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := h.pinger.Ping(ctx); err != nil {
		TulisGalat(w, &AppError{
			Status: http.StatusServiceUnavailable,
			Kode:   "database_tidak_siap",
			Pesan:  "Database belum dapat dijangkau",
		})
		return
	}
	TulisJSON(w, http.StatusOK, ReadyResponse{
		Status:   "siap",
		Database: "terhubung",
	})
}
