// Package devadmin menangani antrean verifikasi pengajuan Owner, deteksi duplikat,
// keputusan peninjauan, pengaturan platform (termasuk branding & halaman awal), dan kebijakan retensi.
package devadmin

import (
	"fmt"
	"time"

	"indekos/backend/internal/domain/onboarding"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	KeputusanSetujui     = "setujui"
	KeputusanMintaRevisi = "minta_revisi"
	KeputusanTolak       = "tolak"
)

type GalatDomain struct {
	Status int
	Kode   string
	Pesan  string
	Detail map[string]any
}

func (g *GalatDomain) Error() string               { return fmt.Sprintf("%s: %s", g.Kode, g.Pesan) }
func (g *GalatDomain) StatusHTTP() int             { return g.Status }
func (g *GalatDomain) KodeGalat() string           { return g.Kode }
func (g *GalatDomain) DetailGalat() map[string]any { return g.Detail }

type BrandingConfig struct {
	Nama    string `json:"nama"`
	Slogan  string `json:"slogan"`
	LogoURL string `json:"logo_url"`
}

type HalamanAwalConfig struct {
	Judul                        string   `json:"judul"`
	Subjudul                     string   `json:"subjudul"`
	JudulPemilik                 string   `json:"judul_pemilik,omitempty"`
	SubjudulPemilik              string   `json:"subjudul_pemilik,omitempty"`
	DaftarKeunggulan             []string `json:"daftar_keunggulan"`
	TampilTombolDaftarPemilik    bool     `json:"tampil_tombol_daftar_pemilik"`
	TampilTombolAktivasiPenghuni bool     `json:"tampil_tombol_aktivasi_penghuni"`
}

type KonfigurasiPublik struct {
	Branding    BrandingConfig    `json:"branding"`
	HalamanAwal HalamanAwalConfig `json:"halaman_awal"`
}

type RingkasanPengajuan struct {
	ID             pgtype.UUID
	PemohonNama    string
	PemohonEmail   string
	Status         string
	NamaProperti   string
	AlamatProperti string
	PerkiraanKamar int32
	UmurJam        float64
	DikirimAt      *time.Time
	DibuatAt       time.Time
}

type SinyalDuplikat struct {
	PengajuanID    pgtype.UUID
	Status         string
	NamaProperti   string
	AlamatProperti string
	KTPSama        bool
	WASama         bool
	AlamatSama     bool
}

type DetailPengajuan struct {
	Pengajuan       onboarding.Pengajuan
	PemohonNama     string
	PemohonEmail    string
	Checklist       map[string]bool
	CatatanInternal string
	Duplikat        []SinyalDuplikat
}

type InputKeputusan struct {
	PengajuanID     pgtype.UUID
	ActorID         pgtype.UUID
	ActorPeran      string
	Keputusan       string
	ItemRevisi      []string
	Alasan          string
	CatatanInternal string
	RequestID       string
}

type HasilKeputusan struct {
	ID          pgtype.UUID
	Status      string
	WorkspaceID pgtype.UUID
}

type PengaturanPlatform struct {
	Kunci     string
	Nilai     map[string]any
	UpdatedAt time.Time
}

type KebijakanRetensi struct {
	Jenis          string
	MasaSimpanHari int32
	Keterangan     string
	Aktif          bool
	UpdatedAt      time.Time
}
