package konfigurasiTahsin

import (
	"encoding/json"
	"errors"
	"io"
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
}

var (
	ensureTahsinMutex  sync.Mutex
	ensuredTahsinCache sync.Map
)

type indikatorPayload struct {
	TahunAjaranID int    `json:"tahun_ajaran_id"`
	Jilid         int    `json:"jilid" validate:"required,gte=1,lte=6"`
	Kode          string `json:"kode" validate:"required"`
	Indikator     string `json:"indikator" validate:"required"`
	Urutan        int    `json:"urutan"`
	Aktif         *bool  `json:"aktif"`
}

type jilidPayload struct {
	TahunAjaranID     int    `json:"tahun_ajaran_id"`
	NamaJilid         string `json:"nama_jilid"`
	Fokus             string `json:"fokus"`
	KriteriaKelulusan string `json:"kriteria_kelulusan"`
	Urutan            int    `json:"urutan"`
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

type DefaultJilidData = database.DefaultTahsinJilidData
type DefaultIndikatorData = database.DefaultTahsinIndikatorData

func GetDefaultTahsinTemplates() []DefaultJilidData {
	return database.GetDefaultTahsinTemplatesData()
}

// EnsureDefaultTahsinTemplate memeriksa dan menginisialisasi template jilid dan indikator bila sekolah belum punya konfigurasi di tahun ajaran lain.
func EnsureDefaultTahsinTemplate(sekolahID int, taIDs ...int) error {
	db := database.DB
	if db == nil || sekolahID <= 0 {
		return nil
	}

	taID := database.ResolveTahunAjaranIDFromRequest(db, 0)
	if len(taIDs) > 0 {
		taID = taIDs[0]
	}

	cacheKey := ensureTahsinCacheKey{db: db, sekolahID: sekolahID, taID: taID}
	if _, ok := ensuredTahsinCache.Load(cacheKey); ok {
		return nil
	}

	ensureTahsinMutex.Lock()
	defer ensureTahsinMutex.Unlock()

	if _, ok := ensuredTahsinCache.Load(cacheKey); ok {
		return nil
	}
	if database.SchoolHasAlquranConfigInOtherYears(db, sekolahID, taID) {
		ensuredTahsinCache.Store(cacheKey, struct{}{})
		return nil
	}
	if err := database.EnsureDefaultTahsinForYear(db, sekolahID, taID); err != nil {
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

	taID := resolveTaID(r, 0)
	_ = EnsureDefaultTahsinTemplate(sekolahID, taID)

	query := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID)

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
	taID := resolveTaID(r, payload.TahunAjaranID)

	// Pastikan kode unik per sekolah & tahun ajaran
	var duplicateCount int64
	database.DB.Model(&models.IndikatorTahsin{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND kode = ?", sekolahID, taID, payload.Kode).
		Count(&duplicateCount)
	if duplicateCount > 0 {
		response.Error(w, http.StatusConflict, "Kode indikator '"+payload.Kode+"' sudah digunakan pada tahun ajaran ini", errors.New("duplicate kode"))
		return
	}

	if payload.Urutan == 0 {
		var maxUrutan int
		database.DB.Model(&models.IndikatorTahsin{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jilid = ?", sekolahID, taID, payload.Jilid).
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
		Jilid:         payload.Jilid,
		Kode:          payload.Kode,
		Indikator:     payload.Indikator,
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
				Where("sekolah_id = ? AND tahun_ajaran_id = ? AND kode = ? AND id != ?", existing.SekolahID, existing.TahunAjaranID, trimmedKode, existing.ID).
				Count(&duplicateCount)
			if duplicateCount > 0 {
				response.Error(w, http.StatusConflict, "Kode indikator '"+trimmedKode+"' sudah digunakan pada tahun ajaran ini", errors.New("duplicate kode"))
				return
			}
			existing.Kode = trimmedKode
		}
	}

	trimmedIndikator := strings.TrimSpace(payload.Indikator)
	if trimmedIndikator != "" {
		existing.Indikator = trimmedIndikator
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

	taID := resolveTaID(r, 0)
	_ = EnsureDefaultTahsinTemplate(sekolahID, taID)

	var list []models.JilidTahsin
	if err := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Order("jilid ASC").Find(&list).Error; err != nil {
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
	taID := resolveTaID(r, payload.TahunAjaranID)

	var existing models.JilidTahsin
	err = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jilid = ?", sekolahID, taID, jilidNum).First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			_ = EnsureDefaultTahsinTemplate(sekolahID, taID)
			err = database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jilid = ?", sekolahID, taID, jilidNum).First(&existing).Error
			if err != nil {
				response.Error(w, http.StatusNotFound, "Data jilid pada tahun ajaran ini belum diinisialisasi", err)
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

	taID := resolveTaID(r, 0)
	db := database.DB
	cacheKey := ensureTahsinCacheKey{db: db, sekolahID: sekolahID, taID: taID}
	ensureTahsinMutex.Lock()
	defer ensureTahsinMutex.Unlock()
	ensuredTahsinCache.Delete(cacheKey)

	// Hapus jilid dan indikator pada tahun ajaran terkait untuk sekolah ini
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Delete(&models.IndikatorTahsin{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus indikator tahsin", err)
		return
	}
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Delete(&models.JilidTahsin{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus jilid tahsin", err)
		return
	}

	if err := database.EnsureDefaultTahsinForYear(db, sekolahID, taID); err != nil {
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
