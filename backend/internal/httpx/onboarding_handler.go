package httpx

import (
	"io"
	"net/http"
	"strings"

	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/tenant"
)

func (h *APIHandler) GetOnboardingOwner(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	p, err := h.onboarding.AmbilPengajuan(r.Context(), id.AkunID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, mapPengajuanOwner(p))
}

func (h *APIHandler) PutOnboardingOwnerDraf(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	req, ok := bacaJSON[SimpanDrafOwnerRequest](w, r)
	if !ok {
		return
	}
	p, err := h.onboarding.SimpanDraf(r.Context(), onboarding.InputSimpanDraf{
		AkunID:         id.AkunID,
		NamaKTP:        req.NamaKtp,
		JenisPemilik:   string(req.JenisPemilik),
		AlamatDomisili: req.AlamatDomisili,
		NomorWA:        req.NomorWa,
		NomorKTP:       derefString(req.NomorKtp),
		NamaProperti:   req.NamaProperti,
		AlamatProperti: req.AlamatProperti,
		PerkiraanKamar: int32(req.PerkiraanKamar),
		KontakProperti: derefString(req.KontakProperti),
	})
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, mapPengajuanOwner(p))
}

func (h *APIHandler) PostOnboardingOwnerDokumen(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6*1024*1024)
	if err := r.ParseMultipartForm(6 * 1024 * 1024); err != nil {
		TulisGalat(w, &AppError{
			Status: http.StatusBadRequest,
			Kode:   "unggah_gagal",
			Pesan:  "Format unggahan multipart tidak valid atau ukuran melebihi batas",
		})
		return
	}
	jenis := strings.TrimSpace(r.FormValue("jenis"))
	f, _, err := r.FormFile("berkas")
	if err != nil {
		TulisGalat(w, &AppError{
			Status: http.StatusBadRequest,
			Kode:   "berkas_wajib",
			Pesan:  "Field berkas wajib disertakan",
		})
		return
	}
	defer func() { _ = f.Close() }()

	isi, err := io.ReadAll(io.LimitReader(f, 5*1024*1024+1))
	if err != nil {
		TulisGalat(w, err)
		return
	}
	if int64(len(isi)) > 5*1024*1024 {
		TulisGalat(w, &AppError{
			Status: http.StatusBadRequest,
			Kode:   "berkas_terlalu_besar",
			Pesan:  "Ukuran berkas maksimal 5 MB",
		})
		return
	}
	doc, err := h.onboarding.UnggahDokumen(r.Context(), id.AkunID, jenis, isi)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusCreated, mapDokumenItem(doc))
}

func (h *APIHandler) DeleteOnboardingOwnerDokumen(w http.ResponseWriter, r *http.Request, dokumenId string) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	did, err := tenant.ParseUUID(strings.TrimSpace(dokumenId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID dokumen tidak valid"})
		return
	}
	if err := h.onboarding.HapusDokumen(r.Context(), id.AkunID, did); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Dokumen dihapus."})
}

func (h *APIHandler) PostOnboardingOwnerKirim(w http.ResponseWriter, r *http.Request) {
	id, ok := wajibLogin(w, r)
	if !ok {
		return
	}
	p, err := h.onboarding.KirimPengajuan(r.Context(), id.AkunID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, mapPengajuanOwner(p))
}

func mapPengajuanOwner(p onboarding.Pengajuan) PengajuanOwnerResponse {
	docs := make([]DokumenPengajuanItem, 0, len(p.Dokumen))
	for _, d := range p.Dokumen {
		docs = append(docs, mapDokumenItem(d))
	}
	var wsPtr, alasanPtr *string
	if p.WorkspaceID.Valid {
		v := tenant.FormatUUID(p.WorkspaceID)
		wsPtr = &v
	}
	if p.AlasanKeputusan != "" {
		v := p.AlasanKeputusan
		alasanPtr = &v
	}
	var revPtr *[]string
	if len(p.ItemRevisi) > 0 {
		v := p.ItemRevisi
		revPtr = &v
	}
	return PengajuanOwnerResponse{
		Id:              tenant.FormatUUID(p.ID),
		WorkspaceId:     wsPtr,
		Status:          p.Status,
		NamaKtp:         p.NamaKTP,
		JenisPemilik:    p.JenisPemilik,
		AlamatDomisili:  p.AlamatDomisili,
		NomorWa:         p.NomorWA,
		KtpTerisi:       p.KTPTerisi,
		NamaProperti:    p.NamaProperti,
		AlamatProperti:  p.AlamatProperti,
		PerkiraanKamar:  int(p.PerkiraanKamar),
		KontakProperti:  p.KontakProperti,
		ItemRevisi:      revPtr,
		AlasanKeputusan: alasanPtr,
		Dokumen:         docs,
	}
}

func mapDokumenItem(d onboarding.Dokumen) DokumenPengajuanItem {
	var urlPtr *string
	if d.URLBertandaTangan != "" {
		v := d.URLBertandaTangan
		urlPtr = &v
	}
	return DokumenPengajuanItem{
		Id:                tenant.FormatUUID(d.ID),
		Jenis:             DokumenPengajuanItemJenis(d.Jenis),
		Mime:              d.MIME,
		Ukuran:            d.Ukuran,
		UrlBertandaTangan: urlPtr,
		DibuatAt:          d.DibuatAt,
	}
}
