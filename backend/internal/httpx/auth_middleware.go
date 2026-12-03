package httpx

import (
	"net/http"
	"net/netip"
	"strings"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5/pgtype"
)

const namaCookieRefresh = "indekos_refresh"

// Autentikasi memverifikasi header Authorization: Bearer <token> bila ada
// dan menyisipkan auth.Identitas ke context. Permintaan tanpa header atau token invalid
// tetap diteruskan ke handler agar rute publik tetap bisa diakses dan rute privat menolak 401.
func Autentikasi(tokens *auth.PembuatToken) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if tokens != nil {
				if authz := r.Header.Get("Authorization"); authz != "" {
					if tok, ok := cutBearer(authz); ok {
						if klaim, err := tokens.Verifikasi(tok, auth.JenisTokenAkses, time.Now().UTC()); err == nil {
							if akunID, err := tenant.ParseUUID(klaim.AkunID); err == nil {
								sesiID, _ := tenant.ParseUUID(klaim.SesiID)
								ctx := auth.WithIdentitas(r.Context(), auth.Identitas{
									AkunID:        akunID,
									SesiID:        sesiID,
									PeranPlatform: klaim.PeranPlatform,
									TOTPLolos:     klaim.TOTPLolos,
								})
								r = r.WithContext(ctx)
							}
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func cutBearer(v string) (string, bool) {
	if len(v) < 7 || !strings.EqualFold(v[:7], "Bearer ") {
		return "", false
	}
	tok := strings.TrimSpace(v[7:])
	return tok, tok != ""
}

func wajibLogin(w http.ResponseWriter, r *http.Request) (auth.Identitas, bool) {
	id, ok := auth.IdentitasFromContext(r.Context())
	if !ok {
		TulisGalat(w, &AppError{
			Status: http.StatusUnauthorized,
			Kode:   "belum_masuk",
			Pesan:  "Autentikasi diperlukan",
		})
		return auth.Identitas{}, false
	}
	return id, true
}

func wajibDevAdmin2FA(w http.ResponseWriter, r *http.Request) (auth.Identitas, bool) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return auth.Identitas{}, false
	}
	if !identitas.PeranPlatformSah(id.PeranPlatform) {
		TulisGalat(w, &AppError{
			Status: http.StatusForbidden,
			Kode:   "akses_ditolak",
			Pesan:  "Hanya peran Dev Admin yang diperbolehkan",
		})
		return auth.Identitas{}, false
	}
	if !id.TOTPLolos {
		TulisGalat(w, &AppError{
			Status: http.StatusForbidden,
			Kode:   "wajib_2fa",
			Pesan:  "Verifikasi 2FA TOTP wajib diselesaikan untuk akses konsol Dev Admin",
		})
		return auth.Identitas{}, false
	}
	return id, true
}

func wajibWorkspace(w http.ResponseWriter, r *http.Request, idSvc *identitas.Service) (auth.Identitas, pgtype.UUID, bool) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return auth.Identitas{}, pgtype.UUID{}, false
	}
	rawWS := strings.TrimSpace(r.Header.Get("X-Workspace-Id"))
	wsID, err := tenant.ParseUUID(rawWS)
	if err != nil {
		TulisGalat(w, &AppError{
			Status: http.StatusBadRequest,
			Kode:   "workspace_wajib",
			Pesan:  "Header X-Workspace-Id wajib valid",
		})
		return auth.Identitas{}, pgtype.UUID{}, false
	}
	if idSvc == nil {
		TulisGalat(w, &AppError{
			Status: http.StatusServiceUnavailable,
			Kode:   "layanan_belum_siap",
			Pesan:  "Layanan identitas belum siap",
		})
		return auth.Identitas{}, pgtype.UUID{}, false
	}
	anggota, err := idSvc.PeriksaKeanggotaanAktif(r.Context(), wsID, id.AkunID)
	if err != nil {
		TulisGalat(w, err)
		return auth.Identitas{}, pgtype.UUID{}, false
	}
	if anggota.PeranSistem == "owner" && !id.TOTPLolos {
		TulisGalat(w, &AppError{
			Status: http.StatusForbidden,
			Kode:   "wajib_2fa",
			Pesan:  "Verifikasi 2FA TOTP wajib diselesaikan oleh Owner",
		})
		return auth.Identitas{}, pgtype.UUID{}, false
	}
	return id, wsID, true
}

func setRefreshCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     namaCookieRefresh,
		Value:    token,
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(identitas.DurasiRefresh.Seconds()),
	})
}

func hapusRefreshCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     namaCookieRefresh,
		Value:    "",
		Path:     "/api/v1/auth",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func ambilRefreshTokenDanCekCSRF(w http.ResponseWriter, r *http.Request, bodyRefresh *string) (string, bool) {
	if bodyRefresh != nil && strings.TrimSpace(*bodyRefresh) != "" {
		return strings.TrimSpace(*bodyRefresh), true
	}
	// Mode cookie web wajib mengirim header anti-CSRF X-Requested-With.
	if strings.TrimSpace(r.Header.Get("X-Requested-With")) == "" {
		TulisGalat(w, &AppError{
			Status: http.StatusForbidden,
			Kode:   "csrf_ditolak",
			Pesan:  "Header X-Requested-With wajib diisi pada mode cookie",
		})
		return "", false
	}
	c, err := r.Cookie(namaCookieRefresh)
	if err != nil || strings.TrimSpace(c.Value) == "" {
		return "", true
	}
	return strings.TrimSpace(c.Value), true
}

func ambilIPNetip(r *http.Request) *netip.Addr {
	raw := ambilIP(r)
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return nil
	}
	return &addr
}
