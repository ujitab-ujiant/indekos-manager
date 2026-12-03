package identitas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"indekos/backend/internal/audit"
	"indekos/backend/internal/auth"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
)

// Service mengorkestrasi transaksi identitas, autentikasi, sesi, 2FA, dan undangan.
type Service struct {
	db        *store.DB
	river     *river.Client[pgx.Tx]
	tokens    *auth.PembuatToken
	sandi     *auth.SandiKolom
	baseURL   string
	brandName string
	sekarang  func() time.Time
}

func NewService(
	db *store.DB,
	riverClient *river.Client[pgx.Tx],
	tokens *auth.PembuatToken,
	sandi *auth.SandiKolom,
	baseURL string,
	brandName string,
) *Service {
	if brandName == "" {
		brandName = "Indekos"
	}
	return &Service{
		db:        db,
		river:     riverClient,
		tokens:    tokens,
		sandi:     sandi,
		baseURL:   strings.TrimRight(baseURL, "/"),
		brandName: brandName,
		sekarang:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) SetSekarang(fn func() time.Time) {
	if fn != nil {
		s.sekarang = fn
	}
}

func (s *Service) now() time.Time {
	return s.sekarang().UTC()
}

// Daftar membuat akun baru bila email belum ada dan men-enqueue email verifikasi secara atomik.
// Jika email sudah terdaftar, metode tetap mengembalikan sukses agar keberadaan email tidak bocor.
func (s *Service) Daftar(ctx context.Context, in InputDaftar) (string, error) {
	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		return "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Nama wajib diisi"}
	}
	email, err := ValidasiEmail(in.Email)
	if err != nil {
		return "", err
	}
	if err := ValidasiPassword(in.Password); err != nil {
		return "", err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: err.Error()}
	}
	rawTok, err := auth.TokenAcak(32)
	if err != nil {
		return "", err
	}
	tokHash := auth.HashToken(rawTok)
	exp := s.now().Add(DurasiToken)

	var dikirim bool
	err = s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, tx pgx.Tx) error {
		if _, err := q.AmbilAkunByEmail(ctx, email); err == nil {
			return nil
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		akun, err := q.BuatAkun(ctx, store.BuatAkunParams{
			Nama:         nama,
			Email:        pgText(email),
			PasswordHash: pgText(hash),
			Status:       StatusAkunAktif,
		})
		if err != nil {
			return fmt.Errorf("buat akun: %w", err)
		}
		if err := q.SisipIdentitasAkun(ctx, store.SisipIdentitasAkunParams{
			AkunID:           akun.ID,
			Jenis:            "email",
			Nilai:            email,
			MetodeVerifikasi: "belum",
		}); err != nil {
			return fmt.Errorf("sisip identitas email: %w", err)
		}
		if _, err := q.SisipTokenSekaliPakai(ctx, store.SisipTokenSekaliPakaiParams{
			AkunID:        akun.ID,
			Jenis:         JenisTokenVerifikasiEmail,
			TokenHash:     tokHash,
			KedaluwarsaAt: pgtype.Timestamptz{Time: exp, Valid: true},
		}); err != nil {
			return fmt.Errorf("simpan token verifikasi: %w", err)
		}
		if s.river != nil {
			tautan := fmt.Sprintf("%s/verifikasi-email?token=%s", s.baseURL, rawTok)
			if _, err := s.river.InsertTx(ctx, tx, jobs.KirimEmailArgs{
				Kepada:    email,
				Subjek:    fmt.Sprintf("[%s] Verifikasi Alamat Email Anda", s.brandName),
				TeksPolos: fmt.Sprintf("Halo %s,\n\nSilakan verifikasi email Anda lewat tautan berikut (berlaku 24 jam):\n%s\n\nToken: %s\n", nama, tautan, rawTok),
			}, nil); err != nil {
				return fmt.Errorf("enqueue email verifikasi: %w", err)
			}
		}
		dikirim = true
		return nil
	})
	if err != nil {
		return "", err
	}
	if !dikirim {
		return "", nil
	}
	return rawTok, nil
}

// VerifikasiEmail memvalidasi token verifikasi sekali pakai dan menandai email terverifikasi.
func (s *Service) VerifikasiEmail(ctx context.Context, rawToken string) error {
	if strings.TrimSpace(rawToken) == "" {
		return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token verifikasi tidak valid atau kedaluwarsa"}
	}
	tokHash := auth.HashToken(strings.TrimSpace(rawToken))
	sekarang := s.now()

	return s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		tok, err := q.AmbilTokenSekaliPakaiByHash(ctx, store.AmbilTokenSekaliPakaiByHashParams{
			TokenHash: tokHash,
			Jenis:     JenisTokenVerifikasiEmail,
		})
		if err != nil {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token verifikasi tidak valid atau kedaluwarsa"}
		}
		if tok.DipakaiAt.Valid || !tok.KedaluwarsaAt.Time.After(sekarang) {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token verifikasi tidak valid atau kedaluwarsa"}
		}
		n, err := q.TandaiTokenDipakai(ctx, tok.ID)
		if err != nil || n == 0 {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token verifikasi sudah digunakan"}
		}
		if err := q.TandaiEmailTerverifikasi(ctx, tok.AkunID); err != nil {
			return err
		}
		return q.TandaiIdentitasEmailTerverifikasi(ctx, tok.AkunID)
	})
}

