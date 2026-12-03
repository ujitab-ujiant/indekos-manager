// Package identitas mengelola akun global, login, sesi refresh, 2FA TOTP,
// setup Dev Admin, dan undangan staf/penghuni.
package identitas

import (
	"fmt"
	"net/netip"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	StatusAkunAktif        = "aktif"
	StatusAkunDitangguhkan = "ditangguhkan"
	StatusAkunNonaktif     = "nonaktif"

	PeranDevAdmin    = "dev_admin"
	PeranDevVerifier = "dev_verifier"
	PeranDevSupport  = "dev_support"

	KanalWeb    = "web"
	KanalMobile = "mobile"

	JenisTokenVerifikasiEmail = "verifikasi_email"
	JenisTokenResetPassword   = "reset_password"
	JenisTokenSetupDevAdmin   = "setup_dev_admin"

	JenisUndanganStaf     = "staf"
	JenisUndanganPenghuni = "penghuni"

	MaksGagalLogin = 5
	DurasiLockout  = 15 * time.Minute
	DurasiRefresh  = 30 * 24 * time.Hour
	DurasiToken    = 24 * time.Hour
	DurasiUndangan = 7 * 24 * time.Hour
)

// GalatDomain memetakan galat aturan bisnis identitas ke kode status HTTP.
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

// RingkasanAkun adalah representasi aman profil akun (tanpa password atau secret).
type RingkasanAkun struct {
	ID                 pgtype.UUID
	Nama               string
	Email              string
	Telepon            string
	PeranPlatform      string
	EmailTerverifikasi bool
	TOTPAktif          bool
}

type Keanggotaan struct {
	WorkspaceID     pgtype.UUID
	WorkspaceNama   string
	WorkspaceStatus string
	PeranSistem     string
}

type ProfilSaya struct {
	Akun        RingkasanAkun
	Keanggotaan []Keanggotaan
}

type HasilMasuk struct {
	Membutuhkan2FA bool
	TantanganToken string
	Sesi           *HasilSesi
}

type HasilSesi struct {
	AccessToken  string
	Kedaluwarsa  time.Time
	RefreshToken string
	Kanal        string
	Akun         RingkasanAkun
}

type SesiPerangkat struct {
	ID              pgtype.UUID
	Kanal           string
	UserAgent       string
	IP              string
	DibuatAt        time.Time
	TerakhirDipakai *time.Time
	KedaluwarsaAt   time.Time
	SesiSaatIni     bool
}

type InputDaftar struct {
	Nama      string
	Email     string
	Password  string
	RequestID string
	IP        *netip.Addr
}

type InputMasuk struct {
	Pengenal  string
	Password  string
	Kanal     string
	UserAgent string
	IP        *netip.Addr
}

type InputMasuk2FA struct {
	TantanganToken string
	Kode           string
	UserAgent      string
	IP             *netip.Addr
}

type InputBuatUndangan struct {
	WorkspaceID   pgtype.UUID
	DibuatOleh    pgtype.UUID
	Jenis         string
	TujuanNama    string
	TujuanEmail   string
	TujuanTelepon string
	PeranLabel    string
	RequestID     string
	IP            *netip.Addr
}

type Undangan struct {
	ID            pgtype.UUID
	WorkspaceID   pgtype.UUID
	Jenis         string
	TujuanNama    string
	TujuanEmail   string
	TujuanTelepon string
	PeranLabel    string
	Status        string
	KedaluwarsaAt time.Time
	DibuatAt      time.Time
}

type InfoUndangan struct {
	WorkspaceNama string
	Jenis         string
	TujuanNama    string
	PeranLabel    string
	Sah           bool
	Status        string
}

type InputTerimaUndangan struct {
	Token    string
	AkunID   pgtype.UUID // opsional jika sudah login
	Password string      // wajib jika membuat akun baru dari tautan
}
