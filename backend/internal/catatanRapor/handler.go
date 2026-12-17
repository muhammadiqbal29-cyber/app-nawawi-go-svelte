package catatanRapor

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"

	"github.com/gorilla/mux"
)

var catatanSqliteTxMutex sync.Mutex

func isRetryableCatatanDBErr(err error) bool {
	if err == nil {
		return false
	}
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1213, 1205, 1062:
			return true
		}
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "deadlock") ||
		strings.Contains(msg, "lock wait timeout") ||
		strings.Contains(msg, "duplicate entry") ||
		strings.Contains(msg, "database is locked") ||
		strings.Contains(msg, "database table is locked") ||
		strings.Contains(msg, "sqlite_busy") ||
		strings.Contains(msg, "unique constraint failed")
}

func runCatatanTx(db *gorm.DB, fn func(tx *gorm.DB) error) error {
	if db != nil && db.Dialector != nil && db.Dialector.Name() == "sqlite" {
		catatanSqliteTxMutex.Lock()
		defer catatanSqliteTxMutex.Unlock()
	}

	const maxAttempts = 6
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := db.Transaction(fn); err != nil {
			lastErr = err
			if isRetryableCatatanDBErr(err) && attempt < maxAttempts-1 {
				time.Sleep(time.Duration(15+attempt*10) * time.Millisecond)
				continue
			}
			return err
		}
		return nil
	}
	return lastErr
}

func normalizeJenisRapor(raw string) string {
	cleaned := strings.TrimSpace(raw)
	switch cleaned {
	case "tahfiz_v2":
		return "tahfiz"
	case "kelulusan_v2":
		return "kelulusan"
	case "tasmi_v2":
		return "tasmi"
	default:
		if strings.HasPrefix(cleaned, "tasmi_v2_") {
			return "tasmi_" + strings.TrimPrefix(cleaned, "tasmi_v2_")
		}
		return cleaned
	}
}

// GetCatatanRaporKelasHandler retrieves the CatatanRapor for all students in a class.
func GetCatatanRaporKelasHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	kelasIDStr := vars["kelas_id"]
	kelasID, err := strconv.Atoi(kelasIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Kelas tidak valid", err)
		return
	}

	sekolahID, ok := r.Context().Value("sekolah_id").(int)
	if !ok {
		sekolahIDStr := r.URL.Query().Get("sekolah_id")
		if sekolahIDStr == "" {
			response.Error(w, http.StatusBadRequest, "sekolah_id diperlukan", nil)
			return
		}
		sekolahID, _ = strconv.Atoi(sekolahIDStr)
	}

	jenisRapor := normalizeJenisRapor(r.URL.Query().Get("jenis_rapor"))
	if jenisRapor == "" {
		response.Error(w, http.StatusBadRequest, "jenis_rapor diperlukan", nil)
		return
	}

	tahunAjaranIDStr := r.URL.Query().Get("tahun_ajaran_id")
	semesterIDStr := r.URL.Query().Get("semester_id")

	var tahunAjaranID, semesterID int
	if tahunAjaranIDStr != "" {
		tahunAjaranID, _ = strconv.Atoi(tahunAjaranIDStr)
	}
	if semesterIDStr != "" {
		semesterID, _ = strconv.Atoi(semesterIDStr)
	}

	if tahunAjaranID == 0 {
		var activeTahun models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&activeTahun).Error; err == nil {
			tahunAjaranID = activeTahun.ID
		}
	}

	if semesterID == 0 {
		var activeSem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", tahunAjaranID, true).First(&activeSem).Error; err == nil {
			semesterID = activeSem.ID
		}
	}

	var siswaList []models.Siswa
	if err := database.DB.Joins("JOIN riwayat_kelas rk ON rk.siswa_id = siswas.id").
		Where("rk.kelas_id = ? AND rk.tahun_ajaran_id = ? AND siswas.sekolah_id = ?", kelasID, tahunAjaranID, sekolahID).
		Select("siswas.*, rk.rombel").
		Order("siswas.nama_lengkap ASC").
		Find(&siswaList).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar siswa", err)
		return
	}

	if len(siswaList) == 0 {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"siswa":   []interface{}{},
			"catatan": []interface{}{},
		})
		return
	}

	var catatan []models.CatatanRapor
	siswaIDs := make([]int, 0, len(siswaList))
	for _, s := range siswaList {
		siswaIDs = append(siswaIDs, s.ID)
	}

	if err := database.DB.Where("siswa_id IN ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_rapor = ?",
		siswaIDs, sekolahID, tahunAjaranID, semesterID, jenisRapor).Find(&catatan).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil catatan rapor", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"siswa":   siswaList,
		"catatan": catatan,
	})
}