// Masuk memverifikasi kredensial email/telepon, menegakkan lockout & non-enumerasi,
// serta mengeluarkan tantangan 2FA bila TOTP aktif pada akun.
func (s *Service) Masuk(ctx context.Context, in InputMasuk) (HasilMasuk, error) {
	kanal, err := NormalisasiKanal(in.Kanal)
	if err != nil {
		return HasilMasuk{}, err
	}
	pengenal := strings.TrimSpace(in.Pengenal)
	if pengenal == "" || in.Password == "" {
		return HasilMasuk{}, &GalatDomain{Status: http.StatusUnauthorized, Kode: "kredensial_salah", Pesan: "Email/telepon atau kata sandi salah"}
	}

	jenis := "email"
	kunciPengenal := strings.ToLower(pengenal)
	if !strings.Contains(pengenal, "@") {
		normTelp, telpErr := auth.NormalisasiTelepon(pengenal)
		if telpErr == nil {
			jenis = "telepon"
			kunciPengenal = normTelp
		}
	}

	kunciLockID := "id:" + jenis + ":" + kunciPengenal
	kunciLockIP := ""
	if in.IP != nil {
		kunciLockIP = "ip:" + in.IP.String()
	}

	sekarang := s.now()
	var hasil HasilMasuk
	var domainErr error

	err = s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if terkunci := s.cekLock(ctx, q, kunciLockID, sekarang) || (kunciLockIP != "" && s.cekLock(ctx, q, kunciLockIP, sekarang)); terkunci {
			domainErr = &GalatDomain{
				Status: http.StatusTooManyRequests,
				Kode:   "terlalu_banyak_permintaan",
				Pesan:  "Terlalu banyak percobaan login gagal, coba lagi nanti",
			}
			return nil
		}

		akun, findErr := q.AmbilAkunByIdentitas(ctx, store.AmbilAkunByIdentitasParams{
			Jenis: jenis,
			Nilai: kunciPengenal,
		})
		hashTarget := auth.HashDummy()
		if findErr == nil && akun.PasswordHash != "" {
			hashTarget = akun.PasswordHash
		}

		cocok := auth.VerifikasiPassword(in.Password, hashTarget)
		bolehMasuk := findErr == nil &&
			cocok &&
			akun.Status == StatusAkunAktif &&
			(jenis != "email" || akun.EmailTerverifikasiAt.Valid)

		if !bolehMasuk {
			if err := s.catatGagal(ctx, q, kunciLockID, sekarang); err != nil {
				return err
			}
			if kunciLockIP != "" {
				if err := s.catatGagal(ctx, q, kunciLockIP, sekarang); err != nil {
					return err
				}
			}
			domainErr = &GalatDomain{
				Status: http.StatusUnauthorized,
				Kode:   "kredensial_salah",
				Pesan:  "Email/telepon atau kata sandi salah",
			}
			return nil
		}

		_ = q.ResetGagalLogin(ctx, kunciLockID)
		if kunciLockIP != "" {
			_ = q.ResetGagalLogin(ctx, kunciLockIP)
		}

		totpRow, totpErr := q.AmbilAkunTOTP(ctx, akun.ID)
		totpAktif := totpErr == nil && totpRow.Aktif
		if totpAktif {
			tantangan, _, err := s.tokens.TerbitkanTantanganMFA(tenant.FormatUUID(akun.ID), kanal, sekarang)
			if err != nil {
				return err
			}
			hasil = HasilMasuk{
				Membutuhkan2FA: true,
				TantanganToken: tantangan,
			}
			return nil
		}

		sesi, err := s.buatSesiBaru(ctx, q, store.AmbilAkunByIDRow(akun), kanal, in.UserAgent, in.IP, false, false, sekarang)
		if err != nil {
			return err
		}
		hasil = HasilMasuk{
			Membutuhkan2FA: false,
			Sesi:           &sesi,
		}
		return nil
	})
	if err != nil {
		return HasilMasuk{}, err
	}
	if domainErr != nil {
		return HasilMasuk{}, domainErr
	}
	return hasil, nil
}

// Masuk2FA memverifikasi kode TOTP 6 digit atau kode cadangan sekali pakai lalu menerbitkan sesi penuh.
func (s *Service) Masuk2FA(ctx context.Context, in InputMasuk2FA) (HasilSesi, error) {
	sekarang := s.now()
	klaim, err := s.tokens.Verifikasi(strings.TrimSpace(in.TantanganToken), auth.JenisTokenMFA, sekarang)
	if err != nil {
		return HasilSesi{}, &GalatDomain{Status: http.StatusUnauthorized, Kode: "mfa_tidak_sah", Pesan: "Token tantangan 2FA tidak valid atau kedaluwarsa"}
	}
	akunID, err := tenant.ParseUUID(klaim.AkunID)
	if err != nil {
		return HasilSesi{}, &GalatDomain{Status: http.StatusUnauthorized, Kode: "mfa_tidak_sah", Pesan: "Token tantangan 2FA tidak valid"}
	}
	kanal := klaim.SesiID
	if kanal != KanalWeb && kanal != KanalMobile {
		kanal = KanalWeb
	}
	kode := strings.TrimSpace(in.Kode)
	if kode == "" {
		return HasilSesi{}, &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Kode 2FA wajib diisi"}
	}

	var hasil HasilSesi
	var domainErr error
	err = s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, akunID)
		if err != nil || akun.Status != StatusAkunAktif {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "mfa_tidak_sah", Pesan: "Akun tidak valid"}
			return nil
		}
		totpRow, err := q.AmbilAkunTOTP(ctx, akun.ID)
		if err != nil || !totpRow.Aktif {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "mfa_tidak_sah", Pesan: "2FA tidak aktif"}
			return nil
		}
		rawSecret, err := s.sandi.Dekripsi(totpRow.SecretTerenkripsi)
		if err != nil {
			return err
		}

		sah := auth.ValidasiKodeTOTP(kode, string(rawSecret), sekarang)
		if !sah {
			kodeHash := auth.HashToken(strings.ToUpper(kode))
			n, pakErr := q.PakaiKodeCadangan(ctx, store.PakaiKodeCadanganParams{
				AkunID:   akun.ID,
				KodeHash: kodeHash,
			})
			if pakErr != nil {
				return pakErr
			}
			sah = n == 1
		}
		if !sah {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "kode_2fa_salah", Pesan: "Kode 2FA atau kode cadangan tidak valid"}
			return nil
		}

		hasil, err = s.buatSesiBaru(ctx, q, akun, kanal, in.UserAgent, in.IP, true, true, sekarang)
		return err
	})
	if err != nil {
		return HasilSesi{}, err
	}
	if domainErr != nil {
		return HasilSesi{}, domainErr
	}
	return hasil, nil
}

