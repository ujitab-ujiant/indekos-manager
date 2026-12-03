package httpx

import (
	"net/http"
	"strings"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/devadmin"
	"indekos/backend/internal/tenant"
)

func (h *APIHandler) GetPlatformConfig(w http.ResponseWriter, r *http.Request) {
	if h.devadmin == nil {
		TulisJSON(w, http.StatusOK, PlatformPublicConfig{
			Branding: BrandingConfig{Nama: "Indekos", Slogan: "", LogoUrl: "/brand/logo-mark.png"},
			HalamanAwal: HalamanAwalConfig{
				Judul:                        "Manajemen Kos",
				Subjudul:                     "",
				DaftarKeunggulan:             []string{},
				TampilTombolDaftarPemilik:    true,
				TampilTombolAktivasiPenghuni: true,
			},
		})
		return
	}
	cfg, err := h.devadmin.AmbilKonfigurasiPublik(r.Context())
	if err != nil {
		TulisGalat(w, err)
		return
	}
	keunggulan := cfg.HalamanAwal.DaftarKeunggulan
	if keunggulan == nil {
		keunggulan = []string{}
	}
	var judulPemilikPtr, subjudulPemilikPtr *string
	if strings.TrimSpace(cfg.HalamanAwal.JudulPemilik) != "" {
		v := cfg.HalamanAwal.JudulPemilik
		judulPemilikPtr = &v
	}
	if strings.TrimSpace(cfg.HalamanAwal.SubjudulPemilik) != "" {
		v := cfg.HalamanAwal.SubjudulPemilik
		subjudulPemilikPtr = &v
	}
	TulisJSON(w, http.StatusOK, PlatformPublicConfig{
		Branding: BrandingConfig{
			Nama:    cfg.Branding.Nama,
			Slogan:  cfg.Branding.Slogan,
			LogoUrl: cfg.Branding.LogoURL,
		},
		HalamanAwal: HalamanAwalConfig{
			Judul:                        cfg.HalamanAwal.Judul,
			Subjudul:                     cfg.HalamanAwal.Subjudul,
			JudulPemilik:                 judulPemilikPtr,
			SubjudulPemilik:              subjudulPemilikPtr,
			DaftarKeunggulan:             keunggulan,
			TampilTombolDaftarPemilik:    cfg.HalamanAwal.TampilTombolDaftarPemilik,
			TampilTombolAktivasiPenghuni: cfg.HalamanAwal.TampilTombolAktivasiPenghuni,
		},
	})
}

func (h *APIHandler) GetDevPengajuan(w http.ResponseWriter, r *http.Request, params GetDevPengajuanParams) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	items, err := h.devadmin.DaftarPengajuan(r.Context(), id.PeranPlatform, derefString(params.Status))
	if err != nil {
		TulisGalat(w, err)
		return
	}
	out := make([]RingkasanPengajuanDevItem, 0, len(items))
	for _, it := range items {
		var emailPtr, alamatPtr *string
		if it.PemohonEmail != "" {
			v := it.PemohonEmail
			emailPtr = &v
		}
		if it.AlamatProperti != "" {
			v := it.AlamatProperti
			alamatPtr = &v
		}
		out = append(out, RingkasanPengajuanDevItem{
			Id:             tenant.FormatUUID(it.ID),
			PemohonNama:    it.PemohonNama,
			PemohonEmail:   emailPtr,
			Status:         it.Status,
			NamaProperti:   it.NamaProperti,
			AlamatProperti: alamatPtr,
			PerkiraanKamar: int(it.PerkiraanKamar),
			UmurJam:        float32(it.UmurJam),
			DikirimAt:      it.DikirimAt,
			DibuatAt:       it.DibuatAt,
		})
	}
	TulisJSON(w, http.StatusOK, DaftarPengajuanDevResponse{Items: out})
}

