package devadmin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"indekos/backend/internal/audit"
	"indekos/backend/internal/domain/onboarding"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

type Service struct {
	db               *store.DB
	river            *river.Client[pgx.Tx]
	storage          storage.Penyimpanan
	defaultBrandName string
	defaultLogoURL   string
}

func NewService(
	db *store.DB,
	riverClient *river.Client[pgx.Tx],
	storeMedia storage.Penyimpanan,
	defaultBrandName string,
	defaultLogoURL string,
) *Service {
	if defaultBrandName == "" {
		defaultBrandName = "Indekos"
	}
	if defaultLogoURL == "" {
		defaultLogoURL = "/brand/logo-mark.png"
	}
	return &Service{
		db:               db,
		river:            riverClient,
		storage:          storeMedia,
		defaultBrandName: defaultBrandName,
		defaultLogoURL:   defaultLogoURL,
	}
}

// AmbilKonfigurasiPublik mengembalikan branding dan konten halaman awal untuk klien web/mobile,
// dengan fallback ke konfigurasi server apabila admin belum mengisinya di pengaturan_platform.
func (s *Service) AmbilKonfigurasiPublik(ctx context.Context) (KonfigurasiPublik, error) {
	cfg := KonfigurasiPublik{
		Branding: BrandingConfig{
			Nama:    s.defaultBrandName,
			Slogan:  "Manajemen kos terpadu dari kamar hingga laporan kas",
			LogoURL: s.defaultLogoURL,
		},
		HalamanAwal: HalamanAwalConfig{
			Judul:                        "Temukan kos nyaman sesuai lokasimu",
			Subjudul:                     "Cari kos terdekat, filter wilayah dan harga, cek kamar tersedia, hingga pantau tagihan kos yang sedang dihuni dari satu akun.",
			JudulPemilik:                 "Punya kos sendiri tapi bingung pencatatan?",
			SubjudulPemilik:              "Dari akun yang sama, beralih ke mode Pemilik untuk mencatat kamar, kontrak, pembayaran cepat, dan laporan kas secara tertib.",
			DaftarKeunggulan:             []string{"Status kamar dan okupansi dihitung otomatis", "Catat pembayaran dalam beberapa ketukan", "Laporan kas append-only dan deposit terpantau"},
			TampilTombolDaftarPemilik:    true,
			TampilTombolAktivasiPenghuni: true,
		},
	}

	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if raw, err := q.AmbilPengaturanPlatform(ctx, "branding"); err == nil && len(raw) > 0 {
			var b BrandingConfig
			if json.Unmarshal(raw, &b) == nil {
				if strings.TrimSpace(b.Nama) != "" {
					cfg.Branding.Nama = b.Nama
				}
				if strings.TrimSpace(b.Slogan) != "" {
					cfg.Branding.Slogan = b.Slogan
				}
				if strings.TrimSpace(b.LogoURL) != "" {
					cfg.Branding.LogoURL = b.LogoURL
				}
			}
		}
		if raw, err := q.AmbilPengaturanPlatform(ctx, "halaman_awal"); err == nil && len(raw) > 0 {
			var h HalamanAwalConfig
			if json.Unmarshal(raw, &h) == nil {
				if strings.TrimSpace(h.Judul) != "" {
					cfg.HalamanAwal.Judul = h.Judul
				}
				if strings.TrimSpace(h.Subjudul) != "" {
					cfg.HalamanAwal.Subjudul = h.Subjudul
				}
				if strings.TrimSpace(h.JudulPemilik) != "" {
					cfg.HalamanAwal.JudulPemilik = h.JudulPemilik
				}
				if strings.TrimSpace(h.SubjudulPemilik) != "" {
					cfg.HalamanAwal.SubjudulPemilik = h.SubjudulPemilik
				}
				if len(h.DaftarKeunggulan) > 0 {
					cfg.HalamanAwal.DaftarKeunggulan = h.DaftarKeunggulan
				}
				cfg.HalamanAwal.TampilTombolDaftarPemilik = h.TampilTombolDaftarPemilik
				cfg.HalamanAwal.TampilTombolAktivasiPenghuni = h.TampilTombolAktivasiPenghuni
			}
		}
		return nil
	})
	return cfg, err
}

