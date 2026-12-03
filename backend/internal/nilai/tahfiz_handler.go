package nilai

import (
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

type tahfizScope struct {
	SiswaID        int
	SekolahID      int
	TahunAjaranID  int
	SemesterID     int
	JenisPenilaian string
	MataPelajaran  string
}

type tahfizDetailPayload struct {
	TahunAjaranID       int    `json:"tahun_ajaran_id"`
	SemesterID          int    `json:"semester_id"`
	JenisPenilaian      string `json:"jenis_penilaian"`
	MataPelajaran       string `json:"mata_pelajaran"`
	NamaMateri          string `json:"nama_materi" validate:"required"`
	Juz                 int    `json:"juz" validate:"gte=0,lte=30"`
	Urutan              int    `json:"urutan"`
	SkorHafalan         *int    `json:"skor_hafalan" validate:"omitempty,gte=0,lte=100"`
	SkorKelancaran      *int    `json:"skor_kelancaran" validate:"omitempty,gte=0,lte=100"`
	SkorMad             *int    `json:"skor_mad" validate:"omitempty,gte=0,lte=100"`
	SkorTajwid          *int    `json:"skor_tajwid" validate:"omitempty,gte=0,lte=100"`
	SkorMakharijulHuruf *int    `json:"skor_makharijul_huruf" validate:"omitempty,gte=0,lte=100"`
}

type setJuzTahfizPayload struct {
	TahunAjaranID   int    `json:"tahun_ajaran_id"`
	SemesterID      int    `json:"semester_id"`
	JenisPenilaian  string `json:"jenis_penilaian"`
	MataPelajaran   string `json:"mata_pelajaran"`
	JuzYangDiujikan string `json:"juz_yang_diujikan" validate:"required"`
}

func normalizeJuzSelectionList(raw string) ([]int, string, error) {
	parts := strings.Split(raw, ",")
	seen := make(map[int]bool)
	var validInts []int
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		j, err := strconv.Atoi(p)
		if err != nil || j < 1 || j > 30 {
			return nil, "", errors.New("nomor juz harus berupa angka antara 1 sampai 30")
		}
		if !seen[j] {
			seen[j] = true
			validInts = append(validInts, j)
		}
	}
	if len(validInts) == 0 {
		return nil, "", errors.New("pilih minimal 1 juz yang diujikan")
	}
	sort.Ints(validInts)
	strParts := make([]string, len(validInts))
	for i, j := range validInts {
		strParts[i] = strconv.Itoa(j)
	}
	return validInts, strings.Join(strParts, ","), nil
}

func parseSetJuzTahfizRequest(w http.ResponseWriter, r *http.Request) (tahfizScope, string, bool) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return tahfizScope{}, "", false
	}

	var payload setJuzTahfizPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return tahfizScope{}, "", false
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return tahfizScope{}, "", false
	}

	_, normalizedJuz, err := normalizeJuzSelectionList(payload.JuzYangDiujikan)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return tahfizScope{}, "", false
	}

	scope, err := resolveTahfizScope(r, siswaID, tahfizDetailPayload{
		TahunAjaranID:  payload.TahunAjaranID,
		SemesterID:     payload.SemesterID,
		JenisPenilaian: payload.JenisPenilaian,
		MataPelajaran:  payload.MataPelajaran,
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return tahfizScope{}, "", false
	}

	if scope.JenisPenilaian == JenisPenilaianKelulusan {
		response.Error(w, http.StatusBadRequest, "Target Juz ujian kelulusan mengikuti konfigurasi sekolah dan tidak dapat diubah per siswa", nil)
		return tahfizScope{}, "", false
	}

	return scope, normalizedJuz, true
}