// Refresh memutar refresh token. Penggunaan ulang token yang sudah diganti/dicabut
// langsung mencabut seluruh keluarga sesi tersebut (deteksi pencurian token).
func (s *Service) Refresh(ctx context.Context, rawRefreshToken, userAgent string, ip *netip.Addr) (HasilSesi, error) {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return HasilSesi{}, &GalatDomain{Status: http.StatusUnauthorized, Kode: "sesi_tidak_sah", Pesan: "Refresh token tidak ditemukan"}
	}
	tokHash := auth.HashToken(strings.TrimSpace(rawRefreshToken))
	sekarang := s.now()

	var hasil HasilSesi
	var domainErr error
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		lama, err := q.AmbilSesiRefreshByHashForUpdate(ctx, tokHash)
		if err != nil {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "sesi_tidak_sah", Pesan: "Sesi tidak valid atau kedaluwarsa"}
			return nil
		}
		if lama.DicabutAt.Valid || lama.DigantikanOleh.Valid {
			if err := q.CabutKeluargaSesi(ctx, lama.KeluargaID); err != nil {
				return err
			}
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "sesi_dicabut", Pesan: "Sesi telah dicabut karena terdeteksi pemakaian ulang token"}
			return nil
		}
		if !lama.KedaluwarsaAt.Time.After(sekarang) {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "sesi_kedaluwarsa", Pesan: "Sesi sudah kedaluwarsa, silakan masuk kembali"}
			return nil
		}

		akun, err := q.AmbilAkunByID(ctx, lama.AkunID)
		if err != nil || akun.Status != StatusAkunAktif {
			domainErr = &GalatDomain{Status: http.StatusUnauthorized, Kode: "sesi_tidak_sah", Pesan: "Akun tidak aktif"}
			return nil
		}

		totpRow, totpErr := q.AmbilAkunTOTP(ctx, akun.ID)
		totpAktif := totpErr == nil && totpRow.Aktif
		totpLolos := totpAktif && totpRow.AktifSejak.Valid && !lama.CreatedAt.Time.Before(totpRow.AktifSejak.Time)

		rawBaru, err := auth.TokenAcak(32)
		if err != nil {
			return err
		}
		baru, err := q.SisipSesiRefresh(ctx, store.SisipSesiRefreshParams{
			AkunID:        akun.ID,
			KeluargaID:    lama.KeluargaID,
			TokenHash:     auth.HashToken(rawBaru),
			UserAgent:     potongUA(userAgent),
			Ip:            ip,
			Kanal:         lama.Kanal,
			KedaluwarsaAt: pgtype.Timestamptz{Time: sekarang.Add(DurasiRefresh), Valid: true},
		})
		if err != nil {
			return fmt.Errorf("sisip sesi refresh baru: %w", err)
		}
		if err := q.TandaiSesiDiganti(ctx, store.TandaiSesiDigantiParams{
			ID:             lama.ID,
			DigantikanOleh: baru.ID,
		}); err != nil {
			return err
		}

		accessTok, exp, err := s.tokens.TerbitkanAkses(
			tenant.FormatUUID(akun.ID),
			tenant.FormatUUID(baru.ID),
			akun.PeranPlatform,
			totpLolos,
			sekarang,
		)
		if err != nil {
			return err
		}

		hasil = HasilSesi{
			AccessToken:  accessTok,
			Kedaluwarsa:  exp,
			RefreshToken: rawBaru,
			Kanal:        lama.Kanal,
			Akun:         ringkasAkun(akun, totpAktif),
		}
		return nil
	})
	if err != nil {
		return HasilSesi{}, err
	}
	if domainErr != nil {
		return HasilSesi{}, domainErr
	}
	return hasil, nil
}

// Keluar mencabut keluarga sesi refresh saat ini (aman dipanggil walau token tidak ditemukan).
func (s *Service) Keluar(ctx context.Context, rawRefreshToken string) error {
	if strings.TrimSpace(rawRefreshToken) == "" {
		return nil
	}
	tokHash := auth.HashToken(strings.TrimSpace(rawRefreshToken))
	return s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		lama, err := q.AmbilSesiRefreshByHashForUpdate(ctx, tokHash)
		if err != nil {
			return nil
		}
		return q.CabutKeluargaSesi(ctx, lama.KeluargaID)
	})
}

