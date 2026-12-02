package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"indekos/backend/internal/entitlement"
)

type fakePinger struct{ err error }

func (f fakePinger) Ping(_ context.Context) error { return f.err }

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestHealthzDanReadyz(t *testing.T) {
	h := NewHandler(ServerOptions{
		Logger:         silentLogger(),
		Pinger:         fakePinger{},
		RateLimitRPS:   100,
		RateLimitBurst: 100,
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz status=%d, ingin 200", rec.Code)
	}
	if rec.Header().Get("X-Request-Id") == "" {
		t.Fatal("X-Request-Id wajib disetel")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("/readyz sehat status=%d, ingin 200", rec2.Code)
	}

	// Simulasi DB tidak terjangkau
	hFail := NewHandler(ServerOptions{
		Logger:         silentLogger(),
		Pinger:         fakePinger{err: errors.New("db mati")},
		RateLimitRPS:   100,
		RateLimitBurst: 100,
	})
	req3 := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rec3 := httptest.NewRecorder()
	hFail.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusServiceUnavailable {
		t.Fatalf("/readyz gagal status=%d, ingin 503", rec3.Code)
	}
	var errBody ErrorResponse
	if err := json.Unmarshal(rec3.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("decode error /readyz: %v", err)
	}
	if errBody.Kode != "database_tidak_siap" || errBody.Pesan == "" {
		t.Fatalf("format galat tidak seragam: %+v", errBody)
	}
}

func TestMiddlewareRecoverRequestIDDanRateLimit(t *testing.T) {
	panicHandler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("rahasia-stack-tidak-boleh-bocor")
	})

	wrapped := Chain(
		panicHandler,
		Recover(silentLogger()),
		RequestID(),
		Logging(silentLogger()),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tes", nil)
	req.Header.Set("X-Request-Id", "req-uji-123")
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("panic status=%d, ingin 500", rec.Code)
	}
	if rec.Header().Get("X-Request-Id") != "req-uji-123" {
		t.Fatalf("X-Request-Id=%q, ingin req-uji-123", rec.Header().Get("X-Request-Id"))
	}
	if strings.Contains(rec.Body.String(), "rahasia-stack-tidak-boleh-bocor") {
		t.Fatal("respons panic membocorkan pesan internal")
	}
	var errBody ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil || errBody.Kode != "galat_internal" {
		t.Fatalf("respons panic tidak seragam: %s", rec.Body.String())
	}

	// Rate limit burst = 2
	okHandler := Chain(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
		RateLimit(1, 2),
	)
	for i := 1; i <= 3; i++ {
		r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		r.RemoteAddr = "203.0.113.10:12345"
		w := httptest.NewRecorder()
		okHandler.ServeHTTP(w, r)
		if i <= 2 && w.Code != http.StatusOK {
			t.Fatalf("permintaan #%d status=%d, ingin 200", i, w.Code)
		}
		if i == 3 && w.Code != http.StatusTooManyRequests {
			t.Fatalf("permintaan #3 status=%d, ingin 429", w.Code)
		}
	}
}

func TestPemetaanGalatEntitlement402(t *testing.T) {
	rec := httptest.NewRecorder()
	TulisGalat(rec, &entitlement.Error{
		Kode:  entitlement.KodeFiturBerbayar,
		Pesan: "Fitur ini hanya tersedia pada paket berbayar",
		Detail: map[string]any{
			"fitur": "laundry",
		},
	})
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("status=%d, ingin 402", rec.Code)
	}
	var body ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if body.Kode != entitlement.KodeFiturBerbayar {
		t.Fatalf("kode=%q, ingin %q", body.Kode, entitlement.KodeFiturBerbayar)
	}
}

func TestPenyajianSPADanHeaderCache(t *testing.T) {
	// Saat dist kosong (belum ada build web) -> 503 aman tanpa panic
	hKosong := NewHandler(ServerOptions{
		Logger:         silentLogger(),
		Pinger:         fakePinger{},
		WebFS:          fstest.MapFS{},
		RateLimitRPS:   100,
		RateLimitBurst: 100,
	})
	recKosong := httptest.NewRecorder()
	hKosong.ServeHTTP(recKosong, httptest.NewRequest(http.MethodGet, "/", nil))
	if recKosong.Code != http.StatusServiceUnavailable {
		t.Fatalf("SPA kosong status=%d, ingin 503", recKosong.Code)
	}

	// Saat web/dist tersedia
	webFS := fstest.MapFS{
		"index.html":    {Data: []byte("<!doctype html><html><body>Indekos</body></html>")},
		"assets/app.js": {Data: []byte("console.log('ok')")},
	}
	h := NewHandler(ServerOptions{
		Logger:         silentLogger(),
		Pinger:         fakePinger{},
		WebFS:          webFS,
		RateLimitRPS:   100,
		RateLimitBurst: 100,
	})

	// /assets/* -> immutable
	recAsset := httptest.NewRecorder()
	h.ServeHTTP(recAsset, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if recAsset.Code != http.StatusOK || !strings.Contains(recAsset.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("aset status=%d cache=%q", recAsset.Code, recAsset.Header().Get("Cache-Control"))
	}

	// Rute SPA -> fallback index.html dengan no-cache
	recSPA := httptest.NewRecorder()
	h.ServeHTTP(recSPA, httptest.NewRequest(http.MethodGet, "/properti/kamar/101", nil))
	if recSPA.Code != http.StatusOK || !strings.Contains(recSPA.Body.String(), "Indekos") {
		t.Fatalf("fallback SPA status=%d body=%s", recSPA.Code, recSPA.Body.String())
	}
	if !strings.Contains(recSPA.Header().Get("Cache-Control"), "no-cache") {
		t.Fatalf("cache index.html=%q, ingin mengandung no-cache", recSPA.Header().Get("Cache-Control"))
	}

	// Rute /api/v1/* tak ada -> 404 JSON, bukan index.html
	recAPI := httptest.NewRecorder()
	h.ServeHTTP(recAPI, httptest.NewRequest(http.MethodGet, "/api/v1/tidak-ada", nil))
	if recAPI.Code != http.StatusNotFound || !strings.Contains(recAPI.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("/api 404 status=%d type=%q", recAPI.Code, recAPI.Header().Get("Content-Type"))
	}
}
