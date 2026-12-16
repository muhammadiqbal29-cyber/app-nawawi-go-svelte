package nilai

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/konfigurasiTahsin"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/middleware"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

type tahsinScope struct {
	SiswaID        int
	SekolahID      int
	TahunAjaranID  int
	SemesterID     int
	JenisPenilaian string
	MataPelajaran  string
}

type tahsinDetailPayload struct {
	TahunAjaranID  int    `json:"tahun_ajaran_id"`
	SemesterID     int    `json:"semester_id"`
	JenisPenilaian string `json:"jenis_penilaian"`
	MataPelajaran  string `json:"mata_pelajaran"`
	Jilid          int    `json:"jilid" validate:"required,gte=1,lte=6"`
	Kode           string `json:"kode" validate:"required"`
	Indikator      string `json:"indikator"`
	Urutan         int    `json:"urutan"`
	Nilai          *int   `json:"nilai"` // V1: 1-5 (null jika dikosongkan)
}

type setJilidTahsinPayload struct {
	TahunAjaranID  int    `json:"tahun_ajaran_id"`
	SemesterID     int    `json:"semester_id"`
	JenisPenilaian string `json:"jenis_penilaian"`
	MataPelajaran  string `json:"mata_pelajaran"`
	Jilid          int    `json:"jilid" validate:"required,gte=1,lte=6"`
}

type saveCatatanTahsinPayload struct {
	TahunAjaranID  int    `json:"tahun_ajaran_id"`
	SemesterID     int    `json:"semester_id"`
	JenisPenilaian string `json:"jenis_penilaian"`
	MataPelajaran  string `json:"mata_pelajaran"`
	Catatan        string `json:"catatan"`
}

func resolveTahsinScope(r *http.Request, siswaID int, taParam, semParam int, jenisParam, mapelParam string) (tahsinScope, error) {
	taID := taParam
	if taID == 0 {
		taID, _ = strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	}
	if taID == 0 {
		var ta models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&ta).Error; err != nil {
			return tahsinScope{}, errors.New("tahun ajaran aktif tidak tersedia")
		}
		taID = ta.ID
	}

	semID := semParam
	if semID == 0 {
		semID, _ = strconv.Atoi(r.URL.Query().Get("semester_id"))
	}
	if semID == 0 {
		var sem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", taID, true).First(&sem).Error; err != nil {
			return tahsinScope{}, errors.New("semester aktif tidak tersedia")
		}
		semID = sem.ID
	}

	jenisPenilaian := jenisParam
	if jenisPenilaian == "" {
		jenisPenilaian = r.URL.Query().Get("jenis_penilaian")
	}
	jenisPenilaian = normalizeJenisPenilaian(jenisPenilaian)
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		return tahsinScope{}, err
	}

	mapel := strings.TrimSpace(mapelParam)
	if mapel == "" {
		mapel = strings.TrimSpace(r.URL.Query().Get("mata_pelajaran"))
	}
	if mapel == "" {
		mapel = "Tahsin"
	}

	var siswa models.Siswa
	if err := database.DB.Select("id, sekolah_id").First(&siswa, siswaID).Error; err != nil {
		return tahsinScope{}, errors.New("siswa tidak ditemukan")
	}

	return tahsinScope{
		SiswaID:        siswaID,
		SekolahID:      siswa.SekolahID,
		TahunAjaranID:  taID,
		SemesterID:     semID,
		JenisPenilaian: jenisPenilaian,
		MataPelajaran:  mapel,
	}, nil
}

func resolveEffectiveTahsinScale(db *gorm.DB, sekolahID, taID, semID int, header *models.NilaiTahsin) (int, int) {
	if header != nil && header.ID > 0 && header.JumlahIndikator > 0 && header.SkorMaks > 0 {
		minVal := header.SkorMin
		if minVal <= 0 {
			minVal = 1
		}
		return minVal, header.SkorMaks
	}
	_, minVal, maksVal := resolveSchoolAlquranConfigForPeriod(db, sekolahID, taID, semID)
	return minVal, maksVal
}

func computeTahsinPredikatFromKriteria(nilaiAkhir float64, countFilled int, kriteria []models.KriteriaPenilaianItem) string {
	if countFilled == 0 {
		return "-"
	}
	return models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
}