// LupaPassword mengirim token reset password bila email terdaftar, selalu sukses tanpa membocorkan akun.
func (s *Service) LupaPassword(ctx context.Context, rawEmail string) (string, error) {
	email, err := ValidasiEmail(rawEmail)
	if err != nil {
		return "", err
	}
	rawTok, err := auth.TokenAcak(32)
	if err != nil {
		return "", err
	}
	var terkirim bool
	err = s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, tx pgx.Tx) error {
		akun, err := q.AmbilAkunByEmail(ctx, email)
		if err != nil {
			return nil
		}
		if err := q.CabutTokenAktifJenis(ctx, store.CabutTokenAktifJenisParams{
			AkunID: akun.ID,
			Jenis:  JenisTokenResetPassword,
		}); err != nil {
			return err
		}
		if _, err := q.SisipTokenSekaliPakai(ctx, store.SisipTokenSekaliPakaiParams{
			AkunID:        akun.ID,
			Jenis:         JenisTokenResetPassword,
			TokenHash:     auth.HashToken(rawTok),
			KedaluwarsaAt: pgtype.Timestamptz{Time: s.now().Add(DurasiToken), Valid: true},
		}); err != nil {
			return err
		}
		if s.river != nil {
			tautan := fmt.Sprintf("%s/reset-password?token=%s", s.baseURL, rawTok)
			if _, err := s.river.InsertTx(ctx, tx, jobs.KirimEmailArgs{
				Kepada:    email,
				Subjek:    fmt.Sprintf("[%s] Atur Ulang Kata Sandi", s.brandName),
				TeksPolos: fmt.Sprintf("Gunakan tautan berikut untuk mengatur ulang kata sandi Anda (berlaku 24 jam):\n%s\n\nToken: %s\n", tautan, rawTok),
			}, nil); err != nil {
				return err
			}
		}
		terkirim = true
		return nil
	})
	if err != nil || !terkirim {
		return "", err
	}
	return rawTok, nil
}

// ResetPassword memvalidasi token sekali pakai, memperbarui password, dan mencabut semua sesi aktif.
func (s *Service) ResetPassword(ctx context.Context, rawToken, passwordBaru string) error {
	return s.pakaiTokenAturPassword(ctx, JenisTokenResetPassword, rawToken, passwordBaru)
}

// SetupDevAdmin menetapkan kata sandi awal akun dev admin memakai token sekali pakai CLI.
func (s *Service) SetupDevAdmin(ctx context.Context, rawToken, passwordBaru string) error {
	return s.pakaiTokenAturPassword(ctx, JenisTokenSetupDevAdmin, rawToken, passwordBaru)
}

func (s *Service) pakaiTokenAturPassword(ctx context.Context, jenis, rawToken, passwordBaru string) error {
	if strings.TrimSpace(rawToken) == "" {
		return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token tidak valid atau kedaluwarsa"}
	}
	if err := ValidasiPassword(passwordBaru); err != nil {
		return err
	}
	hash, err := auth.HashPassword(passwordBaru)
	if err != nil {
		return &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: err.Error()}
	}
	tokHash := auth.HashToken(strings.TrimSpace(rawToken))
	sekarang := s.now()

	return s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		tok, err := q.AmbilTokenSekaliPakaiByHash(ctx, store.AmbilTokenSekaliPakaiByHashParams{
			TokenHash: tokHash,
			Jenis:     jenis,
		})
		if err != nil || tok.DipakaiAt.Valid || !tok.KedaluwarsaAt.Time.After(sekarang) {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token tidak valid atau kedaluwarsa"}
		}
		n, err := q.TandaiTokenDipakai(ctx, tok.ID)
		if err != nil || n == 0 {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token sudah digunakan"}
		}
		if err := q.PerbaruiPasswordAkun(ctx, store.PerbaruiPasswordAkunParams{
			ID:           tok.AkunID,
			PasswordHash: pgText(hash),
		}); err != nil {
			return err
		}
		return q.CabutSemuaSesiAkun(ctx, tok.AkunID)
	})
}

// BuatDevAdminCLI membuat akun dev admin tanpa password bawaan dan token setup sekali pakai
// lewat AdminPool (khusus CLI cmd/admin).
func (s *Service) BuatDevAdminCLI(ctx context.Context, emailRaw, nama, peran string) (pgtype.UUID, string, error) {
	email, err := ValidasiEmail(emailRaw)
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	if peran == "" {
		peran = PeranDevAdmin
	}
	if !PeranPlatformSah(peran) {
		return pgtype.UUID{}, "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Peran platform harus dev_admin, dev_verifier, atau dev_support"}
	}
	nama = strings.TrimSpace(nama)
	if nama == "" {
		nama = "Dev Admin"
	}
	rawTok, err := auth.TokenAcak(32)
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	sekarang := s.now()

	var akunID pgtype.UUID
	err = s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		if _, err := q.AmbilAkunByEmail(ctx, email); err == nil {
			return &GalatDomain{Status: http.StatusConflict, Kode: "email_sudah_ada", Pesan: "Akun dengan email tersebut sudah terdaftar"}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}

		akun, err := q.BuatAkun(ctx, store.BuatAkunParams{
			Nama:                 nama,
			Email:                pgText(email),
			Status:               StatusAkunAktif,
			PeranPlatform:        pgText(peran),
			EmailTerverifikasiAt: pgtype.Timestamptz{Time: sekarang, Valid: true},
		})
		if err != nil {
			return fmt.Errorf("buat dev admin: %w", err)
		}
		if err := q.SisipIdentitasAkun(ctx, store.SisipIdentitasAkunParams{
			AkunID:           akun.ID,
			Jenis:            "email",
			Nilai:            email,
			MetodeVerifikasi: "email_smtp",
			TerverifikasiAt:  pgtype.Timestamptz{Time: sekarang, Valid: true},
		}); err != nil {
			return fmt.Errorf("sisip identitas dev admin: %w", err)
		}
		if _, err := q.SisipTokenSekaliPakai(ctx, store.SisipTokenSekaliPakaiParams{
			AkunID:        akun.ID,
			Jenis:         JenisTokenSetupDevAdmin,
			TokenHash:     auth.HashToken(rawTok),
			KedaluwarsaAt: pgtype.Timestamptz{Time: sekarang.Add(DurasiToken), Valid: true},
		}); err != nil {
			return fmt.Errorf("simpan token setup dev admin: %w", err)
		}
		if _, err := audit.CatatPlatformTx(ctx, q, audit.Entri{
			AkunID:    akun.ID,
			Aksi:      "devadmin.dibuat_cli",
			ObjekTipe: "akun",
			ObjekID:   tenant.FormatUUID(akun.ID),
			Sesudah:   map[string]string{"peran_platform": peran},
		}); err != nil {
			return fmt.Errorf("catat audit buat dev admin: %w", err)
		}
		akunID = akun.ID
		return nil
	})
	if err != nil {
		return pgtype.UUID{}, "", err
	}
	return akunID, rawTok, nil
}