func (s *Service) DaftarPengajuan(ctx context.Context, actorPeran, status string) ([]RingkasanPengajuan, error) {
	if !BolehBacaDev(actorPeran) {
		return nil, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya peran Dev Admin yang dapat mengakses antrean"}
	}
	sekarang := time.Now().UTC()
	var hasil []RingkasanPengajuan
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarPengajuanDev(ctx, store.DaftarPengajuanDevParams{
			Column1: strings.TrimSpace(status),
			Limit:   100,
		})
		if err != nil {
			return err
		}
		hasil = make([]RingkasanPengajuan, 0, len(rows))
		for _, r := range rows {
			refTime := r.CreatedAt.Time
			var dikirimAt *time.Time
			if r.DikirimAt.Valid {
				t := r.DikirimAt.Time
				dikirimAt = &t
				refTime = t
			}
			umur := sekarang.Sub(refTime).Hours()
			if umur < 0 {
				umur = 0
			}
			hasil = append(hasil, RingkasanPengajuan{
				ID:             r.ID,
				PemohonNama:    r.PemohonNama,
				PemohonEmail:   r.PemohonEmail,
				Status:         r.Status,
				NamaProperti:   r.NamaProperti,
				AlamatProperti: r.AlamatProperti,
				PerkiraanKamar: r.PerkiraanKamar,
				UmurJam:        umur,
				DikirimAt:      dikirimAt,
				DibuatAt:       r.CreatedAt.Time,
			})
		}
		return nil
	})
	return hasil, err
}

func (s *Service) DetailPengajuan(ctx context.Context, actorPeran string, pengajuanID pgtype.UUID) (DetailPengajuan, error) {
	if !BolehBacaDev(actorPeran) {
		return DetailPengajuan{}, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya peran Dev Admin yang dapat mengakses detail"}
	}
	var out DetailPengajuan
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.AmbilPengajuanDevByID(ctx, pengajuanID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Pengajuan tidak ditemukan"}
		}
		if err != nil {
			return err
		}
		docs, err := q.DaftarDokumenPengajuanAdmin(ctx, row.ID)
		if err != nil {
			return err
		}
		dups, err := q.CariDuplikatPengajuan(ctx, store.CariDuplikatPengajuanParams{
			ID:             row.ID,
			KtpHmac:        pgtype.Text{String: row.KtpHmac, Valid: row.KtpHmac != ""},
			NomorWa:        pgtype.Text{String: row.NomorWa, Valid: row.NomorWa != ""},
			AlamatProperti: pgtype.Text{String: row.AlamatProperti, Valid: row.AlamatProperti != ""},
		})
		if err != nil {
			return err
		}

		mappedDocs := make([]onboarding.Dokumen, 0, len(docs))
		for _, d := range docs {
			var u string
			if s.storage != nil {
				u, _ = s.storage.URLBertandaTangan(ctx, d.Path, 10*time.Minute)
			}
			mappedDocs = append(mappedDocs, onboarding.Dokumen{
				ID:                d.ID,
				PengajuanID:       d.PengajuanID,
				Jenis:             d.Jenis,
				Path:              d.Path,
				MIME:              d.Mime,
				Ukuran:            d.Ukuran,
				URLBertandaTangan: u,
				DibuatAt:          d.CreatedAt.Time,
			})
		}

		checklist := map[string]bool{}
		if len(row.Checklist) > 0 {
			_ = json.Unmarshal(row.Checklist, &checklist)
		}
		var itemRevisi []string
		if len(row.ItemRevisi) > 0 {
			_ = json.Unmarshal(row.ItemRevisi, &itemRevisi)
		}

		sinyal := make([]SinyalDuplikat, 0, len(dups))
		for _, d := range dups {
			sinyal = append(sinyal, SinyalDuplikat{
				PengajuanID:    d.ID,
				Status:         d.Status,
				NamaProperti:   d.NamaProperti,
				AlamatProperti: d.AlamatProperti,
				KTPSama:        d.KtpSama,
				WASama:         d.WaSama,
				AlamatSama:     d.AlamatSama,
			})
		}

		out = DetailPengajuan{
			Pengajuan: onboarding.Pengajuan{
				ID:              row.ID,
				WorkspaceID:     row.WorkspaceID,
				Status:          row.Status,
				NamaKTP:         row.NamaKtp,
				JenisPemilik:    row.JenisPemilik,
				AlamatDomisili:  row.AlamatDomisili,
				NomorWA:         row.NomorWa,
				KTPTerisi:       row.KtpHmac != "",
				NamaProperti:    row.NamaProperti,
				AlamatProperti:  row.AlamatProperti,
				PerkiraanKamar:  row.PerkiraanKamar,
				KontakProperti:  row.KontakProperti,
				ItemRevisi:      itemRevisi,
				AlasanKeputusan: row.AlasanKeputusan,
				Dokumen:         mappedDocs,
			},
			PemohonNama:     row.PemohonNama,
			PemohonEmail:    row.PemohonEmail,
			Checklist:       checklist,
			CatatanInternal: row.CatatanInternal,
			Duplikat:        sinyal,
		}
		return nil
	})
	return out, err
}

