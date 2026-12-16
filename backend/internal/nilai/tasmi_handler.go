package nilai

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

type tasmiScope struct {
	SiswaID        int
	SekolahID      int
	TahunAjaranID  int
	SemesterID     int
	JenisPenilaian string
	MataPelajaran  string
	Tahap          int
}

const tasmiScopeWhere = "siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ? AND tahap = ?"

var tasmiHeaderConflictCols = []clause.Column{
	{Name: "siswa_id"},
	{Name: "sekolah_id"},
	{Name: "tahun_ajaran_id"},
	{Name: "semester_id"},
	{Name: "jenis_penilaian"},
	{Name: "mata_pelajaran"},
	{Name: "tahap"},
}

func runTasmiTx(scope tasmiScope, fn func(tx *gorm.DB) error) error {
	return runScopedTx(
		fn,
		"tasmi",
		strconv.Itoa(scope.SiswaID),
		strconv.Itoa(scope.SekolahID),
		strconv.Itoa(scope.TahunAjaranID),
		strconv.Itoa(scope.SemesterID),
		scope.JenisPenilaian,
		scope.MataPelajaran,
		strconv.Itoa(scope.Tahap),
	)
}

type tasmiDetailPayload struct {
	TahunAjaranID       int               `json:"tahun_ajaran_id"`
	SemesterID          int               `json:"semester_id"`
	JenisPenilaian      string            `json:"jenis_penilaian"`
	MataPelajaran       string            `json:"mata_pelajaran"`
	Tahap               int               `json:"tahap"`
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

type setJuzTasmiPayload struct {
	TahunAjaranID   int    `json:"tahun_ajaran_id"`
	SemesterID      int    `json:"semester_id"`
	JenisPenilaian  string `json:"jenis_penilaian"`
	MataPelajaran   string `json:"mata_pelajaran"`
	Tahap           int    `json:"tahap"`
	JuzYangDiujikan string `json:"juz_yang_diujikan" validate:"required"`
}

func parseSetJuzTasmiRequest(w http.ResponseWriter, r *http.Request) (tasmiScope, string, bool) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return tasmiScope{}, "", false
	}

	var payload setJuzTasmiPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return tasmiScope{}, "", false
	}

	if err := utils.ValidateStruct(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return tasmiScope{}, "", false
	}

	_, normalizedJuz, err := normalizeJuzSelectionList(payload.JuzYangDiujikan)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return tasmiScope{}, "", false
	}

	scope, err := resolveTasmiScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran, payload.Tahap)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return tasmiScope{}, "", false
	}

	if scope.JenisPenilaian == JenisPenilaianKelulusan {
		response.Error(w, http.StatusBadRequest, "Target Juz ujian kelulusan mengikuti konfigurasi sekolah dan tidak dapat diubah per siswa", nil)
		return tasmiScope{}, "", false
	}

	return scope, normalizedJuz, true
}

func SetJuzTasmiHandler(w http.ResponseWriter, r *http.Request) {
	scope, normalizedJuz, ok := parseSetJuzTasmiRequest(w, r)
	if !ok {
		return
	}

	var header models.NilaiTasmi
	err := runTasmiTx(scope, func(tx *gorm.DB) error {
		h, err := getOrCreateNilaiTasmiHeader(tx, scope, true)
		if err != nil {
			return err
		}
		h.JuzYangDiujikan = normalizedJuz
		if err := recalculateAndSaveNilaiTasmiHeader(tx, &h); err != nil {
			return err
		}
		header = h
		return nil
	})

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal set Juz Tasmi", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Berhasil set juz tasmi",
		"nilai":   header,
	})
}

func GetNilaiTasmiBySiswaHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	scope, err := resolveTasmiScope(r, siswaID, 0, 0, "", "", 0)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	fallbackV1 := shouldUseV1FallbackDefaults(database.DB, scope.SekolahID, legacySkorFields{}, false)
	indikators, _ := loadActiveIndikatorsForSekolahPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, fallbackV1)
	isConfigured := len(indikators) > 0 || database.SchoolHasConfiguredAlquranPeriod(database.DB, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID)
	totalMaksPerMateri := sumActiveIndikatorMaks(indikators)

	var header models.NilaiTasmi
	err = database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("Details.Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ? AND tahap = ?",
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran, scope.Tahap,
	).First(&header).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			resp := map[string]interface{}{
				"nilai":                      nil,
				"details":                    []models.NilaiTasmiDetail{},
				"indikators":                 indikators,
				"is_configured":              isConfigured,
				"total_skor_maks_per_materi": totalMaksPerMateri,
				"siswa_id":                   scope.SiswaID,
				"sekolah_id":                 scope.SekolahID,
				"tahun_ajaran_id":            scope.TahunAjaranID,
				"semester_id":                scope.SemesterID,
				"jenis_penilaian":            scope.JenisPenilaian,
				"mata_pelajaran":             scope.MataPelajaran,
				"tahap":                      scope.Tahap,
			}
			applyRaporStudentContext(resp, scope.SiswaID, scope.TahunAjaranID, scope.SemesterID)
			response.JSON(w, http.StatusOK, resp)
			return
		}
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tasmi", err)
		return
	}

	syncHeaderPredikat(database.DB, &models.NilaiTasmi{}, header.ID, header.SekolahID, header.TahunAjaranID, header.SemesterID, header.JenisPenilaian, header.JumlahMateri, header.NilaiAkhir, &header.Predikat, nil)

	resp := map[string]interface{}{
		"nilai":                      header,
		"details":                    header.Details,
		"indikators":                 indikators,
		"is_configured":              isConfigured,
		"total_skor_maks_per_materi": totalMaksPerMateri,
		"siswa_id":                   scope.SiswaID,
		"sekolah_id":                 scope.SekolahID,
		"tahun_ajaran_id":            scope.TahunAjaranID,
		"semester_id":                scope.SemesterID,
		"jenis_penilaian":            scope.JenisPenilaian,
		"mata_pelajaran":             scope.MataPelajaran,
		"tahap":                      scope.Tahap,
	}
	applyRaporStudentContext(resp, scope.SiswaID, scope.TahunAjaranID, scope.SemesterID)
	response.JSON(w, http.StatusOK, resp)
}

func AutosaveNilaiTasmiDetailHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	var payload tasmiDetailPayload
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

	scope, err := resolveTasmiScope(r, siswaID, payload.TahunAjaranID, payload.SemesterID, payload.JenisPenilaian, payload.MataPelajaran, payload.Tahap)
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
	fallbackV1 := shouldUseV1FallbackDefaults(database.DB, scope.SekolahID, legacy, strings.HasSuffix(r.URL.Path, "/nilai-tasmi/detail") && len(payload.Skors) == 0 && len(payload.SkorMap) == 0 && (payload.SkorHafalan != nil || payload.SkorMad != nil))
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

	detailInput := models.NilaiTasmiDetail{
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

	var savedDetail *models.NilaiTasmiDetail
	var header models.NilaiTasmi

	err = runTasmiTx(scope, func(tx *gorm.DB) error {
		header, err = getOrCreateNilaiTasmiHeader(tx, scope, !isEmpty)
		if err != nil {
			return err
		}
		if header.ID == 0 {
			return nil
		}

		var existing models.NilaiTasmiDetail
		findErr := tx.Where(
			"nilai_tasmi_id = ? AND nama_materi = ?",
			header.ID, detailInput.NamaMateri,
		).First(&existing).Error
		if findErr == nil {
			findErr = applyRowLockIfMySQL(tx).Where("id = ?", existing.ID).First(&existing).Error
		}

		if isEmpty {
			if findErr == nil {
				if err := tx.Where("nilai_tasmi_detail_id = ?", existing.ID).Delete(&models.NilaiTasmiDetailSkor{}).Error; err != nil {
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
				if err := tx.Where("nilai_tasmi_detail_id = ?", existing.ID).Delete(&models.NilaiTasmiDetailSkor{}).Error; err != nil {
					return err
				}
				savedDetail = &existing
			} else if errors.Is(findErr, gorm.ErrRecordNotFound) {
				detailToSave := detailInput
				detailToSave.NilaiTasmiID = header.ID
				if err := tx.Create(&detailToSave).Error; err != nil {
					return err
				}
				savedDetail = &detailToSave
			} else {
				return findErr
			}

			savedSkors := make([]models.NilaiTasmiDetailSkor, 0, len(slots))
			for _, sl := range slots {
				skorRow := models.NilaiTasmiDetailSkor{
					NilaiTasmiDetailID: savedDetail.ID,
					IndikatorID:        sl.IndikatorID,
					KodeIndikator:      sl.KodeIndikator,
					NamaIndikator:      sl.NamaIndikator,
					SkorMin:            sl.SkorMin,
					SkorMaks:           sl.SkorMaks,
					BobotPersen:        sl.BobotPersen,
					Urutan:             sl.Urutan,
					Skor:               sl.Skor,
				}
				if err := tx.Create(&skorRow).Error; err != nil {
					return err
				}
				savedSkors = append(savedSkors, skorRow)
			}
			savedDetail.Skors = savedSkors
		}

		return recalculateAndSaveNilaiTasmiHeader(tx, &header)
	})
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan nilai tasmi", err)
		return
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
		"tahap":           scope.Tahap,
	})
}

