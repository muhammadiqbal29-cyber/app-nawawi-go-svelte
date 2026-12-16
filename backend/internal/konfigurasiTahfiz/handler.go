package konfigurasiTahfiz

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/nilai"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

const jenisPenilaianKelulusan = "kelulusan"

type konfigurasiNilaiTahfizPayload struct {
	TahunAjaranID         int                            `json:"tahun_ajaran_id"`
	SemesterID            int                            `json:"semester_id"`
	Pembagi               int                            `json:"pembagi"`
	JuzKelulusan          string                         `json:"juz_kelulusan"`
	JenisPenilaian        string                         `json:"jenis_penilaian"`
	TingkatLevelKelulusan []int                          `json:"tingkat_level_kelulusan"`
	KriteriaPenilaian     []models.KriteriaPenilaianItem `json:"kriteria_penilaian"`
	Aktif                 *bool                          `json:"aktif"`
	AktifSambungAyat      *bool                          `json:"aktif_sambung_ayat"`
	TahsinSkorMin         *int                           `json:"tahsin_skor_min"`
	TahsinSkorMaks        *int                           `json:"tahsin_skor_maks"`
}

type konfigurasiNilaiTahfizResponse struct {
	ID                     int                                 `json:"id"`
	SekolahID              int                                 `json:"sekolah_id"`
	TahunAjaranID          int                                 `json:"tahun_ajaran_id"`
	SemesterID             int                                 `json:"semester_id"`
	IsConfigured           bool                                `json:"is_configured"`
	JenisPenilaian         string                              `json:"jenis_penilaian"`
	Pembagi                int                                 `json:"pembagi"`
	JuzKelulusan           string                              `json:"juz_kelulusan"`
	TingkatLevelKelulusan  []int                               `json:"tingkat_level_kelulusan"`
	KriteriaPenilaian      []models.KriteriaPenilaianItem      `json:"kriteria_penilaian"`
	Aktif                  bool                                `json:"aktif"`
	AktifSambungAyat       bool                                `json:"aktif_sambung_ayat"`
	TahsinSkorMin          int                                 `json:"tahsin_skor_min"`
	TahsinSkorMaks         int                                 `json:"tahsin_skor_maks"`
	IndikatorTahfiz        []models.IndikatorTahfiz            `json:"indikator_tahfiz"`
	TotalSkorMaksPerMateri int                                 `json:"total_skor_maks_per_materi"`
	TotalBobotPersen       float64                             `json:"total_bobot_persen"`
	TotalSiswaKelulusan    int64                               `json:"total_siswa_kelulusan"`
	AvailableSourceYears   []database.SourceYearAlquranSummary `json:"available_source_years"`
}

func resolveTaIDFromRequest(r *http.Request, explicitID int) int {
	if explicitID > 0 {
		return explicitID
	}
	if r != nil {
		if raw := strings.TrimSpace(r.URL.Query().Get("tahun_ajaran_id")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				return parsed
			}
		}
	}
	return database.ResolveTahunAjaranIDFromRequest(database.DB, 0)
}

func resolvePeriodFromRequest(r *http.Request, explicitTA, explicitSem int) (int, int) {
	taID := resolveTaIDFromRequest(r, explicitTA)
	semID := explicitSem
	if semID <= 0 && r != nil {
		if raw := strings.TrimSpace(r.URL.Query().Get("semester_id")); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
				semID = parsed
			}
		}
	}
	return taID, database.ResolveSemesterIDFromRequest(database.DB, taID, semID)
}

func countSiswaKelulusan(sekolahID, taID, semID int) int64 {
	var ids []int
	query := database.DB.Model(&models.NilaiTahfiz{}).
		Where("sekolah_id = ? AND jenis_penilaian = ?", sekolahID, jenisPenilaianKelulusan)
	if taID > 0 {
		query = query.Where("tahun_ajaran_id = ?", taID)
	}
	if semID > 0 {
		query = query.Where("semester_id = ?", semID)
	}
	query.Distinct("siswa_id").Pluck("siswa_id", &ids)
	return int64(len(ids))
}

