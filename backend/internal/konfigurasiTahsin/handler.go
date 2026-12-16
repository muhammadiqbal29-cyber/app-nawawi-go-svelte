package konfigurasiTahsin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/middleware"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

type ensureTahsinCacheKey struct {
	db        *gorm.DB
	sekolahID int
	taID      int
	semID     int
}

var (
	ensureTahsinMutex  sync.Mutex
	ensuredTahsinCache sync.Map
)

type indikatorPayload struct {
	TahunAjaranID int      `json:"tahun_ajaran_id"`
	SemesterID    int      `json:"semester_id"`
	Jilid         int      `json:"jilid" validate:"required,gte=1,lte=6"`
	Kode          string   `json:"kode" validate:"required"`
	Indikator     string   `json:"indikator" validate:"required"`
	BobotPersen   *float64 `json:"bobot_persen"`
	Urutan        int      `json:"urutan"`
	Aktif         *bool    `json:"aktif"`
}

type jilidPayload struct {
	TahunAjaranID     int    `json:"tahun_ajaran_id"`
	SemesterID        int    `json:"semester_id"`
	NamaJilid         string `json:"nama_jilid"`
	Fokus             string `json:"fokus"`
	KriteriaKelulusan string `json:"kriteria_kelulusan"`
	Urutan            int    `json:"urutan"`
}

type tahsinBobotWeightItem struct {
	ID          int     `json:"id"`
	BobotPersen float64 `json:"bobot_persen"`
}

type tahsinBobotBatchPayload struct {
	TahunAjaranID int                     `json:"tahun_ajaran_id"`
	SemesterID    int                     `json:"semester_id"`
	Jilid         int                     `json:"jilid"`
	AutoBalance   bool                    `json:"auto_balance"`
	Weights       []tahsinBobotWeightItem `json:"weights"`
}

func resolveTaID(r *http.Request, explicitID int) int {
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

func resolvePeriod(r *http.Request, explicitTA, explicitSem int) (int, int) {
	taID := resolveTaID(r, explicitTA)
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

type DefaultJilidData = database.DefaultTahsinJilidData
type DefaultIndikatorData = database.DefaultTahsinIndikatorData

func GetDefaultTahsinTemplates() []DefaultJilidData {
	return database.GetDefaultTahsinTemplatesData()
}

// EnsureDefaultTahsinTemplate memeriksa dan menginisialisasi template jilid dan indikator bila sekolah belum punya konfigurasi di periode lain.
// Variadic periodIDs opsional menerima (taID) atau (taID, semID).
func EnsureDefaultTahsinTemplate(sekolahID int, periodIDs ...int) error {
	db := database.DB
	if db == nil || sekolahID <= 0 {
		return nil
	}

	taID := database.ResolveTahunAjaranIDFromRequest(db, 0)
	if len(periodIDs) > 0 {
		taID = periodIDs[0]
	}
	semID := database.ResolveDefaultSemesterID(db, taID)
	if len(periodIDs) > 1 {
		semID = database.ResolveSemesterIDFromRequest(db, taID, periodIDs[1])
	}

	cacheKey := ensureTahsinCacheKey{db: db, sekolahID: sekolahID, taID: taID, semID: semID}
	if _, ok := ensuredTahsinCache.Load(cacheKey); ok {
		return nil
	}

	ensureTahsinMutex.Lock()
	defer ensureTahsinMutex.Unlock()

	if _, ok := ensuredTahsinCache.Load(cacheKey); ok {
		return nil
	}
	if database.SchoolHasAlquranConfigInOtherPeriods(db, sekolahID, taID, semID) {
		ensuredTahsinCache.Store(cacheKey, struct{}{})
		return nil
	}
	if err := database.EnsureDefaultTahsinForPeriod(db, sekolahID, taID, semID); err != nil {
		return err
	}
	ensuredTahsinCache.Store(cacheKey, struct{}{})
	return nil
}

// GetIndikatorTahsinHandler mengambil daftar indikator penilaian tahsin
func GetIndikatorTahsinHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	taID, semID := resolvePeriod(r, 0, 0)
	_ = EnsureDefaultTahsinTemplate(sekolahID, taID, semID)

	query := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID)

	if jilidStr := r.URL.Query().Get("jilid"); jilidStr != "" {
		if j, err := strconv.Atoi(jilidStr); err == nil && j >= 1 && j <= 6 {
			query = query.Where("jilid = ?", j)
		}
	}

	if aktifStr := r.URL.Query().Get("aktif"); aktifStr == "true" {
		query = query.Where("aktif = ?", true)
	}

	var indikatorList []models.IndikatorTahsin
	if err := query.Order("jilid ASC, urutan ASC, id ASC").Find(&indikatorList).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar indikator tahsin", err)
		return
	}

	response.JSON(w, http.StatusOK, indikatorList)
}

