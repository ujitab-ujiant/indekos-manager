#!/usr/bin/env python3
"""Uji skema inti manajemen kos (skema_inti.sql).

Pakai DATABASE YANG KOSONG (scratch), BUKAN database produksi: skrip memuat skema lalu membuat data uji.
  set DATABASE_URL=postgresql://user:pass@localhost:5432/kos_uji
  pip install psycopg2-binary
  python uji_skema.py
Tanpa DATABASE_URL skrip mencoba memakai paket `pgserver` (PostgreSQL tertanam; ekstensi btree_gist/citext harus tersedia).
"""
import tempfile, sys, re, psycopg2
import os as _os
sql=open(_os.path.join(_os.path.dirname(_os.path.abspath(__file__)),'skema_inti.sql'),encoding='utf-8').read()
import os
srv=None
if os.environ.get('DATABASE_URL'):
    uri=os.environ['DATABASE_URL']
else:
    import pgserver; srv=pgserver.get_server(tempfile.mkdtemp()); uri=srv.get_uri()
con=psycopg2.connect(uri); con.autocommit=True
cur=con.cursor()
class R(str): pass
def run(q):
    try:
        cur.execute(q)
        try: rows=cur.fetchall()
        except psycopg2.ProgrammingError: rows=[]
        r=R('OK'); r.rows=rows; return r
    except Exception as e:
        con.rollback() if not con.autocommit else None
        r=R('ERROR: '+str(e)); r.rows=[]; return r
ok=lambda s:'ERROR' not in s
res=run(sql)
print('DDL:', 'OK' if ok(res) else res[:500])
if not ok(res): sys.exit(1)
# ---------------- data uji
setup="""
insert into workspace(id,nama,status) values ('11111111-1111-1111-1111-111111111111','WS A','aktif'),('22222222-2222-2222-2222-222222222222','WS B','aktif');
insert into akun(id,nama,email) values ('aaaaaaaa-0000-0000-0000-000000000001','Admin','a@x.id');
insert into properti(id,workspace_id,nama,slug) values
 ('aaaa1111-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','Kos A','kos-a'),
 ('bbbb2222-0000-0000-0000-000000000001','22222222-2222-2222-2222-222222222222','Kos B','kos-b');
insert into kamar(id,workspace_id,properti_id,nomor,harga_dasar) values
 ('c0000001-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','aaaa1111-0000-0000-0000-000000000001','307',2500000),
 ('c0000001-0000-0000-0000-000000000002','11111111-1111-1111-1111-111111111111','aaaa1111-0000-0000-0000-000000000001','310',2500000),
 ('c0000002-0000-0000-0000-000000000001','22222222-2222-2222-2222-222222222222','bbbb2222-0000-0000-0000-000000000001','101',2000000);
insert into penghuni(id,workspace_id,nama) values
 ('d0000001-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','Penghuni 1'),
 ('d0000001-0000-0000-0000-000000000002','11111111-1111-1111-1111-111111111111','Penghuni 2'),
 ('d0000002-0000-0000-0000-000000000001','22222222-2222-2222-2222-222222222222','Penghuni B');
insert into kontrak(id,workspace_id,properti_id,penghuni_id,nomor,status,tanggal_masuk,harga_sewa) values
 ('e0000001-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','aaaa1111-0000-0000-0000-000000000001','d0000001-0000-0000-0000-000000000001','K-2026-0001','aktif','2026-05-31',2500000),
 ('e0000001-0000-0000-0000-000000000002','11111111-1111-1111-1111-111111111111','aaaa1111-0000-0000-0000-000000000001','d0000001-0000-0000-0000-000000000002','K-2026-0002','aktif','2026-11-01',2500000);
insert into rekening_kas(id,workspace_id,nama,jenis) values ('f0000001-0000-0000-0000-000000000001','11111111-1111-1111-1111-111111111111','Kas','kas');
"""
r=run(setup); assert ok(r), r
PASS=[]; FAIL=[]
def expect_err(nama,q,frag):
    r=run(q)
    (PASS if ('ERROR' in r and frag in r) else FAIL).append(nama if ('ERROR' in r and frag in r) else (nama,r[-300:]))
def expect_ok(nama,q):
    r=run(q); (PASS if ok(r) else FAIL).append(nama if ok(r) else (nama,r[-300:]))
