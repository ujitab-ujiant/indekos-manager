// Package httpx menyediakan server HTTP net/http, middleware, penanganan galat
// seragam, endpoint probe OpenAPI, dan penyajian berkas web SPA.
package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	"indekos/backend/internal/entitlement"
)

// AppError adalah galat aplikasi terstruktur yang dipetakan ke ErrorResponse.
type AppError struct {
	Status int
	Kode   string
	Pesan  string
	Detail map[string]any
}

func (e *AppError) Error() string {
	return e.Kode + ": " + e.Pesan
}

// TulisJSON menulis payload JSON dengan status HTTP yang diberikan.
func TulisJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// TulisGalat memetakan error ke format ErrorResponse seragam {kode, pesan, detail}.
// Pesan galat internal (non-AppError, non-entitlement) tidak dibocorkan ke klien.
func TulisGalat(w http.ResponseWriter, err error) {
	var entErr *entitlement.Error
	if errors.As(err, &entErr) {
		var detail *map[string]any
		if len(entErr.Detail) > 0 {
			d := entErr.Detail
			detail = &d
		}
		TulisJSON(w, http.StatusPaymentRequired, ErrorResponse{
			Kode:   entErr.Kode,
			Pesan:  entErr.Pesan,
			Detail: detail,
		})
		return
	}

	var appErr *AppError
	if errors.As(err, &appErr) {
		var detail *map[string]any
		if len(appErr.Detail) > 0 {
			d := appErr.Detail
			detail = &d
		}
		status := appErr.Status
		if status == 0 {
			status = http.StatusBadRequest
		}
		TulisJSON(w, status, ErrorResponse{
			Kode:   appErr.Kode,
			Pesan:  appErr.Pesan,
			Detail: detail,
		})
		return
	}

	TulisJSON(w, http.StatusInternalServerError, ErrorResponse{
		Kode:  "galat_internal",
		Pesan: "Terjadi kesalahan pada server",
	})
}