// AmbilProfilSaya mengembalikan ringkasan profil dan daftar keanggotaan workspace akun aktif.
func (s *Service) AmbilProfilSaya(ctx context.Context, akunID pgtype.UUID) (ProfilSaya, error) {
	var hasil ProfilSaya
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, akunID)
		if err != nil {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Akun tidak ditemukan"}
		}
		totpRow, totpErr := q.AmbilAkunTOTP(ctx, akunID)
		totpAktif := totpErr == nil && totpRow.Aktif

		rows, err := q.DaftarKeanggotaanAkun(ctx, akunID)
		if err != nil {
			return err
		}
		keanggotaan := make([]Keanggotaan, 0, len(rows))
		for _, r := range rows {
			keanggotaan = append(keanggotaan, Keanggotaan{
				WorkspaceID:     r.WorkspaceID,
				WorkspaceNama:   r.WorkspaceNama,
				WorkspaceStatus: r.WorkspaceStatus,
				PeranSistem:     r.PeranSistem,
			})
		}
		hasil = ProfilSaya{
			Akun:        ringkasAkun(akun, totpAktif),
			Keanggotaan: keanggotaan,
		}
		return nil
	})
	return hasil, err
}

func (s *Service) DaftarSesi(ctx context.Context, akunID, sesiSaatIniID pgtype.UUID) ([]SesiPerangkat, error) {
	var hasil []SesiPerangkat
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarSesiAktifAkun(ctx, akunID)
		if err != nil {
			return err
		}
		hasil = make([]SesiPerangkat, 0, len(rows))
		for _, r := range rows {
			var terakhir *time.Time
			if r.TerakhirDipakaiAt.Valid {
				t := r.TerakhirDipakaiAt.Time
				terakhir = &t
			}
			ipStr := ""
			if r.Ip != nil {
				ipStr = r.Ip.String()
			}
			hasil = append(hasil, SesiPerangkat{
				ID:              r.ID,
				Kanal:           r.Kanal,
				UserAgent:       r.UserAgent,
				IP:              ipStr,
				DibuatAt:        r.CreatedAt.Time,
				TerakhirDipakai: terakhir,
				KedaluwarsaAt:   r.KedaluwarsaAt.Time,
				SesiSaatIni:     sesiSaatIniID.Valid && r.ID == sesiSaatIniID,
			})
		}
		return nil
	})
	return hasil, err
}

func (s *Service) CabutSemuaSesi(ctx context.Context, akunID pgtype.UUID) error {
	return s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		return q.CabutSemuaSesiAkun(ctx, akunID)
	})
}

func (s *Service) CabutSatuSesi(ctx context.Context, akunID, sesiID pgtype.UUID) error {
	return s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		n, err := q.CabutSatuSesiMilikAkun(ctx, store.CabutSatuSesiMilikAkunParams{
			ID:     sesiID,
			AkunID: akunID,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Sesi tidak ditemukan"}
		}
		return nil
	})
}

// DaftarTOTP menyiapkan secret TOTP baru yang dienkripsi di database sebelum dikonfirmasi.
func (s *Service) DaftarTOTP(ctx context.Context, akunID pgtype.UUID) (auth.PendaftaranTOTP, error) {
	var hasil auth.PendaftaranTOTP
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		akun, err := q.AmbilAkunByID(ctx, akunID)
		if err != nil {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Akun tidak ditemukan"}
		}
		namaAkun := akun.Email
		if namaAkun == "" {
			namaAkun = akun.Nama
		}
		p, err := auth.BuatPendaftaranTOTP(s.brandName, namaAkun)
		if err != nil {
			return err
		}
		enc, err := s.sandi.Enkripsi([]byte(p.SecretBase32))
		if err != nil {
			return err
		}
		if err := q.SimpanAkunTOTP(ctx, store.SimpanAkunTOTPParams{
			AkunID:            akunID,
			SecretTerenkripsi: enc,
		}); err != nil {
			return err
		}
		hasil = p
		return nil
	})
	return hasil, err
}

