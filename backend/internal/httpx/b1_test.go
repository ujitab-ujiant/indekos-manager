package httpx_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/httpx"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pquerna/otp/totp"
)

func siapkanServerB1(t *testing.T) (*store.DB, http.Handler, *identitas.Service, *storage.Lokal) {
	t.Helper()
	db := testdb.Siapkan(t)
	storeMedia, err := storage.NewLokal(t.TempDir(), "http://localhost:8080", strings.Repeat("http-sign-", 4))
	if err != nil {
		t.Fatalf("NewLokal: %v", err)
	}
	sandi, _ := auth.NewSandiKolom(strings.Repeat("78", 32), strings.Repeat("http-hmac-", 4))
	toks, _ := auth.NewPembuatToken(strings.Repeat("http-jwt-secret-", 3), "indekos-test")

	idSvc := identitas.NewService(db, nil, toks, sandi, "http://localhost:8080", "Indekos")
	onSvc := onboarding.NewService(db, storeMedia, sandi)
	devSvc := devadmin.NewService(db, nil, storeMedia, "Indekos", "/brand/logo-mark.png")

	h := httpx.NewHandler(httpx.ServerOptions{
		Pinger:       db,
		Tokens:       toks,
		Identitas:    idSvc,
		Onboarding:   onSvc,
		DevAdmin:     devSvc,
		Storage:      storeMedia,
		CookieSecure: false,
	})
	return db, h, idSvc, storeMedia
}