func calculateNilaiTahsinHeader(
	header *models.NilaiTahsin,
	details []models.NilaiTahsinDetail,
	activeInds []models.IndikatorTahsin,
	kriteria []models.KriteriaPenilaianItem,
) {
	// Fokuskan kalkulasi pada jilid aktif siswa bila tersedia detail ber-jilid sesuai header
	relevantDetails := make([]models.NilaiTahsinDetail, 0, len(details))
	for _, d := range details {
		if d.Jilid == 0 || header.Jilid == 0 || d.Jilid == header.Jilid {
			relevantDetails = append(relevantDetails, d)
		}
	}

	skorMin := header.SkorMin
	if skorMin <= 0 {
		skorMin = 1
	}
	skorMaks := header.SkorMaks
	if skorMaks <= skorMin {
		skorMaks = 100
	}
	header.SkorMin = skorMin
	header.SkorMaks = skorMaks

	weightByKode := make(map[string]float64, len(activeInds))
	activeTotalBobot := 0.0
	for _, ind := range activeInds {
		if ind.BobotPersen > 0 {
			weightByKode[ind.Kode] = ind.BobotPersen
			activeTotalBobot += ind.BobotPersen
		}
	}
	if len(activeInds) > 0 && activeTotalBobot <= 0 {
		fallbackIndWeights := models.EqualWeightsForCount(len(activeInds))
		for i, ind := range activeInds {
			weightByKode[ind.Kode] = fallbackIndWeights[i]
			activeTotalBobot += fallbackIndWeights[i]
		}
	}
	if activeTotalBobot <= 0 && len(relevantDetails) > 0 {
		activeTotalBobot = 100.0
	}

	fallbackDetailWeights := models.EqualWeightsForCount(len(relevantDetails))
	items := make([]models.WeightedScoreItem, 0, len(relevantDetails))
	countFilled := 0
	for idx, d := range relevantDetails {
		if d.Nilai != nil {
			countFilled++
		}
		dMaks := d.SkorMaks
		if dMaks <= 0 {
			dMaks = skorMaks
		}
		dBobot := d.BobotPersen
		if dBobot <= 0 {
			if w, ok := weightByKode[d.Kode]; ok && w > 0 {
				dBobot = w
			} else if idx < len(fallbackDetailWeights) {
				dBobot = fallbackDetailWeights[idx]
			}
		}
		items = append(items, models.WeightedScoreItem{
			Skor:        d.Nilai,
			SkorMaks:    dMaks,
			BobotPersen: dBobot,
		})
	}

	eval := models.EvaluateWeightedItems(items, activeTotalBobot)
	divisor := len(activeInds)
	if divisor <= 0 {
		divisor = len(relevantDetails)
	}
	if divisor <= 0 {
		divisor = countFilled
	}

	header.TotalPoin = eval.TotalPoin
	header.JumlahIndikator = countFilled
	header.TotalMaksPoin = divisor * skorMaks
	header.TotalBobot = eval.TotalBobot
	if header.TotalBobot <= 0 {
		header.TotalBobot = models.Round2(activeTotalBobot)
	}

	if countFilled > 0 {
		header.NilaiAkhir = eval.NilaiPersen
	} else {
		header.NilaiAkhir = 0
	}
	header.Predikat = computeTahsinPredikatFromKriteria(header.NilaiAkhir, countFilled, kriteria)
}

