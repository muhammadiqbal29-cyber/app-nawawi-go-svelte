package nilai

import (
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

type kriteriaCacheKey struct {
	sekolahID      int
	tahunAjaranID  int
	semesterID     int
	jenisPenilaian string
}

type predikatSyncRow struct {
	ID             int
	SekolahID      int
	TahunAjaranID  int
	SemesterID     int
	JenisPenilaian string
	JumlahMateri   int
	NilaiAkhir     float64
	Predikat       string
}

type tahsinPredikatSyncRow struct {
	ID              int
	SekolahID       int
	TahunAjaranID   int
	SemesterID      int
	JenisPenilaian  string
	JumlahIndikator int
	NilaiAkhir      float64
	Predikat        string
}

// GetKriteriaPenilaianFromDB resolves the active Tahfiz/Tasmi/Tahsin grading criteria for a school, academic year, and semester.
// Variadic periodIDs opsional menerima (taID) atau (taID, semID).
func GetKriteriaPenilaianFromDB(db *gorm.DB, sekolahID int, jenisPenilaian string, periodIDs ...int) []models.KriteriaPenilaianItem {
	if db == nil {
		return models.GetDefaultKriteria()
	}
	taID := 0
	if len(periodIDs) > 0 {
		taID = periodIDs[0]
	} else {
		taID = database.ResolveDefaultTahunAjaranID(db)
	}
	semID := 0
	if len(periodIDs) > 1 {
		semID = periodIDs[1]
	} else {
		semID = database.ResolveDefaultSemesterID(db, taID)
	}
	jenis := normalizeJenisPenilaian(jenisPenilaian)
	lookup := func(j string, s int) ([]models.KriteriaPenilaianItem, bool) {
		var konfig models.KonfigurasiNilaiTahfiz
		q := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ?", sekolahID, taID, j)
		if s >= 0 {
			q = q.Where("semester_id = ?", s)
		}
		if err := q.Order("semester_id DESC, id DESC").First(&konfig).Error; err == nil {
			if konfig.KriteriaPenilaian != "" && konfig.KriteriaPenilaian != "[]" {
				return models.DecodeKriteria(konfig.KriteriaPenilaian), true
			}
		}
		return nil, false
	}

	if semID > 0 {
		if k, ok := lookup(jenis, semID); ok {
			return k
		}
		if jenis != JenisPenilaianKelulusan {
			if k, ok := lookup(JenisPenilaianKelulusan, semID); ok {
				return k
			}
		}
	}
	if k, ok := lookup(jenis, -1); ok {
		return k
	}
	if jenis != JenisPenilaianKelulusan {
		if k, ok := lookup(JenisPenilaianKelulusan, -1); ok {
			return k
		}
	}
	return models.GetDefaultKriteria()
}

func getCachedKriteria(db *gorm.DB, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem, sekolahID, taID, semID int, jenisPenilaian string) []models.KriteriaPenilaianItem {
	key := kriteriaCacheKey{
		sekolahID:      sekolahID,
		tahunAjaranID:  taID,
		semesterID:     semID,
		jenisPenilaian: normalizeJenisPenilaian(jenisPenilaian),
	}
	if cached, ok := cache[key]; ok {
		return cached
	}
	kriteria := GetKriteriaPenilaianFromDB(db, key.sekolahID, key.jenisPenilaian, key.tahunAjaranID, key.semesterID)
	cache[key] = kriteria
	return kriteria
}

func expectedHeaderPredikat(jumlahMateri int, nilaiAkhir float64, kriteria []models.KriteriaPenilaianItem) string {
	if jumlahMateri <= 0 && nilaiAkhir <= 0 {
		return ""
	}
	return models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
}

func expectedTahsinHeaderPredikat(jumlahIndikator int, nilaiAkhir float64, kriteria []models.KriteriaPenilaianItem) string {
	if jumlahIndikator <= 0 && nilaiAkhir <= 0 {
		return "-"
	}
	return models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
}

func syncHeaderPredikat(db *gorm.DB, model interface{}, id int, sekolahID int, taID int, semID int, jenisPenilaian string, jumlahMateri int, nilaiAkhir float64, predikat *string, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem) {
	if db == nil || id == 0 || predikat == nil {
		return
	}
	var kriteria []models.KriteriaPenilaianItem
	if cache != nil {
		kriteria = getCachedKriteria(db, cache, sekolahID, taID, semID, jenisPenilaian)
	} else {
		kriteria = GetKriteriaPenilaianFromDB(db, sekolahID, jenisPenilaian, taID, semID)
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
		syncHeaderPredikat(db, &models.NilaiTasmi{}, h.ID, h.SekolahID, h.TahunAjaranID, h.SemesterID, h.JenisPenilaian, h.JumlahMateri, h.NilaiAkhir, &h.Predikat, cache)
	}
}

func syncTablePredikats(tx *gorm.DB, model interface{}, sekolahID, taID, semID int, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem) error {
	var rows []predikatSyncRow
	q := tx.Model(model).Select("id, sekolah_id, tahun_ajaran_id, semester_id, jenis_penilaian, jumlah_materi, nilai_akhir, predikat")
	if sekolahID > 0 {
		q = q.Where("sekolah_id = ?", sekolahID)
	}
	if taID > 0 {
		q = q.Where("tahun_ajaran_id = ?", taID)
	}
	if semID > 0 {
		q = q.Where("semester_id = ?", semID)
	}
	if err := q.Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		kriteria := getCachedKriteria(tx, cache, row.SekolahID, row.TahunAjaranID, row.SemesterID, row.JenisPenilaian)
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

func syncTahsinTablePredikats(tx *gorm.DB, sekolahID, taID, semID int, cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem) error {
	var rows []tahsinPredikatSyncRow
	q := tx.Model(&models.NilaiTahsin{}).Select("id, sekolah_id, tahun_ajaran_id, semester_id, jenis_penilaian, jumlah_indikator, nilai_akhir, predikat")
	if sekolahID > 0 {
		q = q.Where("sekolah_id = ?", sekolahID)
	}
	if taID > 0 {
		q = q.Where("tahun_ajaran_id = ?", taID)
	}
	if semID > 0 {
		q = q.Where("semester_id = ?", semID)
	}
	if err := q.Find(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		kriteria := getCachedKriteria(tx, cache, row.SekolahID, row.TahunAjaranID, row.SemesterID, row.JenisPenilaian)
		expected := expectedTahsinHeaderPredikat(row.JumlahIndikator, row.NilaiAkhir, kriteria)
		if expected == row.Predikat {
			continue
		}
		if err := tx.Model(&models.NilaiTahsin{}).Where("id = ?", row.ID).Update("predikat", expected).Error; err != nil {
			return err
		}
	}
	return nil
}

// SyncSchoolPredikats recalculates stored predicates across Tahfiz, Tasmi, and Tahsin tables
// so existing records match the active school grading configuration.
// Variadic periodIDs opsional menerima (taID) atau (taID, semID).
func SyncSchoolPredikats(db *gorm.DB, sekolahID int, periodIDs ...int) error {
	if db == nil {
		return nil
	}
	taID := 0
	if len(periodIDs) > 0 {
		taID = periodIDs[0]
	}
	semID := 0
	if len(periodIDs) > 1 {
		semID = periodIDs[1]
	}
	return db.Transaction(func(tx *gorm.DB) error {
		cache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)
		headerModels := []interface{}{
			&models.NilaiTahfiz{},
			&models.NilaiTasmi{},
		}
		for _, model := range headerModels {
			if err := syncTablePredikats(tx, model, sekolahID, taID, semID, cache); err != nil {
				return err
			}
		}
		if err := syncTahsinTablePredikats(tx, sekolahID, taID, semID, cache); err != nil {
			return err
		}

		var legacyRows []models.Nilai
		q := tx.Model(&models.Nilai{}).Select("id, sekolah_id, tahun_ajaran_id, semester_id, jenis_penilaian, nilai_akhir, predikat")
		if sekolahID > 0 {
			q = q.Where("sekolah_id = ?", sekolahID)
		}
		if taID > 0 {
			q = q.Where("tahun_ajaran_id = ?", taID)
		}
		if semID > 0 {
			q = q.Where("semester_id = ?", semID)
		}
		if err := q.Find(&legacyRows).Error; err != nil {
			return err
		}
		for _, row := range legacyRows {
			kriteria := getCachedKriteria(tx, cache, row.SekolahID, row.TahunAjaranID, row.SemesterID, row.JenisPenilaian)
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

// SyncTahfizWeightsAndRecalculatePeriod menyelaraskan bobot_persen pada rekaman Tahfiz, Tasmi', dan Setoran Harian
// yang terikat indikator aktif pada periode (sekolahID, taID, semID) yang sama, tanpa mengubah periode lain atau snapshot indikator yang sudah dihapus.
func SyncTahfizWeightsAndRecalculatePeriod(tx *gorm.DB, sekolahID, taID, semID int) error {
	if tx == nil || sekolahID <= 0 {
		return nil
	}
	var inds []models.IndikatorTahfiz
	qInd := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID)
	if semID > 0 {
		qInd = qInd.Where("semester_id = ?", semID)
	}
	if err := qInd.Find(&inds).Error; err != nil {
		return err
	}
	weightByID := make(map[int]float64, len(inds))
	for _, ind := range inds {
		weightByID[ind.ID] = ind.BobotPersen
	}

	kriteriaCache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)

	// 1. NilaiTahfiz
	var tahfizHeaders []models.NilaiTahfiz
	qTz := tx.Preload("Details.Skors").Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID)
	if semID > 0 {
		qTz = qTz.Where("semester_id = ?", semID)
	}
	if err := qTz.Find(&tahfizHeaders).Error; err != nil {
		return err
	}
	for i := range tahfizHeaders {
		h := &tahfizHeaders[i]
		if len(h.Details) == 0 {
			continue
		}
		headerInputs := make([]detailHeaderInput, 0, len(h.Details))
		for j := range h.Details {
			d := &h.Details[j]
			if len(d.Skors) > 0 {
				slots := make([]SkorSnapshotSlot, 0, len(d.Skors))
				for k := range d.Skors {
					sk := &d.Skors[k]
					if sk.IndikatorID != nil {
						if newW, ok := weightByID[*sk.IndikatorID]; ok && newW != sk.BobotPersen {
							sk.BobotPersen = newW
							if err := tx.Model(&models.NilaiTahfizDetailSkor{}).Where("id = ?", sk.ID).Update("bobot_persen", newW).Error; err != nil {
								return err
							}
						}
					}
					slots = append(slots, SkorSnapshotSlot{
						IndikatorID:   sk.IndikatorID,
						KodeIndikator: sk.KodeIndikator,
						NamaIndikator: sk.NamaIndikator,
						SkorMin:       sk.SkorMin,
						SkorMaks:      sk.SkorMaks,
						BobotPersen:   sk.BobotPersen,
						Urutan:        sk.Urutan,
						Skor:          sk.Skor,
					})
				}
				ev := evaluateDetailSlots(slots)
				if d.StatusSetor == "selesai" && ev.NilaiPersen != d.NilaiPersen {
					d.NilaiPersen = ev.NilaiPersen
					if err := tx.Model(&models.NilaiTahfizDetail{}).Where("id = ?", d.ID).Update("nilai_persen", ev.NilaiPersen).Error; err != nil {
						return err
					}
				}
			}
			headerInputs = append(headerInputs, detailTahfizToHeaderInput(*d))
		}
		pembagiOverride := 0
		if h.PembaginYangDigunakan > 0 && h.JenisPenilaian == JenisPenilaianKelulusan {
			pembagiOverride = h.PembaginYangDigunakan
		}
		kriteria := getCachedKriteria(tx, kriteriaCache, h.SekolahID, h.TahunAjaranID, h.SemesterID, h.JenisPenilaian)
		jml, totPoin, totMaks, nilaiAkhir, predikat := calculateUnifiedHeaderFromDetails(headerInputs, pembagiOverride, false, len(h.Details), kriteria)
		if err := tx.Model(&models.NilaiTahfiz{}).Where("id = ?", h.ID).Updates(map[string]interface{}{
			"jumlah_materi":   jml,
			"total_poin":      totPoin,
			"total_maks_poin": totMaks,
			"nilai_akhir":     nilaiAkhir,
			"predikat":        predikat,
		}).Error; err != nil {
			return err
		}
	}

	// 2. NilaiTasmi
	var tasmiHeaders []models.NilaiTasmi
	qTm := tx.Preload("Details.Skors").Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID)
	if semID > 0 {
		qTm = qTm.Where("semester_id = ?", semID)
	}
	if err := qTm.Find(&tasmiHeaders).Error; err != nil {
		return err
	}
	for i := range tasmiHeaders {
		h := &tasmiHeaders[i]
		if len(h.Details) == 0 {
			continue
		}
		headerInputs := make([]detailHeaderInput, 0, len(h.Details))
		for j := range h.Details {
			d := &h.Details[j]
			if len(d.Skors) > 0 {
				slots := make([]SkorSnapshotSlot, 0, len(d.Skors))
				for k := range d.Skors {
					sk := &d.Skors[k]
					if sk.IndikatorID != nil {
						if newW, ok := weightByID[*sk.IndikatorID]; ok && newW != sk.BobotPersen {
							sk.BobotPersen = newW
							if err := tx.Model(&models.NilaiTasmiDetailSkor{}).Where("id = ?", sk.ID).Update("bobot_persen", newW).Error; err != nil {
								return err
							}
						}
					}
					slots = append(slots, SkorSnapshotSlot{
						IndikatorID:   sk.IndikatorID,
						KodeIndikator: sk.KodeIndikator,
						NamaIndikator: sk.NamaIndikator,
						SkorMin:       sk.SkorMin,
						SkorMaks:      sk.SkorMaks,
						BobotPersen:   sk.BobotPersen,
						Urutan:        sk.Urutan,
						Skor:          sk.Skor,
					})
				}
				ev := evaluateDetailSlots(slots)
				if d.StatusSetor == "selesai" && ev.NilaiPersen != d.NilaiPersen {
					d.NilaiPersen = ev.NilaiPersen
					if err := tx.Model(&models.NilaiTasmiDetail{}).Where("id = ?", d.ID).Update("nilai_persen", ev.NilaiPersen).Error; err != nil {
						return err
					}
				}
			}
			headerInputs = append(headerInputs, detailTasmiToHeaderInput(*d))
		}
		pembagiOverride := 0
		if h.PembaginYangDigunakan > 0 {
			pembagiOverride = h.PembaginYangDigunakan
		}
		kriteria := getCachedKriteria(tx, kriteriaCache, h.SekolahID, h.TahunAjaranID, h.SemesterID, h.JenisPenilaian)
		jml, totPoin, totMaks, nilaiAkhir, predikat := calculateUnifiedHeaderFromDetails(headerInputs, pembagiOverride, true, len(h.Details), kriteria)
		if err := tx.Model(&models.NilaiTasmi{}).Where("id = ?", h.ID).Updates(map[string]interface{}{
			"jumlah_materi":   jml,
			"total_poin":      totPoin,
			"total_maks_poin": totMaks,
			"nilai_akhir":     nilaiAkhir,
			"predikat":        predikat,
		}).Error; err != nil {
			return err
		}
	}

	// 3. SetoranTahfizHarian (terikat melalui indikator_id pada SetoranTahfizHarianSkor)
	indIDs := make([]int, 0, len(inds))
	for _, ind := range inds {
		indIDs = append(indIDs, ind.ID)
	}
	if len(indIDs) > 0 {
		var harianIDs []int
		if err := tx.Model(&models.SetoranTahfizHarianSkor{}).
			Distinct("setoran_tahfiz_harian_id").
			Where("indikator_id IN ?", indIDs).
			Pluck("setoran_tahfiz_harian_id", &harianIDs).Error; err != nil {
			return err
		}
		if len(harianIDs) > 0 {
			var harians []models.SetoranTahfizHarian
			if err := tx.Preload("Skors").Where("id IN ?", harianIDs).Find(&harians).Error; err != nil {
				return err
			}
			for i := range harians {
				hr := &harians[i]
				if len(hr.Skors) == 0 {
					continue
				}
				slots := make([]SkorSnapshotSlot, 0, len(hr.Skors))
				for j := range hr.Skors {
					sk := &hr.Skors[j]
					if sk.IndikatorID != nil {
						if newW, ok := weightByID[*sk.IndikatorID]; ok && newW != sk.BobotPersen {
							sk.BobotPersen = newW
							if err := tx.Model(&models.SetoranTahfizHarianSkor{}).Where("id = ?", sk.ID).Update("bobot_persen", newW).Error; err != nil {
								return err
							}
						}
					}
					valCopy := sk.Skor
					slots = append(slots, SkorSnapshotSlot{
						IndikatorID:   sk.IndikatorID,
						KodeIndikator: sk.KodeIndikator,
						NamaIndikator: sk.NamaIndikator,
						SkorMin:       sk.SkorMin,
						SkorMaks:      sk.SkorMaks,
						BobotPersen:   sk.BobotPersen,
						Urutan:        sk.Urutan,
						Skor:          &valCopy,
					})
				}
				ev := evaluateDetailSlots(slots)
				kriteria := getCachedKriteria(tx, kriteriaCache, sekolahID, taID, semID, JenisPenilaianSemester)
				pred := models.GetPredikatNilaiFloat(ev.NilaiPersen, kriteria)
				if err := tx.Model(&models.SetoranTahfizHarian{}).Where("id = ?", hr.ID).Updates(map[string]interface{}{
					"total_poin":      ev.TotalPoin,
					"total_maks_poin": ev.TotalMaksPoin,
					"nilai_persen":    ev.NilaiPersen,
					"predikat":        pred,
				}).Error; err != nil {
					return err
				}
			}
		}
	}
	return nil
}
