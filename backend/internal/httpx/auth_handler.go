package httpx

import (
	"net/http"
	"strings"

	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/tenant"
)

func (h *APIHandler) PostAuthDaftar(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[DaftarRequest](w, r)
	if !ok {
		return
	}
	if _, err := h.identitas.Daftar(r.Context(), identitas.InputDaftar{
		Nama:      req.Nama,
		Email:     string(req.Email),
		Password:  req.Password,
		RequestID: tenant.RequestIDFromContext(r.Context()),
		IP:        ambilIPNetip(r),
	}); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusAccepted, PesanResponse{
		Pesan: "Jika alamat email memenuhi syarat, tautan verifikasi telah dikirim.",
	})
}

func (h *APIHandler) PostAuthVerifikasiEmail(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[TokenRequest](w, r)
	if !ok {
		return
	}
	if err := h.identitas.VerifikasiEmail(r.Context(), req.Token); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Email berhasil diverifikasi."})
}

func (h *APIHandler) PostAuthMasuk(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[MasukRequest](w, r)
	if !ok {
		return
	}
	kanal := identitas.KanalWeb
	if req.Kanal != nil {
		kanal = string(*req.Kanal)
	}
	res, err := h.identitas.Masuk(r.Context(), identitas.InputMasuk{
		Pengenal:  req.Pengenal,
		Password:  req.Password,
		Kanal:     kanal,
		UserAgent: r.UserAgent(),
		IP:        ambilIPNetip(r),
	})
	if err != nil {
		TulisGalat(w, err)
		return
	}
	if res.Membutuhkan2FA {
		tok := res.TantanganToken
		TulisJSON(w, http.StatusOK, MasukResponse{
			Membutuhkan2fa: true,
			TantanganToken: &tok,
		})
		return
	}
	sesiResp := h.kirimSesiToken(w, res.Sesi)
	TulisJSON(w, http.StatusOK, MasukResponse{
		Membutuhkan2fa: false,
		Sesi:           &sesiResp,
	})
}

func (h *APIHandler) PostAuthMasuk2FA(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[Masuk2FARequest](w, r)
	if !ok {
		return
	}
	sesi, err := h.identitas.Masuk2FA(r.Context(), identitas.InputMasuk2FA{
		TantanganToken: req.TantanganToken,
		Kode:           req.Kode,
		UserAgent:      r.UserAgent(),
		IP:             ambilIPNetip(r),
	})
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, h.kirimSesiToken(w, &sesi))
}

func (h *APIHandler) PostAuthRefresh(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[RefreshRequest](w, r)
	if !ok {
		return
	}
	rawRefresh, ok := ambilRefreshTokenDanCekCSRF(w, r, req.RefreshToken)
	if !ok {
		return
	}
	sesi, err := h.identitas.Refresh(r.Context(), rawRefresh, r.UserAgent(), ambilIPNetip(r))
	if err != nil {
		hapusRefreshCookie(w, h.cookieSecure)
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, h.kirimSesiToken(w, &sesi))
}

func (h *APIHandler) PostAuthKeluar(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[RefreshRequest](w, r)
	if !ok {
		return
	}
	rawRefresh, ok := ambilRefreshTokenDanCekCSRF(w, r, req.RefreshToken)
	if !ok {
		return
	}
	_ = h.identitas.Keluar(r.Context(), rawRefresh)
	hapusRefreshCookie(w, h.cookieSecure)
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Berhasil keluar."})
}

func (h *APIHandler) PostAuthLupaPassword(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[LupaPasswordRequest](w, r)
	if !ok {
		return
	}
	if _, err := h.identitas.LupaPassword(r.Context(), string(req.Email)); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusAccepted, PesanResponse{
		Pesan: "Jika alamat email terdaftar, instruksi pengaturan ulang kata sandi telah dikirim.",
	})
}

func (h *APIHandler) PostAuthResetPassword(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[ResetPasswordRequest](w, r)
	if !ok {
		return
	}
	if err := h.identitas.ResetPassword(r.Context(), req.Token, req.PasswordBaru); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Kata sandi berhasil diperbarui."})
}

func (h *APIHandler) PostAuthSetupDevAdmin(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[ResetPasswordRequest](w, r)
	if !ok {
		return
	}
	if err := h.identitas.SetupDevAdmin(r.Context(), req.Token, req.PasswordBaru); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Kata sandi Dev Admin berhasil ditetapkan."})
}