func resolveTasmiScope(r *http.Request, siswaID, payloadTaID, payloadSemID int, payloadJenis, payloadMapel string, payloadTahap int) (tasmiScope, error) {
	taID := payloadTaID
	if taID == 0 {
		taID, _ = strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	}
	if taID == 0 {
		var ta models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&ta).Error; err != nil {
			return tasmiScope{}, errors.New("tahun ajaran aktif tidak tersedia")
		}
		taID = ta.ID
	}

	semID := payloadSemID
	if semID == 0 {
		semID, _ = strconv.Atoi(r.URL.Query().Get("semester_id"))
	}
	if semID == 0 {
		var sem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", taID, true).First(&sem).Error; err != nil {
			return tasmiScope{}, errors.New("semester aktif tidak tersedia")
		}
		semID = sem.ID
	}

	jenisPenilaian := payloadJenis
	if jenisPenilaian == "" {
		jenisPenilaian = r.URL.Query().Get("jenis_penilaian")
	}
	jenisPenilaian = normalizeJenisPenilaian(jenisPenilaian)
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		return tasmiScope{}, err
	}

	mapel := strings.TrimSpace(payloadMapel)
	if mapel == "" {
		mapel = strings.TrimSpace(r.URL.Query().Get("mata_pelajaran"))
	}
	if mapel == "" {
		mapel = "Tasmi"
	}

	var riwayat models.RiwayatKelas
	if err := database.DB.Where(
		"siswa_id = ? AND tahun_ajaran_id = ?",
		siswaID, taID,
	).First(&riwayat).Error; err != nil {
		return tasmiScope{}, errors.New("riwayat kelas siswa pada tahun ajaran ini tidak ditemukan")
	}

	tahap := payloadTahap
	if tahap == 0 {
		tahap, _ = strconv.Atoi(r.URL.Query().Get("tahap"))
	}
	if tahap == 0 {
		tahap = 1
	}

	return tasmiScope{
		SiswaID:        siswaID,
		SekolahID:      riwayat.SekolahID,
		TahunAjaranID:  taID,
		SemesterID:     semID,
		JenisPenilaian: jenisPenilaian,
		MataPelajaran:  mapel,
		Tahap:          tahap,
	}, nil
}