func (s *Service) MulaiTinjau(ctx context.Context, actorID pgtype.UUID, actorPeran string, pengajuanID pgtype.UUID, reqID string) error {
	if !BolehTinjauDev(actorPeran) {
		return &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya dev_admin atau dev_verifier yang dapat meninjau pengajuan"}
	}
	return s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.MulaiTinjauPengajuan(ctx, store.MulaiTinjauPengajuanParams{
			ID:           pengajuanID,
			DitinjauOleh: actorID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusConflict, Kode: "transisi_tidak_sah", Pesan: "Pengajuan tidak dapat ditinjau pada status saat ini"}
		}
		if err != nil {
			return err
		}
		_, err = audit.CatatPlatformTx(ctx, q, audit.Entri{
			AkunID:    actorID,
			Aksi:      "devadmin.pengajuan_ditinjau",
			ObjekTipe: "pengajuan_owner",
			ObjekID:   tenant.FormatUUID(row.ID),
			RequestID: reqID,
		})
		return err
	})
}

func (s *Service) SimpanChecklist(ctx context.Context, actorID pgtype.UUID, actorPeran string, pengajuanID pgtype.UUID, checklist map[string]bool, catatan, reqID string) error {
	if !BolehTinjauDev(actorPeran) {
		return &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya dev_admin atau dev_verifier yang dapat memperbarui checklist"}
	}
	b, err := json.Marshal(checklist)
	if err != nil {
		return err
	}
	return s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		n, err := q.PerbaruiChecklistPengajuan(ctx, store.PerbaruiChecklistPengajuanParams{
			ID:              pengajuanID,
			Checklist:       b,
			CatatanInternal: strings.TrimSpace(catatan),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return &GalatDomain{Status: http.StatusConflict, Kode: "transisi_tidak_sah", Pesan: "Pengajuan tidak berada dalam status tinjau"}
		}
		_, err = audit.CatatPlatformTx(ctx, q, audit.Entri{
			AkunID:    actorID,
			Aksi:      "devadmin.checklist_diperbarui",
			ObjekTipe: "pengajuan_owner",
			ObjekID:   tenant.FormatUUID(pengajuanID),
			Sesudah:   checklist,
			RequestID: reqID,
		})
		return err
	})
}

