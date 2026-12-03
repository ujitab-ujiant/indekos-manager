package identitas_test

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"indekos/backend/internal/auth"
	"indekos/backend/internal/domain/identitas"
	"indekos/backend/internal/jobs"
	"indekos/backend/internal/store"
	"indekos/backend/internal/tenant"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/pquerna/otp/totp"
)

func siapkanIdentitasTest(t *testing.T) (*store.DB, *identitas.Service) {
	t.Helper()
	db := testdb.Siapkan(t)
	workers := jobs.DaftarWorker(nil, nil, nil, nil)
	// Insert-only (runWorker=false) agar tidak berebut job dengan paket jobs saat go test ./... paralel.
	riverClient, err := jobs.NewClient(db.AppPool, workers, nil, false)
	if err != nil {
		t.Fatalf("NewClient river: %v", err)
	}

	toks, err := auth.NewPembuatToken(strings.Repeat("uji-jwt-b1-", 4), "indekos-test")
	if err != nil {
		t.Fatalf("NewPembuatToken: %v", err)
	}
	sandi, err := auth.NewSandiKolom(strings.Repeat("12", 32), strings.Repeat("uji-hmac-b1-", 3))
	if err != nil {
		t.Fatalf("NewSandiKolom: %v", err)
	}
	svc := identitas.NewService(db, riverClient, toks, sandi, "http://localhost:8080", "Indekos Uji")
	return db, svc
}

func cekJobEmailTerdaftar(t *testing.T, db *store.DB, kepada string, subStringTeks string) {
	t.Helper()
	var teks string
	err := db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			"select args->>'teks_polos' from river_job where kind = 'kirim_email' and args->>'kepada' = $1 order by id desc limit 1",
			kepada,
		).Scan(&teks)
	})
	if err != nil {
		t.Fatalf("job kirim_email untuk %s tidak ditemukan di river_job: %v", kepada, err)
	}
	if !strings.Contains(teks, subStringTeks) {
		t.Fatalf("isi job kirim_email tidak memuat %q: %q", subStringTeks, teks)
	}
}