func getOrCreateNilaiTasmiHeader(tx *gorm.DB, scope tasmiScope, createIfMissing bool) (models.NilaiTasmi, error) {
	var header models.NilaiTasmi
	err := tx.Where(
		tasmiScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran, scope.Tahap,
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
		return models.NilaiTasmi{}, nil
	}

	header = models.NilaiTasmi{
		SiswaID:         scope.SiswaID,
		SekolahID:       scope.SekolahID,
		TahunAjaranID:   scope.TahunAjaranID,
		SemesterID:      scope.SemesterID,
		JenisPenilaian:  scope.JenisPenilaian,
		MataPelajaran:   scope.MataPelajaran,
		Tahap:           scope.Tahap,
		JuzYangDiujikan: "",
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
		Columns:   tasmiHeaderConflictCols,
		DoNothing: true,
	}).Create(&header).Error; err != nil {
		return header, err
	}

	var lockedHeader models.NilaiTasmi
	if err := applyRowLockIfMySQL(tx).Where(
		tasmiScopeWhere,
		scope.SiswaID, scope.SekolahID, scope.TahunAjaranID, scope.SemesterID, scope.JenisPenilaian, scope.MataPelajaran, scope.Tahap,
	).First(&lockedHeader).Error; err != nil {
		return lockedHeader, err
	}
	return lockedHeader, nil
}

func recalculateAndSaveNilaiTasmiHeader(tx *gorm.DB, header *models.NilaiTasmi) error {
	var details []models.NilaiTasmiDetail
	if err := tx.Preload("Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where("nilai_tasmi_id = ?", header.ID).Find(&details).Error; err != nil {
		return err
	}

	validSet := resolveTahfizJuzAndPembagi(tx, header.SekolahID, header.TahunAjaranID, header.SemesterID, header.JenisPenilaian, &header.JuzYangDiujikan, &header.PembaginYangDigunakan)
	if len(validSet) > 0 {
		filtered := make([]models.NilaiTasmiDetail, 0, len(details))
		for _, d := range details {
			if d.Juz == 0 || validSet[d.Juz] {
				filtered = append(filtered, d)
			}
		}
		details = filtered
	}

	kriteria := GetKriteriaPenilaian(header.SekolahID, header.JenisPenilaian, header.TahunAjaranID, header.SemesterID)
	calculateNilaiTasmiHeader(header, details, kriteria)
	return tx.Model(&models.NilaiTasmi{}).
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

// GetRiwayatTasmiBySiswaHandler retrieves the tasmi history of a student (optionally filtered by active period)
func GetRiwayatTasmiBySiswaHandler(w http.ResponseWriter, r *http.Request) {
	siswaID, err := siswaIDFromRequest(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}
	sekolahID, _ := r.Context().Value("sekolah_id").(int)
	if sekolahID == 0 {
		sekolahIDStr := r.URL.Query().Get("sekolah_id")
		if sekolahIDStr != "" {
			sekolahID, _ = strconv.Atoi(sekolahIDStr)
		} else {
			sekolahID = 1 // Default fallback
		}
	}

	jenisPenilaian := strings.TrimSpace(r.URL.Query().Get("jenis_penilaian"))
	if jenisPenilaian == "" {
		jenisPenilaian = "semester"
	} else {
		jenisPenilaian = normalizeJenisPenilaian(jenisPenilaian)
	}

	query := database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("Details.Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where(
		"siswa_id = ? AND sekolah_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		siswaID, sekolahID, jenisPenilaian, "Ujian Tasmi",
	)

	explicitTA, _ := strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	if explicitTA > 0 {
		query = query.Where("tahun_ajaran_id = ?", explicitTA)
	}
	if semID, _ := strconv.Atoi(r.URL.Query().Get("semester_id")); semID > 0 {
		query = query.Where("semester_id = ?", semID)
	}

	var headers []models.NilaiTasmi
	err = query.Order("tahun_ajaran_id DESC, semester_id DESC, tahap DESC").Find(&headers).Error

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil riwayat tasmi", err)
		return
	}
	syncTasmiListPredikats(database.DB, headers)

	taID := explicitTA
	if taID <= 0 && len(headers) > 0 && headers[0].TahunAjaranID > 0 {
		taID = headers[0].TahunAjaranID
	}
	if taID <= 0 {
		taID = database.ResolveDefaultTahunAjaranID(database.DB)
	}
	semID, _ := strconv.Atoi(r.URL.Query().Get("semester_id"))
	if semID <= 0 && len(headers) > 0 && headers[0].SemesterID > 0 {
		semID = headers[0].SemesterID
	}
	semID = database.ResolveSemesterIDFromRequest(database.DB, taID, semID)
	fallbackV1 := shouldUseV1FallbackDefaults(database.DB, sekolahID, legacySkorFields{}, false)
	indikators, _ := loadActiveIndikatorsForSekolahPeriod(database.DB, sekolahID, taID, semID, fallbackV1)
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"riwayat":    headers,
		"indikators": indikators,
	})
}