// GetCatatanRaporSiswaHandler retrieves the CatatanRapor for a single student.
func GetCatatanRaporSiswaHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	siswaIDStr := vars["siswa_id"]
	siswaID, err := strconv.Atoi(siswaIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	sekolahID, ok := r.Context().Value("sekolah_id").(int)
	if !ok {
		sekolahIDStr := r.URL.Query().Get("sekolah_id")
		if sekolahIDStr == "" {
			response.Error(w, http.StatusBadRequest, "sekolah_id diperlukan", nil)
			return
		}
		sekolahID, _ = strconv.Atoi(sekolahIDStr)
	}

	jenisRapor := normalizeJenisRapor(r.URL.Query().Get("jenis_rapor"))
	if jenisRapor == "" {
		response.Error(w, http.StatusBadRequest, "jenis_rapor diperlukan", nil)
		return
	}

	tahunAjaranIDStr := r.URL.Query().Get("tahun_ajaran_id")
	semesterIDStr := r.URL.Query().Get("semester_id")

	var tahunAjaranID, semesterID int
	if tahunAjaranIDStr != "" {
		tahunAjaranID, _ = strconv.Atoi(tahunAjaranIDStr)
	}
	if semesterIDStr != "" {
		semesterID, _ = strconv.Atoi(semesterIDStr)
	}

	if tahunAjaranID == 0 {
		var activeTahun models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&activeTahun).Error; err == nil {
			tahunAjaranID = activeTahun.ID
		}
	}

	if semesterID == 0 {
		var activeSem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", tahunAjaranID, true).First(&activeSem).Error; err == nil {
			semesterID = activeSem.ID
		}
	}

	var catatan models.CatatanRapor
	if err := database.DB.Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_rapor = ?",
		siswaID, sekolahID, tahunAjaranID, semesterID, jenisRapor).First(&catatan).Error; err != nil {
		response.JSON(w, http.StatusOK, map[string]interface{}{})
		return
	}

	response.JSON(w, http.StatusOK, catatan)
}

