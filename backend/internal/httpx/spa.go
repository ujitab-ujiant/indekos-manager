package httpx

import (
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// NewSPAHandler menyajikan berkas statis web dengan fallback ke index.html
// untuk rute SPA, serta 404 JSON untuk rute /api/* yang tidak dikenali.
func NewSPAHandler(dist fs.FS) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			TulisGalat(w, &AppError{
				Status: http.StatusNotFound,
				Kode:   "tidak_ditemukan",
				Pesan:  "Endpoint tidak ditemukan",
			})
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			TulisGalat(w, &AppError{
				Status: http.StatusMethodNotAllowed,
				Kode:   "metode_tidak_diizinkan",
				Pesan:  "Metode HTTP tidak didukung",
			})
			return
		}
		if dist == nil {
			webBelumSiap(w)
			return
		}

		bersih := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if bersih == "" {
			layaniIndex(w, r, dist)
			return
		}

		if info, err := fs.Stat(dist, bersih); err == nil && !info.IsDir() {
			if strings.HasPrefix(bersih, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else if bersih == "index.html" {
				setNoCache(w)
			} else {
				w.Header().Set("Cache-Control", "public, max-age=3600")
			}
			layaniBerkas(w, r, dist, bersih, info)
			return
		}

		// Jika permintaan mengarah ke berkas ber-ekstensi pada /assets/ yang tidak ada,
		// kembalikan 404 alih-alih mengirim HTML index.html.
		if strings.HasPrefix(bersih, "assets/") {
			TulisGalat(w, &AppError{
				Status: http.StatusNotFound,
				Kode:   "tidak_ditemukan",
				Pesan:  "Aset tidak ditemukan",
			})
			return
		}
		layaniIndex(w, r, dist)
	})
}

func layaniIndex(w http.ResponseWriter, r *http.Request, dist fs.FS) {
	info, err := fs.Stat(dist, "index.html")
	if err != nil || info.IsDir() {
		webBelumSiap(w)
		return
	}
	setNoCache(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	layaniBerkas(w, r, dist, "index.html", info)
}

func layaniBerkas(w http.ResponseWriter, r *http.Request, dist fs.FS, name string, info fs.FileInfo) {
	f, err := dist.Open(name)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			webBelumSiap(w)
			return
		}
		TulisGalat(w, err)
		return
	}
	defer func() { _ = f.Close() }()

	if ctype := mime.TypeByExtension(path.Ext(name)); ctype != "" && w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", ctype)
	}
	if bolehGzip(r, name) {
		w.Header().Add("Vary", "Accept-Encoding")
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Del("Content-Length")
		gz := gzip.NewWriter(w)
		defer func() { _ = gz.Close() }()
		_, _ = io.Copy(gz, f)
		return
	}
	if rs, ok := f.(io.ReadSeeker); ok {
		http.ServeContent(w, r, name, info.ModTime(), rs)
		return
	}
	data, err := io.ReadAll(f)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	_, _ = w.Write(data)
}

func bolehGzip(r *http.Request, name string) bool {
	if r.Method != http.MethodGet || r.Header.Get("Range") != "" {
		return false
	}
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		return false
	}
	switch strings.ToLower(path.Ext(name)) {
	case ".html", ".js", ".css", ".svg", ".json":
		return true
	default:
		return false
	}
}

func setNoCache(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
}

func webBelumSiap(w http.ResponseWriter) {
	TulisGalat(w, &AppError{
		Status: http.StatusServiceUnavailable,
		Kode:   "web_belum_siap",
		Pesan:  "Antarmuka web belum dibangun",
	})
}