// KonfirmasiTOTP memverifikasi kode TOTP pertama, mengaktifkan 2FA, dan menerbitkan 8 kode cadangan.
func (s *Service) KonfirmasiTOTP(ctx context.Context, akunID pgtype.UUID, kode string) ([]string, error) {
	sekarang := s.now()
	var cadangan []string
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		totpRow, err := q.AmbilAkunTOTP(ctx, akunID)
		if err != nil {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "totp_belum_didaftar", Pesan: "Mulai pendaftaran 2FA terlebih dulu"}
		}
		rawSecret, err := s.sandi.Dekripsi(totpRow.SecretTerenkripsi)
		if err != nil {
			return err
		}
		if !auth.ValidasiKodeTOTP(kode, string(rawSecret), sekarang) {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "kode_2fa_salah", Pesan: "Kode verifikasi TOTP tidak cocok"}
		}
		if err := q.AktifkanAkunTOTP(ctx, akunID); err != nil {
			return err
		}
		if err := q.HapusKodeCadanganAkun(ctx, akunID); err != nil {
			return err
		}
		cadangan, err = auth.BuatKodeCadangan(8)
		if err != nil {
			return err
		}
		for _, k := range cadangan {
			if err := q.SisipKodeCadangan(ctx, store.SisipKodeCadanganParams{
				AkunID:   akunID,
				KodeHash: auth.HashToken(strings.ToUpper(k)),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return cadangan, err
}

// BuatUndangan membuat undangan staf/penghuni di dalam transaksi workspace ber-RLS.
func (s *Service) BuatUndangan(ctx context.Context, in InputBuatUndangan) (Undangan, string, error) {
	if in.Jenis != JenisUndanganStaf && in.Jenis != JenisUndanganPenghuni {
		return Undangan{}, "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Jenis undangan harus staf atau penghuni"}
	}
	nama := strings.TrimSpace(in.TujuanNama)
	if nama == "" {
		return Undangan{}, "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Nama penerima undangan wajib diisi"}
	}
	var emailNorm string
	if strings.TrimSpace(in.TujuanEmail) != "" {
		var err error
		emailNorm, err = ValidasiEmail(in.TujuanEmail)
		if err != nil {
			return Undangan{}, "", err
		}
	}
	var telpNorm string
	if strings.TrimSpace(in.TujuanTelepon) != "" {
		var err error
		telpNorm, err = auth.NormalisasiTelepon(in.TujuanTelepon)
		if err != nil {
			return Undangan{}, "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: err.Error()}
		}
	}
	if emailNorm == "" && telpNorm == "" {
		return Undangan{}, "", &GalatDomain{Status: http.StatusBadRequest, Kode: "validasi_gagal", Pesan: "Email atau nomor telepon penerima wajib diisi"}
	}

	rawTok, err := auth.TokenAcak(24)
	if err != nil {
		return Undangan{}, "", err
	}
	sekarang := s.now()
	exp := sekarang.Add(DurasiUndangan)

	var hasil Undangan
	err = s.db.WithWorkspaceTx(ctx, in.WorkspaceID, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.BuatUndangan(ctx, store.BuatUndanganParams{
			WorkspaceID:   in.WorkspaceID,
			Jenis:         in.Jenis,
			TujuanNama:    nama,
			PeranLabel:    strings.TrimSpace(in.PeranLabel),
			TokenHash:     auth.HashToken(rawTok),
			DibuatOleh:    in.DibuatOleh,
			KedaluwarsaAt: pgtype.Timestamptz{Time: exp, Valid: true},
			TujuanEmail:   pgText(emailNorm),
			TujuanTelepon: pgText(telpNorm),
		})
		if err != nil {
			return fmt.Errorf("buat undangan: %w", err)
		}
		if _, err := audit.CatatTx(ctx, q, audit.Entri{
			WorkspaceID: in.WorkspaceID,
			AkunID:      in.DibuatOleh,
			Aksi:        "undangan.dibuat",
			ObjekTipe:   "undangan",
			ObjekID:     tenant.FormatUUID(row.ID),
			Sesudah:     map[string]string{"jenis": row.Jenis},
			IP:          in.IP,
			RequestID:   in.RequestID,
		}); err != nil {
			return fmt.Errorf("catat audit undangan: %w", err)
		}
		hasil = mapUndangan(row.ID, row.WorkspaceID, row.Jenis, row.TujuanNama, row.TujuanEmail, row.TujuanTelepon, row.PeranLabel, row.DiterimaAt, row.DicabutAt, row.KedaluwarsaAt, row.CreatedAt, sekarang)
		return nil
	})
	return hasil, rawTok, err
}

func (s *Service) DaftarUndangan(ctx context.Context, workspaceID pgtype.UUID) ([]Undangan, error) {
	sekarang := s.now()
	var hasil []Undangan
	err := s.db.WithWorkspaceTx(ctx, workspaceID, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		rows, err := q.DaftarUndanganWorkspace(ctx, 100)
		if err != nil {
			return err
		}
		hasil = make([]Undangan, 0, len(rows))
		for _, r := range rows {
			hasil = append(hasil, mapUndangan(r.ID, r.WorkspaceID, r.Jenis, r.TujuanNama, r.TujuanEmail, r.TujuanTelepon, r.PeranLabel, r.DiterimaAt, r.DicabutAt, r.KedaluwarsaAt, r.CreatedAt, sekarang))
		}
		return nil
	})
	return hasil, err
}

func (s *Service) CabutUndangan(ctx context.Context, workspaceID, actorID, undanganID pgtype.UUID, reqID string, ip *netip.Addr) error {
	return s.db.WithWorkspaceTx(ctx, workspaceID, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		n, err := q.CabutUndangan(ctx, undanganID)
		if err != nil {
			return err
		}
		if n == 0 {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "tidak_ditemukan", Pesan: "Undangan tidak ditemukan atau sudah tidak aktif"}
		}
		_, err = audit.CatatTx(ctx, q, audit.Entri{
			WorkspaceID: workspaceID,
			AkunID:      actorID,
			Aksi:        "undangan.dicabut",
			ObjekTipe:   "undangan",
			ObjekID:     tenant.FormatUUID(undanganID),
			IP:          ip,
			RequestID:   reqID,
		})
		return err
	})
}