func TestAlurDaftarVerifikasiMasukDanRefresh(t *testing.T) {
	db, svc := siapkanIdentitasTest(t)
	ctx := context.Background()
	email := "pemilik-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"

	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from river_job where kind = 'kirim_email' and args->>'kepada' = $1", email)
			_, _ = tx.Exec(ctx, "delete from akun where email = $1::text::citext", email)
			return nil
		})
	})

	tok, err := svc.Daftar(ctx, identitas.InputDaftar{
		Nama:     "Sari Uji",
		Email:    email,
		Password: "PasswordKuat#1",
	})
	if err != nil || tok == "" {
		t.Fatalf("Daftar gagal: tok=%q err=%v", tok, err)
	}

	// Job email verifikasi masuk ke river_job dalam transaksi yang sama.
	cekJobEmailTerdaftar(t, db, email, tok)

	// Daftar ulang dengan email sama harus tetap sukses (tanpa membocorkan email sudah ada)
	// dan tidak mengirim token kedua.
	tokDuplikat, err := svc.Daftar(ctx, identitas.InputDaftar{
		Nama:     "Sari Duplikat",
		Email:    email,
		Password: "PasswordKuat#2",
	})
	if err != nil || tokDuplikat != "" {
		t.Fatalf("daftar email sama seharusnya non-enumerating: tok=%q err=%v", tokDuplikat, err)
	}

	// Login sebelum verifikasi email wajib gagal dengan pesan seragam.
	if _, err := svc.Masuk(ctx, identitas.InputMasuk{
		Pengenal: email,
		Password: "PasswordKuat#1",
		Kanal:    identitas.KanalWeb,
	}); err == nil {
		t.Fatal("login sebelum verifikasi email seharusnya ditolak")
	}

	// Verifikasi email berhasil pada pemakaian pertama dan ditolak pada pemakaian kedua.
	if err := svc.VerifikasiEmail(ctx, tok); err != nil {
		t.Fatalf("VerifikasiEmail gagal: %v", err)
	}
	if err := svc.VerifikasiEmail(ctx, tok); err == nil {
		t.Fatal("token verifikasi sekali pakai seharusnya ditolak pada pemakaian kedua")
	}

	// Token kedaluwarsa ditolak.
	now := time.Now().UTC()
	svc.SetSekarang(func() time.Time { return now.Add(48 * time.Hour) })
	if err := svc.VerifikasiEmail(ctx, "token-sembarang-kedaluwarsa"); err == nil {
		t.Fatal("token tidak valid harus ditolak")
	}
	svc.SetSekarang(func() time.Time { return time.Now().UTC() })

	res, err := svc.Masuk(ctx, identitas.InputMasuk{
		Pengenal:  email,
		Password:  "PasswordKuat#1",
		Kanal:     identitas.KanalWeb,
		UserAgent: "GoTestAgent/1.0",
	})
	if err != nil || res.Sesi == nil || res.Membutuhkan2FA {
		t.Fatalf("Masuk gagal: %+v err=%v", res, err)
	}

	// Rotasi refresh token dan deteksi pemakaian ulang.
	ref1 := res.Sesi.RefreshToken
	sesi2, err := svc.Refresh(ctx, ref1, "GoTestAgent/2.0", nil)
	if err != nil || sesi2.RefreshToken == "" || sesi2.RefreshToken == ref1 {
		t.Fatalf("Refresh rotasi gagal: %+v err=%v", sesi2, err)
	}
	// Reuse token lama ref1 memicu pencabutan seluruh keluarga sesi.
	if _, err := svc.Refresh(ctx, ref1, "GoTestAgent/Evil", nil); err == nil {
		t.Fatal("pemakaian ulang refresh token lama harus ditolak")
	}
	// Token penggantinya (sesi2.RefreshToken) ikut dicabut karena satu keluarga.
	if _, err := svc.Refresh(ctx, sesi2.RefreshToken, "GoTestAgent/2.0", nil); err == nil {
		t.Fatal("keluarga sesi yang terdeteksi reuse harus ikut dicabut")
	}

	// Login ulang, cek daftar sesi aktif, dan uji keluar dari semua perangkat.
	res2, err := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: email, Password: "PasswordKuat#1", Kanal: identitas.KanalMobile})
	if err != nil || res2.Sesi == nil {
		t.Fatalf("Masuk ulang gagal: %v", err)
	}
	daftar, err := svc.DaftarSesi(ctx, res2.Sesi.Akun.ID, pgtype.UUID{})
	if err != nil || len(daftar) != 1 {
		t.Fatalf("DaftarSesi = %d, err=%v", len(daftar), err)
	}
	if err := svc.CabutSemuaSesi(ctx, res2.Sesi.Akun.ID); err != nil {
		t.Fatalf("CabutSemuaSesi gagal: %v", err)
	}
	if _, err := svc.Refresh(ctx, res2.Sesi.RefreshToken, "", nil); err == nil {
		t.Fatal("sesi seharusnya sudah dicabut setelah logout semua perangkat")
	}
}