// UpsertCatatanRaporHandler creates or updates multiple catatan rapor
func UpsertCatatanRaporHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SekolahID     int    `json:"sekolah_id"`
		TahunAjaranID int    `json:"tahun_ajaran_id"`
		SemesterID    int    `json:"semester_id"`
		JenisRapor    string `json:"jenis_rapor"`
		Data []struct {
			SiswaID int    `json:"siswa_id"`
			Catatan string `json:"catatan"`
		} `json:"data"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request tidak valid", err)
		return
	}

	req.JenisRapor = normalizeJenisRapor(req.JenisRapor)
	if req.JenisRapor == "" {
		response.Error(w, http.StatusBadRequest, "jenis_rapor diperlukan", nil)
		return
	}

	if len(req.Data) == 0 {
		response.Success(w, "Tidak ada data yang disimpan")
		return
	}

	sekolahID := req.SekolahID
	if sekolahID == 0 {
		if ctxSekolahID, ok := r.Context().Value("sekolah_id").(int); ok {
			sekolahID = ctxSekolahID
		} else {
			response.Error(w, http.StatusBadRequest, "sekolah_id wajib diisi", nil)
			return
		}
	}

	// Active period
	tahunAjaranID := req.TahunAjaranID
	semesterID := req.SemesterID

	if tahunAjaranID == 0 {
		var activeTahun models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&activeTahun).Error; err == nil {
			tahunAjaranID = activeTahun.ID
		}
	}

	if semesterID == 0 {
		var activeSem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", tahunAjaranID, true).First(&activeSem).Error; err == nil {
			semesterID = activeSem.ID
		}
	}

	// Deduplicate (last write wins) and sort by SiswaID so concurrent writes never deadlock on lock order.
	type catatanEntry struct {
		SiswaID int
		Catatan string
	}
	dedup := make(map[int]string, len(req.Data))
	for _, item := range req.Data {
		if item.SiswaID <= 0 {
			continue
		}
		dedup[item.SiswaID] = item.Catatan
	}
	entries := make([]catatanEntry, 0, len(dedup))
	for sid, cat := range dedup {
		entries = append(entries, catatanEntry{SiswaID: sid, Catatan: cat})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].SiswaID < entries[j].SiswaID
	})

	if len(entries) == 0 {
		response.Success(w, "Tidak ada data yang disimpan")
		return
	}

	conflictCols := []clause.Column{
		{Name: "siswa_id"},
		{Name: "sekolah_id"},
		{Name: "tahun_ajaran_id"},
		{Name: "semester_id"},
		{Name: "jenis_rapor"},
	}

	err := runCatatanTx(database.DB.WithContext(r.Context()), func(tx *gorm.DB) error {
		now := time.Now()
		for _, item := range entries {
			record := models.CatatanRapor{
				SiswaID:       item.SiswaID,
				SekolahID:     sekolahID,
				TahunAjaranID: tahunAjaranID,
				SemesterID:    semesterID,
				JenisRapor:    req.JenisRapor,
				Catatan:       item.Catatan,
				UpdatedAt:     now,
			}
			if err := tx.Clauses(clause.OnConflict{
				Columns:   conflictCols,
				DoUpdates: clause.AssignmentColumns([]string{"catatan", "updated_at"}),
			}).Create(&record).Error; err != nil {
				return err
			}
		}

		// Sync catatan to respective report headers
		for _, item := range entries {
			switch {
			case strings.HasPrefix(req.JenisRapor, "tasmi"):
				tahapInt := 0
				if strings.HasPrefix(req.JenisRapor, "tasmi_") {
					tahapStr := strings.TrimPrefix(req.JenisRapor, "tasmi_")
					tahapInt, _ = strconv.Atoi(tahapStr)
				}

				if tahapInt > 0 {
					if err := tx.Model(&models.NilaiTasmi{}).
						Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND tahap = ?",
							item.SiswaID, sekolahID, tahunAjaranID, semesterID, tahapInt).
						Update("catatan", item.Catatan).Error; err != nil {
						return err
					}
				} else {
					if err := tx.Model(&models.NilaiTasmi{}).
						Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?",
							item.SiswaID, sekolahID, tahunAjaranID, semesterID).
						Update("catatan", item.Catatan).Error; err != nil {
						return err
					}
				}
			case req.JenisRapor == "kelulusan":
				if err := tx.Model(&models.NilaiTahfiz{}).
					Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
						item.SiswaID, sekolahID, tahunAjaranID, semesterID, "kelulusan").
					Update("catatan", item.Catatan).Error; err != nil {
					return err
				}
			case req.JenisRapor == "tahfiz":
				if err := tx.Model(&models.NilaiTahfiz{}).
					Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
						item.SiswaID, sekolahID, tahunAjaranID, semesterID, "semester").
					Update("catatan", item.Catatan).Error; err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan catatan", err)
		return
	}

	logger.LogGuruAction(
		r.Context(),
		sekolahID,
		"Catatan Rapor",
		"Simpan",
		fmt.Sprintf("Menyimpan catatan rapor %s (%d siswa)", req.JenisRapor, len(entries)),
		r.RemoteAddr,
		r.UserAgent(),
	)

	response.Success(w, "Catatan berhasil disimpan")
}