func doJSON(t *testing.T, h http.Handler, method, target string, body any, headers map[string]string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode json: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHTTPAuthCookieCSRFDanDevAdminGuard(t *testing.T) {
	db, h, idSvc, storeMedia := siapkanServerB1(t)
	ctx := context.Background()
	emailUser := "userhttp-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	emailDev := "devhttp-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"

	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from audit_log where objek_tipe = 'akun'")
			_, _ = tx.Exec(ctx, "delete from akun where email = any($1::text[]::citext[])", []string{emailUser, emailDev})
			return nil
		})
	})

	// 1. Endpoint konfigurasi publik berjalan tanpa login.
	recCfg := doJSON(t, h, http.MethodGet, "/api/v1/platform/config", nil, nil)
	if recCfg.Code != http.StatusOK || !strings.Contains(recCfg.Body.String(), "branding") {
		t.Fatalf("GET /api/v1/platform/config = %d %s", recCfg.Code, recCfg.Body.String())
	}

	// 2. User biasa mendaftar, verifikasi, masuk via mode web -> cookie HttpOnly SameSite=Strict Path=/api/v1/auth.
	tokVerif, _ := idSvc.Daftar(ctx, identitas.InputDaftar{Nama: "User HTTP", Email: emailUser, Password: "UserHttp#2026"})
	_ = idSvc.VerifikasiEmail(ctx, tokVerif)

	recLogin := doJSON(t, h, http.MethodPost, "/api/v1/auth/masuk", map[string]any{
		"pengenal": emailUser,
		"password": "UserHttp#2026",
		"kanal":    "web",
	}, nil)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("login web gagal: %d %s", recLogin.Code, recLogin.Body.String())
	}
	var loginPayload httpx.MasukResponse
	_ = json.Unmarshal(recLogin.Body.Bytes(), &loginPayload)
	if loginPayload.Sesi == nil || loginPayload.Sesi.RefreshToken != nil {
		t.Fatal("mode web tidak boleh mengembalikan refresh_token di JSON body")
	}

	var refreshCookie *http.Cookie
	for _, c := range recLogin.Result().Cookies() {
		if c.Name == "indekos_refresh" {
			refreshCookie = c
		}
	}
	if refreshCookie == nil || !refreshCookie.HttpOnly || refreshCookie.SameSite != http.SameSiteStrictMode || refreshCookie.Path != "/api/v1/auth" {
		t.Fatalf("atribut cookie refresh tidak sesuai: %+v", refreshCookie)
	}

	// Refresh cookie tanpa header X-Requested-With wajib ditolak 403 CSRF.
	recNoCSRF := doJSON(t, h, http.MethodPost, "/api/v1/auth/refresh", nil, nil, refreshCookie)
	if recNoCSRF.Code != http.StatusForbidden {
		t.Fatalf("refresh cookie tanpa X-Requested-With seharusnya 403, dapat %d", recNoCSRF.Code)
	}
	// Dengan X-Requested-With berhasil memutar refresh token.
	recCSRFOK := doJSON(t, h, http.MethodPost, "/api/v1/auth/refresh", nil, map[string]string{"X-Requested-With": "XMLHttpRequest"}, refreshCookie)
	if recCSRFOK.Code != http.StatusOK {
		t.Fatalf("refresh cookie dengan X-Requested-With gagal: %d %s", recCSRFOK.Code, recCSRFOK.Body.String())
	}

	// 3. Akses /api/v1/dev/* oleh user biasa ditolak 403.
	recDevUser := doJSON(t, h, http.MethodGet, "/api/v1/dev/pengaturan", nil, map[string]string{
		"Authorization": "Bearer " + loginPayload.Sesi.AccessToken,
	})
	if recDevUser.Code != http.StatusForbidden {
		t.Fatalf("user biasa harus ditolak akses /api/v1/dev/*, dapat %d", recDevUser.Code)
	}

	// 4. Dev Admin tanpa 2FA ditolak, setelah aktifkan TOTP & login 2FA diterima.
	devID, setupTok, _ := idSvc.BuatDevAdminCLI(ctx, emailDev, "Dev HTTP", identitas.PeranDevAdmin)
	_ = idSvc.SetupDevAdmin(ctx, setupTok, "DevHttp#2026")
	recDevPra := doJSON(t, h, http.MethodPost, "/api/v1/auth/masuk", map[string]any{
		"pengenal": emailDev, "password": "DevHttp#2026", "kanal": "mobile",
	}, nil)
	var devPra httpx.MasukResponse
	_ = json.Unmarshal(recDevPra.Body.Bytes(), &devPra)
	// Tanpa 2FA -> /api/v1/dev/pengaturan ditolak 403 wajib_2fa.
	recTolak2FA := doJSON(t, h, http.MethodGet, "/api/v1/dev/pengaturan", nil, map[string]string{
		"Authorization": "Bearer " + devPra.Sesi.AccessToken,
	})
	if recTolak2FA.Code != http.StatusForbidden {
		t.Fatalf("dev_admin tanpa 2FA seharusnya ditolak 403, dapat %d", recTolak2FA.Code)
	}
	// Aktifkan 2FA via API.
	recDaftar2FA := doJSON(t, h, http.MethodPost, "/api/v1/me/2fa/daftar", nil, map[string]string{
		"Authorization": "Bearer " + devPra.Sesi.AccessToken,
	})
	var totpDaftar httpx.DaftarTOTPResponse
	_ = json.Unmarshal(recDaftar2FA.Body.Bytes(), &totpDaftar)
	kodeTOTP, _ := totp.GenerateCode(totpDaftar.Secret, time.Now().UTC())
	recKonf := doJSON(t, h, http.MethodPost, "/api/v1/me/2fa/konfirmasi", map[string]string{"kode": kodeTOTP}, map[string]string{
		"Authorization": "Bearer " + devPra.Sesi.AccessToken,
	})
	if recKonf.Code != http.StatusOK {
		t.Fatalf("konfirmasi 2FA gagal: %d %s", recKonf.Code, recKonf.Body.String())
	}
	// Login ulang -> tantangan 2FA -> selesai 2FA -> akses /api/v1/dev/pengaturan = 200.
	recDevMasuk := doJSON(t, h, http.MethodPost, "/api/v1/auth/masuk", map[string]any{
		"pengenal": emailDev, "password": "DevHttp#2026", "kanal": "mobile",
	}, nil)
	var devTantang httpx.MasukResponse
	_ = json.Unmarshal(recDevMasuk.Body.Bytes(), &devTantang)
	if !devTantang.Membutuhkan2fa || devTantang.TantanganToken == nil {
		t.Fatalf("seharusnya meminta 2FA: %+v", devTantang)
	}
	kodeTOTP2, _ := totp.GenerateCode(totpDaftar.Secret, time.Now().UTC())
	recDevSesi := doJSON(t, h, http.MethodPost, "/api/v1/auth/masuk/2fa", map[string]string{
		"tantangan_token": *devTantang.TantanganToken,
		"kode":            kodeTOTP2,
	}, nil)
	if recDevSesi.Code != http.StatusOK {
		t.Fatalf("masuk 2FA gagal: %d %s", recDevSesi.Code, recDevSesi.Body.String())
	}
	var devSesi httpx.SesiTokenResponse
	_ = json.Unmarshal(recDevSesi.Body.Bytes(), &devSesi)

	recDevOK := doJSON(t, h, http.MethodGet, "/api/v1/dev/pengaturan", nil, map[string]string{
		"Authorization": "Bearer " + devSesi.AccessToken,
	})
	if recDevOK.Code != http.StatusOK {
		t.Fatalf("dev_admin ber-2FA seharusnya 200, dapat %d %s", recDevOK.Code, recDevOK.Body.String())
	}

	// 5. Uji GET /media/signed (Cache-Control: no-store, private & tolak tanda tangan palsu).
	if _, err := storeMedia.Simpan(ctx, "onboarding/uji/foto.png", bytes.NewReader([]byte{0x89, 0x50, 0x4E, 0x47})); err != nil {
		t.Fatalf("Simpan media: %v", err)
	}
	signedURL, _ := storeMedia.URLBertandaTangan(ctx, "onboarding/uji/foto.png", 5*time.Minute)
	reqSigned := httptest.NewRequest(http.MethodGet, strings.TrimPrefix(signedURL, "http://localhost:8080"), nil)
	recSigned := httptest.NewRecorder()
	h.ServeHTTP(recSigned, reqSigned)
	if recSigned.Code != http.StatusOK || recSigned.Header().Get("Cache-Control") != "no-store, private" {
		t.Fatalf("signed media header/status salah: %d cc=%q", recSigned.Code, recSigned.Header().Get("Cache-Control"))
	}
	reqBadSig := httptest.NewRequest(http.MethodGet, strings.TrimPrefix(signedURL, "http://localhost:8080")+"00", nil)
	recBadSig := httptest.NewRecorder()
	h.ServeHTTP(recBadSig, reqBadSig)
	if recBadSig.Code != http.StatusForbidden {
		t.Fatalf("signed media signature palsu seharusnya 403, dapat %d", recBadSig.Code)
	}
	_ = devID
}