func (s *Service) CekUndangan(ctx context.Context, rawToken string) (InfoUndangan, error) {
	if strings.TrimSpace(rawToken) == "" {
		return InfoUndangan{}, &GalatDomain{Status: http.StatusNotFound, Kode: "undangan_tidak_ditemukan", Pesan: "Undangan tidak ditemukan"}
	}
	sekarang := s.now()
	var info InfoUndangan
	err := s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.AmbilUndanganByHashForUpdate(ctx, auth.HashToken(strings.TrimSpace(rawToken)))
		if err != nil {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "undangan_tidak_ditemukan", Pesan: "Undangan tidak ditemukan"}
		}
		st := HitungStatusUndangan(ptrTime(row.DiterimaAt), ptrTime(row.DicabutAt), row.KedaluwarsaAt.Time, sekarang)
		info = InfoUndangan{
			WorkspaceNama: row.WorkspaceNama,
			Jenis:         row.Jenis,
			TujuanNama:    row.TujuanNama,
			PeranLabel:    row.PeranLabel,
			Sah:           st == "menunggu",
			Status:        st,
		}
		return nil
	})
	return info, err
}

// TerimaUndangan menerima token undangan sekali pakai lewat AdminPool (karena penerima belum menjadi anggota workspace),
// menghubungkan atau membuat akun, dan mengaktifkan keanggotaan staf bila jenis undangan adalah staf.
func (s *Service) TerimaUndangan(ctx context.Context, in InputTerimaUndangan) error {
	if strings.TrimSpace(in.Token) == "" {
		return &GalatDomain{Status: http.StatusBadRequest, Kode: "token_tidak_sah", Pesan: "Token undangan tidak valid"}
	}
	tokHash := auth.HashToken(strings.TrimSpace(in.Token))
	sekarang := s.now()

	return s.db.WithAdminTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.AmbilUndanganByHashForUpdate(ctx, tokHash)
		if err != nil {
			return &GalatDomain{Status: http.StatusNotFound, Kode: "undangan_tidak_ditemukan", Pesan: "Undangan tidak ditemukan"}
		}
		st := HitungStatusUndangan(ptrTime(row.DiterimaAt), ptrTime(row.DicabutAt), row.KedaluwarsaAt.Time, sekarang)
		if st != "menunggu" {
			return &GalatDomain{Status: http.StatusBadRequest, Kode: "undangan_tidak_berlaku", Pesan: "Undangan sudah tidak berlaku (" + st + ")"}
		}

		akunID := in.AkunID
		if !akunID.Valid {
			var existing store.AmbilAkunByIdentitasRow
			var findErr error
			if row.TujuanEmail != "" {
				existing, findErr = q.AmbilAkunByIdentitas(ctx, store.AmbilAkunByIdentitasParams{Jenis: "email", Nilai: row.TujuanEmail})
			} else {
				existing, findErr = q.AmbilAkunByIdentitas(ctx, store.AmbilAkunByIdentitasParams{Jenis: "telepon", Nilai: row.TujuanTelepon})
			}
			if findErr == nil {
				akunID = existing.ID
			} else {
				if err := ValidasiPassword(in.Password); err != nil {
					return err
				}
				hash, err := auth.HashPassword(in.Password)
				if err != nil {
					return err
				}
				created, err := q.BuatAkun(ctx, store.BuatAkunParams{
					Nama:         row.TujuanNama,
					Email:        pgText(row.TujuanEmail),
					Telepon:      pgText(row.TujuanTelepon),
					PasswordHash: pgText(hash),
					Status:       StatusAkunAktif,
				})
				if err != nil {
					return fmt.Errorf("buat akun dari undangan: %w", err)
				}
				akunID = created.ID
				if row.TujuanEmail != "" {
					if err := q.SisipIdentitasAkun(ctx, store.SisipIdentitasAkunParams{
						AkunID:           akunID,
						Jenis:            "email",
						Nilai:            row.TujuanEmail,
						MetodeVerifikasi: "tautan_undangan",
						TerverifikasiAt:  pgtype.Timestamptz{Time: sekarang, Valid: true},
					}); err != nil {
						return err
					}
				}
				if row.TujuanTelepon != "" {
					if err := q.SisipIdentitasAkun(ctx, store.SisipIdentitasAkunParams{
						AkunID:           akunID,
						Jenis:            "telepon",
						Nilai:            row.TujuanTelepon,
						MetodeVerifikasi: "tautan_undangan",
						TerverifikasiAt:  pgtype.Timestamptz{Time: sekarang, Valid: true},
					}); err != nil {
						return err
					}
				}
			}
		}

		if row.Jenis == JenisUndanganStaf {
			if err := q.TambahKeanggotaanStafViaAdmin(ctx, store.TambahKeanggotaanStafViaAdminParams{
				WorkspaceID: row.WorkspaceID,
				AkunID:      akunID,
			}); err != nil {
				return fmt.Errorf("tambah keanggotaan staf: %w", err)
			}
		}

		n, err := q.TandaiUndanganDiterima(ctx, store.TandaiUndanganDiterimaParams{
			ID:           row.ID,
			DiterimaOleh: akunID,
		})
		if err != nil || n == 0 {
			return &GalatDomain{Status: http.StatusConflict, Kode: "undangan_sudah_dipakai", Pesan: "Undangan sudah pernah diterima"}
		}
		_, err = audit.CatatPlatformTx(ctx, q, audit.Entri{
			WorkspaceID: row.WorkspaceID,
			AkunID:      akunID,
			Aksi:        "undangan.diterima",
			ObjekTipe:   "undangan",
			ObjekID:     tenant.FormatUUID(row.ID),
			Sesudah:     map[string]string{"jenis": row.Jenis},
		})
		return err
	})
}