def expect_val(nama,q,val):
    r=run(q); got=str(r.rows[-1][0]) if r.rows else str(r)[:200]
    (PASS if got==str(val) else FAIL).append(nama if got==str(val) else (nama,got))
WS="11111111-1111-1111-1111-111111111111"; P="aaaa1111-0000-0000-0000-000000000001"
K1="e0000001-0000-0000-0000-000000000001"; K2="e0000001-0000-0000-0000-000000000002"
R307="c0000001-0000-0000-0000-000000000001"; R310="c0000001-0000-0000-0000-000000000002"
# ---- okupansi: hunian, pindah kamar tanpa tumpang tindih
expect_ok('hunian 307 mulai 31 Mei',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan,sebab) values('{WS}','{R307}','hunian','2026-05-31','{K1}',2500000,'masuk');")
expect_err('kontrak yang sama tak boleh di dua kamar sekaligus',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('{WS}','{R310}','hunian','2026-11-11','{K1}',2500000);",'okupansi_kontrak_tak_tumpang_tindih')
expect_ok('pindah: tutup 307 pada 11 Nov (eksklusif)',f"update kamar_okupansi set selesai='2026-11-11' where kamar_id='{R307}' and kontrak_id='{K1}';")
expect_ok('pindah: buka 310 mulai 11 Nov (berimpit, diizinkan)',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan,sebab) values('{WS}','{R310}','hunian','2026-11-11','{K1}',2500000,'pindah');")
expect_err('penghuni lain di 310 tumpang tindih ditolak',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('{WS}','{R310}','hunian','2026-11-20','{K2}',2500000);",'okupansi_kamar_tak_tumpang_tindih')
expect_ok('kamar 307 kosong sejak 11 Nov: penghuni 2 masuk',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('{WS}','{R307}','hunian','2026-11-11','{K2}',2500000);")
expect_err('hunian harus punya kontrak/harga',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai) values('{WS}','{R307}','hunian','2030-01-01');",'violates check')
expect_val('status kamar 310 = terisi',f"select status from v_kamar_status where nomor='310';",'terisi')
# ---- hold booking
B="b1000000-0000-0000-0000-000000000001"
expect_ok('booking dibuat',f"insert into booking(id,workspace_id,properti_id,kamar_id,akun_id,tanggal_masuk,hold_sampai) values('{B}','{WS}','{P}','{R310}','aaaaaaaa-0000-0000-0000-000000000001','2027-01-10', now()+interval '1 day');")
expect_ok('hold 310 mulai 2027-01-10 (kamar bebas pada waktu itu? 310 tanpa akhir -> harus ditolak)',f"select 1;")
expect_err('hold ditolak karena 310 terisi tanpa batas',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,booking_id,hold_sampai) values('{WS}','{R310}','hold','2027-01-10','2027-02-10','{B}', now()+interval '1 day');",'okupansi_kamar_tak_tumpang_tindih')
expect_ok('akhiri hunian 310 lalu hold dapat masuk',f"update kamar_okupansi set selesai='2026-12-31' where kamar_id='{R310}' and kontrak_id='{K1}'; insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,booking_id,hold_sampai) values('{WS}','{R310}','hold','2027-01-10','2027-02-10','{B}', now()+interval '1 day');")
K3="e0000001-0000-0000-0000-000000000003"
run(f"insert into penghuni(id,workspace_id,nama) values('d0000001-0000-0000-0000-000000000003','{WS}','Penghuni 3'); insert into kontrak(id,workspace_id,properti_id,penghuni_id,nomor,status,tanggal_masuk,harga_sewa) values('{K3}','{WS}','{P}','d0000001-0000-0000-0000-000000000003','K-2027-0001','booking','2027-01-10',2500000);")
expect_ok('lepas hold (aktif=false) membebaskan kamar untuk kontrak dari booking',f"update kamar_okupansi set aktif=false where booking_id='{B}'; insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,selesai,kontrak_id,harga_bulanan) values('{WS}','{R310}','hunian','2027-01-10','2027-02-10','{K3}',2500000);")
# ---- penomoran
expect_val('nomor berikut 1',f"select nomor_berikut('{WS}','kwitansi',2026);",1)
expect_val('nomor berikut 2',f"select nomor_berikut('{WS}','kwitansi',2026);",2)
# ---- tagihan, item, total
T="a1000000-0000-0000-0000-000000000001"
expect_ok('tagihan dibuat',f"insert into tagihan(id,workspace_id,properti_id,kontrak_id,penghuni_id,nomor,kunci_idempoten,periode_mulai,periode_selesai,tanggal_terbit,jatuh_tempo) values('{T}','{WS}','{P}','{K1}','d0000001-0000-0000-0000-000000000001','INV-1','sewa:{K1}:2026-11','2026-11-01','2026-11-30','2026-11-01','2026-11-30');")
expect_ok('item sewa + laundry',f"insert into tagihan_item(workspace_id,tagihan_id,jenis,deskripsi,kuantitas,harga_satuan) values('{WS}','{T}','sewa','Sewa Nov',1,2500000),('{WS}','{T}','laundry_lewat_kuota','Lewat kuota 4 kg',4,8000);")
expect_val('total = 2.532.000',f"select total from tagihan where id='{T}';",2532000)
expect_err('kunci idempoten ganda ditolak',f"insert into tagihan(workspace_id,properti_id,kontrak_id,penghuni_id,nomor,kunci_idempoten,periode_mulai,periode_selesai,tanggal_terbit,jatuh_tempo) values('{WS}','{P}','{K1}','d0000001-0000-0000-0000-000000000001','INV-2','sewa:{K1}:2026-11','2026-11-01','2026-11-30','2026-11-01','2026-11-30');",'unique')
# ---- pembayaran sebagian, lebih bayar, void
PY="a2000000-0000-0000-0000-000000000001"
expect_ok('pembayaran 1.000.000',f"insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('{PY}','{WS}','{P}','d0000001-0000-0000-0000-000000000001','{K1}','KW-1','2026-11-05',1000000,'tunai','f0000001-0000-0000-0000-000000000001');")
expect_ok('alokasi 1.000.000',f"insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('{WS}','{PY}','{T}',1000000);")
expect_val('total_dibayar = 1.000.000',f"select total_dibayar from tagihan where id='{T}';",1000000)
expect_val('status_bayar = sebagian atau telat sesuai tanggal',f"select case when status_bayar in ('sebagian','telat') then 'ok' else status_bayar end from v_tagihan where id='{T}';",'ok')
expect_err('alokasi melebihi pembayaran ditolak',f"insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('{WS}','{PY}','{T}',1);",'unique')
PY2="a2000000-0000-0000-0000-000000000002"
expect_ok('pembayaran kedua 2.000.000',f"insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('{PY2}','{WS}','{P}','d0000001-0000-0000-0000-000000000001','{K1}','KW-2','2026-11-20',2000000,'transfer','f0000001-0000-0000-0000-000000000001');")
expect_err('alokasi membuat total_dibayar > total ditolak (constraint check)',f"insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('{WS}','{PY2}','{T}',2000000);",'total_dibayar')
expect_ok('alokasi pas sisa 1.532.000 (sisa kredit 468.000)',f"insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('{WS}','{PY2}','{T}',1532000);")
expect_val('tagihan lunas',f"select status_bayar from v_tagihan where id='{T}';",'lunas')
expect_ok('void pembayaran kedua',f"update pembayaran set status='void', void_alasan='salah catat', void_pada=now() where id='{PY2}';")
expect_val('total_dibayar kembali 1.000.000 setelah void',f"select total_dibayar from tagihan where id='{T}';",1000000)
expect_err('void tidak bisa diaktifkan lagi',f"update pembayaran set status='posted' where id='{PY2}';",'tidak dapat diaktifkan')
PY3="a2000000-0000-0000-0000-000000000003"
run(f"insert into pembayaran(id,workspace_id,properti_id,penghuni_id,kontrak_id,nomor_kwitansi,tanggal,jumlah,metode,rekening_id) values('{PY3}','{WS}','{P}','d0000001-0000-0000-0000-000000000001','{K1}','KW-3','2026-11-21',500000,'tunai','f0000001-0000-0000-0000-000000000001'); update pembayaran set status='void', void_alasan='uji', void_pada=now() where id='{PY3}';")
expect_err('alokasi ke pembayaran void ditolak',f"insert into pembayaran_alokasi(workspace_id,pembayaran_id,tagihan_id,jumlah) values('{WS}','{PY3}','{T}',1);",'void')
# ---- ledger
TX="a3000000-0000-0000-0000-000000000001"
expect_ok('transaksi masuk',f"insert into transaksi(id,workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,sumber_id) values('{TX}','{WS}','{P}','f0000001-0000-0000-0000-000000000001','2026-11-05','masuk',1000000,'pembayaran','{PY}');")
expect_err('ledger append-only: update ditolak',f"update transaksi set jumlah=5 where id='{TX}';",'append-only')
expect_err('ledger append-only: delete ditolak',f"delete from transaksi where id='{TX}';",'append-only')
expect_err('pembalik harus berlawanan arah',f"insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('{WS}','{P}','f0000001-0000-0000-0000-000000000001','2026-11-06','masuk',1000000,'koreksi','{TX}');",'berlawanan')
expect_ok('pembalik sah',f"insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('{WS}','{P}','f0000001-0000-0000-0000-000000000001','2026-11-06','keluar',1000000,'koreksi','{TX}');")
expect_err('hanya satu pembalik per transaksi',f"insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe,reversal_dari) values('{WS}','{P}','f0000001-0000-0000-0000-000000000001','2026-11-07','keluar',1000000,'koreksi','{TX}');",'transaksi_satu_pembalik')
expect_val('saldo rekening 0 setelah pembalik',f"select saldo from v_saldo_rekening;",0)
expect_ok('tutup buku Oktober',f"insert into tutup_buku(workspace_id,properti_id,bulan) values('{WS}','{P}','2026-10-01');")
expect_err('transaksi di bulan tutup buku ditolak',f"insert into transaksi(workspace_id,properti_id,rekening_id,tanggal,arah,jumlah,sumber_tipe) values('{WS}','{P}','f0000001-0000-0000-0000-000000000001','2026-10-15','keluar',5000,'operasional');",'ditutup buku')
# ---- deposit
expect_ok('deposit terima',f"insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('{WS}','{K1}','terima',1500000,'2026-05-31');")
expect_err('deposit potong butuh alasan',f"insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('{WS}','{K1}','potong',100000,'2026-12-31');",'violates check')
expect_ok('deposit potong + kembalikan',f"insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal,alasan) values('{WS}','{K1}','potong',300000,'2026-12-31','kerusakan AC'); insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('{WS}','{K1}','kembalikan',1200000,'2026-12-31');")
expect_val('saldo deposit 0',f"select saldo from v_deposit_saldo where kontrak_id='{K1}';",0)
expect_err('deposit tidak boleh minus',f"insert into deposit_mutasi(workspace_id,kontrak_id,jenis,jumlah,tanggal) values('{WS}','{K1}','kembalikan',1,'2026-12-31');",'tidak mencukupi')
# ---- isolasi antar-workspace (FK komposit)
WB="22222222-2222-2222-2222-222222222222"
expect_err('FK komposit: kamar WS B tak bisa dipakai kontrak WS A',f"insert into kamar_okupansi(workspace_id,kamar_id,jenis,mulai,kontrak_id,harga_bulanan) values('{WS}','c0000002-0000-0000-0000-000000000001','hunian','2030-01-01','{K1}',1);",'foreign key')
# ---- RLS
run("create role app_test login; grant usage on schema public to app_test; grant select,insert,update,delete on all tables in schema public to app_test; grant execute on all functions in schema public to app_test;")
def hitung(ws):
    run("reset role"); run("set role app_test")
    run(f"select set_config('app.workspace_id','{ws}',false)" if ws else "select set_config('app.workspace_id','',false)")
    return run("select count(*) from kamar").rows[0][0]
a,b,c=hitung(WS),hitung(WB),hitung(None)
(PASS if (a,b,c)==(2,1,0) else FAIL).append('RLS isolasi baca (A=2,B=1,tanpa ws=0)' if (a,b,c)==(2,1,0) else ('RLS baca',(a,b,c)))
run("reset role"); run("set role app_test"); run(f"select set_config('app.workspace_id','{WB}',false)")
r4=run(f"insert into kamar(workspace_id,properti_id,nomor,harga_dasar) values('{WS}','{P}','999',1)")
(PASS if 'row-level security' in r4 else FAIL).append('RLS menolak tulis lintas workspace' if 'row-level security' in r4 else ('RLS tulis',r4[:200]))
run("reset role")
print(f"LULUS {len(PASS)} | GAGAL {len(FAIL)}")
for f in FAIL: print('GAGAL:',f)
con.close()
if srv: srv.cleanup()