func resolveDefaultKelulusanJuz(sekolahID int) string {
	defaultJuz := "26,27,28,29,30"
	var school models.Sekolah
	if errSchool := database.DB.Select("jenjang").First(&school, sekolahID).Error; errSchool == nil {
		jenjangUpper := strings.ToUpper(school.Jenjang)
		if strings.Contains(jenjangUpper, "SD") || strings.Contains(jenjangUpper, "MI") {
			defaultJuz = "29,30"
		} else if strings.Contains(jenjangUpper, "SMA") || strings.Contains(jenjangUpper, "MA") {
			defaultJuz = "28,29,30"
		}
	}
	return defaultJuz
}

func GetKonfigurasiNilaiTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	taID, semID := resolvePeriodFromRequest(r, 0, 0)

	jenisPenilaian := r.URL.Query().Get("jenis_penilaian")
	if jenisPenilaian == "" {
		jenisPenilaian = jenisPenilaianKelulusan
	}

	totalSiswaKelulusan := countSiswaKelulusan(sekolahID, taID, semID)

	var konfig models.KonfigurasiNilaiTahfiz
	err = database.DB.Where(
		"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
		sekolahID, taID, semID, jenisPenilaian,
	).First(&konfig).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			indikators, totalMaks, totalBobot := loadSchoolIndikatorsForPeriod(sekolahID, taID, semID)
			isConfigured := len(indikators) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, sekolahID, taID, semID)
			response.JSON(w, http.StatusOK, konfigurasiNilaiTahfizResponse{
				SekolahID:              sekolahID,
				TahunAjaranID:          taID,
				SemesterID:             semID,
				IsConfigured:           isConfigured,
				JenisPenilaian:         jenisPenilaian,
				Pembagi:                1,
				JuzKelulusan:           resolveDefaultKelulusanJuz(sekolahID),
				TingkatLevelKelulusan:  []int{},
				KriteriaPenilaian:      models.GetDefaultKriteria(),
				Aktif:                  true,
				AktifSambungAyat:       false,
				TahsinSkorMin:          1,
				TahsinSkorMaks:         100,
				IndikatorTahfiz:        indikators,
				TotalSkorMaksPerMateri: totalMaks,
				TotalBobotPersen:       totalBobot,
				TotalSiswaKelulusan:    totalSiswaKelulusan,
				AvailableSourceYears:   database.ListAvailableSourcePeriodsForSchool(database.DB, sekolahID, taID, semID),
			})
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil konfigurasi nilai tahfiz", err)
		return
	}

	response.JSON(w, http.StatusOK, toKonfigurasiNilaiTahfizResponse(konfig, totalSiswaKelulusan))
}

func UpsertKonfigurasiNilaiTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload konfigurasiNilaiTahfizPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	taID, semID := resolvePeriodFromRequest(r, payload.TahunAjaranID, payload.SemesterID)

	jenisPenilaian := payload.JenisPenilaian
	if jenisPenilaian == "" {
		jenisPenilaian = jenisPenilaianKelulusan
	}

	if jenisPenilaian == jenisPenilaianKelulusan {
		// Validasi Anti-Human-Error: Wajib memilih minimal 1 Juz
		juzStr := strings.TrimSpace(payload.JuzKelulusan)
		if juzStr == "" {
			response.Error(w, http.StatusBadRequest, "Wajib memilih minimal 1 Juz untuk standar ujian kelulusan", nil)
			return
		}

		juzList := strings.Split(juzStr, ",")
		var validJuz []string
		for _, j := range juzList {
			j = strings.TrimSpace(j)
			if j != "" {
				validJuz = append(validJuz, j)
			}
		}

		if len(validJuz) == 0 {
			response.Error(w, http.StatusBadRequest, "Wajib memilih minimal 1 Juz untuk standar ujian kelulusan", nil)
			return
		}

		// Hitung otomatis pembagi dari jumlah surah aktif pada juz-juz tersebut pada periode terkait
		var surahCount int64
		database.DB.Model(&models.MateriTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND juz IN ? AND aktif = ?", sekolahID, taID, semID, validJuz, true).
			Count(&surahCount)

		if surahCount > 0 {
			payload.Pembagi = int(surahCount)
		} else if payload.Pembagi <= 0 {
			payload.Pembagi = 1
		}
	} else if payload.Pembagi < 1 {
		payload.Pembagi = 1
	}

	aktif := true
	if payload.Aktif != nil {
		aktif = *payload.Aktif
	}

	totalSiswaKelulusan := countSiswaKelulusan(sekolahID, taID, semID)

	encodedKriteria := models.EncodeKriteria(payload.KriteriaPenilaian)
	statusCode := http.StatusOK

	var konfig models.KonfigurasiNilaiTahfiz
	err = database.DB.Where(
		"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
		sekolahID, taID, semID, jenisPenilaian,
	).First(&konfig).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusInternalServerError, "Gagal mengambil konfigurasi nilai tahfiz", err)
			return
		}
		konfig = models.KonfigurasiNilaiTahfiz{
			SekolahID:             sekolahID,
			TahunAjaranID:         taID,
			SemesterID:            semID,
			JenisPenilaian:        jenisPenilaian,
			Pembagi:               payload.Pembagi,
			JuzKelulusan:          payload.JuzKelulusan,
			TingkatLevelKelulusan: encodeTingkatLevels(payload.TingkatLevelKelulusan),
			KriteriaPenilaian:     encodedKriteria,
			Aktif:                 aktif,
			AktifSambungAyat:      payload.AktifSambungAyat != nil && *payload.AktifSambungAyat,
			TahsinSkorMin:         resolveTahsinMin(payload.TahsinSkorMin, 1),
			TahsinSkorMaks:        resolveTahsinMaks(payload.TahsinSkorMaks, 100),
		}
		if err := database.DB.Create(&konfig).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal menyimpan konfigurasi nilai tahfiz", err)
			return
		}
		statusCode = http.StatusCreated
	} else {
		konfig.Pembagi = payload.Pembagi
		konfig.JuzKelulusan = payload.JuzKelulusan
		konfig.TingkatLevelKelulusan = encodeTingkatLevels(payload.TingkatLevelKelulusan)
		konfig.KriteriaPenilaian = encodedKriteria
		konfig.Aktif = aktif
		if payload.AktifSambungAyat != nil {
			konfig.AktifSambungAyat = *payload.AktifSambungAyat
		}
		if payload.TahsinSkorMin != nil && payload.TahsinSkorMaks != nil && *payload.TahsinSkorMaks > *payload.TahsinSkorMin {
			konfig.TahsinSkorMin = *payload.TahsinSkorMin
			konfig.TahsinSkorMaks = *payload.TahsinSkorMaks
		} else {
			if konfig.TahsinSkorMin <= 0 {
				konfig.TahsinSkorMin = 1
			}
			if konfig.TahsinSkorMaks <= konfig.TahsinSkorMin {
				konfig.TahsinSkorMaks = 100
			}
		}
		if err := database.DB.Save(&konfig).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal menyimpan konfigurasi nilai tahfiz", err)
			return
		}
	}

	if jenisPenilaian == jenisPenilaianKelulusan {
		// Pastikan baris semester pada periode yang sama tidak menyimpan kriteria usang yang menimpa kriteria sekolah terbaru.
		_ = database.DB.Model(&models.KonfigurasiNilaiTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian <> ?", sekolahID, taID, semID, jenisPenilaianKelulusan).
			Update("kriteria_penilaian", encodedKriteria).Error
	}
	_ = nilai.SyncSchoolPredikats(database.DB, sekolahID, taID, semID)

	response.JSON(w, statusCode, toKonfigurasiNilaiTahfizResponse(konfig, totalSiswaKelulusan))
}

func sekolahIDFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["sekolah_id"])
}

func resolveTahsinMin(ptr *int, fallback int) int {
	if ptr != nil && *ptr >= 0 {
		return *ptr
	}
	return fallback
}