func (h *APIHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	profil, err := h.identitas.AmbilProfilSaya(r.Context(), id.AkunID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	anggota := make([]KeanggotaanItem, 0, len(profil.Keanggotaan))
	for _, k := range profil.Keanggotaan {
		anggota = append(anggota, KeanggotaanItem{
			WorkspaceId:     tenant.FormatUUID(k.WorkspaceID),
			WorkspaceNama:   k.WorkspaceNama,
			WorkspaceStatus: k.WorkspaceStatus,
			PeranSistem:     k.PeranSistem,
		})
	}
	TulisJSON(w, http.StatusOK, ProfilSayaResponse{
		Akun:        mapRingkasanAkun(profil.Akun),
		Keanggotaan: anggota,
	})
}

func (h *APIHandler) GetMeSesi(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	items, err := h.identitas.DaftarSesi(r.Context(), id.AkunID, id.SesiID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	resp := make([]SesiPerangkatItem, 0, len(items))
	for _, it := range items {
		var ipPtr *string
		if it.IP != "" {
			v := it.IP
			ipPtr = &v
		}
		resp = append(resp, SesiPerangkatItem{
			Id:                tenant.FormatUUID(it.ID),
			Kanal:             it.Kanal,
			UserAgent:         it.UserAgent,
			Ip:                ipPtr,
			DibuatAt:          it.DibuatAt,
			TerakhirDipakaiAt: it.TerakhirDipakai,
			KedaluwarsaAt:     it.KedaluwarsaAt,
			SesiSaatIni:       it.SesiSaatIni,
		})
	}
	TulisJSON(w, http.StatusOK, DaftarSesiResponse{Items: resp})
}

func (h *APIHandler) DeleteMeSesiSemua(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	if err := h.identitas.CabutSemuaSesi(r.Context(), id.AkunID); err != nil {
		TulisGalat(w, err)
		return
	}
	hapusRefreshCookie(w, h.cookieSecure)
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Semua sesi perangkat telah dicabut."})
}

func (h *APIHandler) DeleteMeSesiSatu(w http.ResponseWriter, r *http.Request, sesiId string) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	sid, err := tenant.ParseUUID(strings.TrimSpace(sesiId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID sesi tidak valid"})
		return
	}
	if err := h.identitas.CabutSatuSesi(r.Context(), id.AkunID, sid); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Sesi perangkat dicabut."})
}

func (h *APIHandler) PostMe2FADaftar(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	p, err := h.identitas.DaftarTOTP(r.Context(), id.AkunID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, DaftarTOTPResponse{
		Secret:     p.SecretBase32,
		UrlOtpauth: p.URLOTPAuth,
	})
}

func (h *APIHandler) PostMe2FAKonfirmasi(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	req, ok := bacaJSON[KonfirmasiTOTPRequest](w, r)
	if !ok {
		return
	}
	cad, err := h.identitas.KonfirmasiTOTP(r.Context(), id.AkunID, req.Kode)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, AktifTOTPResponse{KodeCadangan: cad})
}

func (h *APIHandler) kirimSesiToken(w http.ResponseWriter, s *identitas.HasilSesi) SesiTokenResponse {
	resp := SesiTokenResponse{
		AccessToken:   s.AccessToken,
		KedaluwarsaAt: s.Kedaluwarsa,
		Akun:          mapRingkasanAkun(s.Akun),
	}
	if s.Kanal == identitas.KanalWeb {
		setRefreshCookie(w, s.RefreshToken, h.cookieSecure)
	} else {
		rt := s.RefreshToken
		resp.RefreshToken = &rt
	}
	return resp
}

func mapRingkasanAkun(a identitas.RingkasanAkun) RingkasanAkun {
	var peranPtr *string
	if a.PeranPlatform != "" {
		v := a.PeranPlatform
		peranPtr = &v
	}
	var telpPtr *string
	if a.Telepon != "" {
		v := a.Telepon
		telpPtr = &v
	}
	return RingkasanAkun{
		Id:                 tenant.FormatUUID(a.ID),
		Nama:               a.Nama,
		Email:              a.Email,
		Telepon:            telpPtr,
		PeranPlatform:      peranPtr,
		EmailTerverifikasi: a.EmailTerverifikasi,
		TotpAktif:          a.TOTPAktif,
	}
}
