package onboarding

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/storage"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	db      *store.DB
	storage storage.Penyimpanan
	sandi   *auth.SandiKolom
}

func NewService(db *store.DB, storeMedia storage.Penyimpanan, sandi *auth.SandiKolom) *Service {
	return &Service{
		db:      db,
		storage: storeMedia,
		sandi:   sandi,
	}
}

// AmbilPengajuan mengembalikan status pengajuan terbaru milik akun beserta URL bertanda tangan dokumen.
func (s *Service) AmbilPengajuan(ctx context.Context, akunID pgtype.UUID) (Pengajuan, error) {
	var out Pengajuan
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.AmbilPengajuanOwnerTerbaru(ctx, akunID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "belum_ada_pengajuan", Pesan: "Belum ada pengajuan pemilik kos"}
		}
		if err != nil {
			return err
		}
		docs, err := q.DaftarDokumenPengajuan(ctx, row.ID)
		if err != nil {
			return err
		}
		out = s.mapPengajuan(ctx, row, docs)
		return nil
	})
	return out, err
}

// SimpanDraf membuat atau memperbarui draf pengajuan Owner. Hanya diizinkan bila email sudah terverifikasi.
func (s *Service) SimpanDraf(ctx context.Context, in InputSimpanDraf) (Pengajuan, error) {
	if err := ValidasiDraf(in); err != nil {
		return Pengajuan{}, err
	}
	normWA := strings.TrimSpace(in.NomorWA)
	if normWA != "" {
		w, err := auth.NormalisasiTelepon(normWA)
		if err != nil {
			return Pengajuan{}, &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: err.Error()}
		}
		normWA = w
	}

	var ktpEnc []byte
	var ktpHMAC pgtype.Text
	if strings.TrimSpace(in.NomorKTP) != "" {
		enc, err := s.sandi.Enkripsi([]byte(strings.TrimSpace(in.NomorKTP)))
		if err != nil {
			return Pengajuan{}, err
		}
		ktpEnc = enc
		ktpHMAC = pgtype.Text{String: s.sandi.HMACKTP(in.NomorKTP), Valid: true}
	}

	var out Pengajuan
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, in.AkunID)
		if err != nil {
			return &GalatDomain{Status: http.StatusUnauthorized, Kode: "akun_tidak_sah", Pesan: "Akun tidak valid"}
		}
		if !akun.EmailTerverifikasiAt.Valid {
			return &GalatDomain{Status: http.StatusForbidden, Kode: "email_belum_terverifikasi", Pesan: "Verifikasi email diperlukan sebelum mendaftar sebagai pemilik kos"}
		}

		terbaru, findErr := q.AmbilPengajuanOwnerTerbaru(ctx, in.AkunID)
		if errors.Is(findErr, pgx.ErrNoRows) {
			created, err := q.BuatPengajuanOwnerDraf(ctx, store.BuatPengajuanOwnerDrafParams{
				AkunID:          in.AkunID,
				NamaKtp:         strings.TrimSpace(in.NamaKTP),
				JenisPemilik:    in.JenisPemilik,
				AlamatDomisili:  strings.TrimSpace(in.AlamatDomisili),
				NomorWa:         normWA,
				KtpTerenkripsi:  ktpEnc,
				KtpHmac:         ktpHMAC,
				NamaProperti:    strings.TrimSpace(in.NamaProperti),
				AlamatProperti:  strings.TrimSpace(in.AlamatProperti),
				PerkiraanKamar:  in.PerkiraanKamar,
				KontakProperti:  strings.TrimSpace(in.KontakProperti),
			})
			if err != nil {
				return fmt.Errorf("buat draf pengajuan: %w", err)
			}
			out = s.mapPengajuan(ctx, store.AmbilPengajuanOwnerTerbaruRow(created), nil)
			return nil
		}
		if findErr != nil {
			return findErr
		}
		if terbaru.Status != StatusDraf && terbaru.Status != StatusPerluRevisi {
			return &GalatDomain{Status: http.StatusConflict, Kode: "tidak_dapat_diubah", Pesan: "Pengajuan sedang ditinjau atau sudah diputuskan"}
		}

		updated, err := q.PerbaruiPengajuanOwnerDraf(ctx, store.PerbaruiPengajuanOwnerDrafParams{
			ID:             terbaru.ID,
			NamaKtp:        strings.TrimSpace(in.NamaKTP),
			JenisPemilik:   in.JenisPemilik,
			AlamatDomisili: strings.TrimSpace(in.AlamatDomisili),
			NomorWa:        normWA,
			NamaProperti:   strings.TrimSpace(in.NamaProperti),
			AlamatProperti: strings.TrimSpace(in.AlamatProperti),
			PerkiraanKamar: in.PerkiraanKamar,
			KontakProperti: strings.TrimSpace(in.KontakProperti),
			KtpTerenkripsi: ktpEnc,
			KtpHmac:        ktpHMAC,
		})
		if err != nil {
			return fmt.Errorf("perbarui draf pengajuan: %w", err)
		}
		docs, err := q.DaftarDokumenPengajuan(ctx, updated.ID)
		if err != nil {
			return err
		}
		out = s.mapPengajuan(ctx, store.AmbilPengajuanOwnerTerbaruRow(updated), docs)
		return nil
	})
	return out, err
}

