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
	"gorm.io/gorm/clause"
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

const tahfizScopeWhere = "siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?"

var tahfizHeaderConflictCols = []clause.Column{
	{Name: "siswa_id"},
	{Name: "sekolah_id"},
	{Name: "tahun_ajaran_id"},
	{Name: "semester_id"},
	{Name: "jenis_penilaian"},
	{Name: "mata_pelajaran"},
}

func runTahfizTx(scope tahfizScope, fn func(tx *gorm.DB) error) error {
	return runScopedTx(
		fn,
		"tahfiz",
		strconv.Itoa(scope.SiswaID),
		strconv.Itoa(scope.SekolahID),
		strconv.Itoa(scope.TahunAjaranID),
		strconv.Itoa(scope.SemesterID),
		scope.JenisPenilaian,
		scope.MataPelajaran,
	)
}

type tahfizDetailPayload struct {
	TahunAjaranID       int               `json:"tahun_ajaran_id"`
	SemesterID          int               `json:"semester_id"`
	JenisPenilaian      string            `json:"jenis_penilaian"`
	MataPelajaran       string            `json:"mata_pelajaran"`
	NamaMateri          string            `json:"nama_materi" validate:"required"`
	Juz                 int               `json:"juz" validate:"gte=0,lte=30"`
	Urutan              int               `json:"urutan"`
	Skors               []SkorPayloadItem `json:"skors"`
	SkorMap             map[string]*int   `json:"skor_map"`
	SkorHafalan         *int              `json:"skor_hafalan" validate:"omitempty,gte=0,lte=100"`
	SkorKelancaran      *int              `json:"skor_kelancaran" validate:"omitempty,gte=0,lte=100"`
	SkorMad             *int              `json:"skor_mad" validate:"omitempty,gte=0,lte=100"`
	SkorTajwid          *int              `json:"skor_tajwid" validate:"omitempty,gte=0,lte=100"`
	SkorMakharijulHuruf *int              `json:"skor_makharijul_huruf" validate:"omitempty,gte=0,lte=100"`
}

type SambungAyatItemPayload struct {
	Juz        int    `json:"juz" validate:"required,gte=1,lte=30"`
	Nilai      *int   `json:"nilai"`
	Predikat   string `json:"predikat"`
	Keterangan string `json:"keterangan"`
}

