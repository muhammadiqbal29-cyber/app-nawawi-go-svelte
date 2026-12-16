package konfigurasiTahfiz

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/middleware"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/nilai"
	"siakad-nawawi-be/internal/response"
)

type indikatorTahfizPayload struct {
	TahunAjaranID int      `json:"tahun_ajaran_id"`
	SemesterID    int      `json:"semester_id"`
	Kode          string   `json:"kode"`
	Nama          string   `json:"nama"`
	SkorMin       *int     `json:"skor_min"`
	SkorMaks      int      `json:"skor_maks"`
	BobotPersen   *float64 `json:"bobot_persen"`
	Urutan        int      `json:"urutan"`
	Aktif         *bool    `json:"aktif"`
}

type tahfizBobotWeightItem struct {
	ID          int     `json:"id"`
	BobotPersen float64 `json:"bobot_persen"`
}

type tahfizBobotBatchPayload struct {
	TahunAjaranID int                     `json:"tahun_ajaran_id"`
	SemesterID    int                     `json:"semester_id"`
	AutoBalance   bool                    `json:"auto_balance"`
	Weights       []tahfizBobotWeightItem `json:"weights"`
}

type alquranPengaturanPayload struct {
	TahunAjaranID    int   `json:"tahun_ajaran_id"`
	SemesterID       int   `json:"semester_id"`
	AktifSambungAyat *bool `json:"aktif_sambung_ayat"`
	TahsinSkorMin    *int  `json:"tahsin_skor_min"`
	TahsinSkorMaks   *int  `json:"tahsin_skor_maks"`
}

type copyAlquranConfigPayload struct {
	SourceTahunAjaranID int  `json:"source_tahun_ajaran_id"`
	SourceSemesterID    int  `json:"source_semester_id"`
	TargetTahunAjaranID int  `json:"target_tahun_ajaran_id"`
	TargetSemesterID    int  `json:"target_semester_id"`
	ReplaceExisting     bool `json:"replace_existing"`
}

type initTemplateAlquranPayload struct {
	TahunAjaranID int `json:"tahun_ajaran_id"`
	SemesterID    int `json:"semester_id"`
}

type siswaTerdataStats struct {
	Tahfiz int64 `json:"tahfiz"`
	Tasmi  int64 `json:"tasmi"`
	Tahsin int64 `json:"tahsin"`
	Total  int64 `json:"total"`
}

func slugifyKodeIndikator(raw string) string {
	var b strings.Builder
	prevUnderscore := false
	for _, r := range strings.ToLower(strings.TrimSpace(raw)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevUnderscore = false
		} else if !prevUnderscore && b.Len() > 0 {
			b.WriteByte('_')
			prevUnderscore = true
		}
	}
	res := strings.Trim(b.String(), "_")
	if len(res) > 40 {
		res = res[:40]
	}
	if res == "" {
		return "indikator"
	}
	return res
}

