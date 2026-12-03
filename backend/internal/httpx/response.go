// Package httpx menyediakan server HTTP net/http, middleware, penanganan galat
// seragam, endpoint probe OpenAPI, dan penyajian berkas web SPA.
package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"indekos/backend/internal/entitlement"
)

type domainError interface {
	error
	StatusHTTP() int
	KodeGalat() string
	DetailGalat() map[string]any
}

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

	var domErr domainError
	if errors.As(err, &domErr) {
		var detail *map[string]any
		if d := domErr.DetailGalat(); len(d) > 0 {
			detail = &d
		}
		status := domErr.StatusHTTP()
		if status == 0 {
			status = http.StatusBadRequest
		}
		TulisJSON(w, status, ErrorResponse{
			Kode:   domErr.KodeGalat(),
			Pesan:  pesanBersihDomain(domErr),
			Detail: detail,
		})
		return
	}

	TulisJSON(w, http.StatusInternalServerError, ErrorResponse{
		Kode:  "galat_internal",
		Pesan: "Terjadi kesalahan pada server",
	})
}

func pesanBersihDomain(err domainError) string {
	// Format Error() pada GalatDomain adalah "<kode>: <pesan>", ambil bagian pesan saja.
	raw := err.Error()
	prefix := err.KodeGalat() + ": "
	if len(raw) > len(prefix) && raw[:len(prefix)] == prefix {
		return raw[len(prefix):]
	}
	return raw
}

func bacaJSON[T any](w http.ResponseWriter, r *http.Request) (T, bool) {
	var dst T
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&dst); err != nil && !errors.Is(err, io.EOF) {
		TulisGalat(w, &AppError{
			Status: http.StatusBadRequest,
			Kode:   "json_tidak_valid",
			Pesan:  "Format body JSON tidak valid",
		})
		return dst, false
	}
	return dst, true
}