// UnggahDokumen memvalidasi MIME riil (magic bytes) & ukuran berkas, menyimpannya secara acak
// di penyimpanan privat, dan menautkannya ke pengajuan aktif.
func (s *Service) UnggahDokumen(ctx context.Context, akunID pgtype.UUID, jenis string, isi []byte) (Dokumen, error) {
	if s.storage == nil {
		return Dokumen{}, errors.New("penyimpanan berkas belum tersedia")
	}

	var out Dokumen
	var storedPath string
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, akunID)
		if err != nil || !akun.EmailTerverifikasiAt.Valid {
			return &GalatDomain{Status: http.StatusForbidden, Kode: "email_belum_terverifikasi", Pesan: "Verifikasi email diperlukan sebelum mengunggah dokumen"}
		}
		aturan := s.muatAturan(ctx, q)

		head := isi
		if len(head) > 512 {
			head = isi[:512]
		}
		detectedMIME := http.DetectContentType(head)
		ext, err := ValidasiBerkas(jenis, detectedMIME, int64(len(isi)), aturan)
		if err != nil {
			return err
		}
		normMIME := strings.Split(detectedMIME, ";")[0]

		terbaru, err := q.AmbilPengajuanOwnerTerbaru(ctx, akunID)
		if errors.Is(err, pgx.ErrNoRows) {
			created, cErr := q.BuatPengajuanOwnerDraf(ctx, store.BuatPengajuanOwnerDrafParams{
				AkunID:       akunID,
				JenisPemilik: "perorangan",
			})
			if cErr != nil {
				return cErr
			}
			terbaru = store.AmbilPengajuanOwnerTerbaruRow(created)
		} else if err != nil {
			return err
		}
		if terbaru.Status != StatusDraf && terbaru.Status != StatusPerluRevisi {
			return &GalatDomain{Status: http.StatusConflict, Kode: "tidak_dapat_diubah", Pesan: "Dokumen tidak dapat diubah pada status saat ini"}
		}

		docs, err := q.DaftarDokumenPengajuan(ctx, terbaru.ID)
		if err != nil {
			return err
		}
		if jenis == DokBuktiKepemilikan {
			jml := 0
			for _, d := range docs {
				if d.Jenis == DokBuktiKepemilikan {
					jml++
				}
			}
			maks := aturan.BuktiKepemilikanMaks
			if maks <= 0 {
				maks = 5
			}
			if jml >= maks {
				return &GalatDomain{Status: http.StatusBadRequest, Kode: "dokumen_berlebih", Pesan: "Maksimal 5 bukti kepemilikan diperbolehkan"}
			}
		}

		// Gunakan kunci penyimpanan acak tanpa nama berkas asli dari pengguna.
		kunci := fmt.Sprintf("onboarding/%s/%s%s", tenant.FormatUUID(terbaru.ID), tenant.FormatUUID(tenant.NewUUID()), ext)
		if _, err := s.storage.Simpan(ctx, kunci, bytes.NewReader(isi)); err != nil {
			return fmt.Errorf("simpan berkas privat: %w", err)
		}
		storedPath = kunci

		sum := sha256.Sum256(isi)
		row, err := q.TambahDokumenPengajuan(ctx, store.TambahDokumenPengajuanParams{
			PengajuanID: terbaru.ID,
			Jenis:       jenis,
			Path:        kunci,
			Mime:        normMIME,
			Ukuran:      int64(len(isi)),
			Sha256:      hex.EncodeToString(sum[:]),
		})
		if err != nil {
			return err
		}

		signedURL, _ := s.storage.URLBertandaTangan(ctx, row.Path, 10*time.Minute)
		out = Dokumen{
			ID:                row.ID,
			PengajuanID:       row.PengajuanID,
			Jenis:             row.Jenis,
			Path:              row.Path,
			MIME:              row.Mime,
			Ukuran:            row.Ukuran,
			URLBertandaTangan: signedURL,
			DibuatAt:          row.CreatedAt.Time,
		}
		return nil
	})
	if err != nil && storedPath != "" {
		_ = s.storage.Hapus(ctx, storedPath)
	}
	return out, err
}

func (s *Service) HapusDokumen(ctx context.Context, akunID, dokumenID pgtype.UUID) error {
	var pathHapus string
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		doc, err := q.AmbilDokumenPengajuanByID(ctx, store.AmbilDokumenPengajuanByIDParams{
			ID:     dokumenID,
			AkunID: akunID,
		})
		if err != nil {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Dokumen tidak ditemukan atau tidak bisa dihapus"}
		}
		if _, err := q.HapusDokumenPengajuan(ctx, doc.ID); err != nil {
			return err
		}
		pathHapus = doc.Path
		return nil
	})
	if err != nil {
		return err
	}
	if pathHapus != "" && s.storage != nil {
		err := s.storage.Hapus(ctx, pathHapus)
		if err != nil && !errors.Is(err, storage.ErrTidakDitemukan) {
			return err
		}
	}
	return nil
}