func SetJuzTahfizHandler(w http.ResponseWriter, r *http.Request) {
	scope, normalizedJuz, ok := parseSetJuzTahfizRequest(w, r)
	if !ok {
		return
	}

	var header models.NilaiTahfiz
	err := database.DB.Transaction(func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTahfizHeader(tx, scope, true)
		if err != nil {
			return err
		}
		h.JuzYangDiujikan = normalizedJuz
		if err := recalculateAndSaveNilaiTahfizHeader(tx, &h); err != nil {
			return err
		}
		header = h
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan juz ujian tahfiz", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Berhasil menyimpan juz yang diujikan",
		"nilai":   header,
	})
}

func applyRaporStudentContext(resp map[string]interface{}, siswaID, taID, semID int) {
	var siswa models.Siswa
	if err := database.DB.First(&siswa, siswaID).Error; err == nil && siswa.ID > 0 {
		resp["siswa"] = siswa
	}

	var riwayat models.RiwayatKelas
	if err := database.DB.Where("siswa_id = ? AND tahun_ajaran_id = ?", siswaID, taID).First(&riwayat).Error; err == nil && riwayat.ID > 0 {
		resp["riwayat"] = riwayat
		if riwayat.KelasID != nil && *riwayat.KelasID > 0 {
			var kelas models.Kelas
			if err := database.DB.First(&kelas, *riwayat.KelasID).Error; err == nil && kelas.ID > 0 {
				resp["kelas"] = kelas
			}
		}
	}

	var semester models.Semester
	if err := database.DB.First(&semester, semID).Error; err == nil && semester.ID > 0 {
		resp["semester"] = semester
	}

	var tahunAjaran models.TahunAjaran
	if err := database.DB.First(&tahunAjaran, taID).Error; err == nil && tahunAjaran.ID > 0 {
		resp["tahun_ajaran"] = tahunAjaran
	}
}

func GetNilaiTahfizBySiswaHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	scope, err := resolveTahfizScope(r, siswaID, tahfizDetailPayload{})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	var header models.NilaiTahfiz
	err = database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp := map[string]interface{}{
				"nilai":           nil,
				"details":         []models.NilaiTahfizDetail{},
				"siswa_id":        scope.SiswaID,
				"sekolah_id":      scope.SekolahID,
				"tahun_ajaran_id": scope.TahunAjaranID,
				"semester_id":     scope.SemesterID,
				"jenis_penilaian": scope.JenisPenilaian,
				"mata_pelajaran":  scope.MataPelajaran,
			}
			applyRaporStudentContext(resp, scope.SiswaID, scope.TahunAjaranID, scope.SemesterID)
			response.JSON(w, http.StatusOK, resp)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tahfiz", err)
		return
	}

	_ = syncSemesterTahfizHeaderIfStale(database.DB, &header)

	resp := map[string]interface{}{
		"nilai":           header,
		"details":         header.Details,
		"siswa_id":        scope.SiswaID,
		"sekolah_id":      scope.SekolahID,
		"tahun_ajaran_id": scope.TahunAjaranID,
		"semester_id":     scope.SemesterID,
		"jenis_penilaian": scope.JenisPenilaian,
		"mata_pelajaran":  scope.MataPelajaran,
	}
	applyRaporStudentContext(resp, scope.SiswaID, scope.TahunAjaranID, scope.SemesterID)
	response.JSON(w, http.StatusOK, resp)
}

func AutosaveNilaiTahfizDetailHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload tahfizDetailPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	scope, err := resolveTahfizScope(r, siswaID, payload)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	detailInput := models.NilaiTahfizDetail{
		NamaMateri:          payload.NamaMateri,
		Juz:                 payload.Juz,
		Urutan:              payload.Urutan,
		SkorHafalan:         payload.SkorHafalan,
		SkorKelancaran:      payload.SkorKelancaran,
		SkorMad:             payload.SkorMad,
		SkorTajwid:          payload.SkorTajwid,
		SkorMakharijulHuruf: payload.SkorMakharijulHuruf,
	}
	if err := calculateTahfizDetail(&detailInput); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	var savedDetail *models.NilaiTahfizDetail
	var header models.NilaiTahfiz

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		header, err = getOrCreateNilaiTahfizHeader(tx, scope, !isTahfizDetailEmpty(detailInput))
		if err != nil {
			return err
		}
		if header.ID == 0 {
			return nil
		}

		var existing models.NilaiTahfizDetail
		findErr := tx.Where(
			"nilai_tahfiz_id = ? AND nama_materi = ?",
			header.ID, detailInput.NamaMateri,
		).First(&existing).Error

		if isTahfizDetailEmpty(detailInput) {
			if findErr == nil {
				if err := tx.Delete(&existing).Error; err != nil {
					return err
				}
			} else if !errors.Is(findErr, gorm.ErrRecordNotFound) {
				return findErr
			}
		} else {
			if findErr == nil {
				existing.Juz = detailInput.Juz
				existing.Urutan = detailInput.Urutan
				existing.SkorHafalan = detailInput.SkorHafalan
				existing.SkorKelancaran = detailInput.SkorKelancaran
				existing.SkorMad = detailInput.SkorMad
				existing.SkorTajwid = detailInput.SkorTajwid
				existing.SkorMakharijulHuruf = detailInput.SkorMakharijulHuruf
				existing.TotalPoin = detailInput.TotalPoin
				existing.StatusSetor = detailInput.StatusSetor
				if err := tx.Save(&existing).Error; err != nil {
					return err
				}
				savedDetail = &existing
			} else if errors.Is(findErr, gorm.ErrRecordNotFound) {
				detailInput.NilaiTahfizID = header.ID
				if err := tx.Create(&detailInput).Error; err != nil {
					return err
				}
				savedDetail = &detailInput
			} else {
				return findErr
			}
		}

		return recalculateAndSaveNilaiTahfizHeader(tx, &header)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan nilai tahfiz", err)
		return
	}

	// Logging Aktivitas Autosave
	role, _ := r.Context().Value("role").(string)
	if role == "guru" {
		userID, _ := r.Context().Value("user_id").(int)
		var guru models.Guru
		if err := database.DB.Where("user_id = ?", userID).First(&guru).Error; err == nil {
			// (Opsional) Cek akses log_aktivitas bisa dilakukan di dalam logger jika perlu
			logger.LogAutosaveActivity(r.Context(), &guru, scope.SekolahID, 
				"Penilaian Tahfiz V1", "Edit Nilai", 
				"Memperbarui nilai tahfiz pada mata pelajaran "+scope.MataPelajaran, 
				r.RemoteAddr, r.UserAgent())
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"nilai":           header,
		"detail":          savedDetail,
		"siswa_id":        scope.SiswaID,
		"sekolah_id":      scope.SekolahID,
		"tahun_ajaran_id": scope.TahunAjaranID,
		"semester_id":     scope.SemesterID,
		"jenis_penilaian": scope.JenisPenilaian,
		"mata_pelajaran":  scope.MataPelajaran,
	})
}

func siswaIDFromRequest(r *http.Request) (int, error) {
	vars := mux.Vars(r)
	return strconv.Atoi(vars["siswa_id"])
}