// CreateIndikatorTahsinHandler menambah indikator penilaian tahsin baru
func CreateIndikatorTahsinHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	var payload indikatorPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	payload.Kode = strings.TrimSpace(payload.Kode)
	payload.Indikator = strings.TrimSpace(payload.Indikator)
	taID, semID := resolvePeriod(r, payload.TahunAjaranID, payload.SemesterID)

	bobot := 0.0
	if payload.BobotPersen != nil {
		if *payload.BobotPersen < 0 || *payload.BobotPersen > 100 {
			response.Error(w, http.StatusBadRequest, "Bobot persen harus berada pada rentang 0 sampai 100", nil)
			return
		}
		bobot = models.Round2(*payload.BobotPersen)
	}

	// Pastikan kode unik per sekolah, tahun ajaran, dan semester
	var duplicateCount int64
	database.DB.Model(&models.IndikatorTahsin{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND kode = ?", sekolahID, taID, semID, payload.Kode).
		Count(&duplicateCount)
	if duplicateCount > 0 {
		response.Error(w, http.StatusConflict, "Kode indikator '"+payload.Kode+"' sudah digunakan pada periode ini", errors.New("duplicate kode"))
		return
	}

	if payload.Urutan == 0 {
		var maxUrutan int
		database.DB.Model(&models.IndikatorTahsin{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolahID, taID, semID, payload.Jilid).
			Select("COALESCE(MAX(urutan), 0)").
			Scan(&maxUrutan)
		payload.Urutan = maxUrutan + 1
	}

	defaultAktif := true
	if payload.Aktif == nil {
		payload.Aktif = &defaultAktif
	}

	item := models.IndikatorTahsin{
		SekolahID:     sekolahID,
		TahunAjaranID: taID,
		SemesterID:    semID,
		Jilid:         payload.Jilid,
		Kode:          payload.Kode,
		Indikator:     payload.Indikator,
		BobotPersen:   bobot,
		Urutan:        payload.Urutan,
		Aktif:         *payload.Aktif,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan indikator tahsin", err)
		return
	}

	logger.LogGuruAction(r.Context(), sekolahID, "Konfigurasi Tahsin", "Tambah Indikator", "Menambah indikator tahsin: "+item.Kode+" ("+item.Indikator+")", r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusCreated, item)
}

// UpdateIndikatorTahsinHandler mengedit indikator tahsin
func UpdateIndikatorTahsinHandler(w http.ResponseWriter, r *http.Request) {
	id, err := idFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID indikator tidak valid", err)
		return
	}

	var existing models.IndikatorTahsin
	if err := database.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Indikator tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil indikator", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, existing.SekolahID) {
		return
	}

	var payload indikatorPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if payload.Jilid != 0 && (payload.Jilid < 1 || payload.Jilid > 6) {
		response.Error(w, http.StatusBadRequest, "Nomor jilid harus antara 1 sampai 6", nil)
		return
	}

	trimmedKode := strings.TrimSpace(payload.Kode)
	if trimmedKode != "" {
		if trimmedKode != existing.Kode {
			var duplicateCount int64
			database.DB.Model(&models.IndikatorTahsin{}).
				Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND kode = ? AND id != ?", existing.SekolahID, existing.TahunAjaranID, existing.SemesterID, trimmedKode, existing.ID).
				Count(&duplicateCount)
			if duplicateCount > 0 {
				response.Error(w, http.StatusConflict, "Kode indikator '"+trimmedKode+"' sudah digunakan pada periode ini", errors.New("duplicate kode"))
				return
			}
			existing.Kode = trimmedKode
		}
	}

	trimmedIndikator := strings.TrimSpace(payload.Indikator)
	if trimmedIndikator != "" {
		existing.Indikator = trimmedIndikator
	}

	if payload.BobotPersen != nil {
		if *payload.BobotPersen < 0 || *payload.BobotPersen > 100 {
			response.Error(w, http.StatusBadRequest, "Bobot persen harus berada pada rentang 0 sampai 100", nil)
			return
		}
		existing.BobotPersen = models.Round2(*payload.BobotPersen)
	}

	if payload.Jilid >= 1 && payload.Jilid <= 6 {
		existing.Jilid = payload.Jilid
	}

	if payload.Urutan > 0 {
		existing.Urutan = payload.Urutan
	}

	if payload.Aktif != nil {
		existing.Aktif = *payload.Aktif
	}

	if err := database.DB.Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui indikator tahsin", err)
		return
	}

	logger.LogGuruAction(r.Context(), existing.SekolahID, "Konfigurasi Tahsin", "Update Indikator", "Memperbarui indikator tahsin: "+existing.Kode, r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, existing)
}

