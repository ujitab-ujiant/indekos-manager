package httpx

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"time"

	"indekos/backend/internal/storage"
)

// NewSignedMediaHandler menyajikan berkas privat apabila tanda tangan HMAC URL sah
// dan belum kedaluwarsa, dengan header no-store agar dokumen KTP tidak di-cache peramban.
func NewSignedMediaHandler(storeMedia *storage.Lokal) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if storeMedia == nil {
			TulisGalat(w, &AppError{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Berkas tidak ditemukan"})
			return
		}
		q := r.URL.Query()
		kunci := q.Get("kunci")
		expStr := q.Get("exp")
		sig := q.Get("sig")
		expUnix, err := strconv.ParseInt(expStr, 10, 64)
		if err != nil {
			TulisGalat(w, &AppError{Status: http.StatusForbidden, Kode: "tanda_tangan_tidak_sah", Pesan: "URL bertanda tangan tidak valid"})
			return
		}
		if err := storeMedia.VerifikasiTandaTangan(kunci, expUnix, sig, time.Now().UTC()); err != nil {
			TulisGalat(w, &AppError{Status: http.StatusForbidden, Kode: "tanda_tangan_tidak_sah", Pesan: "URL bertanda tangan kedaluwarsa atau tidak valid"})
			return
		}

		rc, err := storeMedia.Buka(r.Context(), kunci)
		if err != nil {
			if errors.Is(err, storage.ErrTidakDitemukan) {
				TulisGalat(w, &AppError{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Berkas tidak ditemukan"})
				return
			}
			TulisGalat(w, err)
			return
		}
		defer func() { _ = rc.Close() }()

		w.Header().Set("Cache-Control", "no-store, private")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if ctype := mime.TypeByExtension(path.Ext(kunci)); ctype != "" {
			w.Header().Set("Content-Type", ctype)
		}
		_, _ = io.Copy(w, rc)
	})
}