func (h *APIHandler) GetDevPengajuanDetail(w http.ResponseWriter, r *http.Request, pengajuanId string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	pid, err := tenant.ParseUUID(strings.TrimSpace(pengajuanId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID pengajuan tidak valid"})
		return
	}
	detail, err := h.devadmin.DetailPengajuan(r.Context(), id.PeranPlatform, pid)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	dups := make([]DuplikatSinyalItem, 0, len(detail.Duplikat))
	for _, d := range detail.Duplikat {
		var alamatPtr *string
		if d.AlamatProperti != "" {
			v := d.AlamatProperti
			alamatPtr = &v
		}
		dups = append(dups, DuplikatSinyalItem{
			PengajuanId:    tenant.FormatUUID(d.PengajuanID),
			Status:         d.Status,
			NamaProperti:   d.NamaProperti,
			AlamatProperti: alamatPtr,
			KtpSama:        d.KTPSama,
			WaSama:         d.WASama,
			AlamatSama:     d.AlamatSama,
		})
	}
	TulisJSON(w, http.StatusOK, DetailPengajuanDevResponse{
		Pengajuan:       mapPengajuanOwner(detail.Pengajuan),
		PemohonNama:     detail.PemohonNama,
		PemohonEmail:    detail.PemohonEmail,
		Checklist:       detail.Checklist,
		CatatanInternal: detail.CatatanInternal,
		Duplikat:        dups,
	})
}

func (h *APIHandler) PostDevPengajuanTinjau(w http.ResponseWriter, r *http.Request, pengajuanId string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	pid, err := tenant.ParseUUID(strings.TrimSpace(pengajuanId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID pengajuan tidak valid"})
		return
	}
	if err := h.devadmin.MulaiTinjau(r.Context(), id.AkunID, id.PeranPlatform, pid, tenant.RequestIDFromContext(r.Context())); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Pengajuan ditandai sedang ditinjau."})
}

func (h *APIHandler) PutDevPengajuanChecklist(w http.ResponseWriter, r *http.Request, pengajuanId string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	pid, err := tenant.ParseUUID(strings.TrimSpace(pengajuanId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID pengajuan tidak valid"})
		return
	}
	req, ok := bacaJSON[ChecklistDevRequest](w, r)
	if !ok {
		return
	}
	if err := h.devadmin.SimpanChecklist(r.Context(), id.AkunID, id.PeranPlatform, pid, req.Checklist, derefString(req.CatatanInternal), tenant.RequestIDFromContext(r.Context())); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Checklist verifikasi diperbarui."})
}

func (h *APIHandler) PostDevPengajuanKeputusan(w http.ResponseWriter, r *http.Request, pengajuanId string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	pid, err := tenant.ParseUUID(strings.TrimSpace(pengajuanId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID pengajuan tidak valid"})
		return
	}
	req, ok := bacaJSON[KeputusanDevRequest](w, r)
	if !ok {
		return
	}
	var itemRevisi []string
	if req.ItemRevisi != nil {
		itemRevisi = *req.ItemRevisi
	}
	res, err := h.devadmin.PutuskanPengajuan(r.Context(), devadmin.InputKeputusan{
		PengajuanID:     pid,
		ActorID:         id.AkunID,
		ActorPeran:      id.PeranPlatform,
		Keputusan:       string(req.Keputusan),
		ItemRevisi:      itemRevisi,
		Alasan:          derefString(req.Alasan),
		CatatanInternal: derefString(req.CatatanInternal),
		RequestID:       tenant.RequestIDFromContext(r.Context()),
	})
	if err != nil {
		TulisGalat(w, err)
		return
	}
	var wsPtr *string
	if res.WorkspaceID.Valid {
		v := tenant.FormatUUID(res.WorkspaceID)
		wsPtr = &v
	}
	TulisJSON(w, http.StatusOK, KeputusanDevResponse{
		Id:          tenant.FormatUUID(res.ID),
		Status:      res.Status,
		WorkspaceId: wsPtr,
	})
}

func (h *APIHandler) GetDevPengaturan(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	items, err := h.devadmin.DaftarPengaturan(r.Context(), id.PeranPlatform)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	out := make([]PengaturanItem, 0, len(items))
	for _, it := range items {
		out = append(out, PengaturanItem{
			Kunci:     it.Kunci,
			Nilai:     it.Nilai,
			UpdatedAt: it.UpdatedAt,
		})
	}
	TulisJSON(w, http.StatusOK, DaftarPengaturanResponse{Items: out})
}

func (h *APIHandler) PutDevPengaturan(w http.ResponseWriter, r *http.Request, kunci string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	req, ok := bacaJSON[UbahPengaturanRequest](w, r)
	if !ok {
		return
	}
	it, err := h.devadmin.UbahPengaturan(r.Context(), id.AkunID, id.PeranPlatform, strings.TrimSpace(kunci), req.Nilai, tenant.RequestIDFromContext(r.Context()))
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PengaturanItem{
		Kunci:     it.Kunci,
		Nilai:     it.Nilai,
		UpdatedAt: it.UpdatedAt,
	})
}

func (h *APIHandler) GetDevRetensi(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	items, err := h.devadmin.DaftarRetensi(r.Context(), id.PeranPlatform)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	out := make([]RetensiItem, 0, len(items))
	for _, it := range items {
		out = append(out, RetensiItem{
			Jenis:          it.Jenis,
			MasaSimpanHari: int(it.MasaSimpanHari),
			Keterangan:     it.Keterangan,
			Aktif:          it.Aktif,
			UpdatedAt:      it.UpdatedAt,
		})
	}
	TulisJSON(w, http.StatusOK, DaftarRetensiResponse{Items: out})
}

func (h *APIHandler) PutDevRetensi(w http.ResponseWriter, r *http.Request, jenis string) {
	id, ok := wajibDevAdmin2FA(w, r)
	if !ok {
		return
	}
	req, ok := bacaJSON[UbahRetensiRequest](w, r)
	if !ok {
		return
	}
	it, err := h.devadmin.UbahRetensi(r.Context(), id.AkunID, id.PeranPlatform, strings.TrimSpace(jenis), int32(req.MasaSimpanHari), req.Aktif, tenant.RequestIDFromContext(r.Context()))
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, RetensiItem{
		Jenis:          it.Jenis,
		MasaSimpanHari: int(it.MasaSimpanHari),
		Keterangan:     it.Keterangan,
		Aktif:          it.Aktif,
		UpdatedAt:      it.UpdatedAt,
	})
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func authIdentitasOpsional(r *http.Request) (auth.Identitas, bool) {
	return auth.IdentitasFromContext(r.Context())
}