// PeriksaKeanggotaanAktif memvalidasi apakah akun adalah anggota aktif workspace tertentu.
func (s *Service) PeriksaKeanggotaanAktif(ctx context.Context, workspaceID, akunID pgtype.UUID) (Keanggotaan, error) {
	var out Keanggotaan
	err := s.db.WithAppTx(ctx, func(ctx context.Context, q *store.Queries, _ pgx.Tx) error {
		row, err := q.AmbilKeanggotaanWorkspace(ctx, store.AmbilKeanggotaanWorkspaceParams{
			WorkspaceID: workspaceID,
			AkunID:      akunID,
		})
		if err != nil || row.Status != StatusAkunAktif {
			return &GalatDomain{Status: http.StatusForbidden, Kode: "akses_ditolak", Pesan: "Anda tidak memiliki akses ke workspace ini"}
		}
		out = Keanggotaan{
			WorkspaceID: row.WorkspaceID,
			PeranSistem: row.PeranSistem,
		}
		return nil
	})
	return out, err
}

func (s *Service) buatSesiBaru(
	ctx context.Context,
	q *store.Queries,
	akun store.AmbilAkunByIDRow,
	kanal string,
	userAgent string,
	ip *netip.Addr,
	totpAktif bool,
	totpLolos bool,
	sekarang time.Time,
) (HasilSesi, error) {
	rawRefresh, err := auth.TokenAcak(32)
	if err != nil {
		return HasilSesi{}, err
	}
	sesiRow, err := q.SisipSesiRefresh(ctx, store.SisipSesiRefreshParams{
		AkunID:        akun.ID,
		KeluargaID:    tenant.NewUUID(),
		TokenHash:     auth.HashToken(rawRefresh),
		UserAgent:     potongUA(userAgent),
		Ip:            ip,
		Kanal:         kanal,
		KedaluwarsaAt: pgtype.Timestamptz{Time: sekarang.Add(DurasiRefresh), Valid: true},
	})
	if err != nil {
		return HasilSesi{}, fmt.Errorf("simpan sesi refresh: %w", err)
	}
	accessTok, exp, err := s.tokens.TerbitkanAkses(
		tenant.FormatUUID(akun.ID),
		tenant.FormatUUID(sesiRow.ID),
		akun.PeranPlatform,
		totpLolos,
		sekarang,
	)
	if err != nil {
		return HasilSesi{}, err
	}
	return HasilSesi{
		AccessToken:  accessTok,
		Kedaluwarsa:  exp,
		RefreshToken: rawRefresh,
		Kanal:        kanal,
		Akun:         ringkasAkun(akun, totpAktif),
	}, nil
}

func (s *Service) cekLock(ctx context.Context, q *store.Queries, kunci string, sekarang time.Time) bool {
	row, err := q.AmbilPercobaanLoginForUpdate(ctx, kunci)
	if err != nil {
		return false
	}
	if !row.TerkunciSampai.Valid {
		return false
	}
	t := row.TerkunciSampai.Time
	return ApakahTerkunci(&t, sekarang)
}

func (s *Service) catatGagal(ctx context.Context, q *store.Queries, kunci string, sekarang time.Time) error {
	_, err := q.CatatGagalLogin(ctx, store.CatatGagalLoginParams{
		Kunci:          kunci,
		GagalBerturut:  MaksGagalLogin,
		TerkunciSampai: pgtype.Timestamptz{Time: sekarang.Add(DurasiLockout), Valid: true},
	})
	return err
}

func ringkasAkun(a store.AmbilAkunByIDRow, totpAktif bool) RingkasanAkun {
	return RingkasanAkun{
		ID:                 a.ID,
		Nama:               a.Nama,
		Email:              a.Email,
		Telepon:            a.Telepon,
		PeranPlatform:      a.PeranPlatform,
		EmailTerverifikasi: a.EmailTerverifikasiAt.Valid,
		TOTPAktif:          totpAktif,
	}
}

func mapUndangan(
	id, wsID pgtype.UUID,
	jenis, nama, email, telp, peran string,
	diterimaAt, dicabutAt, kedaluwarsaAt, createdAt pgtype.Timestamptz,
	sekarang time.Time,
) Undangan {
	return Undangan{
		ID:            id,
		WorkspaceID:   wsID,
		Jenis:         jenis,
		TujuanNama:    nama,
		TujuanEmail:   email,
		TujuanTelepon: telp,
		PeranLabel:    peran,
		Status:        HitungStatusUndangan(ptrTime(diterimaAt), ptrTime(dicabutAt), kedaluwarsaAt.Time, sekarang),
		KedaluwarsaAt: kedaluwarsaAt.Time,
		DibuatAt:      createdAt.Time,
	}
}

func ptrTime(ts pgtype.Timestamptz) *time.Time {
	if !ts.Valid {
		return nil
	}
	t := ts.Time
	return &t
}

func pgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func potongUA(ua string) string {
	ua = strings.TrimSpace(ua)
	if len(ua) > 250 {
		return ua[:250]
	}
	return ua
}