func generateUniqueIndikatorKodeForPeriod(db *gorm.DB, sekolahID, taID, semID int, baseRaw string) string {
	base := slugifyKodeIndikator(baseRaw)
	candidate := base
	for suffix := 2; suffix <= 100; suffix++ {
		var count int64
		db.Model(&models.IndikatorTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND kode = ?", sekolahID, taID, semID, candidate).
			Count(&count)
		if count == 0 {
			return candidate
		}
		candidate = fmt.Sprintf("%s_%d", base, suffix)
	}
	return fmt.Sprintf("%s_%d", base, 999)
}

func countSiswaTerdataAlquran(sekolahID, taID, semID int) siswaTerdataStats {
	uniqAll := make(map[int]struct{})
	countTable := func(model interface{}, cond string) int64 {
		var ids []int
		query := database.DB.Model(model).
			Where("sekolah_id = ? AND "+cond, sekolahID)
		if taID > 0 {
			query = query.Where("tahun_ajaran_id = ?", taID)
		}
		if semID > 0 {
			query = query.Where("semester_id = ?", semID)
		}
		query.Distinct("siswa_id").Pluck("siswa_id", &ids)
		for _, id := range ids {
			uniqAll[id] = struct{}{}
		}
		return int64(len(ids))
	}

	tahfizCnt := countTable(&models.NilaiTahfiz{}, "(jumlah_materi > 0 OR nilai_akhir > 0)")
	tasmiCnt := countTable(&models.NilaiTasmi{}, "(jumlah_materi > 0 OR nilai_akhir > 0)")
	tahsinCnt := countTable(&models.NilaiTahsin{}, "(jumlah_indikator > 0 OR nilai_akhir > 0)")
	return siswaTerdataStats{
		Tahfiz: tahfizCnt,
		Tasmi:  tasmiCnt,
		Tahsin: tahsinCnt,
		Total:  int64(len(uniqAll)),
	}
}

func resolveSchoolAlquranToggles(sekolahID, taID, semID int) (aktifSambung bool, tahsinMin int, tahsinMaks int) {
	tahsinMin = 1
	tahsinMaks = 100
	var konfig models.KonfigurasiNilaiTahfiz
	q := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolahID, taID, semID, jenisPenilaianKelulusan)
	if err := q.First(&konfig).Error; err == nil {
		aktifSambung = konfig.AktifSambungAyat
		if konfig.TahsinSkorMin > 0 {
			tahsinMin = konfig.TahsinSkorMin
		}
		if konfig.TahsinSkorMaks > tahsinMin {
			tahsinMaks = konfig.TahsinSkorMaks
		}
	}
	return aktifSambung, tahsinMin, tahsinMaks
}

func buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, taID, semID int, onlyActive bool) map[string]interface{} {
	indikators, totalMaks, totalBobot := loadSchoolIndikatorsForPeriod(sekolahID, taID, semID)
	isConfigured := len(indikators) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, sekolahID, taID, semID)
	if onlyActive {
		filtered := make([]models.IndikatorTahfiz, 0, len(indikators))
		for _, item := range indikators {
			if item.Aktif {
				filtered = append(filtered, item)
			}
		}
		indikators = filtered
	}
	aktifSambung, tahsinMin, tahsinMaks := resolveSchoolAlquranToggles(sekolahID, taID, semID)
	stats := countSiswaTerdataAlquran(sekolahID, taID, semID)

	return map[string]interface{}{
		"sekolah_id":                 sekolahID,
		"tahun_ajaran_id":            taID,
		"semester_id":                semID,
		"is_configured":              isConfigured,
		"indikator":                  indikators,
		"total_skor_maks_per_materi": totalMaks,
		"total_bobot_persen":         totalBobot,
		"aktif_sambung_ayat":         aktifSambung,
		"tahsin_skor_min":            tahsinMin,
		"tahsin_skor_maks":           tahsinMaks,
		"total_siswa_terdata":        stats,
		"available_source_years":     database.ListAvailableSourcePeriodsForSchool(database.DB, sekolahID, taID, semID),
	}
}

func buildIndikatorTahfizResponsePayload(sekolahID, taID int, onlyActive bool) map[string]interface{} {
	return buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, taID, database.ResolveDefaultSemesterID(database.DB, taID), onlyActive)
}

// GetIndikatorTahfizHandler mengambil daftar indikator penilaian Tahfiz/Tasmi per sekolah, tahun ajaran, dan semester.
func GetIndikatorTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}
	taID, semID := resolvePeriodFromRequest(r, 0, 0)
	onlyActive := r.URL.Query().Get("aktif") == "true"

	response.JSON(w, http.StatusOK, buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, taID, semID, onlyActive))
}