func resolveTahfizScope(r *http.Request, siswaID int, payload tahfizDetailPayload) (tahfizScope, error) {
	taID := payload.TahunAjaranID
	if taID == 0 {
		taID, _ = strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	}
	if taID == 0 {
		var ta models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&ta).Error; err != nil {
			return tahfizScope{}, errors.New("tahun ajaran aktif tidak tersedia")
		}
		taID = ta.ID
	}

	semID := payload.SemesterID
	if semID == 0 {
		semID, _ = strconv.Atoi(r.URL.Query().Get("semester_id"))
	}
	if semID == 0 {
		var sem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", taID, true).First(&sem).Error; err != nil {
			return tahfizScope{}, errors.New("semester aktif tidak tersedia")
		}
		semID = sem.ID
	}

	jenisPenilaian := payload.JenisPenilaian
	if jenisPenilaian == "" {
		jenisPenilaian = r.URL.Query().Get("jenis_penilaian")
	}
	jenisPenilaian = normalizeJenisPenilaian(jenisPenilaian)
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		return tahfizScope{}, err
	}

	mapel := strings.TrimSpace(payload.MataPelajaran)
	if mapel == "" {
		mapel = strings.TrimSpace(r.URL.Query().Get("mata_pelajaran"))
	}
	if mapel == "" {
		mapel = "Tahfiz"
	}

	var riwayat models.RiwayatKelas
	if err := database.DB.Where(
		"siswa_id = ? AND tahun_ajaran_id = ?",
		siswaID, taID,
	).First(&riwayat).Error; err != nil {
		return tahfizScope{}, errors.New("riwayat kelas siswa pada tahun ajaran ini tidak ditemukan")
	}

	return tahfizScope{
		SiswaID:        siswaID,
		SekolahID:      riwayat.SekolahID,
		TahunAjaranID:  taID,
		SemesterID:     semID,
		JenisPenilaian: jenisPenilaian,
		MataPelajaran:  mapel,
	}, nil
}

func getOrCreateNilaiTahfizHeader(tx *gorm.DB, scope tahfizScope, createIfMissing bool) (models.NilaiTahfiz, error) {
	var header models.NilaiTahfiz
	err := tx.Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error
	if err == nil {
		return header, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return header, err
	}
	if !createIfMissing {
		return models.NilaiTahfiz{}, nil
	}

	header = models.NilaiTahfiz{
		SiswaID:        scope.SiswaID,
		SekolahID:      scope.SekolahID,
		TahunAjaranID:  scope.TahunAjaranID,
		SemesterID:     scope.SemesterID,
		JenisPenilaian: scope.JenisPenilaian,
		MataPelajaran:  scope.MataPelajaran,
	}
	if scope.JenisPenilaian == JenisPenilaianKelulusan {
		var konfig models.KonfigurasiNilaiTahfiz
		err := tx.Where(
			"sekolah_id = ? AND jenis_penilaian = ? AND aktif = ?",
			scope.SekolahID, JenisPenilaianKelulusan, true,
		).First(&konfig).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return header, err
		}
		if err == nil {
			header.JuzYangDiujikan = konfig.JuzKelulusan
			if konfig.Pembagi > 0 {
				header.PembaginYangDigunakan = konfig.Pembagi
			}
		}
	}
	if err := tx.Create(&header).Error; err != nil {
		return header, err
	}
	return header, nil
}

func resolveTahfizJuzAndPembagi(tx *gorm.DB, sekolahID int, jenisPenilaian string, juzYangDiujikan *string, pembagi *int) map[int]bool {
	return resolveTahfizJuzSelection(tx, sekolahID, jenisPenilaian, juzYangDiujikan, pembagi, true)
}

func resolveTahfizJuzSelection(tx *gorm.DB, sekolahID int, jenisPenilaian string, juzYangDiujikan *string, pembagi *int, countSelectedJuzAsPembagi bool) map[int]bool {
	if jenisPenilaian == JenisPenilaianKelulusan && *juzYangDiujikan == "" {
		var konfig models.KonfigurasiNilaiTahfiz
		if err := tx.Where("sekolah_id = ? AND jenis_penilaian = ? AND aktif = ?", sekolahID, JenisPenilaianKelulusan, true).First(&konfig).Error; err == nil {
			*juzYangDiujikan = konfig.JuzKelulusan
			if konfig.Pembagi > 0 {
				*pembagi = konfig.Pembagi
			}
		}
	}

	if jenisPenilaian != JenisPenilaianKelulusan && !countSelectedJuzAsPembagi {
		// Ujian Tahfiz semester membagi nilai berdasarkan jumlah surah yang disetor, bukan seluruh surah dalam Juz.
		*pembagi = 0
	}

	if *juzYangDiujikan != "" {
		validInts, normalizedStr, err := normalizeJuzSelectionList(*juzYangDiujikan)
		if err == nil && len(validInts) > 0 {
			*juzYangDiujikan = normalizedStr
			validSet := make(map[int]bool, len(validInts))
			for _, j := range validInts {
				validSet[j] = true
			}
			if jenisPenilaian == JenisPenilaianKelulusan || countSelectedJuzAsPembagi {
				var count int64
				if err := tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND juz IN ? AND aktif = ?", sekolahID, validInts, true).Count(&count).Error; err == nil && count > 0 {
					*pembagi = int(count)
				}
			}
			return validSet
		}
	}

	if jenisPenilaian == JenisPenilaianKelulusan && *pembagi <= 0 {
		var count int64
		if err := tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND aktif = ?", sekolahID, true).Count(&count).Error; err == nil && count > 0 {
			*pembagi = int(count)
		}
	}
	return nil
}