type SaveSambungAyatPayload struct {
	SiswaID        int                      `json:"siswa_id"`
	TahunAjaranID  int                      `json:"tahun_ajaran_id"`
	SemesterID     int                      `json:"semester_id"`
	JenisPenilaian string                   `json:"jenis_penilaian"`
	MataPelajaran  string                   `json:"mata_pelajaran"`
	Items          []SambungAyatItemPayload `json:"items"`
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
	err := runTahfizTx(scope, func(tx *gorm.DB) error {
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

func SaveSambungAyatTahfizHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload SaveSambungAyatPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	scope, err := resolveTahfizScope(r, siswaID, tahfizDetailPayload{
		TahunAjaranID:  payload.TahunAjaranID,
		SemesterID:     payload.SemesterID,
		JenisPenilaian: payload.JenisPenilaian,
		MataPelajaran:  payload.MataPelajaran,
	})
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	normalizedByJuz := make(map[int]models.NilaiTahfizSambungAyat, len(payload.Items))
	normalizedOrder := make([]int, 0, len(payload.Items))
	for _, item := range payload.Items {
		if item.Juz < 1 || item.Juz > 30 {
			response.Error(w, http.StatusBadRequest, "Nomor Juz sambung ayat tidak valid", nil)
			return
		}
		if item.Nilai != nil {
			if *item.Nilai < 1 || *item.Nilai > 100 {
				response.Error(w, http.StatusBadRequest, "Nilai sambung ayat harus berada pada rentang 1 sampai 100", nil)
				return
			}
			val := *item.Nilai
			if _, exists := normalizedByJuz[item.Juz]; !exists {
				normalizedOrder = append(normalizedOrder, item.Juz)
			}
			normalizedByJuz[item.Juz] = models.NilaiTahfizSambungAyat{
				Juz:        item.Juz,
				Nilai:      &val,
				Predikat:   "",
				Keterangan: strings.TrimSpace(item.Keterangan),
			}
			continue
		}
		pred := strings.TrimSpace(item.Predikat)
		if pred == "" {
			continue
		}
		if _, exists := normalizedByJuz[item.Juz]; !exists {
			normalizedOrder = append(normalizedOrder, item.Juz)
		}
		normalizedByJuz[item.Juz] = models.NilaiTahfizSambungAyat{
			Juz:        item.Juz,
			Nilai:      nil,
			Predikat:   pred,
			Keterangan: strings.TrimSpace(item.Keterangan),
		}
	}

	savedItems := make([]models.NilaiTahfizSambungAyat, 0, len(normalizedOrder))
	err = runTahfizTx(scope, func(tx *gorm.DB) error {
		header, err := getOrCreateNilaiTahfizHeader(tx, scope, len(normalizedOrder) > 0)
		if err != nil {
			return err
		}
		if header.ID == 0 {
			return nil
		}

		if err := tx.Where("nilai_tahfiz_id = ?", header.ID).Delete(&models.NilaiTahfizSambungAyat{}).Error; err != nil {
			return err
		}

		for _, juz := range normalizedOrder {
			row := normalizedByJuz[juz]
			row.NilaiTahfizID = header.ID
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			savedItems = append(savedItems, row)
		}
		return nil
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan data sambung ayat", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":      "Berhasil menyimpan nilai sambung ayat",
		"sambung_ayat": savedItems,
	})
}

func sumActiveIndikatorMaks(indikators []models.IndikatorTahfiz) int {
	total := 0
	for _, ind := range indikators {
		if ind.Aktif {
			total += ind.SkorMaks
		}
	}
	return total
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

	fallbackV1 := shouldUseV1FallbackDefaults(database.DB, scope.SekolahID, legacySkorFields{}, false)
	indikators, _ := loadActiveIndikatorsForSekolahPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, fallbackV1)
	aktifSambung, _, _ := resolveSchoolAlquranConfigForPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)
	isConfigured := len(indikators) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)
	totalMaksPerMateri := sumActiveIndikatorMaks(indikators)

	var header models.NilaiTahfiz
	err = database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("Details.Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("SambungAyat", func(db *gorm.DB) *gorm.DB {
		return db.Order("juz ASC, id ASC")
	}).Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp := map[string]interface{}{
				"nilai":                      nil,
				"details":                    []models.NilaiTahfizDetail{},
				"sambung_ayat":               []models.NilaiTahfizSambungAyat{},
				"indikators":                 indikators,
				"is_configured":              isConfigured,
				"aktif_sambung_ayat":         aktifSambung,
				"total_skor_maks_per_materi": totalMaksPerMateri,
				"siswa_id":                   scope.SiswaID,
				"sekolah_id":                 scope.SekolahID,
				"tahun_ajaran_id":            scope.TahunAjaranID,
				"semester_id":                scope.SemesterID,
				"jenis_penilaian":            scope.JenisPenilaian,
				"mata_pelajaran":             scope.MataPelajaran,
			}
			applyRaporStudentContext(resp, scope.SiswaID, scope.TahunAjaranID, scope.SemesterID)
			response.JSON(w, http.StatusOK, resp)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tahfiz", err)
		return
	}

	_ = syncSemesterTahfizHeaderIfStale(database.DB, &header)

	sambungAyat := header.SambungAyat
	if sambungAyat == nil {
		sambungAyat = []models.NilaiTahfizSambungAyat{}
	}

	resp := map[string]interface{}{
		"nilai":                      header,
		"details":                    header.Details,
		"sambung_ayat":               sambungAyat,
		"indikators":                 indikators,
		"is_configured":              isConfigured,
		"aktif_sambung_ayat":         aktifSambung,
		"total_skor_maks_per_materi": totalMaksPerMateri,
		"siswa_id":                   scope.SiswaID,
		"sekolah_id":                 scope.SekolahID,
		"tahun_ajaran_id":            scope.TahunAjaranID,
		"semester_id":                scope.SemesterID,
		"jenis_penilaian":            scope.JenisPenilaian,
		"mata_pelajaran":             scope.MataPelajaran,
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

	namaMateri := strings.TrimSpace(payload.NamaMateri)
	if namaMateri == "" {
		response.Error(w, http.StatusBadRequest, "nama materi wajib diisi", nil)
		return
	}

	scope, err := resolveTahfizScope(r, siswaID, payload)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	legacy := legacySkorFields{
		Hafalan:         payload.SkorHafalan,
		Kelancaran:      payload.SkorKelancaran,
		Mad:             payload.SkorMad,
		Tajwid:          payload.SkorTajwid,
		MakharijulHuruf: payload.SkorMakharijulHuruf,
	}
	fallbackV1 := shouldUseV1FallbackDefaults(database.DB, scope.SekolahID, legacy, strings.HasSuffix(r.URL.Path, "/nilai-tahfiz/detail") && len(payload.Skors) == 0 && len(payload.SkorMap) == 0 && (payload.SkorHafalan != nil || payload.SkorMad != nil))
	indikators, err := loadActiveIndikatorsForSekolahPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, fallbackV1)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat indikator penilaian", err)
		return
	}

	slots, err := resolveDetailSkorSlots(indikators, payload.Skors, payload.SkorMap, legacy)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	eval := evaluateDetailSlots(slots)
	isEmpty := eval.StatusSetor == "kosong"

	detailInput := models.NilaiTahfizDetail{
		NamaMateri:          namaMateri,
		Juz:                 payload.Juz,
		Urutan:              payload.Urutan,
		SkorHafalan:         eval.Legacy.Hafalan,
		SkorKelancaran:      eval.Legacy.Kelancaran,
		SkorMad:             eval.Legacy.Mad,
		SkorTajwid:          eval.Legacy.Tajwid,
		SkorMakharijulHuruf: eval.Legacy.MakharijulHuruf,
		TotalPoin:           eval.TotalPoin,
		TotalMaksPoin:       eval.TotalMaksPoin,
		NilaiPersen:         eval.NilaiPersen,
		StatusSetor:         eval.StatusSetor,
	}

	var savedDetail *models.NilaiTahfizDetail
	var header models.NilaiTahfiz

	err = runTahfizTx(scope, func(tx *gorm.DB) error {
		header, err = getOrCreateNilaiTahfizHeader(tx, scope, !isEmpty)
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
		if findErr == nil {
			findErr = applyRowLockIfMySQL(tx).Where("id = ?", existing.ID).First(&existing).Error
		}

		if isEmpty {
			if findErr == nil {
				if err := tx.Where("nilai_tahfiz_detail_id = ?", existing.ID).Delete(&models.NilaiTahfizDetailSkor{}).Error; err != nil {
					return err
				}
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
				existing.TotalMaksPoin = detailInput.TotalMaksPoin
				existing.NilaiPersen = detailInput.NilaiPersen
				existing.StatusSetor = detailInput.StatusSetor
				if err := tx.Save(&existing).Error; err != nil {
					return err
				}
				if err := tx.Where("nilai_tahfiz_detail_id = ?", existing.ID).Delete(&models.NilaiTahfizDetailSkor{}).Error; err != nil {
					return err
				}
				savedDetail = &existing
			} else if errors.Is(findErr, gorm.ErrRecordNotFound) {
				detailToSave := detailInput
				detailToSave.NilaiTahfizID = header.ID
				if err := tx.Create(&detailToSave).Error; err != nil {
					return err
				}
				savedDetail = &detailToSave
			} else {
				return findErr
			}

			savedSkors := make([]models.NilaiTahfizDetailSkor, 0, len(slots))
			for _, sl := range slots {
				skorRow := models.NilaiTahfizDetailSkor{
					NilaiTahfizDetailID: savedDetail.ID,
					IndikatorID:         sl.IndikatorID,
					KodeIndikator:       sl.KodeIndikator,
					NamaIndikator:       sl.NamaIndikator,
					SkorMin:             sl.SkorMin,
					SkorMaks:            sl.SkorMaks,
					BobotPersen:         sl.BobotPersen,
					Urutan:              sl.Urutan,
					Skor:                sl.Skor,
				}
				if err := tx.Create(&skorRow).Error; err != nil {
					return err
				}
				savedSkors = append(savedSkors, skorRow)
			}
			savedDetail.Skors = savedSkors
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
			logger.LogAutosaveActivity(r.Context(), &guru, scope.SekolahID,
				"Penilaian Tahfiz", "Edit Nilai",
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
		tahfizScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&header).Error
	if err == nil {
		if lockErr := applyRowLockIfMySQL(tx).Where("id = ?", header.ID).First(&header).Error; lockErr != nil {
			return header, lockErr
		}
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
			"sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND aktif = ?",
			scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, JenisPenilaianKelulusan, true,
		).First(&konfig).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			err = tx.Where(
				"sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ? AND aktif = ?",
				scope.SekolahID, scope.TahunAjaranID, JenisPenilaianKelulusan, true,
			).Order("semester_id DESC, id DESC").First(&konfig).Error
		}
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
	if err := tx.Clauses(clause.OnConflict{
		Columns:   tahfizHeaderConflictCols,
		DoNothing: true,
	}).Create(&header).Error; err != nil {
		return header, err
	}

	var lockedHeader models.NilaiTahfiz
	if err := applyRowLockIfMySQL(tx).Where(
		tahfizScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran,
	).First(&lockedHeader).Error; err != nil {
		return lockedHeader, err
	}
	return lockedHeader, nil
}

func resolveTahfizJuzAndPembagi(tx *gorm.DB, sekolahID, taID, semID int, jenisPenilaian string, juzYangDiujikan *string, pembagi *int) map[int]bool {
	return resolveTahfizJuzSelection(tx, sekolahID, taID, semID, jenisPenilaian, juzYangDiujikan, pembagi, true)
}

func resolveTahfizJuzSelection(tx *gorm.DB, sekolahID, taID, semID int, jenisPenilaian string, juzYangDiujikan *string, pembagi *int, countSelectedJuzAsPembagi bool) map[int]bool {
	if jenisPenilaian == JenisPenilaianKelulusan && *juzYangDiujikan == "" {
		var konfig models.KonfigurasiNilaiTahfiz
		q := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ? AND aktif = ?", sekolahID, taID, JenisPenilaianKelulusan, true)
		if semID > 0 {
			q = q.Where("semester_id = ?", semID)
		}
		if err := q.Order("semester_id DESC, id DESC").First(&konfig).Error; err == nil {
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
				qMat := tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ? AND juz IN ? AND aktif = ?", sekolahID, taID, validInts, true)
				if semID > 0 {
					var semCount int64
					if err := tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND juz IN ? AND aktif = ?", sekolahID, taID, semID, validInts, true).Count(&semCount).Error; err == nil && semCount > 0 {
						count = semCount
					}
				}
				if count == 0 {
					_ = qMat.Count(&count).Error
				}
				if count > 0 {
					*pembagi = int(count)
				}
			}
			return validSet
		}
	}

	if jenisPenilaian == JenisPenilaianKelulusan && *pembagi <= 0 {
		var count int64
		if semID > 0 {
			_ = tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolahID, taID, semID, true).Count(&count).Error
		}
		if count == 0 {
			_ = tx.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ? AND aktif = ?", sekolahID, taID, true).Count(&count).Error
		}
		if count > 0 {
			*pembagi = int(count)
		}
	}
	return nil
}