func getOrCreateNilaiTahsinHeader(tx *gorm.DB, scope tahsinScope, createIfMissing bool) (models.NilaiTahsin, error) {
	var header models.NilaiTahsin
	err := tx.Where(
		tahsinScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error

	if err == nil {
		if lockErr := applyRowLockIfMySQL(tx).Where("id = ?", header.ID).First(&header).Error; lockErr != nil {
			return models.NilaiTahsin{}, lockErr
		}
		return header, nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return models.NilaiTahsin{}, err
	}

	if !createIfMissing {
		return models.NilaiTahsin{}, nil
	}

	_, minVal, maksVal := resolveSchoolAlquranConfigForPeriod(tx, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)
	now := time.Now()
	header = models.NilaiTahsin{
		SiswaID:         scope.SiswaID,
		SekolahID:       scope.SekolahID,
		TahunAjaranID:   scope.TahunAjaranID,
		SemesterID:      scope.SemesterID,
		JenisPenilaian:  scope.JenisPenilaian,
		MataPelajaran:   scope.MataPelajaran,
		Jilid:           1, // Default Iqro 1
		SkorMin:         minVal,
		SkorMaks:        maksVal,
		JumlahIndikator: 0,
		TotalPoin:       0,
		TotalMaksPoin:   0,
		TotalBobot:      0,
		NilaiAkhir:      0,
		Predikat:        "-",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := tx.Clauses(clause.OnConflict{
		Columns:   tahsinHeaderConflictCols,
		DoNothing: true,
	}).Create(&header).Error; err != nil {
		return models.NilaiTahsin{}, err
	}

	var lockedHeader models.NilaiTahsin
	if err := applyRowLockIfMySQL(tx).Where(
		tahsinScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&lockedHeader).Error; err != nil {
		return models.NilaiTahsin{}, err
	}

	return lockedHeader, nil
}

func recalculateAndSaveNilaiTahsinHeader(tx *gorm.DB, header *models.NilaiTahsin) error {
	var details []models.NilaiTahsinDetail
	if err := tx.Where("nilai_tahsin_id = ?", header.ID).Find(&details).Error; err != nil {
		return err
	}

	var activeInds []models.IndikatorTahsin
	if err := tx.Where(
		"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ? AND aktif = ?",
		header.SekolahID, header.TahunAjaranID, header.SemesterID, header.Jilid, true,
	).Order("urutan ASC, id ASC").Find(&activeInds).Error; err != nil {
		return err
	}
	if len(activeInds) == 0 && header.SemesterID > 0 {
		_ = tx.Where(
			"sekolah_id = ? AND tahun_ajaran_id = ? AND jilid = ? AND aktif = ?",
			header.SekolahID, header.TahunAjaranID, header.Jilid, true,
		).Order("semester_id DESC, urutan ASC, id ASC").Find(&activeInds).Error
	}

	if header.JumlahIndikator == 0 || header.SkorMaks == 0 {
		_, minVal, maksVal := resolveSchoolAlquranConfigForPeriod(tx, header.SekolahID, header.TahunAjaranID, header.SemesterID)
		header.SkorMin = minVal
		header.SkorMaks = maksVal
	}

	kriteria := GetKriteriaPenilaianFromDB(tx, header.SekolahID, header.JenisPenilaian, header.TahunAjaranID, header.SemesterID)
	calculateNilaiTahsinHeader(header, details, activeInds, kriteria)
	return tx.Save(header).Error
}

// GetNilaiTahsinBySiswaHandler mengambil nilai tahsin v1 siswa beserta konfigurasi indikator dan jilid
func GetNilaiTahsinBySiswaHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	scope, err := resolveTahsinScope(r, siswaID, 0, 0, "", "")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, scope.SekolahID) {
		return
	}

	_ = konfigurasiTahsin.EnsureDefaultTahsinTemplate(scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)

	var siswa models.Siswa
	_ = database.DB.First(&siswa, siswaID)

	var header models.NilaiTahsin
	err = database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("jilid ASC, urutan ASC, id ASC")
	}).Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error

	var jilids []models.JilidTahsin
	_ = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", scope.SekolahID, scope.TahunAjaranID, scope.SemesterID).Order("jilid ASC").Find(&jilids)

	var indikators []models.IndikatorTahsin
	_ = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, true).Order("jilid ASC, urutan ASC, id ASC").Find(&indikators)
	isConfigured := len(indikators) > 0 || len(jilids) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)
	kriteria := GetKriteriaPenilaianFromDB(database.DB, scope.SekolahID, scope.JenisPenilaian, scope.TahunAjaranID, scope.SemesterID)

	var sekolah models.Sekolah
	_ = database.DB.First(&sekolah, scope.SekolahID)
	includeLogoValue := r.URL.Query().Get("include_logo")
	if includeLogoValue != "1" && includeLogoValue != "true" {
		sekolah = sekolah.WithoutLogoBase64()
	}

	var riwayat models.RiwayatKelas
	_ = database.DB.Where("siswa_id = ? AND tahun_ajaran_id = ?", siswaID, scope.TahunAjaranID).First(&riwayat)

	var kelas models.Kelas
	if riwayat.KelasID != nil {
		_ = database.DB.First(&kelas, *riwayat.KelasID)
	}

	var tahunAjaran models.TahunAjaran
	_ = database.DB.First(&tahunAjaran, scope.TahunAjaranID)

	var semester models.Semester
	_ = database.DB.First(&semester, scope.SemesterID)

	if err != nil && errors.Is(err, gorm.ErrRecordNotFound) {
		skorMin, skorMaks := resolveEffectiveTahsinScale(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, nil)
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"siswa":              siswa,
			"nilai":              nil,
			"details":            []models.NilaiTahsinDetail{},
			"indikator_list":     indikators,
			"jilid_list":         jilids,
			"kriteria_penilaian": kriteria,
			"is_configured":      isConfigured,
			"skor_min":           skorMin,
			"skor_maks":          skorMaks,
			"scope":              scope,
			"sekolah":            sekolah,
			"riwayat":            riwayat,
			"kelas":              kelas,
			"tahun_ajaran":       tahunAjaran,
			"semester":           semester,
		})
		return
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai tahsin", err)
		return
	}

	skorMin, skorMaks := resolveEffectiveTahsinScale(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, &header)
	header.Predikat = expectedTahsinHeaderPredikat(header.JumlahIndikator, header.NilaiAkhir, kriteria)
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"siswa":              siswa,
		"nilai":              header,
		"details":            header.Details,
		"indikator_list":     indikators,
		"jilid_list":         jilids,
		"kriteria_penilaian": kriteria,
		"is_configured":      isConfigured,
		"skor_min":           skorMin,
		"skor_maks":          skorMaks,
		"scope":              scope,
		"sekolah":            sekolah,
		"riwayat":            riwayat,
		"kelas":              kelas,
		"tahun_ajaran":       tahunAjaran,
		"semester":           semester,
	})
}

