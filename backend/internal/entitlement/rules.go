package entitlement

import "time"

// apakahGratisPenuh menentukan apakah mode promo gratis masih berlaku pada waktu sekarang.
func apakahGratisPenuh(sekarang time.Time, snap SnapshotWorkspace) bool {
	if snap.PlanMode != ModeGratisPenuh {
		return false
	}
	if snap.GratisSampai != nil && sekarang.After(*snap.GratisSampai) {
		return false
	}
	return true
}

func memilikiOverrideAktif(sekarang time.Time, snap SnapshotWorkspace, fiturKunci string) bool {
	ov, ok := snap.Overrides[fiturKunci]
	if !ok {
		return false
	}
	if ov.Sampai != nil && sekarang.After(*ov.Sampai) {
		return false
	}
	return true
}

// EvaluasiFitur memutuskan secara murni apakah workspace berhak memakai fiturKunci.
func EvaluasiFitur(sekarang time.Time, snap SnapshotWorkspace, fiturKunci string) error {
	if apakahGratisPenuh(sekarang, snap) || memilikiOverrideAktif(sekarang, snap, fiturKunci) {
		return nil
	}
	if _, ok := snap.FiturPaket[fiturKunci]; ok {
		return nil
	}
	return &Error{
		Kode:  KodeFiturBerbayar,
		Pesan: "Fitur ini hanya tersedia pada paket berbayar",
		Detail: map[string]any{
			"fitur": fiturKunci,
			"paket": snap.PaketKunci,
		},
	}
}

// EvaluasiBatas memutuskan secara murni apakah jumlahSaatIni masih berada di bawah
// batas paket (mis. jumlahSaatIni adalah jumlah data saat ini sebelum menambah 1).
func EvaluasiBatas(sekarang time.Time, snap SnapshotWorkspace, fiturKunci, kunciBatas string, jumlahSaatIni int64) error {
	if err := EvaluasiFitur(sekarang, snap, fiturKunci); err != nil {
		return err
	}
	if apakahGratisPenuh(sekarang, snap) || memilikiOverrideAktif(sekarang, snap, fiturKunci) {
		return nil
	}
	fitur := snap.FiturPaket[fiturKunci]
	maks, adaBatas := fitur.Batas[kunciBatas]
	if !adaBatas || maks < 0 {
		return nil
	}
	if jumlahSaatIni >= maks {
		return &Error{
			Kode:  KodeBatasPaket,
			Pesan: "Batas paket telah tercapai",
			Detail: map[string]any{
				"fitur":    fiturKunci,
				"batas":    kunciBatas,
				"maksimal": maks,
				"saat_ini": jumlahSaatIni,
				"paket":    snap.PaketKunci,
			},
		}
	}
	return nil
}