func GetRiwayatTasmiV2BySiswaHandler(w http.ResponseWriter, r *http.Request) {
	GetRiwayatTasmiBySiswaHandler(w, r)
}

// GetRekapTasmiKelasHandler retrieves the history summary of tasmi for all students in a class
func GetRekapTasmiKelasHandler(w http.ResponseWriter, r *http.Request) {
	kelasIDStr := r.URL.Query().Get("kelas_id")
	if kelasIDStr == "" {
		vars := mux.Vars(r)
		kelasIDStr = vars["kelas_id"]
	}
	if kelasIDStr == "" {
		response.Error(w, http.StatusBadRequest, "kelas_id diperlukan", nil)
		return
	}
	sekolahID, _ := r.Context().Value("sekolah_id").(int)
	if sekolahID == 0 {
		sekolahIDStr := r.URL.Query().Get("sekolah_id")
		if sekolahIDStr != "" {
			sekolahID, _ = strconv.Atoi(sekolahIDStr)
		} else {
			sekolahID = 1
		}
	}
	rombel := r.URL.Query().Get("rombel")

	taID, _ := strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	if taID == 0 {
		var activeTahun models.TahunAjaran
		database.DB.Where("status = ?", "Active").First(&activeTahun)
		taID = activeTahun.ID
	}

	var siswaList []models.Siswa
	query := database.DB.Joins("JOIN riwayat_kelas rk ON rk.siswa_id = siswas.id").
		Where("rk.kelas_id = ? AND rk.tahun_ajaran_id = ? AND siswas.sekolah_id = ?", kelasIDStr, taID, sekolahID)
	if rombel != "" && rombel != "__kosong__" {
		query = query.Where("rk.rombel = ?", rombel)
	} else if rombel == "__kosong__" {
		query = query.Where("(rk.rombel = '' OR rk.rombel IS NULL)")
	}
	query.Select("siswas.id, siswas.nama_lengkap").Find(&siswaList)

	siswaIDs := make([]int, 0, len(siswaList))
	for _, s := range siswaList {
		siswaIDs = append(siswaIDs, s.ID)
	}

	var headers []models.NilaiTasmi
	if len(siswaIDs) > 0 {
		q := database.DB.Where(
			"siswa_id IN ? AND sekolah_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
			siswaIDs, sekolahID, "semester", "Ujian Tasmi",
		)
		if qTa, _ := strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id")); qTa > 0 {
			q = q.Where("tahun_ajaran_id = ?", qTa)
		}
		if qSem, _ := strconv.Atoi(r.URL.Query().Get("semester_id")); qSem > 0 {
			q = q.Where("semester_id = ?", qSem)
		}
		q.Order("tahun_ajaran_id DESC, semester_id DESC, tahap DESC").Find(&headers)
		syncTasmiListPredikats(database.DB, headers)
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"rekap": headers,
	})
}

func GetRekapTasmiV2KelasHandler(w http.ResponseWriter, r *http.Request) {
	GetRekapTasmiKelasHandler(w, r)
}