func TestLockoutNonEnumerasiDanResetPassword(t *testing.T) {
	db, svc := siapkanIdentitasTest(t)
	ctx := context.Background()
	emailAda := "lock-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	emailTidakAda := "hantu-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"
	ip := netip.MustParseAddr("192.0.2.55")

	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from percobaan_login where kunci like $1", "%"+emailAda+"%")
			_, _ = tx.Exec(ctx, "delete from percobaan_login where kunci like $1", "%"+emailTidakAda+"%")
			_, _ = tx.Exec(ctx, "delete from percobaan_login where kunci = $1", "ip:192.0.2.55")
			_, _ = tx.Exec(ctx, "delete from akun where email = $1::text::citext", emailAda)
			return nil
		})
	})

	tok, err := svc.Daftar(ctx, identitas.InputDaftar{Nama: "Bima", Email: emailAda, Password: "PasswordAwal#1"})
	if err != nil {
		t.Fatalf("Daftar: %v", err)
	}
	if err := svc.VerifikasiEmail(ctx, tok); err != nil {
		t.Fatalf("VerifikasiEmail: %v", err)
	}

	// Respons galat antara email terdaftar dan tidak terdaftar harus identik kode & pesannya.
	_, errAda := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailAda, Password: "salah-password"})
	_, errHantu := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailTidakAda, Password: "salah-password"})
	if errAda == nil || errHantu == nil || errAda.Error() != errHantu.Error() {
		t.Fatalf("respons gagal login membocorkan keberadaan email: ada=%v hantu=%v", errAda, errHantu)
	}

	// 5 kegagalan pada identitas+IP mengunci sementara (429).
	for i := 0; i < identitas.MaksGagalLogin; i++ {
		_, _ = svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailAda, Password: "salah-password", IP: &ip})
	}
	_, errLocked := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailAda, Password: "PasswordAwal#1", IP: &ip})
	if errLocked == nil || !strings.Contains(errLocked.Error(), "terlalu_banyak_permintaan") {
		t.Fatalf("seharusnya terkunci 429 meski password benar, dapat: %v", errLocked)
	}

	// Reset password bekerja tanpa IP lock dan mencabut sesi aktif.
	tokReset, err := svc.LupaPassword(ctx, emailAda)
	if err != nil || tokReset == "" {
		t.Fatalf("LupaPassword gagal: %v", err)
	}
	if tokHantu, err := svc.LupaPassword(ctx, emailTidakAda); err != nil || tokHantu != "" {
		t.Fatalf("LupaPassword untuk email hantu tidak boleh error atau mengeluarkan token")
	}
	if err := svc.ResetPassword(ctx, tokReset, "PasswordBaru#99"); err != nil {
		t.Fatalf("ResetPassword gagal: %v", err)
	}
	// Reset kedua dengan token sama harus gagal.
	if err := svc.ResetPassword(ctx, tokReset, "PasswordBaru#100"); err == nil {
		t.Fatal("token reset sekali pakai harus ditolak")
	}
}

