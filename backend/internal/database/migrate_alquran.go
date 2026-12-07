package database

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"strings"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/models"
)

const unifiedAlquranConfigSeedKey = "unified_alquran_config_v1"

type defaultIndikatorTemplate struct {
	Kode     string
	Nama     string
	SkorMin  int
	SkorMaks int
	Urutan   int
}

func defaultIndikatorTemplates(useV1Scale bool) []defaultIndikatorTemplate {
	if useV1Scale {
		return []defaultIndikatorTemplate{
			{Kode: "hafalan", Nama: "Hafalan", SkorMin: 0, SkorMaks: 5, Urutan: 1},
			{Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 5, Urutan: 2},
			{Kode: "mad", Nama: "Mad", SkorMin: 0, SkorMaks: 5, Urutan: 3},
			{Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 5, Urutan: 4},
			{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", SkorMin: 0, SkorMaks: 5, Urutan: 5},
		}
	}
	return []defaultIndikatorTemplate{
		{Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 100, Urutan: 1},
		{Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 100, Urutan: 2},
		{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", SkorMin: 0, SkorMaks: 100, Urutan: 3},
	}
}

// ResolveDefaultUseV1ScaleForSekolah menentukan skala default (5 indikator 0-5 vs 3 indikator 0-100)
// saat sekolah belum memiliki baris indikator sama sekali.
func ResolveDefaultUseV1ScaleForSekolah(db *gorm.DB, sekolahID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	var school models.Sekolah
	if err := db.Select("id, jenjang, fitur").First(&school, sekolahID).Error; err != nil {
		return false
	}
	mode := detectSchoolLegacyMode(db, school)
	if mode.wasV2 {
		return false
	}
	jenjangUpper := strings.ToUpper(school.Jenjang)
	if strings.Contains(jenjangUpper, "SD") || strings.Contains(jenjangUpper, "MI") {
		return true
	}
	if strings.Contains(jenjangUpper, "SMP") || strings.Contains(jenjangUpper, "MTS") ||
		strings.Contains(jenjangUpper, "SMA") || strings.Contains(jenjangUpper, "MA") ||
		strings.Contains(jenjangUpper, "SMK") {
		return false
	}
	return mode.wasV1
}

// EnsureDefaultIndikatorTahfiz membuat indikator bawaan sekolah pada tahun ajaran tertentu jika belum memiliki indikator.
func EnsureDefaultIndikatorTahfiz(db *gorm.DB, sekolahID, taID int, useV1Scale bool) ([]models.IndikatorTahfiz, error) {
	if db == nil || sekolahID <= 0 {
		return nil, nil
	}
	var existing []models.IndikatorTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Order("urutan ASC, id ASC").Find(&existing).Error; err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return existing, nil
	}

	templates := defaultIndikatorTemplates(useV1Scale)
	created := make([]models.IndikatorTahfiz, 0, len(templates))
	for _, tpl := range templates {
		item := models.IndikatorTahfiz{
			SekolahID:     sekolahID,
			TahunAjaranID: taID,
			Kode:          tpl.Kode,
			Nama:          tpl.Nama,
			SkorMin:       tpl.SkorMin,
			SkorMaks:      tpl.SkorMaks,
			Urutan:        tpl.Urutan,
			Aktif:         true,
		}
		if err := db.Create(&item).Error; err != nil {
			return nil, err
		}
		created = append(created, item)
	}
	return created, nil
}

type schoolLegacyMode struct {
	wasV1 bool
	wasV2 bool
}

func detectSchoolLegacyMode(db *gorm.DB, sekolah models.Sekolah) schoolLegacyMode {
	mode := schoolLegacyMode{}
	var fiturList []string
	if strings.TrimSpace(sekolah.Fitur) != "" {
		_ = json.Unmarshal([]byte(sekolah.Fitur), &fiturList)
	}
	for _, f := range fiturList {
		switch f {
		case "input_tahfiz_v2", "input_tasmi_v2", "input_tahsin_v2":
			mode.wasV2 = true
		case "input_tahfiz", "input_tasmi", "input_tahsin":
			mode.wasV1 = true
		}
	}

	hasV2Rows := func(table string) bool {
		if !db.Migrator().HasTable(table) {
			return false
		}
		var cnt int64
		db.Table(table).Where("sekolah_id = ?", sekolah.ID).Count(&cnt)
		return cnt > 0
	}
	if hasV2Rows("nilai_tahfiz_v2") || hasV2Rows("nilai_tasmi_v2") || hasV2Rows("nilai_tahsin_v2") {
		mode.wasV2 = true
	}
	if hasV2Rows("nilai_tahfizs") || hasV2Rows("nilai_tasmis") || hasV2Rows("nilai_tahsins") {
		var scoredV1 int64
		if db.Migrator().HasTable("nilai_tahfizs") {
			db.Table("nilai_tahfizs").Where("sekolah_id = ? AND (jumlah_materi > 0 OR nilai_akhir > 0)", sekolah.ID).Count(&scoredV1)
		}
		var tasmiV1 int64
		if db.Migrator().HasTable("nilai_tasmis") {
			db.Table("nilai_tasmis").Where("sekolah_id = ?", sekolah.ID).Count(&tasmiV1)
		}
		var tahsinV1 int64
		if db.Migrator().HasTable("nilai_tahsins") {
			db.Table("nilai_tahsins").Where("sekolah_id = ? AND skor_maks = 0", sekolah.ID).Count(&tahsinV1)
		}
		if scoredV1 > 0 || tasmiV1 > 0 || tahsinV1 > 0 {
			mode.wasV1 = true
		}
	}
	return mode
}

func indicatorMapByKode(db *gorm.DB, sekolahID, taID int) map[string]*int {
	var list []models.IndikatorTahfiz
	_ = db.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Find(&list).Error
	res := make(map[string]*int, len(list))
	for i := range list {
		idCopy := list[i].ID
		res[list[i].Kode] = &idCopy
	}
	return res
}

type legacySkorSpec struct {
	Kode   string
	Nama   string
	Urutan int
	Value  *int
}

func buildLegacyV1Specs(hafalan, kelancaran, mad, tajwid, makharij *int) []legacySkorSpec {
	return []legacySkorSpec{
		{Kode: "hafalan", Nama: "Hafalan", Urutan: 1, Value: hafalan},
		{Kode: "kelancaran", Nama: "Kelancaran", Urutan: 2, Value: kelancaran},
		{Kode: "mad", Nama: "Mad", Urutan: 3, Value: mad},
		{Kode: "tajwid", Nama: "Tajwid", Urutan: 4, Value: tajwid},
		{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", Urutan: 5, Value: makharij},
	}
}

func buildLegacyV2Specs(kelancaran, tajwid, makharij *int) []legacySkorSpec {
	return []legacySkorSpec{
		{Kode: "kelancaran", Nama: "Kelancaran", Urutan: 1, Value: kelancaran},
		{Kode: "tajwid", Nama: "Tajwid", Urutan: 2, Value: tajwid},
		{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", Urutan: 3, Value: makharij},
	}
}

func calcPersen(totalPoin, totalMaks int, status string) float64 {
	if status != "selesai" || totalMaks <= 0 {
		return 0
	}
	return math.Round((float64(totalPoin)*100.0/float64(totalMaks))*100) / 100
}

func normalizeFiturSlice(list []string) ([]string, bool) {
	changed := false
	seen := make(map[string]bool, len(list))
	out := make([]string, 0, len(list))
	for _, f := range list {
		mapped := f
		switch f {
		case "input_tahfiz_v2":
			mapped = "input_tahfiz"
			changed = true
		case "input_tasmi_v2":
			mapped = "input_tasmi"
			changed = true
		case "input_tahsin_v2":
			mapped = "input_tahsin"
			changed = true
		}
		if !seen[mapped] {
			seen[mapped] = true
			out = append(out, mapped)
		} else if mapped != f {
			changed = true
		}
	}
	return out, changed
}

// MigrateUnifiedAlquranData menyatukan data V1 & V2 Al-Qur'an (Tahfiz, Tasmi', Tahsin)
// ke skema dinamis tunggal tanpa kehilangan atau mengubah nilai siswa yang sudah ada.
func MigrateUnifiedAlquranData(db *gorm.DB) error {
	if db == nil {
		return nil
	}

	var schools []models.Sekolah
	if err := db.Order("id ASC").Find(&schools).Error; err != nil {
		return err
	}

	modes := make(map[int]schoolLegacyMode, len(schools))
	for _, s := range schools {
		modes[s.ID] = detectSchoolLegacyMode(db, s)
	}

	var seedMarker models.SystemConfig
	configAlreadySeeded := db.Where(models.SystemConfig{Key: unifiedAlquranConfigSeedKey}).First(&seedMarker).Error == nil

	err := db.Transaction(func(tx *gorm.DB) error {
		// 1. Seed default IndikatorTahfiz & konfigurasi sekolah (Sambung Ayat + Skala Tahsin)
		for _, s := range schools {
			mode := modes[s.ID]
			useV1Scale := mode.wasV1 && !mode.wasV2

			defaultTA := ResolveDefaultTahunAjaranID(tx)
			if !SchoolHasAlquranConfigInOtherYears(tx, s.ID, defaultTA) {
				if _, err := EnsureDefaultIndikatorTahfiz(tx, s.ID, defaultTA, useV1Scale); err != nil {
					return err
				}
			}

			if !configAlreadySeeded {
				aktifSambung := !useV1Scale
				tahsinMin := 1
				tahsinMaks := 100
				if useV1Scale {
					tahsinMaks = 5
				}

				var konfigs []models.KonfigurasiNilaiTahfiz
				if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ?", s.ID, defaultTA).Find(&konfigs).Error; err == nil && len(konfigs) > 0 {
					if err := tx.Model(&models.KonfigurasiNilaiTahfiz{}).
						Where("sekolah_id = ? AND tahun_ajaran_id = ?", s.ID, defaultTA).
						Updates(map[string]interface{}{
							"aktif_sambung_ayat": aktifSambung,
							"tahsin_skor_min":    tahsinMin,
							"tahsin_skor_maks":   tahsinMaks,
						}).Error; err != nil {
						return err
					}
				}
			}
		}

		if !configAlreadySeeded {
			marker := models.SystemConfig{
				Key:   unifiedAlquranConfigSeedKey,
				Value: "true",
			}
			if err := tx.Where(models.SystemConfig{Key: unifiedAlquranConfigSeedKey}).FirstOrCreate(&marker).Error; err != nil {
				return err
			}
		}

		// Cache map kode -> indikator_id per sekolah
		schoolIndMap := make(map[int]map[string]*int, len(schools))
		for _, s := range schools {
			schoolIndMap[s.ID] = indicatorMapByKode(tx, s.ID, ResolveDefaultTahunAjaranID(tx))
		}

		// 2. Backfill detail_skors untuk NilaiTahfiz V1 existing
		if err := backfillLegacyTahfizDetails(tx, schoolIndMap); err != nil {
			return err
		}

		// 3. Migrasi NilaiTahfizV2 -> NilaiTahfiz (+ Sambung Ayat)
		if tx.Migrator().HasTable("nilai_tahfiz_v2") {
			if err := migrateTahfizV2Tables(tx, schoolIndMap); err != nil {
				return err
			}
		}

		// 4. Backfill detail_skors untuk NilaiTasmi V1 existing
		if err := backfillLegacyTasmiDetails(tx, schoolIndMap); err != nil {
			return err
		}

		// 5. Migrasi NilaiTasmiV2 -> NilaiTasmi
		if tx.Migrator().HasTable("nilai_tasmi_v2") {
			if err := migrateTasmiV2Tables(tx, schoolIndMap); err != nil {
				return err
			}
		}

		// 6. Backfill & Migrasi NilaiTahsinV2 -> NilaiTahsin
		if err := migrateTahsinTables(tx); err != nil {
			return err
		}

		// 7. Normalisasi fitur V2 -> tunggal di sekolahs, gurus, dan catatan_rapors
		if err := normalizeLegacyFeatureFlags(tx, schools); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		slog.Error("Gagal migrasi data Paket Al-Qur'an terpadu", "error", err)
		return err
	}
	return nil
}

func backfillLegacyTahfizDetails(tx *gorm.DB, schoolIndMap map[int]map[string]*int) error {
	var headers []models.NilaiTahfiz
	if err := tx.Preload("Details.Skors").Find(&headers).Error; err != nil {
		return err
	}
	for _, h := range headers {
		indMap := schoolIndMap[h.SekolahID]
		headerTotalMaks := 0
		for _, d := range h.Details {
			rowMaks := d.TotalMaksPoin
			if len(d.Skors) == 0 {
				rowMaks = 25
				specs := buildLegacyV1Specs(d.SkorHafalan, d.SkorKelancaran, d.SkorMad, d.SkorTajwid, d.SkorMakharijulHuruf)
				for _, sp := range specs {
					skorRow := models.NilaiTahfizDetailSkor{
						NilaiTahfizDetailID: d.ID,
						IndikatorID:         indMap[sp.Kode],
						KodeIndikator:       sp.Kode,
						NamaIndikator:       sp.Nama,
						SkorMin:             0,
						SkorMaks:            5,
						Urutan:              sp.Urutan,
						Skor:                sp.Value,
					}
					if err := tx.Create(&skorRow).Error; err != nil {
						return err
					}
				}
				persen := calcPersen(d.TotalPoin, rowMaks, d.StatusSetor)
				if err := tx.Model(&models.NilaiTahfizDetail{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
					"total_maks_poin": rowMaks,
					"nilai_persen":    persen,
				}).Error; err != nil {
					return err
				}
			} else if d.TotalMaksPoin == 0 {
				for _, sk := range d.Skors {
					rowMaks += sk.SkorMaks
				}
				persen := calcPersen(d.TotalPoin, rowMaks, d.StatusSetor)
				if err := tx.Model(&models.NilaiTahfizDetail{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
					"total_maks_poin": rowMaks,
					"nilai_persen":    persen,
				}).Error; err != nil {
					return err
				}
			}
			if d.StatusSetor == "selesai" {
				headerTotalMaks += rowMaks
			}
		}
		if headerTotalMaks > 0 && h.TotalMaksPoin == 0 {
			if err := tx.Model(&models.NilaiTahfiz{}).Where("id = ?", h.ID).Update("total_maks_poin", headerTotalMaks).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func migrateTahfizV2Tables(tx *gorm.DB, schoolIndMap map[int]map[string]*int) error {
	var v2Headers []models.NilaiTahfizV2
	if err := tx.Preload("Details").Preload("SambungAyat").Find(&v2Headers).Error; err != nil {
		return err
	}
	for _, v2 := range v2Headers {
		var target models.NilaiTahfiz
		err := tx.Where(
			"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
			v2.SiswaID, v2.SekolahID, v2.TahunAjaranID, v2.SemesterID, v2.JenisPenilaian, v2.MataPelajaran,
		).First(&target).Error

		totalMaksHeader := v2.JumlahMateri * 300
		if errors.Is(err, gorm.ErrRecordNotFound) {
			target = models.NilaiTahfiz{
				SiswaID:               v2.SiswaID,
				SekolahID:             v2.SekolahID,
				TahunAjaranID:         v2.TahunAjaranID,
				SemesterID:            v2.SemesterID,
				JenisPenilaian:        v2.JenisPenilaian,
				MataPelajaran:         v2.MataPelajaran,
				JuzYangDiujikan:       v2.JuzYangDiujikan,
				JumlahMateri:          v2.JumlahMateri,
				TotalPoin:             v2.TotalPoin,
				TotalMaksPoin:         totalMaksHeader,
				NilaiAkhir:            v2.NilaiAkhir,
				Predikat:              v2.Predikat,
				Catatan:               v2.Catatan,
				PembaginYangDigunakan: v2.PembaginYangDigunakan,
				CreatedAt:             v2.CreatedAt,
				UpdatedAt:             v2.UpdatedAt,
			}
			if err := tx.Create(&target).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if target.JumlahMateri == 0 && (v2.JumlahMateri > 0 || len(v2.Details) > 0 || len(v2.SambungAyat) > 0) {
			if err := tx.Model(&target).Updates(map[string]interface{}{
				"juz_yang_diujikan":       v2.JuzYangDiujikan,
				"jumlah_materi":           v2.JumlahMateri,
				"total_poin":              v2.TotalPoin,
				"total_maks_poin":         totalMaksHeader,
				"nilai_akhir":             v2.NilaiAkhir,
				"predikat":                v2.Predikat,
				"catatan":                 fallbackNonEmpty(target.Catatan, v2.Catatan),
				"pembagin_yang_digunakan": v2.PembaginYangDigunakan,
			}).Error; err != nil {
				return err
			}
		}

		indMap := schoolIndMap[v2.SekolahID]
		for _, d2 := range v2.Details {
			var existingDetail models.NilaiTahfizDetail
			dErr := tx.Preload("Skors").Where("nilai_tahfiz_id = ? AND nama_materi = ?", target.ID, d2.NamaMateri).First(&existingDetail).Error
			rowMaks := 300
			persen := calcPersen(d2.TotalPoin, rowMaks, d2.StatusSetor)
			if errors.Is(dErr, gorm.ErrRecordNotFound) {
				existingDetail = models.NilaiTahfizDetail{
					NilaiTahfizID:       target.ID,
					NamaMateri:          d2.NamaMateri,
					Juz:                 d2.Juz,
					Urutan:              d2.Urutan,
					SkorKelancaran:      d2.SkorKelancaran,
					SkorTajwid:          d2.SkorTajwid,
					SkorMakharijulHuruf: d2.SkorMakharijulHuruf,
					TotalPoin:           d2.TotalPoin,
					TotalMaksPoin:       rowMaks,
					NilaiPersen:         persen,
					StatusSetor:         d2.StatusSetor,
					CreatedAt:           d2.CreatedAt,
					UpdatedAt:           d2.UpdatedAt,
				}
				if err := tx.Create(&existingDetail).Error; err != nil {
					return err
				}
			} else if dErr != nil {
				return dErr
			}

			if len(existingDetail.Skors) == 0 {
				specs := buildLegacyV2Specs(d2.SkorKelancaran, d2.SkorTajwid, d2.SkorMakharijulHuruf)
				for _, sp := range specs {
					skorRow := models.NilaiTahfizDetailSkor{
						NilaiTahfizDetailID: existingDetail.ID,
						IndikatorID:         indMap[sp.Kode],
						KodeIndikator:       sp.Kode,
						NamaIndikator:       sp.Nama,
						SkorMin:             0,
						SkorMaks:            100,
						Urutan:              sp.Urutan,
						Skor:                sp.Value,
					}
					if err := tx.Create(&skorRow).Error; err != nil {
						return err
					}
				}
			}
		}

		for _, sa := range v2.SambungAyat {
			var existingSA models.NilaiTahfizSambungAyat
			saErr := tx.Where("nilai_tahfiz_id = ? AND juz = ?", target.ID, sa.Juz).First(&existingSA).Error
			if errors.Is(saErr, gorm.ErrRecordNotFound) {
				row := models.NilaiTahfizSambungAyat{
					NilaiTahfizID: target.ID,
					Juz:           sa.Juz,
					Nilai:         sa.Nilai,
					Predikat:      sa.Predikat,
					Keterangan:    sa.Keterangan,
					CreatedAt:     sa.CreatedAt,
					UpdatedAt:     sa.UpdatedAt,
				}
				if err := tx.Create(&row).Error; err != nil {
					return err
				}
			} else if saErr != nil {
				return saErr
			}
		}
	}
	return nil
}

func backfillLegacyTasmiDetails(tx *gorm.DB, schoolIndMap map[int]map[string]*int) error {
	var headers []models.NilaiTasmi
	if err := tx.Preload("Details.Skors").Find(&headers).Error; err != nil {
		return err
	}
	for _, h := range headers {
		indMap := schoolIndMap[h.SekolahID]
		headerTotalMaks := 0
		for _, d := range h.Details {
			rowMaks := d.TotalMaksPoin
			if len(d.Skors) == 0 {
				rowMaks = 25
				specs := buildLegacyV1Specs(d.SkorHafalan, d.SkorKelancaran, d.SkorMad, d.SkorTajwid, d.SkorMakharijulHuruf)
				for _, sp := range specs {
					skorRow := models.NilaiTasmiDetailSkor{
						NilaiTasmiDetailID: d.ID,
						IndikatorID:        indMap[sp.Kode],
						KodeIndikator:      sp.Kode,
						NamaIndikator:      sp.Nama,
						SkorMin:            0,
						SkorMaks:           5,
						Urutan:             sp.Urutan,
						Skor:               sp.Value,
					}
					if err := tx.Create(&skorRow).Error; err != nil {
						return err
					}
				}
				persen := calcPersen(d.TotalPoin, rowMaks, d.StatusSetor)
				if err := tx.Model(&models.NilaiTasmiDetail{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
					"total_maks_poin": rowMaks,
					"nilai_persen":    persen,
				}).Error; err != nil {
					return err
				}
			} else if d.TotalMaksPoin == 0 {
				for _, sk := range d.Skors {
					rowMaks += sk.SkorMaks
				}
				persen := calcPersen(d.TotalPoin, rowMaks, d.StatusSetor)
				if err := tx.Model(&models.NilaiTasmiDetail{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
					"total_maks_poin": rowMaks,
					"nilai_persen":    persen,
				}).Error; err != nil {
					return err
				}
			}
			if d.StatusSetor == "selesai" {
				headerTotalMaks += rowMaks
			}
		}
		if headerTotalMaks > 0 && h.TotalMaksPoin == 0 {
			if err := tx.Model(&models.NilaiTasmi{}).Where("id = ?", h.ID).Update("total_maks_poin", headerTotalMaks).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func migrateTasmiV2Tables(tx *gorm.DB, schoolIndMap map[int]map[string]*int) error {
	var v2Headers []models.NilaiTasmiV2
	if err := tx.Preload("Details").Find(&v2Headers).Error; err != nil {
		return err
	}
	for _, v2 := range v2Headers {
		var target models.NilaiTasmi
		err := tx.Where(
			"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ? AND tahap = ?",
			v2.SiswaID, v2.SekolahID, v2.TahunAjaranID, v2.SemesterID, v2.JenisPenilaian, v2.MataPelajaran, v2.Tahap,
		).First(&target).Error

		totalMaksHeader := v2.JumlahMateri * 300
		if errors.Is(err, gorm.ErrRecordNotFound) {
			target = models.NilaiTasmi{
				SiswaID:               v2.SiswaID,
				SekolahID:             v2.SekolahID,
				TahunAjaranID:         v2.TahunAjaranID,
				SemesterID:            v2.SemesterID,
				JenisPenilaian:        v2.JenisPenilaian,
				MataPelajaran:         v2.MataPelajaran,
				Tahap:                 v2.Tahap,
				JuzYangDiujikan:       v2.JuzYangDiujikan,
				JumlahMateri:          v2.JumlahMateri,
				TotalPoin:             v2.TotalPoin,
				TotalMaksPoin:         totalMaksHeader,
				NilaiAkhir:            v2.NilaiAkhir,
				Predikat:              v2.Predikat,
				Catatan:               v2.Catatan,
				PembaginYangDigunakan: v2.PembaginYangDigunakan,
				CreatedAt:             v2.CreatedAt,
				UpdatedAt:             v2.UpdatedAt,
			}
			if err := tx.Create(&target).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if target.JumlahMateri == 0 && (v2.JumlahMateri > 0 || len(v2.Details) > 0) {
			if err := tx.Model(&target).Updates(map[string]interface{}{
				"juz_yang_diujikan":       v2.JuzYangDiujikan,
				"jumlah_materi":           v2.JumlahMateri,
				"total_poin":              v2.TotalPoin,
				"total_maks_poin":         totalMaksHeader,
				"nilai_akhir":             v2.NilaiAkhir,
				"predikat":                v2.Predikat,
				"catatan":                 fallbackNonEmpty(target.Catatan, v2.Catatan),
				"pembagin_yang_digunakan": v2.PembaginYangDigunakan,
			}).Error; err != nil {
				return err
			}
		}

		indMap := schoolIndMap[v2.SekolahID]
		for _, d2 := range v2.Details {
			var existingDetail models.NilaiTasmiDetail
			dErr := tx.Preload("Skors").Where("nilai_tasmi_id = ? AND nama_materi = ?", target.ID, d2.NamaMateri).First(&existingDetail).Error
			rowMaks := 300
			persen := calcPersen(d2.TotalPoin, rowMaks, d2.StatusSetor)
			if errors.Is(dErr, gorm.ErrRecordNotFound) {
				existingDetail = models.NilaiTasmiDetail{
					NilaiTasmiID:        target.ID,
					NamaMateri:          d2.NamaMateri,
					Juz:                 d2.Juz,
					Urutan:              d2.Urutan,
					SkorKelancaran:      d2.SkorKelancaran,
					SkorTajwid:          d2.SkorTajwid,
					SkorMakharijulHuruf: d2.SkorMakharijulHuruf,
					TotalPoin:           d2.TotalPoin,
					TotalMaksPoin:       rowMaks,
					NilaiPersen:         persen,
					StatusSetor:         d2.StatusSetor,
					CreatedAt:           d2.CreatedAt,
					UpdatedAt:           d2.UpdatedAt,
				}
				if err := tx.Create(&existingDetail).Error; err != nil {
					return err
				}
			} else if dErr != nil {
				return dErr
			}

			if len(existingDetail.Skors) == 0 {
				specs := buildLegacyV2Specs(d2.SkorKelancaran, d2.SkorTajwid, d2.SkorMakharijulHuruf)
				for _, sp := range specs {
					skorRow := models.NilaiTasmiDetailSkor{
						NilaiTasmiDetailID: existingDetail.ID,
						IndikatorID:        indMap[sp.Kode],
						KodeIndikator:      sp.Kode,
						NamaIndikator:      sp.Nama,
						SkorMin:            0,
						SkorMaks:           100,
						Urutan:             sp.Urutan,
						Skor:               sp.Value,
					}
					if err := tx.Create(&skorRow).Error; err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func migrateTahsinTables(tx *gorm.DB) error {
	// Backfill legacy V1 NilaiTahsin rows (skor_maks = 0 -> 1..5)
	if err := tx.Model(&models.NilaiTahsin{}).
		Where("skor_maks = 0").
		Updates(map[string]interface{}{
			"skor_min":  1,
			"skor_maks": 5,
		}).Error; err != nil {
		return err
	}
	if err := tx.Model(&models.NilaiTahsinDetail{}).
		Where("skor_maks = 0").
		Updates(map[string]interface{}{
			"skor_min":  1,
			"skor_maks": 5,
		}).Error; err != nil {
		return err
	}

	if !tx.Migrator().HasTable("nilai_tahsin_v2") {
		return nil
	}

	var v2Headers []models.NilaiTahsinV2
	if err := tx.Preload("Details").Find(&v2Headers).Error; err != nil {
		return err
	}
	for _, v2 := range v2Headers {
		var target models.NilaiTahsin
		err := tx.Where(
			"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
			v2.SiswaID, v2.SekolahID, v2.TahunAjaranID, v2.SemesterID, v2.JenisPenilaian, v2.MataPelajaran,
		).First(&target).Error

		totalMaksHeader := v2.JumlahIndikator * 100
		if errors.Is(err, gorm.ErrRecordNotFound) {
			target = models.NilaiTahsin{
				SiswaID:         v2.SiswaID,
				SekolahID:       v2.SekolahID,
				TahunAjaranID:   v2.TahunAjaranID,
				SemesterID:      v2.SemesterID,
				JenisPenilaian:  v2.JenisPenilaian,
				MataPelajaran:   v2.MataPelajaran,
				Jilid:           v2.Jilid,
				SkorMin:         1,
				SkorMaks:        100,
				JumlahIndikator: v2.JumlahIndikator,
				TotalPoin:       v2.TotalPoin,
				TotalMaksPoin:   totalMaksHeader,
				NilaiAkhir:      v2.NilaiAkhir,
				Predikat:        v2.Predikat,
				Catatan:         v2.Catatan,
				CreatedAt:       v2.CreatedAt,
				UpdatedAt:       v2.UpdatedAt,
			}
			if err := tx.Create(&target).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if target.JumlahIndikator == 0 && (v2.JumlahIndikator > 0 || len(v2.Details) > 0) {
			if err := tx.Model(&target).Updates(map[string]interface{}{
				"jilid":            v2.Jilid,
				"skor_min":         1,
				"skor_maks":        100,
				"jumlah_indikator": v2.JumlahIndikator,
				"total_poin":       v2.TotalPoin,
				"total_maks_poin":  totalMaksHeader,
				"nilai_akhir":      v2.NilaiAkhir,
				"predikat":         v2.Predikat,
				"catatan":          fallbackNonEmpty(target.Catatan, v2.Catatan),
			}).Error; err != nil {
				return err
			}
		}

		for _, d2 := range v2.Details {
			var existingDetail models.NilaiTahsinDetail
			dErr := tx.Where("nilai_tahsin_id = ? AND kode = ?", target.ID, d2.Kode).First(&existingDetail).Error
			if errors.Is(dErr, gorm.ErrRecordNotFound) {
				detailRow := models.NilaiTahsinDetail{
					NilaiTahsinID:     target.ID,
					IndikatorTahsinID: d2.IndikatorTahsinID,
					Jilid:             d2.Jilid,
					Kode:              d2.Kode,
					Indikator:         d2.Indikator,
					Urutan:            d2.Urutan,
					SkorMin:           1,
					SkorMaks:          100,
					Nilai:             d2.Nilai,
					CreatedAt:         d2.CreatedAt,
					UpdatedAt:         d2.UpdatedAt,
				}
				if err := tx.Create(&detailRow).Error; err != nil {
					return err
				}
			} else if dErr != nil {
				return dErr
			}
		}
	}
	return nil
}

func normalizeLegacyFeatureFlags(tx *gorm.DB, schools []models.Sekolah) error {
	for _, s := range schools {
		if strings.TrimSpace(s.Fitur) == "" {
			continue
		}
		var list []string
		if err := json.Unmarshal([]byte(s.Fitur), &list); err != nil {
			continue
		}
		norm, changed := normalizeFiturSlice(list)
		if changed {
			raw, _ := json.Marshal(norm)
			if err := tx.Model(&models.Sekolah{}).Where("id = ?", s.ID).Update("fitur", string(raw)).Error; err != nil {
				return err
			}
		}
	}

	var gurus []models.Guru
	if err := tx.Find(&gurus).Error; err == nil {
		for _, g := range gurus {
			updates := map[string]interface{}{}
			if strings.TrimSpace(g.AksesFitur) != "" {
				var list []string
				if err := json.Unmarshal([]byte(g.AksesFitur), &list); err == nil {
					if norm, changed := normalizeFiturSlice(list); changed {
						raw, _ := json.Marshal(norm)
						updates["akses_fitur"] = string(raw)
					}
				}
			}
			if strings.TrimSpace(g.AksesSekolah) != "" {
				var m map[string][]string
				if err := json.Unmarshal([]byte(g.AksesSekolah), &m); err == nil {
					mapChanged := false
					for k, list := range m {
						if norm, changed := normalizeFiturSlice(list); changed {
							m[k] = norm
							mapChanged = true
						}
					}
					if mapChanged {
						raw, _ := json.Marshal(m)
						updates["akses_sekolah"] = string(raw)
					}
				}
			}
			if len(updates) > 0 {
				if err := tx.Model(&models.Guru{}).Where("id = ?", g.ID).Updates(updates).Error; err != nil {
					return err
				}
			}
		}
	}

	if tx.Migrator().HasTable("catatan_rapors") {
		replacements := map[string]string{
			"tahfiz_v2":    "tahfiz",
			"kelulusan_v2": "kelulusan",
			"tasmi_v2":     "tasmi",
		}
		for from, to := range replacements {
			var rows []models.CatatanRapor
			if err := tx.Where("jenis_rapor = ?", from).Find(&rows).Error; err == nil {
				for _, r := range rows {
					var cnt int64
					tx.Model(&models.CatatanRapor{}).Where(
						"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_rapor = ?",
						r.SiswaID, r.SekolahID, r.TahunAjaranID, r.SemesterID, to,
					).Count(&cnt)
					if cnt == 0 {
						if err := tx.Model(&models.CatatanRapor{}).Where("id = ?", r.ID).Update("jenis_rapor", to).Error; err != nil {
							return err
						}
					}
				}
			}
		}
	}

	return nil
}

func fallbackNonEmpty(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return primary
	}
	return fallback
}