func recalculateAndSaveNilaiTahfizHeader(tx *gorm.DB, header *models.NilaiTahfiz) error {
	var details []models.NilaiTahfizDetail
	if err := tx.Where("nilai_tahfiz_id = ?", header.ID).Find(&details).Error; err != nil {
		return err
	}

	validSet := resolveTahfizJuzSelection(tx, header.SekolahID, header.JenisPenilaian, &header.JuzYangDiujikan, &header.PembaginYangDigunakan, false)
	if len(validSet) > 0 {
		filtered := make([]models.NilaiTahfizDetail, 0, len(details))
		for _, d := range details {
			if d.Juz == 0 || validSet[d.Juz] {
				filtered = append(filtered, d)
			}
		}
		details = filtered
	}

	kriteria := GetKriteriaPenilaian(header.SekolahID, header.JenisPenilaian)
	calculateNilaiTahfizHeader(header, details, kriteria)
	return tx.Model(&models.NilaiTahfiz{}).
		Where("id = ?", header.ID).
		Updates(map[string]interface{}{
			"jumlah_materi":           header.JumlahMateri,
			"total_poin":              header.TotalPoin,
			"nilai_akhir":             header.NilaiAkhir,
			"predikat":                header.Predikat,
			"pembagin_yang_digunakan": header.PembaginYangDigunakan,
			"juz_yang_diujikan":       header.JuzYangDiujikan,
		}).Error
}

func syncSemesterTahfizHeaderIfStale(db *gorm.DB, header *models.NilaiTahfiz) error {
	if db == nil || header == nil || header.ID == 0 {
		return nil
	}
	if header.JenisPenilaian == JenisPenilaianKelulusan || header.PembaginYangDigunakan <= 0 {
		syncHeaderPredikat(db, &models.NilaiTahfiz{}, header.ID, header.SekolahID, header.JenisPenilaian, header.JumlahMateri, header.NilaiAkhir, &header.Predikat, nil)
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return recalculateAndSaveNilaiTahfizHeader(tx, header)
	})
}

// RepairSemesterTahfizDivisors resets any legacy whole-Juz divisor snapshots on
// semester tahfiz headers and recalculates nilai_akhir from submitted surahs.
func RepairSemesterTahfizDivisors(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	return db.Transaction(func(tx *gorm.DB) error {
		var v1Headers []models.NilaiTahfiz
		if err := tx.Where("jenis_penilaian <> ? AND pembagin_yang_digunakan > 0", JenisPenilaianKelulusan).
			Find(&v1Headers).Error; err != nil {
			return err
		}
		for i := range v1Headers {
			if err := recalculateAndSaveNilaiTahfizHeader(tx, &v1Headers[i]); err != nil {
				return err
			}
		}

		var v2Headers []models.NilaiTahfizV2
		if err := tx.Where("jenis_penilaian <> ? AND pembagin_yang_digunakan > 0", JenisPenilaianKelulusan).
			Find(&v2Headers).Error; err != nil {
			return err
		}
		for i := range v2Headers {
			if err := recalculateAndSaveNilaiTahfizV2Header(tx, &v2Headers[i]); err != nil {
				return err
			}
		}
		return nil
	})
}