func Test2FATOTPDevAdminDanUndanganRLS(t *testing.T) {
	db, svc := siapkanIdentitasTest(t)
	ctx := context.Background()
	wsA, wsB := testdb.BuatDuaWorkspace(t, db)
	emailDev := "dev-" + tenant.FormatUUID(tenant.NewUUID())[:8] + "@example.invalid"

	t.Cleanup(func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			_, _ = tx.Exec(ctx, "delete from audit_log where objek_tipe in ('akun','undangan')")
			_, _ = tx.Exec(ctx, "delete from akun where email = $1::text::citext or nama = 'Staf Baru'", emailDev)
			return nil
		})
	})

	devID, setupTok, err := svc.BuatDevAdminCLI(ctx, emailDev, "Dev Uji", identitas.PeranDevAdmin)
	if err != nil || setupTok == "" {
		t.Fatalf("BuatDevAdminCLI gagal: %v", err)
	}
	if err := svc.SetupDevAdmin(ctx, setupTok, "DevAdmin#2026"); err != nil {
		t.Fatalf("SetupDevAdmin gagal: %v", err)
	}

	// Login pertama belum aktif 2FA -> dapat token untuk mendaftar TOTP.
	res1, err := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailDev, Password: "DevAdmin#2026", Kanal: identitas.KanalWeb})
	if err != nil || res1.Sesi == nil || res1.Membutuhkan2FA {
		t.Fatalf("login pra-2FA gagal: %+v err=%v", res1, err)
	}
	pendaftaran, err := svc.DaftarTOTP(ctx, devID)
	if err != nil || pendaftaran.SecretBase32 == "" {
		t.Fatalf("DaftarTOTP gagal: %v", err)
	}
	kode, err := totp.GenerateCode(pendaftaran.SecretBase32, time.Now().UTC())
	if err != nil {
		t.Fatalf("totp.GenerateCode: %v", err)
	}
	cadangan, err := svc.KonfirmasiTOTP(ctx, devID, kode)
	if err != nil || len(cadangan) != 8 {
		t.Fatalf("KonfirmasiTOTP gagal: len=%d err=%v", len(cadangan), err)
	}

	// Login berikutnya wajib melalui tantangan 2FA.
	res2, err := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailDev, Password: "DevAdmin#2026", Kanal: identitas.KanalWeb})
	if err != nil || !res2.Membutuhkan2FA || res2.TantanganToken == "" {
		t.Fatalf("login setelah TOTP aktif wajib membutuhkan 2FA: %+v err=%v", res2, err)
	}
	// Pakai kode cadangan sekali pakai.
	sesi2FA, err := svc.Masuk2FA(ctx, identitas.InputMasuk2FA{
		TantanganToken: res2.TantanganToken,
		Kode:           cadangan[0],
	})
	if err != nil || sesi2FA.AccessToken == "" {
		t.Fatalf("Masuk2FA kode cadangan gagal: %v", err)
	}
	// Kode cadangan sama ditolak pada percobaan kedua.
	res3, _ := svc.Masuk(ctx, identitas.InputMasuk{Pengenal: emailDev, Password: "DevAdmin#2026"})
	if _, err := svc.Masuk2FA(ctx, identitas.InputMasuk2FA{TantanganToken: res3.TantanganToken, Kode: cadangan[0]}); err == nil {
		t.Fatal("kode cadangan sekali pakai seharusnya ditolak pada pemakaian kedua")
	}

	// Undangan di wsA tidak boleh terlihat dari wsB (RLS).
	undA, tokUnd, err := svc.BuatUndangan(ctx, identitas.InputBuatUndangan{
		WorkspaceID:   wsA,
		DibuatOleh:    devID,
		Jenis:         identitas.JenisUndanganStaf,
		TujuanNama:    "Staf Baru",
		TujuanTelepon: "081200001122",
		PeranLabel:    "Penjaga",
	})
	if err != nil || tokUnd == "" {
		t.Fatalf("BuatUndangan gagal: %v", err)
	}
	listA, err := svc.DaftarUndangan(ctx, wsA)
	if err != nil || len(listA) != 1 || listA[0].ID != undA.ID {
		t.Fatalf("DaftarUndangan wsA = %+v, err=%v", listA, err)
	}
	listB, err := svc.DaftarUndangan(ctx, wsB)
	if err != nil || len(listB) != 0 {
		t.Fatalf("kebocoran RLS undangan ke wsB: %+v err=%v", listB, err)
	}
	if err := svc.CabutUndangan(ctx, wsB, devID, undA.ID, "", nil); err == nil {
		t.Fatal("wsB tidak boleh bisa mencabut undangan milik wsA")
	}

	info, err := svc.CekUndangan(ctx, tokUnd)
	if err != nil || !info.Sah || info.Status != "menunggu" {
		t.Fatalf("CekUndangan gagal: %+v err=%v", info, err)
	}
	if err := svc.TerimaUndangan(ctx, identitas.InputTerimaUndangan{Token: tokUnd, Password: "StafPassword#1"}); err != nil {
		t.Fatalf("TerimaUndangan gagal: %v", err)
	}
	// Terima undangan kedua kali harus ditolak.
	if err := svc.TerimaUndangan(ctx, identitas.InputTerimaUndangan{Token: tokUnd, Password: "StafPassword#2"}); err == nil {
		t.Fatal("undangan sekali pakai tidak boleh diterima dua kali")
	}
}