// DeleteIndikatorTahsinHandler menghapus indikator tahsin
func DeleteIndikatorTahsinHandler(w http.ResponseWriter, r *http.Request) {
	id, err := idFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID indikator tidak valid", err)
		return
	}

	var existing models.IndikatorTahsin
	if err := database.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Indikator tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data indikator", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, existing.SekolahID) {
		return
	}

	if err := database.DB.Delete(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus indikator tahsin", err)
		return
	}

	logger.LogGuruAction(r.Context(), existing.SekolahID, "Konfigurasi Tahsin", "Hapus Indikator", "Menghapus indikator tahsin: "+existing.Kode, r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, map[string]string{"message": "Indikator berhasil dihapus"})
}

// GetJilidTahsinHandler mengambil daftar konfigurasi jilid tahsin 1-6
func GetJilidTahsinHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	taID, semID := resolvePeriod(r, 0, 0)
	_ = EnsureDefaultTahsinTemplate(sekolahID, taID, semID)

	var list []models.JilidTahsin
	if err := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).Order("jilid ASC").Find(&list).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data jilid tahsin", err)
		return
	}

	response.JSON(w, http.StatusOK, list)
}

// UpdateJilidTahsinHandler memperbarui fokus dan kriteria kelulusan tiap jilid
func UpdateJilidTahsinHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	vars := mux.Vars(r)
	jilidNum, err := strconv.Atoi(vars["jilid"])
	if err != nil || jilidNum < 1 || jilidNum > 6 {
		response.Error(w, http.StatusBadRequest, "Nomor jilid tidak valid (1-6)", err)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	var payload jilidPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}
	taID, semID := resolvePeriod(r, payload.TahunAjaranID, payload.SemesterID)

	var existing models.JilidTahsin
	err = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolahID, taID, semID, jilidNum).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = EnsureDefaultTahsinTemplate(sekolahID, taID, semID)
			err = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolahID, taID, semID, jilidNum).First(&existing).Error
			if err != nil {
				response.Error(w, http.StatusNotFound, "Data jilid pada periode ini belum diinisialisasi", err)
				return
			}
		} else {
			response.Error(w, http.StatusInternalServerError, "Gagal mengambil data jilid", err)
			return
		}
	}

	var rawFields map[string]json.RawMessage
	_ = json.Unmarshal(bodyBytes, &rawFields)

	if _, hasNama := rawFields["nama_jilid"]; hasNama && strings.TrimSpace(payload.NamaJilid) != "" {
		existing.NamaJilid = strings.TrimSpace(payload.NamaJilid)
	}
	if _, hasFokus := rawFields["fokus"]; hasFokus {
		existing.Fokus = strings.TrimSpace(payload.Fokus)
	}
	if _, hasKriteria := rawFields["kriteria_kelulusan"]; hasKriteria {
		existing.KriteriaKelulusan = strings.TrimSpace(payload.KriteriaKelulusan)
	}

	if err := database.DB.Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui data jilid tahsin", err)
		return
	}

	logger.LogGuruAction(r.Context(), sekolahID, "Konfigurasi Tahsin", "Update Jilid", "Memperbarui info jilid "+strconv.Itoa(jilidNum), r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, existing)
}

