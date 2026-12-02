package store_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"indekos/backend/internal/store"
	"indekos/backend/internal/testdb"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// TestSkemaInti49Kasus menjalankan 49 skenario integritas dari docs/uji_skema.py
// langsung di atas skema hasil migrasi goose pada PostgreSQL 16 sungguhan.
func TestSkemaInti49Kasus(t *testing.T) {
	db := testdb.Siapkan(t)
	ctx := context.Background()

	const (
		wsA  = "11111111-1111-1111-1111-111111111111"
		wsB  = "22222222-2222-2222-2222-222222222222"
		ak1  = "aaaaaaaa-0000-0000-0000-000000000001"
		pA   = "aaaa1111-0000-0000-0000-000000000001"
		pB   = "bbbb2222-0000-0000-0000-000000000001"
		r307 = "c0000001-0000-0000-0000-000000000001"
		r310 = "c0000001-0000-0000-0000-000000000002"
		rB   = "c0000002-0000-0000-0000-000000000001"
		ph1  = "d0000001-0000-0000-0000-000000000001"
		ph2  = "d0000001-0000-0000-0000-000000000002"
		ph3  = "d0000001-0000-0000-0000-000000000003"
		phB  = "d0000002-0000-0000-0000-000000000001"
		k1   = "e0000001-0000-0000-0000-000000000001"
		k2   = "e0000001-0000-0000-0000-000000000002"
		k3   = "e0000001-0000-0000-0000-000000000003"
		rek  = "f0000001-0000-0000-0000-000000000001"
		bk1  = "b1000000-0000-0000-0000-000000000001"
		t1   = "a1000000-0000-0000-0000-000000000001"
		py1  = "a2000000-0000-0000-0000-000000000001"
		py2  = "a2000000-0000-0000-0000-000000000002"
		py3  = "a2000000-0000-0000-0000-000000000003"
		tx1  = "a3000000-0000-0000-0000-000000000001"
	)

	bersihkanDataUji := func() {
		_ = db.WithAdminTx(context.Background(), func(ctx context.Context, _ *store.Queries, tx pgx.Tx) error {
			stmts := []string{
				"delete from deposit_mutasi where workspace_id in ('" + wsA + "','" + wsB + "')",
				"alter table transaksi disable trigger transaksi_append_only",
				"delete from transaksi where workspace_id in ('" + wsA + "','" + wsB + "')",
				"alter table transaksi enable trigger transaksi_append_only",
				"delete from tutup_buku where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from pembayaran_alokasi where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from pembayaran where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from tagihan_item where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from tagihan where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from kamar_okupansi where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from booking where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from kontrak where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from penghuni where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from kamar where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from tipe_kamar where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from rekening_kas where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from penomoran where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from properti where workspace_id in ('" + wsA + "','" + wsB + "')",
				"delete from workspace where id in ('" + wsA + "','" + wsB + "')",
				"delete from akun where id = '" + ak1 + "'",
			}
			for _, s := range stmts {
				if _, err := tx.Exec(ctx, s); err != nil {
					return err
				}
			}
			return nil
		})
	}
	bersihkanDataUji()
	t.Cleanup(bersihkanDataUji)

	execAdmin := func(q string) error {
		_, err := db.AdminPool.Exec(ctx, q)
		return err
	}
	expectOK := func(nama, q string) {
		t.Helper()
		if err := execAdmin(q); err != nil {
			t.Fatalf("[%s] mengharapkan sukses, dapat error: %v", nama, err)
		}
	}
	expectErr := func(nama, q, frag string) {
		t.Helper()
		err := execAdmin(q)
		if err == nil || !strings.Contains(err.Error(), frag) {
			t.Fatalf("[%s] mengharapkan error mengandung %q, dapat: %v", nama, frag, err)
		}
	}
	expectVal := func(nama, q, want string) {
		t.Helper()
		var got any
		if err := db.AdminPool.QueryRow(ctx, q).Scan(&got); err != nil {
			t.Fatalf("[%s] query gagal: %v", nama, err)
		}
		var gotStr string
		if num, ok := got.(pgtype.Numeric); ok {
			iv, err := num.Int64Value()
			if err != nil || !iv.Valid {
				t.Fatalf("[%s] konversi numeric %+v gagal: %v", nama, num, err)
			}
			gotStr = fmt.Sprint(iv.Int64)
		} else {
			gotStr = fmt.Sprint(got)
		}
		if gotStr != want {
			t.Fatalf("[%s] nilai = %s, ingin %s", nama, gotStr, want)
		}
	}

	// Setup awal (sama dengan docs/uji_skema.py)
	expectOK("setup awal", fmt.Sprintf(`
insert into workspace(id,nama,status) values ('%s','WS A','aktif'),('%s','WS B','aktif');
insert into akun(id,nama,email) values ('%s','Admin','admin-uji@example.invalid');
insert into properti(id,workspace_id,nama,slug) values
 ('%s','%s','Kos A','kos-a-uji'),
 ('%s','%s','Kos B','kos-b-uji');
insert into kamar(id,workspace_id,properti_id,nomor,harga_dasar) values
 ('%s','%s','%s','307',2500000),
 ('%s','%s','%s','310',2500000),
 ('%s','%s','%s','101',2000000);
insert into penghuni(id,workspace_id,nama) values
 ('%s','%s','Penghuni 1'),
 ('%s','%s','Penghuni 2'),
 ('%s','%s','Penghuni B');
insert into kontrak(id,workspace_id,properti_id,penghuni_id,nomor,status,tanggal_masuk,harga_sewa) values
 ('%s','%s','%s','%s','K-2026-0001','aktif','2026-05-31',2500000),
 ('%s','%s','%s','%s','K-2026-0002','aktif','2026-11-01',2500000);
insert into rekening_kas(id,workspace_id,nama,jenis) values ('%s','%s','Kas','kas');
`, wsA, wsB, ak1, pA, wsA, pB, wsB, r307, wsA, pA, r310, wsA, pA, rB, wsB, pB, ph1, wsA, ph2, wsA, phB, wsB, k1, wsA, pA, ph1, k2, wsA, pA, ph2, rek, wsA))

	// 1-8. Okupansi: hunian, pindah kamar tanpa tumpang tindih, view status
	expectOK("1 hunian 307 mulai 31 Mei", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan,sebab) values('%s','%s','hunian','2026-05-31','%s',2500000,'masuk')", wsA, r307, k1))
	expectErr("2 kontrak tak boleh di dua kamar", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('%s','%s','hunian','2026-11-11','%s',2500000)", wsA, r310, k1), "okupansi_kontrak_tak_tumpang_tindih")
	expectOK("3 pindah tutup 307 pada 11 Nov", fmt.Sprintf("update kamar_okupansi set selesai='2026-11-11' where kamar_id='%s' and kontrak_id='%s'", r307, k1))
	expectOK("4 pindah buka 310 mulai 11 Nov", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan,sebab) values('%s','%s','hunian','2026-11-11','%s',2500000,'pindah')", wsA, r310, k1))
	expectErr("5 penghuni lain di 310 tumpang tindih ditolak", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('%s','%s','hunian','2026-11-20','%s',2500000)", wsA, r310, k2), "okupansi_kamar_tak_tumpang_tindih")
	expectOK("6 kamar 307 kosong sejak 11 Nov", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('%s','%s','hunian','2026-11-11','%s',2500000)", wsA, r307, k2))
	expectErr("7 hunian harus punya kontrak dan harga", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai) values('%s','%s','hunian','2030-01-01')", wsA, r307), "violates check")
	expectVal("8 status kamar 310 terisi", fmt.Sprintf("select status from v_kamar_status where kamar_id='%s'", r310), "terisi")

	// 9-13. Hold booking
	expectOK("9 booking dibuat", fmt.Sprintf("insert into booking(id,workspace_id,properti_id,kamar_id,akun_id,tanggal_masuk,hold_sampai) values('%s','%s','%s','%s','%s','2027-01-10', now()+interval '1 day')", bk1, wsA, pA, r310, ak1))
	expectOK("10 select 1", "select 1")
	expectErr("11 hold ditolak karena 310 terisi tanpa batas", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,booking_id,hold_sampai) values('%s','%s','hold','2027-01-10','2027-02-10','%s', now()+interval '1 day')", wsA, r310, bk1), "okupansi_kamar_tak_tumpang_tindih")
	expectOK("12 akhiri hunian 310 lalu hold masuk", fmt.Sprintf("update kamar_okupansi set selesai='2026-12-31' where kamar_id='%s' and kontrak_id='%s'; insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,booking_id,hold_sampai) values('%s','%s','hold','2027-01-10','2027-02-10','%s', now()+interval '1 day')", r310, k1, wsA, r310, bk1))
	expectOK("12b setup penghuni 3 dan kontrak 3", fmt.Sprintf("insert into penghuni(id,workspace_id,nama) values('%s','%s','Penghuni 3'); insert into kontrak(id,workspace_id,properti_id,penghuni_id,nomor,status,tanggal_masuk,harga_sewa) values('%s','%s','%s','%s','K-2027-0001','booking','2027-01-10',2500000)", ph3, wsA, k3, wsA, pA, ph3))
	expectOK("13 lepas hold membebaskan kamar untuk kontrak", fmt.Sprintf("update kamar_okupansi set aktif=false where booking_id='%s'; insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,kontrak_id,harga_bulanan) values('%s','%s','hunian','2027-01-10','2027-02-10','%s',2500000)", bk1, wsA, r310, k3))

	// 14-15. Penomoran
	expectVal("14 nomor berikut 1", fmt.Sprintf("select nomor_berikut('%s','kwitansi',2026)", wsA), "1")
	expectVal("15 nomor berikut 2", fmt.Sprintf("select nomor_berikut('%s','kwitansi',2026)", wsA), "2")

	// 16-19. Tagihan & trigger total
	expectOK("16 tagihan dibuat", fmt.Sprintf("insert into tagihan(id,workspace_id,properti_id,kontrak_id,penghuni_id,nomor,kunci_idempoten,periode_mulai,periode_selesai,tanggal_terbit,jatuh_tempo) values('%s','%s','%s','%s','%s','INV-1','sewa:%s:2026-11','2026-11-01','2026-11-30','2026-11-01','2026-11-30')", t1, wsA, pA, k1, ph1, k1))
	expectOK("17 item sewa + laundry", fmt.Sprintf("insert into tagihan_item(workspace_id,tagihan_id,jenis,deskripsi,kuantitas,harga_satuan) values('%s','%s','sewa','Sewa Nov',1,2500000),('%s','%s','laundry_lewat_kuota','Lewat kuota 4 kg',4,8000)", wsA, t1, wsA, t1))
	expectVal("18 total = 2532000", fmt.Sprintf("select total from tagihan where id='%s'", t1), "2532000")
	expectErr("19 kunci idempoten ganda ditolak", fmt.Sprintf("insert into tagihan(workspace_id,properti_id,kontrak_id,penghuni_id,nomor,kunci_idempoten,periode_mulai,periode_selesai,tanggal_terbit,jatuh_tempo) values('%s','%s','%s','%s','INV-2','sewa:%s:2026-11','2026-11-01','2026-11-30','2026-11-01','2026-11-30')", wsA, pA, k1, ph1, k1), "unique")

	// 20-32. Pembayaran sebagian, lebih bayar, void
	expectOK("20 pembayaran 1jt", fmt.Sprintf("insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('%s','%s','%s','%s','%s','KW-1','2026-11-05',1000000,'tunai','%s')", py1, wsA, pA, ph1, k1, rek))
	expectOK("21 alokasi 1jt", fmt.Sprintf("insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('%s','%s','%s',1000000)", wsA, py1, t1))
	expectVal("22 total_dibayar = 1000000", fmt.Sprintf("select total_dibayar from tagihan where id='%s'", t1), "1000000")
	expectVal("23 status_bayar sebagian/telat", fmt.Sprintf("select case when status_bayar in ('sebagian','telat') then 'ok' else status_bayar end from v_tagihan where id='%s'", t1), "ok")
	expectErr("24 alokasi ganda ditolak", fmt.Sprintf("insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('%s','%s','%s',1)", wsA, py1, t1), "unique")
	expectOK("25 pembayaran kedua 2jt", fmt.Sprintf("insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('%s','%s','%s','%s','%s','KW-2','2026-11-20',2000000,'transfer','%s')", py2, wsA, pA, ph1, k1, rek))
	expectErr("26 alokasi melebihi total tagihan ditolak", fmt.Sprintf("insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('%s','%s','%s',2000000)", wsA, py2, t1), "tagihan_check1")
	expectOK("27 alokasi pas sisa 1532000", fmt.Sprintf("insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('%s','%s','%s',1532000)", wsA, py2, t1))
	expectVal("28 tagihan lunas", fmt.Sprintf("select status_bayar from v_tagihan where id='%s'", t1), "lunas")
	expectOK("29 void pembayaran kedua", fmt.Sprintf("update pembayaran set status='void', void_alasan='salah catat', void_pada=now() where id='%s'", py2))
	expectVal("30 total_dibayar kembali 1000000", fmt.Sprintf("select total_dibayar from tagihan where id='%s'", t1), "1000000")
	expectErr("31 void tak bisa diaktifkan lagi", fmt.Sprintf("update pembayaran set status='posted' where id='%s'", py2), "tidak dapat diaktifkan")
	expectOK("31b buat pembayaran langsung void", fmt.Sprintf("insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('%s','%s','%s','%s','%s','KW-3','2026-11-21',500000,'tunai','%s'); update pembayaran set status='void', void_alasan='uji', void_pada=now() where id='%s'", py3, wsA, pA, ph1, k1, rek, py3))
	expectErr("32 alokasi ke pembayaran void ditolak", fmt.Sprintf("insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('%s','%s','%s',1)", wsA, py3, t1), "void")

	// 33-41. Ledger append-only, pembalik, tutup buku
	expectOK("33 transaksi masuk", fmt.Sprintf("insert into transaksi(id,workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,sumber_id) values('%s','%s','%s','%s','2026-11-05','masuk',1000000,'pembayaran','%s')", tx1, wsA, pA, rek, py1))
	expectErr("34 ledger update ditolak", fmt.Sprintf("update transaksi set jumlah=5 where id='%s'", tx1), "append-only")
	expectErr("35 ledger delete ditolak", fmt.Sprintf("delete from transaksi where id='%s'", tx1), "append-only")
	expectErr("36 pembalik harus berlawanan arah", fmt.Sprintf("insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('%s','%s','%s','2026-11-06','masuk',1000000,'koreksi','%s')", wsA, pA, rek, tx1), "berlawanan")
	expectOK("37 pembalik sah", fmt.Sprintf("insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('%s','%s','%s','2026-11-06','keluar',1000000,'koreksi','%s')", wsA, pA, rek, tx1))
	expectErr("38 hanya satu pembalik per transaksi", fmt.Sprintf("insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('%s','%s','%s','2026-11-07','keluar',1000000,'koreksi','%s')", wsA, pA, rek, tx1), "transaksi_satu_pembalik")
	expectVal("39 saldo rekening 0", fmt.Sprintf("select saldo from v_saldo_rekening where rekening_id='%s'", rek), "0")
	expectOK("40 tutup buku Oktober", fmt.Sprintf("insert into tutup_buku(workspace_id,properti_id,bulan) values('%s','%s','2026-10-01')", wsA, pA))
	expectErr("41 transaksi di bulan tutup buku ditolak", fmt.Sprintf("insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe) values('%s','%s','%s','2026-10-15','keluar',5000,'operasional')", wsA, pA, rek), "ditutup buku")

	// 42-46. Deposit
	expectOK("42 deposit terima", fmt.Sprintf("insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('%s','%s','terima',1500000,'2026-05-31')", wsA, k1))
	expectErr("43 deposit potong butuh alasan", fmt.Sprintf("insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('%s','%s','potong',100000,'2026-12-31')", wsA, k1), "violates check")
	expectOK("44 deposit potong dan kembalikan", fmt.Sprintf("insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal,alasan) values('%s','%s','potong',300000,'2026-12-31','kerusakan AC'); insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('%s','%s','kembalikan',1200000,'2026-12-31')", wsA, k1, wsA, k1))
	expectVal("45 saldo deposit 0", fmt.Sprintf("select saldo from v_deposit_saldo where kontrak_id='%s'", k1), "0")
	expectErr("46 deposit tidak boleh minus", fmt.Sprintf("insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('%s','%s','kembalikan',1,'2026-12-31')", wsA, k1), "tidak mencukupi")

	// 47. FK komposit lintas workspace
	expectErr("47 FK komposit lintas workspace", fmt.Sprintf("insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('%s','%s','hunian','2030-01-01','%s',1)", wsA, rB, k1), "foreign key")

	// 48-49. RLS baca dan tulis memakai peran aplikasi (indekos_app)
	hitungKamarApp := func(ws string) int {
		tx, err := db.AppPool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin app pool: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if ws != "" {
			if _, err := tx.Exec(ctx, "select set_config('app.workspace_id', $1, true)", ws); err != nil {
				t.Fatalf("set_config: %v", err)
			}
		}
		var cnt int
		if err := tx.QueryRow(ctx, "select count(*) from kamar").Scan(&cnt); err != nil {
			t.Fatalf("count kamar: %v", err)
		}
		return cnt
	}
	if a, b, c := hitungKamarApp(wsA), hitungKamarApp(wsB), hitungKamarApp(""); a != 2 || b != 1 || c != 0 {
		t.Fatalf("48 RLS baca gagal: got (%d, %d, %d), want (2, 1, 0)", a, b, c)
	}

	txWrite, err := db.AppPool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin write RLS: %v", err)
	}
	if _, err := txWrite.Exec(ctx, "select set_config('app.workspace_id', $1, true)", wsB); err != nil {
		_ = txWrite.Rollback(ctx)
		t.Fatalf("set_config wsB: %v", err)
	}
	_, errSilang := txWrite.Exec(ctx, "insert into kamar(workspace_id,properti_id,nomor,harga_dasar) values($1,$2,'999',1)", wsA, pA)
	_ = txWrite.Rollback(ctx)
	if errSilang == nil || !strings.Contains(errSilang.Error(), "row-level security") {
		t.Fatalf("49 RLS tulis lintas workspace harus ditolak, dapat: %v", errSilang)
	}
}