func recalculateAndSaveNilaiTahfizHeader(tx *gorm.DB, header *models.NilaiTahfiz) error {
	var details []models.NilaiTahfizDetail
	if err := tx.Preload("Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where("nilai_tahfiz_id = ?", header.ID).Find(&details).Error; err != nil {
		return err
	}

	validSet := resolveTahfizJuzSelection(tx, header.SekolahID, header.TahunAjaranID, header.SemesterID, header.JenisPenilaian, &header.JuzYangDiujikan, &header.PembaginYangDigunakan, false)
	if len(validSet) > 0 {
		filtered := make([]models.NilaiTahfizDetail, 0, len(details))
		for _, d := range details {
			if d.Juz == 0 || validSet[d.Juz] {
				filtered = append(filtered, d)
			}
		}
		details = filtered
	}

	kriteria := GetKriteriaPenilaian(header.SekolahID, header.JenisPenilaian, header.TahunAjaranID, header.SemesterID)
	calculateNilaiTahfizHeader(header, details, kriteria)
	return tx.Model(&models.NilaiTahfiz{}).
		Where("id = ?", header.ID).
		Updates(map[string]interface{}{
			"jumlah_materi":           header.JumlahMateri,
			"total_poin":              header.TotalPoin,
			"total_maks_poin":         header.TotalMaksPoin,
			"nilai_akhir":             header.NilaiAkhir,
			"predikat":                header.Predikat,
			"pembagin_yang_digunakan": header.PembaginYangDigunakan,
			"juz_yang_diujikan":       header.JuzYangDiujikan,
		}).Error
}

func syncSemesterTahfizHeaderIfStale(db *gorm.DB, header *models.NilaiTahfiz, caches ...map[kriteriaCacheKey][]models.KriteriaPenilaianItem) error {
	if db == nil || header == nil || header.ID == 0 {
		return nil
	}
	var cache map[kriteriaCacheKey][]models.KriteriaPenilaianItem
	if len(caches) > 0 {
		cache = caches[0]
	}
	if header.JenisPenilaian == JenisPenilaianKelulusan || header.PembaginYangDigunakan <= 0 {
		syncHeaderPredikat(db, &models.NilaiTahfiz{}, header.ID, header.SekolahID, header.TahunAjaranID, header.SemesterID, header.JenisPenilaian, header.JumlahMateri, header.NilaiAkhir, &header.Predikat, cache)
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
		var headers []models.NilaiTahfiz
		if err := tx.Where("jenis_penilaian <> ? AND pembagin_yang_digunakan > 0", JenisPenilaianKelulusan).
			Find(&headers).Error; err != nil {
			return err
		}
		for i := range headers {
			if err := recalculateAndSaveNilaiTahfizHeader(tx, &headers[i]); err != nil {
				return err
			}
		}
		return nil
	})
}