// UpdateTahsinIndikatorBobotBatchHandler memperbarui bobot persen indikator Tahsin per jilid (total 100%)
// serta menyelaraskan nilai akhir dan predikat siswa di periode (TA, Semester) yang sama saja.
func UpdateTahsinIndikatorBobotBatchHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	var payload tahsinBobotBatchPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}
	if payload.Jilid < 1 || payload.Jilid > 6 {
		response.Error(w, http.StatusBadRequest, "Nomor jilid harus antara 1 sampai 6", nil)
		return
	}

	taID, semID := resolvePeriod(r, payload.TahunAjaranID, payload.SemesterID)

	var allInds []models.IndikatorTahsin
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolahID, taID, semID, payload.Jilid).
		Order("urutan ASC, id ASC").
		Find(&allInds).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil indikator tahsin", err)
		return
	}
	if len(allInds) == 0 {
		response.Error(w, http.StatusNotFound, "Belum ada indikator Tahsin untuk jilid tersebut pada periode ini", nil)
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
		var activeIndices []int
		for i, ind := range allInds {
			if ind.Aktif {
				activeIndices = append(activeIndices, i)
			} else {
				allInds[i].BobotPersen = 0
			}
		}
		if len(activeIndices) == 0 {
			response.Error(w, http.StatusBadRequest, "Minimal harus ada 1 indikator aktif untuk dibagi rata 100%", nil)
			return
		}
		equal := models.EqualWeightsForCount(len(activeIndices))
		for k, idx := range activeIndices {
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
			response.Error(w, http.StatusBadRequest, fmt.Sprintf("Total bobot indikator aktif Jilid %d harus 100%% (saat ini %.2f%%)", payload.Jilid, models.Round2(activeSum)), nil)
			return
		}
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		activeByKode := make(map[string]models.IndikatorTahsin, len(allInds))
		activeTotalBobot := 0.0
		activeCount := 0
		for i := range allInds {
			if err := tx.Model(&models.IndikatorTahsin{}).Where("id = ?", allInds[i].ID).Update("bobot_persen", allInds[i].BobotPersen).Error; err != nil {
				return err
			}
			if allInds[i].Aktif {
				activeByKode[allInds[i].Kode] = allInds[i]
				activeTotalBobot += allInds[i].BobotPersen
				activeCount++
			}
		}

		// Ambil kriteria predikat Al-Qur'an untuk sekolah/periode terkait
		kriteria := models.GetDefaultKriteria()
		var konfig models.KonfigurasiNilaiTahfiz
		if errCfg := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolahID, taID, semID, "kelulusan").First(&konfig).Error; errCfg == nil {
			kriteria = models.DecodeKriteria(konfig.KriteriaPenilaian)
		}

		// Sinkronkan hanya NilaiTahsin pada periode & jilid yang sama (periode lama tetap utuh)
		var headers []models.NilaiTahsin
		if err := tx.Preload("Details").
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolahID, taID, semID, payload.Jilid).
			Find(&headers).Error; err != nil {
			return err
		}
		for i := range headers {
			h := &headers[i]
			items := make([]models.WeightedScoreItem, 0, len(h.Details))
			countFilled := 0
			for j := range h.Details {
				d := &h.Details[j]
				if d.Nilai != nil {
					countFilled++
				}
				if matchedInd, ok := activeByKode[d.Kode]; ok {
					d.BobotPersen = matchedInd.BobotPersen
					indIDCopy := matchedInd.ID
					d.IndikatorTahsinID = &indIDCopy
					if err := tx.Model(&models.NilaiTahsinDetail{}).Where("id = ?", d.ID).Updates(map[string]interface{}{
						"bobot_persen":        d.BobotPersen,
						"indikator_tahsin_id": indIDCopy,
					}).Error; err != nil {
						return err
					}
				}
				dMaks := d.SkorMaks
				if dMaks <= 0 {
					dMaks = h.SkorMaks
				}
				if dMaks <= 0 {
					dMaks = 5
				}
				items = append(items, models.WeightedScoreItem{
					Skor:        d.Nilai,
					SkorMaks:    dMaks,
					BobotPersen: d.BobotPersen,
				})
			}

			eval := models.EvaluateWeightedItems(items, activeTotalBobot)
			divisorCount := activeCount
			if divisorCount <= 0 {
				divisorCount = len(h.Details)
			}
			skorMaksHeader := h.SkorMaks
			if skorMaksHeader <= 0 {
				skorMaksHeader = 5
			}
			totalBobot := eval.TotalBobot
			if totalBobot <= 0 {
				totalBobot = models.Round2(activeTotalBobot)
			}
			nilaiAkhir := 0.0
			predikat := "-"
			if countFilled > 0 {
				nilaiAkhir = eval.NilaiPersen
				predikat = models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
			}
			if err := tx.Model(&models.NilaiTahsin{}).Where("id = ?", h.ID).Updates(map[string]interface{}{
				"jumlah_indikator": countFilled,
				"total_poin":       eval.TotalPoin,
				"total_maks_poin":  divisorCount * skorMaksHeader,
				"total_bobot":      totalBobot,
				"nilai_akhir":      nilaiAkhir,
				"predikat":         predikat,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan bobot indikator tahsin", err)
		return
	}

	logger.LogGuruAction(r.Context(), sekolahID, "Konfigurasi Tahsin", "Update Bobot", "Memperbarui bobot persen indikator Jilid "+strconv.Itoa(payload.Jilid), r.RemoteAddr, r.UserAgent())

	totalBobot := 0.0
	for _, ind := range allInds {
		if ind.Aktif {
			totalBobot += ind.BobotPersen
		}
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":     "Bobot indikator tahsin berhasil disimpan",
		"jilid":       payload.Jilid,
		"total_bobot": models.Round2(totalBobot),
		"indikator":   allInds,
	})
}