// PutuskanPengajuan memproses ACC/revisi/tolak. Bila disetujui, pembuatan workspace,
// penautan Owner terkunci, perubahan status, enqueue email River, dan audit log
// dieksekusi dalam SATU transaksi database.
func (s *Service) PutuskanPengajuan(ctx context.Context, in InputKeputusan) (HasilKeputusan, error) {
	if !BolehTinjauDev(in.ActorPeran) {
		return HasilKeputusan{}, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya dev_admin atau dev_verifier yang dapat memutuskan pengajuan"}
	}

	var hasil HasilKeputusan
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, tx pgx.Tx) error {
		row, err := q.AmbilPengajuanDevByID(ctx, in.PengajuanID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Pengajuan tidak ditemukan"}
		}
		if err != nil {
			return err
		}
		statusBaru, err := ValidasiKeputusan(row.Status, in.Keputusan, in.ItemRevisi, in.Alasan)
		if err != nil {
			return err
		}

		var wsID pgtype.UUID
		if statusBaru == "disetujui" {
			namaWS := strings.TrimSpace(row.NamaProperti)
			if namaWS == "" {
				namaWS = "Workspace " + row.PemohonNama
			}
			ws, err := q.BuatWorkspaceAktif(ctx, namaWS)
			if err != nil {
				return fmt.Errorf("buat workspace aktif: %w", err)
			}
			wsID = ws.ID
			if err := q.TambahOwnerWorkspace(ctx, store.TambahOwnerWorkspaceParams{
				WorkspaceID: wsID,
				AkunID:      row.AkunID,
			}); err != nil {
				return fmt.Errorf("tautkan owner workspace: %w", err)
			}
		}

		revisiJSON := []byte("[]")
		if len(in.ItemRevisi) > 0 {
			revisiJSON, err = json.Marshal(in.ItemRevisi)
			if err != nil {
				return err
			}
		}

		dec, err := q.PutuskanPengajuanOwner(ctx, store.PutuskanPengajuanOwnerParams{
			ID:              row.ID,
			Status:          statusBaru,
			WorkspaceID:     wsID,
			ItemRevisi:      revisiJSON,
			AlasanKeputusan: strings.TrimSpace(in.Alasan),
			CatatanInternal: strings.TrimSpace(in.CatatanInternal),
			DitinjauOleh:    in.ActorID,
		})
		if err != nil {
			return err
		}

		if s.river != nil && row.PemohonEmail != "" {
			subjek, teks := susunEmailKeputusan(s.defaultBrandName, row.PemohonNama, statusBaru, in.Alasan, in.ItemRevisi)
			if _, err := s.river.InsertTx(ctx, tx, jobs.KirimEmailArgs{
				Kepada:    row.PemohonEmail,
				Subjek:    subjek,
				TeksPolos: teks,
			}, nil); err != nil {
				return fmt.Errorf("enqueue email keputusan: %w", err)
			}
		}

		if _, err := audit.CatatPlatformTx(ctx, q, audit.Entri{
			WorkspaceID: wsID,
			AkunID:      in.ActorID,
			Aksi:        "devadmin.pengajuan_" + statusBaru,
			ObjekTipe:   "pengajuan_owner",
			ObjekID:     tenant.FormatUUID(row.ID),
			Sebelum:     map[string]string{"status": row.Status},
			Sesudah:     map[string]string{"status": statusBaru},
			RequestID:   in.RequestID,
		}); err != nil {
			return err
		}

		hasil = HasilKeputusan{
			ID:          dec.ID,
			Status:      dec.Status,
			WorkspaceID: dec.WorkspaceID,
		}
		return nil
	})
	return hasil, err
}

func (s *Service) DaftarPengaturan(ctx context.Context, actorPeran string) ([]PengaturanPlatform, error) {
	if !BolehBacaDev(actorPeran) {
		return nil, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya peran Dev Admin yang dapat melihat pengaturan platform"}
	}
	var out []PengaturanPlatform
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarSemuaPengaturanPlatform(ctx)
		if err != nil {
			return err
		}
		out = make([]PengaturanPlatform, 0, len(rows))
		for _, r := range rows {
			m := map[string]any{}
			if err := json.Unmarshal(r.Nilai, &m); err != nil {
				m = map[string]any{"nilai": string(r.Nilai)}
			}
			out = append(out, PengaturanPlatform{
				Kunci:     r.Kunci,
				Nilai:     m,
				UpdatedAt: r.UpdatedAt.Time,
			})
		}
		return nil
	})
	return out, err
}

func (s *Service) UbahPengaturan(ctx context.Context, actorID pgtype.UUID, actorPeran, kunci string, nilai map[string]any, reqID string) (PengaturanPlatform, error) {
	if !BolehUbahPengaturan(actorPeran) {
		return PengaturanPlatform{}, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya dev_admin yang boleh mengubah pengaturan platform"}
	}
	if err := ValidasiPengaturan(kunci, nilai); err != nil {
		return PengaturanPlatform{}, err
	}
	rawBaru, err := json.Marshal(nilai)
	if err != nil {
		return PengaturanPlatform{}, err
	}

	var out PengaturanPlatform
	err = s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		sebelum, _ := q.AmbilPengaturanPlatform(ctx, kunci)
		saved, err := q.SimpanPengaturanPlatform(ctx, store.SimpanPengaturanPlatformParams{
			Kunci:      kunci,
			Nilai:      rawBaru,
			DiubahOleh: actorID,
		})
		if err != nil {
			return err
		}
		if _, err := audit.CatatPlatformTx(ctx, q, audit.Entri{
			AkunID:    actorID,
			Aksi:      "devadmin.pengaturan_diubah",
			ObjekTipe: "pengaturan_platform",
			ObjekID:   kunci,
			Sebelum:   sebelum,
			Sesudah:   rawBaru,
			RequestID: reqID,
		}); err != nil {
			return err
		}
		m := map[string]any{}
		_ = json.Unmarshal(saved.Nilai, &m)
		out = PengaturanPlatform{
			Kunci:     saved.Kunci,
			Nilai:     m,
			UpdatedAt: saved.UpdatedAt.Time,
		}
		return nil
	})
	return out, err
}

