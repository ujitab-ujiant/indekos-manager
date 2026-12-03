package httpx

import (
	"net/http"
	"strings"

	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/tenant"
)

func (h *APIHandler) GetUndangan(w http.ResponseWriter, r *http.Request) {
	_, wsID, ok := wajibWorkspace(w, r, h.identitas)
	if !ok {
		return
	}
	items, err := h.identitas.DaftarUndangan(r.Context(), wsID)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	resp := make([]UndanganItem, 0, len(items))
	for _, u := range items {
		resp = append(resp, mapUndanganItem(u))
	}
	TulisJSON(w, http.StatusOK, DaftarUndanganResponse{Items: resp})
}

func (h *APIHandler) PostUndangan(w http.ResponseWriter, r *http.Request) {
	id, wsID, ok := wajibWorkspace(w, r, h.identitas)
	if !ok {
		return
	}
	req, ok := bacaJSON[BuatUndanganRequest](w, r)
	if !ok {
		return
	}
	u, tok, err := h.identitas.BuatUndangan(r.Context(), identitas.InputBuatUndangan{
		WorkspaceID:   wsID,
		DibuatOleh:    id.AkunID,
		Jenis:         string(req.Jenis),
		TujuanNama:    req.TujuanNama,
		TujuanEmail:   derefString(req.TujuanEmail),
		TujuanTelepon: derefString(req.TujuanTelepon),
		PeranLabel:    derefString(req.PeranLabel),
		RequestID:     tenant.RequestIDFromContext(r.Context()),
		IP:            ambilIPNetip(r),
	})
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusCreated, BuatUndanganResponse{
		Undangan: mapUndanganItem(u),
		Token:    tok,
	})
}

func (h *APIHandler) DeleteUndangan(w http.ResponseWriter, r *http.Request, undanganId string) {
	id, wsID, ok := wajibWorkspace(w, r, h.identitas)
	if !ok {
		return
	}
	uid, err := tenant.ParseUUID(strings.TrimSpace(undanganId))
	if err != nil {
		TulisGalat(w, &AppError{Status: http.StatusBadRequest, Kode: "id_tidak_valid", Pesan: "ID undangan tidak valid"})
		return
	}
	if err := h.identitas.CabutUndangan(r.Context(), wsID, id.AkunID, uid, tenant.RequestIDFromContext(r.Context()), ambilIPNetip(r)); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Undangan dicabut."})
}

func (h *APIHandler) GetUndanganCek(w http.ResponseWriter, r *http.Request, params GetUndanganCekParams) {
	info, err := h.identitas.CekUndangan(r.Context(), params.Token)
	if err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, InfoUndanganResponse{
		WorkspaceNama: info.WorkspaceNama,
		Jenis:         info.Jenis,
		TujuanNama:    info.TujuanNama,
		PeranLabel:    info.PeranLabel,
		Sah:           info.Sah,
		Status:        info.Status,
	})
}

func (h *APIHandler) PostUndanganTerima(w http.ResponseWriter, r *http.Request) {
	req, ok := bacaJSON[TerimaUndanganRequest](w, r)
	if !ok {
		return
	}
	in := identitas.InputTerimaUndangan{
		Token:    req.Token,
		Password: derefString(req.Password),
	}
	if id, loggedIn := authIdentitasOpsional(r); loggedIn {
		in.AkunID = id.AkunID
	}
	if err := h.identitas.TerimaUndangan(r.Context(), in); err != nil {
		TulisGalat(w, err)
		return
	}
	TulisJSON(w, http.StatusOK, PesanResponse{Pesan: "Undangan berhasil diterima."})
}

func mapUndanganItem(u identitas.Undangan) UndanganItem {
	var emailPtr, telpPtr *string
	if u.TujuanEmail != "" {
		v := u.TujuanEmail
		emailPtr = &v
	}
	if u.TujuanTelepon != "" {
		v := u.TujuanTelepon
		telpPtr = &v
	}
	return UndanganItem{
		Id:            tenant.FormatUUID(u.ID),
		WorkspaceId:   tenant.FormatUUID(u.WorkspaceID),
		Jenis:         u.Jenis,
		TujuanNama:    u.TujuanNama,
		TujuanEmail:   emailPtr,
		TujuanTelepon: telpPtr,
		PeranLabel:    u.PeranLabel,
		Status:        u.Status,
		KedaluwarsaAt: u.KedaluwarsaAt,
		DibuatAt:      u.DibuatAt,
	}
}