// ResetTemplateTahsinHandler mengembalikan konfigurasi indikator dan jilid ke template standar
func ResetTemplateTahsinHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	taID, semID := resolvePeriod(r, 0, 0)
	db := database.DB
	cacheKey := ensureTahsinCacheKey{db: db, sekolahID: sekolahID, taID: taID, semID: semID}
	ensureTahsinMutex.Lock()
	defer ensureTahsinMutex.Unlock()
	ensuredTahsinCache.Delete(cacheKey)

	// Hapus jilid dan indikator pada periode terkait untuk sekolah ini
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).Delete(&models.IndikatorTahsin{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus indikator tahsin", err)
		return
	}
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).Delete(&models.JilidTahsin{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus jilid tahsin", err)
		return
	}

	if err := database.EnsureDefaultTahsinForPeriod(db, sekolahID, taID, semID); err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menginisialisasi template tahsin", err)
		return
	}
	ensuredTahsinCache.Store(cacheKey, struct{}{})

	logger.LogGuruAction(r.Context(), sekolahID, "Konfigurasi Tahsin", "Reset Template", "Mengembalikan indikator tahsin ke template standar", r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, map[string]string{"message": "Indikator tahsin berhasil direset ke template standar"})
}

func sekolahIDFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["sekolah_id"])
}

func idFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["id"])
}