func (s *Service) DaftarRetensi(ctx context.Context, actorPeran string) ([]KebijakanRetensi, error) {
	if !BolehBacaDev(actorPeran) {
		return nil, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya peran Dev Admin yang dapat melihat kebijakan retensi"}
	}
	var out []KebijakanRetensi
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarKebijakanRetensi(ctx)
		if err != nil {
			return err
		}
		out = make([]KebijakanRetensi, 0, len(rows))
		for _, r := range rows {
			out = append(out, KebijakanRetensi{
				Jenis:          r.Jenis,
				MasaSimpanHari: r.MasaSimpanHari,
				Keterangan:     r.Keterangan,
				Aktif:          r.Aktif,
				UpdatedAt:      r.UpdatedAt.Time,
			})
		}
		return nil
	})
	return out, err
}

func (s *Service) UbahRetensi(ctx context.Context, actorID pgtype.UUID, actorPeran, jenis string, hari int32, aktif bool, reqID string) (KebijakanRetensi, error) {
	if !BolehUbahPengaturan(actorPeran) {
		return KebijakanRetensi{}, &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Hanya dev_admin yang boleh mengubah kebijakan retensi"}
	}
	if hari <= 0 || hari > 3650 {
		return KebijakanRetensi{}, &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Masa simpan harus antara 1 sampai 3650 hari"}
	}
	var out KebijakanRetensi
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.UbahKebijakanRetensi(ctx, store.UbahKebijakanRetensiParams{
			Jenis:          jenis,
			MasaSimpanHari: hari,
			Aktif:          aktif,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Kebijakan retensi tidak ditemukan"}
		}
		if err != nil {
			return err
		}
		if _, err := audit.CatatPlatformTx(ctx, q, audit.Entri{
			AkunID:    actorID,
			Aksi:      "devadmin.retensi_diubah",
			ObjekTipe: "kebijakan_retensi",
			ObjekID:   jenis,
			Sesudah:   map[string]any{"hari": hari, "aktif": aktif},
			RequestID: reqID,
		}); err != nil {
			return err
		}
		out = KebijakanRetensi{
			Jenis:          row.Jenis,
			MasaSimpanHari: row.MasaSimpanHari,
			Keterangan:     row.Keterangan,
			Aktif:          row.Aktif,
			UpdatedAt:      row.UpdatedAt.Time,
		}
		return nil
	})
	return out, err
}

func susunEmailKeputusan(brand, nama, status, alasan string, itemRevisi []string) (string, string) {
	switch status {
	case "disetujui":
		return fmt.Sprintf("[%s] Pendaftaran Pemilik Disetujui", brand),
			fmt.Sprintf("Halo %s,\n\nPengajuan pemilik kos Anda telah disetujui. Mode Pemilik kini aktif pada akun Anda.\n", nama)
	case "perlu_revisi":
		return fmt.Sprintf("[%s] Pendaftaran Pemilik Perlu Revisi", brand),
			fmt.Sprintf("Halo %s,\n\nMohon lengkapi atau perbaiki item berikut:\n- %s\n\nCatatan: %s\n", nama, strings.Join(itemRevisi, "\n- "), alasan)
	default:
		return fmt.Sprintf("[%s] Pendaftaran Pemilik Ditolak", brand),
			fmt.Sprintf("Halo %s,\n\nMohon maaf, pengajuan pemilik kos belum dapat disetujui.\nAlasan: %s\n", nama, alasan)
	}
}