// CreateIndikatorTahfizHandler menambah indikator penilaian Tahfiz/Tasmi baru (khusus Admin).
func CreateIndikatorTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload indikatorTahfizPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	nama := strings.TrimSpace(payload.Nama)
	if nama == "" {
		response.Error(w, http.StatusBadRequest, "Nama indikator wajib diisi", nil)
		return
	}

	skorMin := 0
	if payload.SkorMin != nil {
		skorMin = *payload.SkorMin
	}
	if skorMin < 0 {
		response.Error(w, http.StatusBadRequest, "Skor minimal tidak boleh kurang dari 0", nil)
		return
	}
	if payload.SkorMaks <= skorMin {
		response.Error(w, http.StatusBadRequest, "Skor maksimal harus lebih besar dari skor minimal", nil)
		return
	}
	bobot := 0.0
	if payload.BobotPersen != nil {
		if *payload.BobotPersen < 0 || *payload.BobotPersen > 100 {
			response.Error(w, http.StatusBadRequest, "Bobot persen harus berada pada rentang 0 sampai 100", nil)
			return
		}
		bobot = models.Round2(*payload.BobotPersen)
	}

	taID, semID := resolvePeriodFromRequest(r, payload.TahunAjaranID, payload.SemesterID)
	if !database.SchoolHasAlquranConfigInOtherPeriods(database.DB, sekolahID, taID, semID) {
		useV1 := database.ResolveDefaultUseV1ScaleForSekolah(database.DB, sekolahID)
		_, _ = database.EnsureDefaultIndikatorTahfizForPeriod(database.DB, sekolahID, taID, semID, useV1)
	}

	kodeInput := strings.TrimSpace(payload.Kode)
	if kodeInput == "" {
		kodeInput = nama
	}
	kode := generateUniqueIndikatorKodeForPeriod(database.DB, sekolahID, taID, semID, kodeInput)

	urutan := payload.Urutan
	if urutan <= 0 {
		var maxUrutan int
		database.DB.Model(&models.IndikatorTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
			Select("COALESCE(MAX(urutan), 0)").
			Scan(&maxUrutan)
		urutan = maxUrutan + 1
	}

	aktif := true
	if payload.Aktif != nil {
		aktif = *payload.Aktif
	}

	item := models.IndikatorTahfiz{
		SekolahID:     sekolahID,
		TahunAjaranID: taID,
		SemesterID:    semID,
		Kode:          kode,
		Nama:          nama,
		SkorMin:       skorMin,
		SkorMaks:      payload.SkorMaks,
		BobotPersen:   bobot,
		Urutan:        urutan,
		Aktif:         aktif,
	}
	if err := database.DB.Create(&item).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan indikator tahfiz", err)
		return
	}

	response.JSON(w, http.StatusCreated, item)
}

// UpdateIndikatorTahfizHandler memperbarui indikator penilaian Tahfiz/Tasmi (khusus Admin).
func UpdateIndikatorTahfizHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID indikator tidak valid", err)
		return
	}

	var existing models.IndikatorTahfiz
	if err := database.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Indikator tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data indikator", err)
		return
	}

	var payload indikatorTahfizPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	nama := strings.TrimSpace(payload.Nama)
	if nama == "" {
		response.Error(w, http.StatusBadRequest, "Nama indikator wajib diisi", nil)
		return
	}

	skorMin := existing.SkorMin
	if payload.SkorMin != nil {
		skorMin = *payload.SkorMin
	}
	if skorMin < 0 {
		response.Error(w, http.StatusBadRequest, "Skor minimal tidak boleh kurang dari 0", nil)
		return
	}

	skorMaks := payload.SkorMaks
	if skorMaks <= 0 {
		skorMaks = existing.SkorMaks
	}
	if skorMaks <= skorMin {
		response.Error(w, http.StatusBadRequest, "Skor maksimal harus lebih besar dari skor minimal", nil)
		return
	}

	nextAktif := existing.Aktif
	if payload.Aktif != nil {
		nextAktif = *payload.Aktif
	}

	if existing.Aktif && !nextAktif {
		var otherActive int64
		database.DB.Model(&models.IndikatorTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND id <> ? AND aktif = ?", existing.SekolahID, existing.TahunAjaranID, existing.SemesterID, existing.ID, true).
			Count(&otherActive)
		if otherActive == 0 {
			response.Error(w, http.StatusBadRequest, "Minimal harus ada 1 indikator aktif pada unit sekolah ini", nil)
			return
		}
	}

	if payload.BobotPersen != nil {
		if *payload.BobotPersen < 0 || *payload.BobotPersen > 100 {
			response.Error(w, http.StatusBadRequest, "Bobot persen harus berada pada rentang 0 sampai 100", nil)
			return
		}
		existing.BobotPersen = models.Round2(*payload.BobotPersen)
	}
	existing.Nama = nama
	existing.SkorMin = skorMin
	existing.SkorMaks = skorMaks
	if payload.Urutan > 0 {
		existing.Urutan = payload.Urutan
	}
	existing.Aktif = nextAktif

	if err := database.DB.Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui indikator tahfiz", err)
		return
	}

	response.JSON(w, http.StatusOK, existing)
}

