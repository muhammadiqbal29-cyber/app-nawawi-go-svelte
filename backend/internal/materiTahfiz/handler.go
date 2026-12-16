package materiTahfiz

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/middleware"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type materiPayload struct {
	TahunAjaranID int    `json:"tahun_ajaran_id"`
	SemesterID    int    `json:"semester_id"`
	NamaMateri    string `json:"nama_materi" validate:"required"`
	Juz           int    `json:"juz" validate:"gte=0,lte=30"`
	Urutan        int    `json:"urutan"`
	Aktif         *bool  `json:"aktif"`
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

// GetMateriTahfizHandler — admin: ambil semua materi (aktif & nonaktif) per sekolah, tahun ajaran, dan semester
func GetMateriTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	taID, semID := resolvePeriod(r, 0, 0)

	var materi []models.MateriTahfiz
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Order("juz ASC, urutan ASC, id ASC").
		Find(&materi).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar materi", err)
		return
	}

	response.JSON(w, http.StatusOK, materi)
}

// GetMateriTahfizAktifHandler — guru: ambil materi aktif saja per sekolah, tahun ajaran, dan semester (mendukung filter ?juz=26,27 atau ?jenis_penilaian=kelulusan)
func GetMateriTahfizAktifHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	taID, semID := resolvePeriod(r, 0, 0)

	query := database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolahID, taID, semID, true)

	juzParam := strings.TrimSpace(r.URL.Query().Get("juz"))
	jenisPenilaian := strings.TrimSpace(r.URL.Query().Get("jenis_penilaian"))

	if juzParam != "" {
		parts := strings.Split(juzParam, ",")
		var validJuz []string
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				validJuz = append(validJuz, p)
			}
		}
		if len(validJuz) > 0 {
			query = query.Where("juz IN ?", validJuz)
		}
	} else if jenisPenilaian == "kelulusan" {
		var konfig models.KonfigurasiNilaiTahfiz
		if err := database.DB.Where(
			"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND aktif = ?",
			sekolahID, taID, semID, "kelulusan", true,
		).First(&konfig).Error; err == nil && konfig.JuzKelulusan != "" {
			parts := strings.Split(konfig.JuzKelulusan, ",")
			var validJuz []string
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					validJuz = append(validJuz, p)
				}
			}
			if len(validJuz) > 0 {
				query = query.Where("juz IN ?", validJuz)
			}
		}
	}

	var materi []models.MateriTahfiz
	if err := query.Order("juz ASC, urutan ASC, id ASC").Find(&materi).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar materi", err)
		return
	}

	response.JSON(w, http.StatusOK, materi)
}

// CreateMateriTahfizHandler — admin: tambah materi baru
func CreateMateriTahfizHandler(w http.ResponseWriter, r *http.Request) {
	sekolahID, err := sekolahIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	var payload materiPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	taID, semID := resolvePeriod(r, payload.TahunAjaranID, payload.SemesterID)

	// Jika urutan tidak dikirim, taruh di akhir periode terkait
	if payload.Urutan == 0 {
		var maxUrutan int
		database.DB.Model(&models.MateriTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
			Select("COALESCE(MAX(urutan), 0)").
			Scan(&maxUrutan)
		payload.Urutan = maxUrutan + 1
	}

	defaultAktif := true
	if payload.Aktif == nil {
		payload.Aktif = &defaultAktif
	}

	materi := models.MateriTahfiz{
		SekolahID:     sekolahID,
		TahunAjaranID: taID,
		SemesterID:    semID,
		NamaMateri:    payload.NamaMateri,
		Juz:           payload.Juz,
		Urutan:        payload.Urutan,
		Aktif:         *payload.Aktif,
	}

	if err := database.DB.Create(&materi).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan materi", err)
		return
	}

	logger.LogGuruAction(r.Context(), sekolahID, "Konfigurasi Materi Tahfiz", "Tambah", "Menambah materi tahfiz: "+materi.NamaMateri, r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusCreated, materi)
}