// KirimPengajuan memvalidasi kelengkapan draf, memeriksa keunikan KTP (1 KTP 1 workspace),
// dan mengirim pengajuan ke antrean peninjauan Dev Admin.
func (s *Service) KirimPengajuan(ctx context.Context, akunID pgtype.UUID) (Pengajuan, error) {
	var out Pengajuan
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, akunID)
		if err != nil || !akun.EmailTerverifikasiAt.Valid {
			return &GalatDomain{Status: http.StatusForbidden, Kode: "email_belum_terverifikasi", Pesan: "Verifikasi email diperlukan sebelum mengirim pengajuan"}
		}
		row, err := q.AmbilPengajuanOwnerTerbaru(ctx, akunID)
		if errors.Is(err, pgx.ErrNoRows) {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "belum_ada_pengajuan", Pesan: "Draf pengajuan belum dibuat"}
		}
		if err != nil {
			return err
		}
		docs, err := q.DaftarDokumenPengajuan(ctx, row.ID)
		if err != nil {
			return err
		}
		p := s.mapPengajuan(ctx, row, docs)
		aturan := s.muatAturan(ctx, q)
		if err := ValidasiSiapKirim(p, p.Dokumen, aturan); err != nil {
			return err
		}

		dipakai, err := q.CekKTPHMACDipakaiLain(ctx, store.CekKTPHMACDipakaiLainParams{
			KtpHmac: pgtype.Text{String: row.KtpHmac, Valid: row.KtpHmac != ""},
			ID:      row.ID,
		})
		if err != nil {
			return err
		}
		if dipakai > 0 {
			return &GalatDomain{
				Status: http.StatusConflict,
				Kode:   "ktp_sudah_terdaftar",
				Pesan:  "Nomor KTP sudah terhubung ke workspace atau pengajuan lain",
			}
		}

		sent, err := q.KirimPengajuanOwner(ctx, store.KirimPengajuanOwnerParams{
			ID:     row.ID,
			AkunID: akunID,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return &GalatDomain{
					Status: http.StatusConflict,
					Kode:   "ktp_sudah_terdaftar",
					Pesan:  "Nomor KTP sudah terhubung ke workspace atau pengajuan lain",
				}
			}
			return err
		}
		out = s.mapPengajuan(ctx, store.AmbilPengajuanOwnerTerbaruRow(sent), docs)
		return nil
	})
	return out, err
}

func (s *Service) muatAturan(ctx context.Context, q *store.Queries) AturanDokumenVerifikasi {
	aturan := AturanDefault()
	raw, err := q.AmbilPengaturanPlatform(ctx, "dokumen_verifikasi")
	if err != nil || len(raw) == 0 {
		return aturan
	}
	var parsed AturanDokumenVerifikasi
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return aturan
	}
	if len(parsed.Wajib) > 0 {
		aturan.Wajib = parsed.Wajib
	}
	if parsed.BuktiKepemilikanMin > 0 {
		aturan.BuktiKepemilikanMin = parsed.BuktiKepemilikanMin
	}
	if parsed.BuktiKepemilikanMaks > 0 {
		aturan.BuktiKepemilikanMaks = parsed.BuktiKepemilikanMaks
	}
	if parsed.UkuranMaksBytes > 0 {
		aturan.UkuranMaksBytes = parsed.UkuranMaksBytes
	}
	if len(parsed.MIMETerizinkan) > 0 {
		aturan.MIMETerizinkan = parsed.MIMETerizinkan
	}
	return aturan
}

func (s *Service) mapPengajuan(ctx context.Context, r store.AmbilPengajuanOwnerTerbaruRow, docs []store.PengajuanDokuman) Pengajuan {
	var itemRevisi []string
	if len(r.ItemRevisi) > 0 {
		_ = json.Unmarshal(r.ItemRevisi, &itemRevisi)
	}
	mappedDocs := make([]Dokumen, 0, len(docs))
	for _, d := range docs {
		var u string
		if s.storage != nil {
			u, _ = s.storage.URLBertandaTangan(ctx, d.Path, 10*time.Minute)
		}
		mappedDocs = append(mappedDocs, Dokumen{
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
	return Pengajuan{
		ID:              r.ID,
		WorkspaceID:     r.WorkspaceID,
		Status:          r.Status,
		NamaKTP:         r.NamaKtp,
		JenisPemilik:    r.JenisPemilik,
		AlamatDomisili:  r.AlamatDomisili,
		NomorWA:         r.NomorWa,
		KTPTerisi:       len(r.KtpTerenkripsi) > 0,
		NamaProperti:    r.NamaProperti,
		AlamatProperti:  r.AlamatProperti,
		PerkiraanKamar:  r.PerkiraanKamar,
		KontakProperti:  r.KontakProperti,
		ItemRevisi:      itemRevisi,
		AlasanKeputusan: r.AlasanKeputusan,
		Dokumen:         mappedDocs,
	}
}