// DeleteIndikatorTahfizHandler menghapus indikator tanpa merusak snapshot riwayat nilai siswa (khusus Admin).
func DeleteIndikatorTahfizHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID indikator tidak valid", err)
		return
	}

	var existing models.IndikatorTahfiz
	if err := database.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Indikator tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data indikator", err)
		return
	}

	if existing.Aktif {
		var otherActive int64
		database.DB.Model(&models.IndikatorTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND id <> ? AND aktif = ?", existing.SekolahID, existing.TahunAjaranID, existing.SemesterID, existing.ID, true).
			Count(&otherActive)
		if otherActive == 0 {
			response.Error(w, http.StatusBadRequest, "Tidak dapat menghapus satu-satunya indikator aktif pada unit sekolah ini", nil)
			return
		}
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		// Lepaskan referensi FK agar snapshot nama_indikator/skor_maks pada nilai lama tetap aman 100%
		_ = tx.Model(&models.NilaiTahfizDetailSkor{}).Where("indikator_id = ?", existing.ID).Update("indikator_id", nil).Error
		_ = tx.Model(&models.NilaiTasmiDetailSkor{}).Where("indikator_id = ?", existing.ID).Update("indikator_id", nil).Error
		_ = tx.Model(&models.SetoranTahfizHarianSkor{}).Where("indikator_id = ?", existing.ID).Update("indikator_id", nil).Error
		return tx.Delete(&models.IndikatorTahfiz{}, existing.ID).Error
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus indikator tahfiz", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Indikator berhasil dihapus",
		"id":      existing.ID,
	})
}

// UpdateTahfizIndikatorBobotBatchHandler mengatur bobot persen indikator Tahfiz/Tasmi per periode (total 100%)
// serta menyelaraskan nilai periode yang sama tanpa mengubah periode sebelumnya.
func UpdateTahfizIndikatorBobotBatchHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload tahfizBobotBatchPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	taID, semID := resolvePeriodFromRequest(r, payload.TahunAjaranID, payload.SemesterID)

	var allInds []models.IndikatorTahfiz
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Order("urutan ASC, id ASC").
		Find(&allInds).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar indikator tahfiz", err)
		return
	}
	if len(allInds) == 0 {
		response.Error(w, http.StatusNotFound, "Belum ada indikator Tahfiz pada periode ini", nil)
		return
	}

	weightByID := make(map[int]float64, len(payload.Weights))
	for _, wItem := range payload.Weights {
		if wItem.BobotPersen < 0 || wItem.BobotPersen > 100 {
			response.Error(w, http.StatusBadRequest, "Bobot persen indikator harus berada pada rentang 0 sampai 100", nil)
			return
		}
		weightByID[wItem.ID] = models.Round2(wItem.BobotPersen)
	}

	if payload.AutoBalance {
		var activeIdx []int
		for i, ind := range allInds {
			if ind.Aktif {
				activeIdx = append(activeIdx, i)
			} else {
				allInds[i].BobotPersen = 0
			}
		}
		if len(activeIdx) == 0 {
			response.Error(w, http.StatusBadRequest, "Minimal harus ada 1 indikator aktif untuk dibagi rata 100%", nil)
			return
		}
		equal := models.EqualWeightsForCount(len(activeIdx))
		for k, idx := range activeIdx {
			allInds[idx].BobotPersen = equal[k]
		}
	} else {
		activeSum := 0.0
		activeCount := 0
		for i, ind := range allInds {
			if nextVal, ok := weightByID[ind.ID]; ok {
				allInds[i].BobotPersen = nextVal
			}
			if allInds[i].Aktif {
				activeSum += allInds[i].BobotPersen
				activeCount++
			}
		}
		if activeCount == 0 {
			response.Error(w, http.StatusBadRequest, "Minimal harus ada 1 indikator aktif", nil)
			return
		}
		if math.Abs(activeSum-100.0) > 0.05 {
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Total bobot indikator aktif harus 100%% (saat ini %.2f%%)", models.Round2(activeSum)), nil)
			return
		}
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		for i := range allInds {
			if err := tx.Model(&models.IndikatorTahfiz{}).Where("id = ?", allInds[i].ID).Update("bobot_persen", allInds[i].BobotPersen).Error; err != nil {
				return err
			}
		}
		return nilai.SyncTahfizWeightsAndRecalculatePeriod(tx, sekolahID, taID, semID)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan bobot indikator tahfiz", err)
		return
	}

	res := buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, taID, semID, false)
	res["message"] = "Bobot indikator Tahfiz/Tasmi' berhasil disimpan"
	response.JSON(w, http.StatusOK, res)
}

