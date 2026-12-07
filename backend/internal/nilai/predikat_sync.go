package nilai

import (
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

type kriteriaCacheKey struct {
	sekolahID      int
	tahunAjaranID  int
	jenisPenilaian string
}

type predikatSyncRow struct {
	ID             int
	SekolahID      int
	TahunAjaranID  int
	JenisPenilaian string
	JumlahMateri   int
	NilaiAkhir     float64
	Predikat       string
}

// GetKriteriaPenilaianFromDB resolves the active Tahfiz/Tasmi grading criteria for a school and academic year.
func GetKriteriaPenilaianFromDB(db *gorm.DB, sekolahID int, jenisPenilaian string, taIDs ...int) []models.KriteriaPenilaianItem {
	if db == nil {
		return models.GetDefaultKriteria()
	}
	taID := 0
	if len(taIDs) > 0 {
		taID = taIDs[0]
	} else {
		taID = database.ResolveDefaultTahunAjaranID(db)
	}
	jenis := normalizeJenisPenilaian(jenisPenilaian)
	var konfig models.KonfigurasiNilaiTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ?", sekolahID, taID, jenis).First(&konfig).Error; err == nil {
		if konfig.KriteriaPenilaian != "" && konfig.KriteriaPenilaian != "[]" {
			return models.DecodeKriteria(konfig.KriteriaPenilaian)
		}
	}
	// Konfigurasi Predikat Nilai Rapor Tahfiz & Tasmi' disimpan bersama di baris jenis_penilaian = 'kelulusan'.
	if jenis != JenisPenilaianKelulusan {
		var kelKonfig models.KonfigurasiNilaiTahfiz
		if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ?", sekolahID, taID, JenisPenilaianKelulusan).First(&kelKonfig).Error; err == nil {
			if kelKonfig.KriteriaPenilaian != "" && kelKonfig.KriteriaPenilaian != "[]" {
				return models.DecodeKriteria(kelKonfig.KriteriaPenilaian)
			}
		}
	}
	return models.GetDefaultKriteria()
}

func getCachedKriteria(db *gorm.DB, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem, sekolahID, taID int, jenisPenilaian string) []models.KriteriaPenilaianItem {
	key := kriteriaCacheKey{
		sekolahID:      sekolahID,
		tahunAjaranID:  taID,
		jenisPenilaian: normalizeJenisPenilaian(jenisPenilaian),
	}
	if cached, ok := cache[key]; ok {
		return cached
	}
	kriteria := GetKriteriaPenilaianFromDB(db, key.sekolahID, key.jenisPenilaian, key.tahunAjaranID)
	cache[key] = kriteria
	return kriteria
}

func expectedHeaderPredikat(jumlahMateri int, nilaiAkhir float64, kriteria []models.KriteriaPenilaianItem) string {
	if jumlahMateri <= 0 && nilaiAkhir <= 0 {
		return ""
	}
	return models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
}

func syncHeaderPredikat(db *gorm.DB, model interface{}, id int, sekolahID int, taID int, jenisPenilaian string, jumlahMateri int, nilaiAkhir float64, predikat *string, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem) {
	if db == nil || id == 0 || predikat == nil {
		return
	}
	var kriteria []models.KriteriaPenilaianItem
	if cache != nil {
		kriteria = getCachedKriteria(db, cache, sekolahID, taID, jenisPenilaian)
	} else {
		kriteria = GetKriteriaPenilaianFromDB(db, sekolahID, jenisPenilaian, taID)
	}
	expected := expectedHeaderPredikat(jumlahMateri, nilaiAkhir, kriteria)
	if expected == *predikat {
		return
	}
	*predikat = expected
	_ = db.Model(model).Where("id = ?", id).Update("predikat", expected).Error
}

func syncTasmiListPredikats(db *gorm.DB, headers []models.NilaiTasmi) {
	if db == nil || len(headers) == 0 {
		return
	}
	cache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)
	for i := range headers {
		h := &headers[i]
		syncHeaderPredikat(db, &models.NilaiTasmi{}, h.ID, h.SekolahID, h.TahunAjaranID, h.JenisPenilaian, h.JumlahMateri, h.NilaiAkhir, &h.Predikat, cache)
	}
}

func syncTablePredikats(tx *gorm.DB, model interface{}, sekolahID, taID int, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem) error {
	var rows []predikatSyncRow
	q := tx.Model(model).Select("id, sekolah_id, tahun_ajaran_id, jenis_penilaian, jumlah_materi, nilai_akhir, predikat")
	if sekolahID > 0 {
		q = q.Where("sekolah_id = ?", sekolahID)
	}
	if taID > 0 {
		q = q.Where("tahun_ajaran_id = ?", taID)
	}
	if err := q.Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		kriteria := getCachedKriteria(tx, cache, row.SekolahID, row.TahunAjaranID, row.JenisPenilaian)
		expected := expectedHeaderPredikat(row.JumlahMateri, row.NilaiAkhir, kriteria)
		if expected == row.Predikat {
			continue
		}
		if err := tx.Model(model).Where("id = ?", row.ID).Update("predikat", expected).Error; err != nil {
			return err
		}
	}
	return nil
}

// SyncSchoolPredikats recalculates stored predicates across Tahfiz and Tasmi tables
// so existing records match the active school grading configuration.
func SyncSchoolPredikats(db *gorm.DB, sekolahID int, taIDs ...int) error {
	if db == nil {
		return nil
	}
	taID := 0
	if len(taIDs) > 0 {
		taID = taIDs[0]
	}
	return db.Transaction(func(tx *gorm.DB) error {
		cache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)
		headerModels := []interface{}{
			&models.NilaiTahfiz{},
			&models.NilaiTasmi{},
		}
		for _, model := range headerModels {
			if err := syncTablePredikats(tx, model, sekolahID, taID, cache); err != nil {
				return err
			}
		}

		var legacyRows []models.Nilai
		q := tx.Model(&models.Nilai{}).Select("id, sekolah_id, tahun_ajaran_id, jenis_penilaian, nilai_akhir, predikat")
		if sekolahID > 0 {
			q = q.Where("sekolah_id = ?", sekolahID)
		}
		if taID > 0 {
			q = q.Where("tahun_ajaran_id = ?", taID)
		}
		if err := q.Find(&legacyRows).Error; err != nil {
			return err
		}
		for _, row := range legacyRows {
			kriteria := getCachedKriteria(tx, cache, row.SekolahID, row.TahunAjaranID, row.JenisPenilaian)
			expected := models.GetPredikatNilai(row.NilaiAkhir, kriteria)
			if expected == row.Predikat {
				continue
			}
			if err := tx.Model(&models.Nilai{}).Where("id = ?", row.ID).Update("predikat", expected).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
