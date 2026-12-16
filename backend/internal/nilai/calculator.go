package nilai

import (
	"errors"
	"strings"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

const (
	JenisPenilaianSemester  = "semester"
	JenisPenilaianKelulusan = "kelulusan"
)

func normalizeJenisPenilaian(jenis string) string {
	jenis = strings.ToLower(strings.TrimSpace(jenis))
	if jenis == "" {
		return JenisPenilaianSemester
	}
	return jenis
}

func validateJenisPenilaian(jenis string) error {
	switch normalizeJenisPenilaian(jenis) {
	case JenisPenilaianSemester, JenisPenilaianKelulusan:
		return nil
	default:
		return errors.New("jenis penilaian tidak valid")
	}
}

func validateSkorNilai(n models.Nilai) error {
	scores := []int{n.Skor1, n.Skor2, n.Skor3, n.Skor4, n.Skor5}
	for _, score := range scores {
		if score < 0 || score > 5 {
			return errors.New("skor nilai harus berada pada rentang 0 sampai 5")
		}
	}
	return nil
}

func calculateNilaiTahfiz(n *models.Nilai, kriteria []models.KriteriaPenilaianItem) error {
	n.JenisPenilaian = normalizeJenisPenilaian(n.JenisPenilaian)
	if err := validateJenisPenilaian(n.JenisPenilaian); err != nil {
		return err
	}
	if err := validateSkorNilai(*n); err != nil {
		return err
	}

	n.NilaiAkhir = (n.Skor1 + n.Skor2 + n.Skor3 + n.Skor4 + n.Skor5) * 4
	n.Predikat = models.GetPredikatNilai(n.NilaiAkhir, kriteria)
	return nil
}

func validateSkorTahfizDetail(d models.NilaiTahfizDetail) error {
	scores := []*int{
		d.SkorHafalan,
		d.SkorKelancaran,
		d.SkorMad,
		d.SkorTajwid,
		d.SkorMakharijulHuruf,
	}
	for _, score := range scores {
		if score != nil {
			if *score < 0 || *score > 5 {
				return errors.New("skor tahfiz harus berada pada rentang 0 sampai 5")
			}
		}
	}
	return nil
}

func isTahfizDetailEmpty(d models.NilaiTahfizDetail) bool {
	return d.SkorHafalan == nil &&
		d.SkorKelancaran == nil &&
		d.SkorMad == nil &&
		d.SkorTajwid == nil &&
		d.SkorMakharijulHuruf == nil
}

func isTahfizDetailComplete(d models.NilaiTahfizDetail) bool {
	return d.SkorHafalan != nil &&
		d.SkorKelancaran != nil &&
		d.SkorMad != nil &&
		d.SkorTajwid != nil &&
		d.SkorMakharijulHuruf != nil
}

func calculateTahfizDetail(d *models.NilaiTahfizDetail) error {
	d.NamaMateri = strings.TrimSpace(d.NamaMateri)
	if d.NamaMateri == "" {
		return errors.New("nama materi wajib diisi")
	}
	if err := validateSkorTahfizDetail(*d); err != nil {
		return err
	}

	d.TotalPoin = 0
	if d.SkorHafalan != nil {
		d.TotalPoin += *d.SkorHafalan
	}
	if d.SkorKelancaran != nil {
		d.TotalPoin += *d.SkorKelancaran
	}
	if d.SkorMad != nil {
		d.TotalPoin += *d.SkorMad
	}
	if d.SkorTajwid != nil {
		d.TotalPoin += *d.SkorTajwid
	}
	if d.SkorMakharijulHuruf != nil {
		d.TotalPoin += *d.SkorMakharijulHuruf
	}

	if isTahfizDetailComplete(*d) {
		d.StatusSetor = "selesai"
	} else if isTahfizDetailEmpty(*d) {
		d.StatusSetor = "kosong"
	} else {
		d.StatusSetor = "draft"
	}
	return nil
}

func calculateNilaiTahfizHeader(header *models.NilaiTahfiz, details []models.NilaiTahfizDetail, kriteria []models.KriteriaPenilaianItem) {
	inputs := make([]detailHeaderInput, 0, len(details))
	for _, d := range details {
		inputs = append(inputs, detailTahfizToHeaderInput(d))
	}
	jml, tot, maks, akhir, pred := calculateUnifiedHeaderFromDetails(inputs, header.PembaginYangDigunakan, false, len(details), kriteria)
	header.JumlahMateri = jml
	header.TotalPoin = tot
	header.TotalMaksPoin = maks
	header.NilaiAkhir = akhir
	header.Predikat = pred
}

func validateSkorTasmiDetail(d models.NilaiTasmiDetail) error {
	scores := []*int{
		d.SkorHafalan,
		d.SkorKelancaran,
		d.SkorMad,
		d.SkorTajwid,
		d.SkorMakharijulHuruf,
	}
	for _, score := range scores {
		if score != nil {
			if *score < 0 || *score > 5 {
				return errors.New("skor tasmi harus berada pada rentang 0 sampai 5")
			}
		}
	}
	return nil
}

func isTasmiDetailEmpty(d models.NilaiTasmiDetail) bool {
	return d.SkorHafalan == nil &&
		d.SkorKelancaran == nil &&
		d.SkorMad == nil &&
		d.SkorTajwid == nil &&
		d.SkorMakharijulHuruf == nil
}

func isTasmiDetailComplete(d models.NilaiTasmiDetail) bool {
	return d.SkorHafalan != nil &&
		d.SkorKelancaran != nil &&
		d.SkorMad != nil &&
		d.SkorTajwid != nil &&
		d.SkorMakharijulHuruf != nil
}

func calculateTasmiDetail(d *models.NilaiTasmiDetail) error {
	d.NamaMateri = strings.TrimSpace(d.NamaMateri)
	if d.NamaMateri == "" {
		return errors.New("nama materi wajib diisi")
	}
	if err := validateSkorTasmiDetail(*d); err != nil {
		return err
	}

	d.TotalPoin = 0
	if d.SkorHafalan != nil {
		d.TotalPoin += *d.SkorHafalan
	}
	if d.SkorKelancaran != nil {
		d.TotalPoin += *d.SkorKelancaran
	}
	if d.SkorMad != nil {
		d.TotalPoin += *d.SkorMad
	}
	if d.SkorTajwid != nil {
		d.TotalPoin += *d.SkorTajwid
	}
	if d.SkorMakharijulHuruf != nil {
		d.TotalPoin += *d.SkorMakharijulHuruf
	}

	if isTasmiDetailComplete(*d) {
		d.StatusSetor = "selesai"
	} else if isTasmiDetailEmpty(*d) {
		d.StatusSetor = "kosong"
	} else {
		d.StatusSetor = "draft"
	}
	return nil
}

func calculateNilaiTasmiHeader(header *models.NilaiTasmi, details []models.NilaiTasmiDetail, kriteria []models.KriteriaPenilaianItem) {
	inputs := make([]detailHeaderInput, 0, len(details))
	for _, d := range details {
		inputs = append(inputs, detailTasmiToHeaderInput(d))
	}
	jml, tot, maks, akhir, pred := calculateUnifiedHeaderFromDetails(inputs, header.PembaginYangDigunakan, true, len(details), kriteria)
	header.JumlahMateri = jml
	header.TotalPoin = tot
	header.TotalMaksPoin = maks
	header.NilaiAkhir = akhir
	header.Predikat = pred
}

func GetKriteriaPenilaian(sekolahID int, jenisPenilaian string, periodIDs ...int) []models.KriteriaPenilaianItem {
	return GetKriteriaPenilaianFromDB(database.DB, sekolahID, jenisPenilaian, periodIDs...)
}
