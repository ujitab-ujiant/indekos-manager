// Package onboarding mengelola pendaftaran pemilik kos (Owner), penyimpanan draf,
// unggahan dokumen verifikasi privat, keunikan KTP, dan pengiriman antrean review.
package onboarding

import (
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	StatusDraf           = "draf"
	StatusMenungguReview = "menunggu_review"
	StatusSedangDitinjau = "sedang_ditinjau"
	StatusDisetujui      = "disetujui"
	StatusDitolak        = "ditolak"
	StatusPerluRevisi    = "perlu_revisi"

	DokPasFoto          = "pas_foto"
	DokKTP              = "ktp"
	DokFotoDepan        = "foto_depan"
	DokBuktiKepemilikan = "bukti_kepemilikan"

	MaksUploadDefaultBytes int64 = 5 * 1024 * 1024
)

type GalatDomain struct {
	Status int
	Kode   string
	Pesan  string
	Detail map[string]any
}

func (g *GalatDomain) Error() string              { return fmt.Sprintf("%s: %s", g.Kode, g.Pesan) }
func (g *GalatDomain) StatusHTTP() int            { return g.Status }
func (g *GalatDomain) KodeGalat() string          { return g.Kode }
func (g *GalatDomain) DetailGalat() map[string]any { return g.Detail }

// AturanDokumenVerifikasi membaca konfigurasi dokumen dari pengaturan_platform.
type AturanDokumenVerifikasi struct {
	Wajib                []string `json:"wajib"`
	BuktiKepemilikanMin  int      `json:"bukti_kepemilikan_min"`
	BuktiKepemilikanMaks int      `json:"bukti_kepemilikan_maks"`
	UkuranMaksBytes      int64    `json:"ukuran_maks_bytes"`
	MIMETerizinkan       []string `json:"mime_diizinkan"`
}

func AturanDefault() AturanDokumenVerifikasi {
	return AturanDokumenVerifikasi{
		Wajib:                []string{DokPasFoto, DokKTP, DokFotoDepan},
		BuktiKepemilikanMin:  1,
		BuktiKepemilikanMaks: 5,
		UkuranMaksBytes:      MaksUploadDefaultBytes,
		MIMETerizinkan:       []string{"image/jpeg", "image/png", "application/pdf"},
	}
}

type InputSimpanDraf struct {
	AkunID          pgtype.UUID
	NamaKTP         string
	JenisPemilik    string
	AlamatDomisili  string
	NomorWA         string
	NomorKTP        string // opsional saat update bila tidak diubah
	NamaProperti    string
	AlamatProperti  string
	PerkiraanKamar  int32
	KontakProperti  string
}

type Dokumen struct {
	ID                pgtype.UUID
	PengajuanID       pgtype.UUID
	Jenis             string
	Path              string
	MIME              string
	Ukuran            int64
	URLBertandaTangan string
	DibuatAt          time.Time
}

type Pengajuan struct {
	ID              pgtype.UUID
	WorkspaceID     pgtype.UUID
	Status          string
	NamaKTP         string
	JenisPemilik    string
	AlamatDomisili  string
	NomorWA         string
	KTPTerisi       bool
	NamaProperti    string
	AlamatProperti  string
	PerkiraanKamar  int32
	KontakProperti  string
	ItemRevisi      []string
	AlasanKeputusan string
	Dokumen         []Dokumen
}