func TestHTTPKebocoranWorkspaceUndanganDanUploadMultipart(t *testing.T) {
	db, h, idSvc, _ := siapkanServerB1(t)
	ctx := context.Background()
	wsA, wsB := testdb.BuatDuaWorkspace(t, db)

	emailA := "ownera-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	emailB := "ownerb-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	tokA, _ := idSvc.Daftar(ctx, identitas.InputDaftar{Nama: "Owner A", Email: emailA, Password: "PasswordOwner#1"})
	tokB, _ := idSvc.Daftar(ctx, identitas.InputDaftar{Nama: "Owner B", Email: emailB, Password: "PasswordOwner#1"})
	_ = idSvc.VerifikasiEmail(ctx, tokA)
	_ = idSvc.VerifikasiEmail(ctx, tokB)

	resA, _ := idSvc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailA, Password: "PasswordOwner#1"})
	resB, _ := idSvc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailB, Password: "PasswordOwner#1"})
	idA := resA.Sesi.Akun.ID
	idB := resB.Sesi.Akun.ID

	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from pengajuan_owner where akun_id = any($1)", []pgtype.UUID{idA, idB})
			_, _ = tx.Exec(ctx, "delete from akun where id = any($1)", []pgtype.UUID{idA, idB})
			return nil
		})
	})

	// Tautkan A sebagai staf aktif di wsA dan B sebagai staf aktif di wsB untuk uji endpoint workspace.
	if err := db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if err := q.TambahKeanggotaanStafViaAdmin(ctx, store.TambahKeanggotaanStafViaAdminParams{WorkspaceID: wsA, AkunID: idA}); err != nil {
			return err
		}
		return q.TambahKeanggotaanStafViaAdmin(ctx, store.TambahKeanggotaanStafViaAdminParams{WorkspaceID: wsB, AkunID: idB})
	}); err != nil {
		t.Fatalf("seed keanggotaan: %v", err)
	}

	// A membuat undangan di wsA.
	recBuat := doJSON(t, h, http.MethodPost, "/api/v1/undangan", map[string]any{
		"jenis":          "penghuni",
		"tujuan_nama":    "Penghuni A",
		"tujuan_telepon": "081200009999",
	}, map[string]string{
		"Authorization":  "Bearer " + resA.Sesi.AccessToken,
		"X-Workspace-Id": tenant.FormatUUID(wsA),
	})
	if recBuat.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/undangan gagal: %d %s", recBuat.Code, recBuat.Body.String())
	}

	// B mencoba mengakses wsA -> ditolak 403.
	recBocorkah := doJSON(t, h, http.MethodGet, "/api/v1/undangan", nil, map[string]string{
		"Authorization":  "Bearer " + resB.Sesi.AccessToken,
		"X-Workspace-Id": tenant.FormatUUID(wsA),
	})
	if recBocorkah.Code != http.StatusForbidden {
		t.Fatalf("akun B tidak boleh membaca wsA, dapat %d", recBocorkah.Code)
	}
	// B membaca wsB sendiri -> daftar kosong (tidak melihat undangan wsA).
	recB := doJSON(t, h, http.MethodGet, "/api/v1/undangan", nil, map[string]string{
		"Authorization":  "Bearer " + resB.Sesi.AccessToken,
		"X-Workspace-Id": tenant.FormatUUID(wsB),
	})
	if recB.Code != http.StatusOK || strings.Contains(recB.Body.String(), "Penghuni A") {
		t.Fatalf("kebocoran data undangan ke wsB: %d %s", recB.Code, recB.Body.String())
	}

	// Upload dokumen multipart melalui HTTP.
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("jenis", "ktp")
	part, _ := mw.CreateFormFile("berkas", "ktp-uji.png")
	_, _ = part.Write(append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, make([]byte, 24)...))
	_ = mw.Close()

	reqUp := httptest.NewRequest(http.MethodPost, "/api/v1/onboarding/owner/dokumen", &body)
	reqUp.Header.Set("Content-Type", mw.FormDataContentType())
	reqUp.Header.Set("Authorization", "Bearer "+resA.Sesi.AccessToken)
	recUp := httptest.NewRecorder()
	h.ServeHTTP(recUp, reqUp)
	if recUp.Code != http.StatusCreated {
		t.Fatalf("upload multipart gagal: %d %s", recUp.Code, recUp.Body.String())
	}
}