// AutosaveNilaiTahsinDetailHandler autosave satu baris skor indikator tahsin sesuai skala sekolah
func AutosaveNilaiTahsinDetailHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload tahsinDetailPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	scope, err := resolveTahsinScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, scope.SekolahID) {
		return
	}

	var existingHeader models.NilaiTahsin
	_ = database.DB.Where(
		tahsinScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&existingHeader).Error
	skorMin, skorMaks := resolveEffectiveTahsinScale(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, &existingHeader)

	if payload.Nilai != nil && (*payload.Nilai < skorMin || *payload.Nilai > skorMaks) {
		response.Error(w, http.StatusBadRequest, fmt.Sprintf("Nilai Tahsin harus antara %d sampai %d", skorMin, skorMaks), nil)
		return
	}

	var savedDetail models.NilaiTahsinDetail
	var header models.NilaiTahsin

	err = runTahsinTx("unified", scope, func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTahsinHeader(tx, scope, true)
		if err != nil {
			return err
		}
		header = h
		effMin, effMaks := resolveEffectiveTahsinScale(tx, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, &header)
		header.SkorMin = effMin
		header.SkorMaks = effMaks

		// Update jilid yang diujikan jika jilid di payload berbeda
		if header.Jilid != payload.Jilid {
			header.Jilid = payload.Jilid
		}

		if payload.Nilai == nil {
			if err := tx.Where("nilai_tahsin_id = ? AND kode = ?", header.ID, payload.Kode).
				Delete(&models.NilaiTahsinDetail{}).Error; err != nil {
				return err
			}
		} else {
			var indIDPtr *int
			var bobotSnapshot float64
			var matchedInd models.IndikatorTahsin
			if errInd := tx.Where(
				"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ? AND kode = ?",
				scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, payload.Jilid, payload.Kode,
			).First(&matchedInd).Error; errInd == nil {
				idCopy := matchedInd.ID
				indIDPtr = &idCopy
				bobotSnapshot = matchedInd.BobotPersen
			}
			if bobotSnapshot <= 0 {
				var jilidActiveCnt int64
				tx.Model(&models.IndikatorTahsin{}).
					Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ? AND aktif = ?",
						scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, payload.Jilid, true).
					Count(&jilidActiveCnt)
				if jilidActiveCnt > 0 {
					wList := models.EqualWeightsForCount(int(jilidActiveCnt))
					if len(wList) > 0 {
						bobotSnapshot = wList[0]
					}
				}
			}

			now := time.Now()
			detail := models.NilaiTahsinDetail{
				NilaiTahsinID:     header.ID,
				IndikatorTahsinID: indIDPtr,
				Jilid:             payload.Jilid,
				Kode:              payload.Kode,
				Indikator:         payload.Indikator,
				Urutan:            payload.Urutan,
				SkorMin:           effMin,
				SkorMaks:          effMaks,
				BobotPersen:       bobotSnapshot,
				Nilai:             payload.Nilai,
				CreatedAt:         now,
				UpdatedAt:         now,
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{
					{Name: "nilai_tahsin_id"},
					{Name: "kode"},
				},
				DoUpdates: clause.AssignmentColumns([]string{"jilid", "indikator_tahsin_id", "indikator", "urutan", "skor_min", "skor_maks", "bobot_persen", "nilai", "updated_at"}),
			}).Create(&detail).Error; err != nil {
				return err
			}
			if err := tx.Where("nilai_tahsin_id = ? AND kode = ?", header.ID, payload.Kode).
				First(&savedDetail).Error; err != nil {
				return err
			}
		}

		header.UpdatedAt = time.Now()
		return recalculateAndSaveNilaiTahsinHeader(tx, &header)
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan skor indikator tahsin", err)
		return
	}

	logTahsinAutosaveActivity(r, scope.SekolahID, "Edit Nilai", fmt.Sprintf("Memperbarui nilai tahsin %s (Jilid %d)", scope.MataPelajaran, header.Jilid))

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"detail": savedDetail,
		"header": header,
	})
}