// UpdateAlquranPengaturanAdminHandler mengatur Sambung Ayat & Skala Tahsin per unit sekolah & periode (khusus Admin).
func UpdateAlquranPengaturanAdminHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload alquranPengaturanPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}
	taID, semID := resolvePeriodFromRequest(r, payload.TahunAjaranID, payload.SemesterID)

	var konfig models.KonfigurasiNilaiTahfiz
	err = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolahID, taID, semID, jenisPenilaianKelulusan).First(&konfig).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		konfig = models.KonfigurasiNilaiTahfiz{
			SekolahID:             sekolahID,
			TahunAjaranID:         taID,
			SemesterID:            semID,
			JenisPenilaian:        jenisPenilaianKelulusan,
			Pembagi:               1,
			JuzKelulusan:          resolveDefaultKelulusanJuz(sekolahID),
			TingkatLevelKelulusan: "[]",
			KriteriaPenilaian:     models.EncodeKriteria(models.GetDefaultKriteria()),
			Aktif:                 true,
			TahsinSkorMin:         1,
			TahsinSkorMaks:        100,
		}
		if payload.AktifSambungAyat != nil {
			konfig.AktifSambungAyat = *payload.AktifSambungAyat
		}
		if payload.TahsinSkorMin != nil {
			konfig.TahsinSkorMin = *payload.TahsinSkorMin
		}
		if payload.TahsinSkorMaks != nil {
			konfig.TahsinSkorMaks = *payload.TahsinSkorMaks
		}
		if konfig.TahsinSkorMin < 0 || konfig.TahsinSkorMaks <= konfig.TahsinSkorMin {
			response.Error(w, http.StatusBadRequest, "Skala nilai Tahsin tidak valid (skor maksimal harus lebih besar dari skor minimal)", nil)
			return
		}
		if err := database.DB.Create(&konfig).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal menyimpan pengaturan Al-Qur'an", err)
			return
		}
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil pengaturan Al-Qur'an", err)
		return
	} else {
		if payload.AktifSambungAyat != nil {
			konfig.AktifSambungAyat = *payload.AktifSambungAyat
		}
		if payload.TahsinSkorMin != nil {
			konfig.TahsinSkorMin = *payload.TahsinSkorMin
		}
		if payload.TahsinSkorMaks != nil {
			konfig.TahsinSkorMaks = *payload.TahsinSkorMaks
		}
		if konfig.TahsinSkorMin < 0 || konfig.TahsinSkorMaks <= konfig.TahsinSkorMin {
			response.Error(w, http.StatusBadRequest, "Skala nilai Tahsin tidak valid (skor maksimal harus lebih besar dari skor minimal)", nil)
			return
		}
		if err := database.DB.Save(&konfig).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal menyimpan pengaturan Al-Qur'an", err)
			return
		}
	}

	// Sinkronkan toggle sambung ayat & skala tahsin pada baris semester di periode yang sama (jika ada)
	_ = database.DB.Model(&models.KonfigurasiNilaiTahfiz{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian <> ?", sekolahID, taID, semID, jenisPenilaianKelulusan).
		Updates(map[string]interface{}{
			"aktif_sambung_ayat": konfig.AktifSambungAyat,
			"tahsin_skor_min":    konfig.TahsinSkorMin,
			"tahsin_skor_maks":   konfig.TahsinSkorMaks,
		}).Error

	response.JSON(w, http.StatusOK, toKonfigurasiNilaiTahfizResponse(konfig, countSiswaKelulusan(sekolahID, taID, semID)))
}

// CopyAlquranConfigHandler menyalin indikator, pengaturan, jilid/indikator tahsin, dan materi tahfiz antar periode Tahun Ajaran & Semester (khusus Admin).
func CopyAlquranConfigHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload copyAlquranConfigPayload
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
			return
		}
	}
	if payload.SourceTahunAjaranID <= 0 {
		if v, errConv := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("source_tahun_ajaran_id"))); errConv == nil {
			payload.SourceTahunAjaranID = v
		}
	}
	if payload.SourceSemesterID <= 0 {
		if v, errConv := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("source_semester_id"))); errConv == nil {
			payload.SourceSemesterID = v
		}
	}
	if payload.TargetTahunAjaranID <= 0 {
		if v, errConv := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("target_tahun_ajaran_id"))); errConv == nil {
			payload.TargetTahunAjaranID = v
		}
	}
	if payload.TargetSemesterID <= 0 {
		if v, errConv := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("target_semester_id"))); errConv == nil {
			payload.TargetSemesterID = v
		}
	}

	if payload.SourceTahunAjaranID <= 0 || payload.TargetTahunAjaranID <= 0 {
		response.Error(w, http.StatusBadRequest, "Tahun ajaran sumber dan tujuan wajib dipilih", nil)
		return
	}

	srcSem := database.ResolveSemesterIDFromRequest(database.DB, payload.SourceTahunAjaranID, payload.SourceSemesterID)
	dstSem := database.ResolveSemesterIDFromRequest(database.DB, payload.TargetTahunAjaranID, payload.TargetSemesterID)

	if err := database.CopyAlquranConfigBetweenPeriods(
		database.DB,
		sekolahID,
		payload.SourceTahunAjaranID,
		srcSem,
		payload.TargetTahunAjaranID,
		dstSem,
		payload.ReplaceExisting,
	); err != nil {
		if strings.Contains(err.Error(), "sudah memiliki konfigurasi") {
			response.Error(w, http.StatusConflict, err.Error(), nil)
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	res := buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, payload.TargetTahunAjaranID, dstSem, false)
	res["message"] = "Konfigurasi Al-Qur'an berhasil disalin ke periode tujuan"
	response.JSON(w, http.StatusOK, res)
}

// InitTemplateAlquranYearHandler menginisialisasi template standar Al-Qur'an pada periode baru atas pilihan eksplisit Admin.
func InitTemplateAlquranYearHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload initTemplateAlquranPayload
	if r.Body != nil && r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
			return
		}
	}
	taID, semID := resolvePeriodFromRequest(r, payload.TahunAjaranID, payload.SemesterID)
	if taID <= 0 {
		response.Error(w, http.StatusBadRequest, "Tahun ajaran tidak valid", nil)
		return
	}
	if database.SchoolHasConfiguredAlquranPeriod(database.DB, sekolahID, taID, semID) {
		response.Error(w, http.StatusConflict, "Periode ini sudah memiliki konfigurasi indikator Al-Qur'an", nil)
		return
	}
	if err := database.InitDefaultAlquranConfigForPeriod(database.DB, sekolahID, taID, semID); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	res := buildIndikatorTahfizResponsePayloadForPeriod(sekolahID, taID, semID, false)
	res["message"] = "Template standar Al-Qur'an berhasil diterapkan pada periode ini"
	response.JSON(w, http.StatusOK, res)
}