// UpdateMateriTahfizHandler — admin: edit materi
func UpdateMateriTahfizHandler(w http.ResponseWriter, r *http.Request) {
	id, err := idFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID tidak valid", err)
		return
	}

	var existing models.MateriTahfiz
	if err := database.DB.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Materi tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil materi", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, existing.SekolahID) {
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	var payload materiPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}
	var rawFields map[string]json.RawMessage
	_ = json.Unmarshal(bodyBytes, &rawFields)

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	oldName := existing.NamaMateri
	newName := existing.NamaMateri
	if payload.NamaMateri != "" {
		if payload.NamaMateri != existing.NamaMateri {
			var count int64
			qLock := database.DB.Model(&models.NilaiTahfizDetail{}).
				Joins("JOIN nilai_tahfizs ON nilai_tahfiz_details.nilai_tahfiz_id = nilai_tahfizs.id").
				Where("nilai_tahfiz_details.nama_materi = ? AND nilai_tahfizs.sekolah_id = ?", existing.NamaMateri, existing.SekolahID)
			if existing.TahunAjaranID > 0 {
				qLock = qLock.Where("nilai_tahfizs.tahun_ajaran_id = ?", existing.TahunAjaranID)
			}
			if existing.SemesterID > 0 {
				qLock = qLock.Where("nilai_tahfizs.semester_id = ?", existing.SemesterID)
			}
			qLock.Count(&count)
			if count > 0 {
				response.Error(w, http.StatusConflict, "Nama materi tidak dapat diubah karena sudah memiliki rekaman nilai. Silakan buat materi baru atau ubah status menjadi Nonaktif.", errors.New("materi name is locked"))
				return
			}
		}
		existing.NamaMateri = payload.NamaMateri
		newName = payload.NamaMateri
	}
	if _, hasJuz := rawFields["juz"]; hasJuz && payload.Juz >= 0 {
		existing.Juz = payload.Juz
	}
	if payload.Urutan > 0 {
		existing.Urutan = payload.Urutan
	}
	if payload.Aktif != nil {
		existing.Aktif = *payload.Aktif
	}

	if err := database.DB.Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui materi", err)
		return
	}

	logMessage := "Memperbarui materi tahfiz: " + newName
	if oldName != "" && newName != oldName {
		logMessage = "Memperbarui materi tahfiz: " + oldName + " -> " + newName
	}
	logger.LogGuruAction(r.Context(), existing.SekolahID, "Konfigurasi Materi Tahfiz", "Edit", logMessage, r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, existing)
}

// DeleteMateriTahfizHandler — admin: hapus materi
func DeleteMateriTahfizHandler(w http.ResponseWriter, r *http.Request) {
	id, err := idFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID tidak valid", err)
		return
	}
	var materi models.MateriTahfiz
	if err := database.DB.First(&materi, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Error(w, http.StatusNotFound, "Materi tidak ditemukan", err)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal memuat materi", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, materi.SekolahID) {
		return
	}

	var count int64
	qLock := database.DB.Model(&models.NilaiTahfizDetail{}).
		Joins("JOIN nilai_tahfizs ON nilai_tahfiz_details.nilai_tahfiz_id = nilai_tahfizs.id").
		Where("nilai_tahfiz_details.nama_materi = ? AND nilai_tahfizs.sekolah_id = ?", materi.NamaMateri, materi.SekolahID)
	if materi.TahunAjaranID > 0 {
		qLock = qLock.Where("nilai_tahfizs.tahun_ajaran_id = ?", materi.TahunAjaranID)
	}
	if materi.SemesterID > 0 {
		qLock = qLock.Where("nilai_tahfizs.semester_id = ?", materi.SemesterID)
	}
	qLock.Count(&count)

	if count > 0 {
		response.Error(w, http.StatusConflict, "Materi tidak dapat dihapus karena sudah memiliki data nilai siswa. Silakan edit dan ubah statusnya menjadi Nonaktif.", errors.New("materi is in use"))
		return
	}

	result := database.DB.Delete(&models.MateriTahfiz{}, id)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menghapus materi", result.Error)
		return
	}
	if result.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Materi tidak ditemukan", errors.New("record not found"))
		return
	}

	logger.LogGuruAction(r.Context(), materi.SekolahID, "Konfigurasi Materi Tahfiz", "Hapus", "Menghapus materi tahfiz: "+materi.NamaMateri, r.RemoteAddr, r.UserAgent())

	response.JSON(w, http.StatusOK, map[string]string{"message": "Materi berhasil dihapus"})
}

func sekolahIDFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["sekolah_id"])
}

func idFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["id"])
}