// SaveTahsinJilidHandler mengubah Iqro/Jilid yang diujikan untuk siswa
func SaveTahsinJilidHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload setJilidTahsinPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	scope, err := resolveTahsinScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, scope.SekolahID) {
		return
	}

	var header models.NilaiTahsin
	err = runTahsinTx("unified", scope, func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTahsinHeader(tx, scope, true)
		if err != nil {
			return err
		}
		header = h
		header.Jilid = payload.Jilid
		return recalculateAndSaveNilaiTahsinHeader(tx, &header)
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengubah jilid tahsin", err)
		return
	}

	logTahsinAutosaveActivity(r, scope.SekolahID, "Ubah Jilid", fmt.Sprintf("Mengubah jilid ujian tahsin %s ke Jilid %d", scope.MataPelajaran, header.Jilid))

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Iqro yang diujikan berhasil diperbarui",
		"header":  header,
	})
}

// SaveCatatanTahsinHandler menyimpan catatan guru untuk ujian tahsin V1
func SaveCatatanTahsinHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload saveCatatanTahsinPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	scope, err := resolveTahsinScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, scope.SekolahID) {
		return
	}

	var header models.NilaiTahsin
	err = runTahsinTx("unified", scope, func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTahsinHeader(tx, scope, true)
		if err != nil {
			return err
		}
		header = h
		return tx.Model(&header).Update("catatan", payload.Catatan).Error
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan catatan", err)
		return
	}

	logger.LogGuruAction(
		r.Context(),
		scope.SekolahID,
		"Penilaian Tahsin",
		"Simpan Catatan",
		fmt.Sprintf("Menyimpan catatan ujian tahsin %s (Jilid %d)", scope.MataPelajaran, header.Jilid),
		r.RemoteAddr,
		r.UserAgent(),
	)

	header.Catatan = payload.Catatan
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Catatan berhasil disimpan",
		"header":  header,
	})
}

// ResetNilaiTahsinHandler menghapus seluruh detail indikator tahsin V1 siswa dan mereset nilai akhir
func ResetNilaiTahsinHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload struct {
		TahunAjaranID  int    `json:"tahun_ajaran_id"`
		SemesterID     int    `json:"semester_id"`
		JenisPenilaian string `json:"jenis_penilaian"`
		MataPelajaran  string `json:"mata_pelajaran"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	scope, err := resolveTahsinScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, scope.SekolahID) {
		return
	}

	var header models.NilaiTahsin
	err = runTahsinTx("unified", scope, func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTahsinHeader(tx, scope, false)
		if err != nil {
			return err
		}
		if h.ID == 0 {
			return nil
		}
		header = h

		// Hapus semua detail
		if err := tx.Where("nilai_tahsin_id = ?", header.ID).Delete(&models.NilaiTahsinDetail{}).Error; err != nil {
			return err
		}

		// Reset header dan sesuaikan ke skala aktif sekolah
		_, minVal, maksVal := resolveSchoolAlquranConfigForPeriod(tx, header.SekolahID, header.TahunAjaranID, header.SemesterID)
		header.SkorMin = minVal
		header.SkorMaks = maksVal
		header.JumlahIndikator = 0
		header.TotalPoin = 0
		header.TotalMaksPoin = 0
		header.TotalBobot = 0
		header.NilaiAkhir = 0
		header.Predikat = "-"
		return tx.Model(&header).Select("skor_min", "skor_maks", "jumlah_indikator", "total_poin", "total_maks_poin", "total_bobot", "nilai_akhir", "predikat").Updates(&header).Error
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mereset nilai tahsin", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Seluruh nilai indikator berhasil dihapus",
		"header":  header,
	})
}

func logTahsinAutosaveActivity(r *http.Request, sekolahID int, aksi, deskripsi string) {
	role, _ := r.Context().Value("role").(string)
	if role != "guru" || database.DB == nil {
		return
	}
	userID, ok := r.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		return
	}
	var guru models.Guru
	if err := database.DB.WithContext(r.Context()).Where("user_id = ?", userID).First(&guru).Error; err == nil {
		logger.LogAutosaveActivity(r.Context(), &guru, sekolahID,
			"Penilaian Tahsin", aksi, deskripsi, r.RemoteAddr, r.UserAgent())
	}
}