func resolveTahsinMaks(ptr *int, fallback int) int {
	if ptr != nil && *ptr > 0 {
		return *ptr
	}
	return fallback
}

func loadSchoolIndikatorsForPeriod(sekolahID, taID, semID int) ([]models.IndikatorTahfiz, int, float64) {
	var list []models.IndikatorTahfiz
	_ = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Order("urutan ASC, id ASC").
		Find(&list).Error
	if len(list) == 0 && !database.SchoolHasAlquranConfigInOtherPeriods(database.DB, sekolahID, taID, semID) {
		useV1 := database.ResolveDefaultUseV1ScaleForSekolah(database.DB, sekolahID)
		list, _ = database.EnsureDefaultIndikatorTahfizForPeriod(database.DB, sekolahID, taID, semID, useV1)
	}
	totalMaks := 0
	totalBobot := 0.0
	for _, ind := range list {
		if ind.Aktif {
			totalMaks += ind.SkorMaks
			totalBobot += ind.BobotPersen
		}
	}
	return list, totalMaks, models.Round2(totalBobot)
}

func loadSchoolIndikatorsForResponse(sekolahID, taID int) ([]models.IndikatorTahfiz, int) {
	list, totalMaks, _ := loadSchoolIndikatorsForPeriod(sekolahID, taID, database.ResolveDefaultSemesterID(database.DB, taID))
	return list, totalMaks
}

func toKonfigurasiNilaiTahfizResponse(konfig models.KonfigurasiNilaiTahfiz, totalSiswa int64) konfigurasiNilaiTahfizResponse {
	indikators, totalMaks, totalBobot := loadSchoolIndikatorsForPeriod(konfig.SekolahID, konfig.TahunAjaranID, konfig.SemesterID)
	isConfigured := len(indikators) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, konfig.SekolahID, konfig.TahunAjaranID, konfig.SemesterID)
	tahsinMin := konfig.TahsinSkorMin
	if tahsinMin <= 0 {
		tahsinMin = 1
	}
	tahsinMaks := konfig.TahsinSkorMaks
	if tahsinMaks <= tahsinMin {
		tahsinMaks = 100
	}
	return konfigurasiNilaiTahfizResponse{
		ID:                     konfig.ID,
		SekolahID:              konfig.SekolahID,
		TahunAjaranID:          konfig.TahunAjaranID,
		SemesterID:             konfig.SemesterID,
		IsConfigured:           isConfigured,
		JenisPenilaian:         konfig.JenisPenilaian,
		Pembagi:                konfig.Pembagi,
		JuzKelulusan:           konfig.JuzKelulusan,
		TingkatLevelKelulusan:  decodeTingkatLevels(konfig.TingkatLevelKelulusan),
		KriteriaPenilaian:      models.DecodeKriteria(konfig.KriteriaPenilaian),
		Aktif:                  konfig.Aktif,
		AktifSambungAyat:       konfig.AktifSambungAyat,
		TahsinSkorMin:          tahsinMin,
		TahsinSkorMaks:         tahsinMaks,
		IndikatorTahfiz:        indikators,
		TotalSkorMaksPerMateri: totalMaks,
		TotalBobotPersen:       totalBobot,
		TotalSiswaKelulusan:    totalSiswa,
		AvailableSourceYears:   database.ListAvailableSourcePeriodsForSchool(database.DB, konfig.SekolahID, konfig.TahunAjaranID, konfig.SemesterID),
	}
}

func encodeTingkatLevels(levels []int) string {
	cleaned := make([]int, 0, len(levels))
	seen := make(map[int]bool)
	for _, level := range levels {
		if level <= 0 || seen[level] {
			continue
		}
		seen[level] = true
		cleaned = append(cleaned, level)
	}
	data, err := json.Marshal(cleaned)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func decodeTingkatLevels(raw string) []int {
	if raw == "" {
		return []int{}
	}
	var levels []int
	if err := json.Unmarshal([]byte(raw), &levels); err != nil {
		return []int{}
	}
	return levels
}
