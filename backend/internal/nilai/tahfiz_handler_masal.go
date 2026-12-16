package nilai

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
)

type tahfizMasalKey struct {
	siswaID   int
	sekolahID int
}

type tahfizMasalContext struct {
	kelasID        int
	taID           int
	semID          int
	jenisPenilaian string
	mapel          string
	riwayatList    []models.RiwayatKelas
	siswaByID      map[int]models.Siswa
	sekolahByID    map[int]models.Sekolah
	kelas          models.Kelas
	semester       models.Semester
	tahunAjaran    models.TahunAjaran
	siswaIDs       []int
	sekolahIDs     []int
}

func loadTahfizMasalContext(w http.ResponseWriter, r *http.Request) (*tahfizMasalContext, bool) {
	return loadMasalContextWithDefaultMapel(w, r, "Tahfiz")
}

func loadMasalContextWithDefaultMapel(w http.ResponseWriter, r *http.Request, defaultMapel string) (*tahfizMasalContext, bool) {
	vars := mux.Vars(r)
	kelasID, err := strconv.Atoi(vars["kelas_id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Kelas tidak valid", err)
		return nil, false
	}

	rombel := r.URL.Query().Get("rombel")
	taID, _ := strconv.Atoi(r.URL.Query().Get("tahun_ajaran_id"))
	if taID == 0 {
		var ta models.TahunAjaran
		if err := database.DB.Where("status = ?", "Active").First(&ta).Error; err != nil {
			response.Error(w, http.StatusBadRequest, "tahun ajaran aktif tidak tersedia", err)
			return nil, false
		}
		taID = ta.ID
	}

	semID, _ := strconv.Atoi(r.URL.Query().Get("semester_id"))
	if semID == 0 {
		var sem models.Semester
		if err := database.DB.Where("tahun_ajaran_id = ? AND status_aktif = ?", taID, true).First(&sem).Error; err != nil {
			response.Error(w, http.StatusBadRequest, "semester aktif tidak tersedia", err)
			return nil, false
		}
		semID = sem.ID
	}

	jenisPenilaian := r.URL.Query().Get("jenis_penilaian")
	if jenisPenilaian == "" {
		jenisPenilaian = JenisPenilaianSemester
	}
	jenisPenilaian = normalizeJenisPenilaian(jenisPenilaian)
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return nil, false
	}

	mapel := strings.TrimSpace(r.URL.Query().Get("mata_pelajaran"))
	if mapel == "" {
		mapel = defaultMapel
	}

	var riwayatList []models.RiwayatKelas
	query := database.DB.Where("kelas_id = ? AND tahun_ajaran_id = ?", kelasID, taID)
	if rombel != "" && rombel != "__kosong__" {
		query = query.Where("rombel = ?", rombel)
	} else if rombel == "__kosong__" {
		query = query.Where("(rombel = '' OR rombel IS NULL)")
	}

	if err := query.Find(&riwayatList).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil daftar siswa", err)
		return nil, false
	}

	ctx := &tahfizMasalContext{
		kelasID:        kelasID,
		taID:           taID,
		semID:          semID,
		jenisPenilaian: jenisPenilaian,
		mapel:          mapel,
		riwayatList:    riwayatList,
		siswaByID:      make(map[int]models.Siswa, len(riwayatList)),
		sekolahByID:    make(map[int]models.Sekolah),
	}
	if len(riwayatList) == 0 {
		return ctx, true
	}

	siswaSeen := make(map[int]struct{}, len(riwayatList))
	sekolahSeen := make(map[int]struct{})
	for _, riwayat := range riwayatList {
		if _, ok := siswaSeen[riwayat.SiswaID]; !ok {
			siswaSeen[riwayat.SiswaID] = struct{}{}
			ctx.siswaIDs = append(ctx.siswaIDs, riwayat.SiswaID)
		}
		if _, ok := sekolahSeen[riwayat.SekolahID]; !ok {
			sekolahSeen[riwayat.SekolahID] = struct{}{}
			ctx.sekolahIDs = append(ctx.sekolahIDs, riwayat.SekolahID)
		}
	}

	database.DB.First(&ctx.kelas, kelasID)
	database.DB.First(&ctx.semester, semID)
	database.DB.First(&ctx.tahunAjaran, taID)

	var siswas []models.Siswa
	if err := database.DB.Where("id IN ?", ctx.siswaIDs).Find(&siswas).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data siswa masal", err)
		return nil, false
	}
	for _, s := range siswas {
		ctx.siswaByID[s.ID] = s
	}

	var sekolahs []models.Sekolah
	if err := database.DB.Where("id IN ?", ctx.sekolahIDs).Find(&sekolahs).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data sekolah masal", err)
		return nil, false
	}
	includeLogoValue := r.URL.Query().Get("include_logo")
	includeLogo := includeLogoValue == "1" || includeLogoValue == "true"
	for _, s := range sekolahs {
		if !includeLogo {
			s = s.WithoutLogoBase64()
		}
		ctx.sekolahByID[s.ID] = s
	}

	return ctx, true
}

func loadSchoolAlquranMasalMetadata(sekolahIDs []int, taID, semID int) (map[int][]models.IndikatorTahfiz, map[int]bool) {
	indikatorsBySchool := make(map[int][]models.IndikatorTahfiz, len(sekolahIDs))
	sambungBySchool := make(map[int]bool, len(sekolahIDs))
	for _, skID := range sekolahIDs {
		fallbackV1 := shouldUseV1FallbackDefaults(database.DB, skID, legacySkorFields{}, false)
		inds, _ := loadActiveIndikatorsForSekolahPeriod(database.DB, skID, taID, semID, fallbackV1)
		indikatorsBySchool[skID] = inds
		aktifSambung, _, _ := resolveSchoolAlquranConfigForPeriod(database.DB, skID, taID, semID)
		sambungBySchool[skID] = aktifSambung
	}
	return indikatorsBySchool, sambungBySchool
}

func buildMasalResultEntry(
	ctx *tahfizMasalContext,
	siswa models.Siswa,
	riwayat models.RiwayatKelas,
	nilai interface{},
	details interface{},
	sambungAyat interface{},
	indikators []models.IndikatorTahfiz,
	aktifSambungAyat bool,
) map[string]interface{} {
	return map[string]interface{}{
		"nilai":              nilai,
		"details":            details,
		"sambung_ayat":       sambungAyat,
		"indikators":         indikators,
		"aktif_sambung_ayat": aktifSambungAyat,
		"siswa":              siswa,
		"riwayat":            riwayat,
		"sekolah":            ctx.sekolahByID[riwayat.SekolahID],
		"kelas":              ctx.kelas,
		"semester":           ctx.semester,
		"tahun_ajaran":       ctx.tahunAjaran,
		"sekolah_id":         riwayat.SekolahID,
		"tahun_ajaran_id":    ctx.taID,
		"semester_id":        ctx.semID,
		"jenis_penilaian":    ctx.jenisPenilaian,
		"mata_pelajaran":     ctx.mapel,
	}
}

func parseValidJuzSetInMemory(juzYangDiujikan *string) map[int]bool {
	if juzYangDiujikan == nil || strings.TrimSpace(*juzYangDiujikan) == "" {
		return nil
	}
	validInts, normalizedStr, err := normalizeJuzSelectionList(*juzYangDiujikan)
	if err != nil || len(validInts) == 0 {
		return nil
	}
	*juzYangDiujikan = normalizedStr
	validSet := make(map[int]bool, len(validInts))
	for _, j := range validInts {
		validSet[j] = true
	}
	return validSet
}

func computeTahfizMasalHeaderInMemory(
	header *models.NilaiTahfiz,
	kriteriaCache map[kriteriaCacheKey][]models.KriteriaPenilaianItem,
) {
	kriteria := getCachedKriteria(database.DB, kriteriaCache, header.SekolahID, header.TahunAjaranID, header.SemesterID, header.JenisPenilaian)
	if header.JenisPenilaian != JenisPenilaianKelulusan && header.PembaginYangDigunakan > 0 {
		header.PembaginYangDigunakan = 0
		details := header.Details
		if validSet := parseValidJuzSetInMemory(&header.JuzYangDiujikan); len(validSet) > 0 {
			filtered := make([]models.NilaiTahfizDetail, 0, len(details))
			for _, d := range details {
				if d.Juz == 0 || validSet[d.Juz] {
					filtered = append(filtered, d)
				}
			}
			details = filtered
		}
		calculateNilaiTahfizHeader(header, details, kriteria)
		return
	}
	header.Predikat = expectedHeaderPredikat(header.JumlahMateri, header.NilaiAkhir, kriteria)
}

func GetNilaiTahfizMasalHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := loadTahfizMasalContext(w, r)
	if !ok {
		return
	}
	results := make([]map[string]interface{}, 0, len(ctx.riwayatList))
	if len(ctx.riwayatList) == 0 {
		response.JSON(w, http.StatusOK, results)
		return
	}

	var headers []models.NilaiTahfiz
	if err := database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("Details.Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("SambungAyat", func(db *gorm.DB) *gorm.DB {
		return db.Order("juz ASC, id ASC")
	}).Where(
		"siswa_id IN ? AND sekolah_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		ctx.siswaIDs, ctx.sekolahIDs, ctx.taID, ctx.semID, ctx.jenisPenilaian, ctx.mapel,
	).Order("id ASC").Find(&headers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tahfiz masal", err)
		return
	}

	indikatorsBySchool, sambungBySchool := loadSchoolAlquranMasalMetadata(ctx.sekolahIDs, ctx.taID, ctx.semID)
	headerByKey := make(map[tahfizMasalKey]models.NilaiTahfiz, len(headers))
	kriteriaCache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)
	for _, h := range headers {
		key := tahfizMasalKey{siswaID: h.SiswaID, sekolahID: h.SekolahID}
		if _, exists := headerByKey[key]; !exists {
			computeTahfizMasalHeaderInMemory(&h, kriteriaCache)
			headerByKey[key] = h
		}
	}

	for _, riwayat := range ctx.riwayatList {
		siswa, foundSiswa := ctx.siswaByID[riwayat.SiswaID]
		if !foundSiswa {
			continue
		}

		inds := indikatorsBySchool[riwayat.SekolahID]
		aktifSambung := sambungBySchool[riwayat.SekolahID]

		key := tahfizMasalKey{siswaID: siswa.ID, sekolahID: riwayat.SekolahID}
		header, foundHeader := headerByKey[key]
		if !foundHeader {
			results = append(results, buildMasalResultEntry(
				ctx, siswa, riwayat, nil, []models.NilaiTahfizDetail{}, []models.NilaiTahfizSambungAyat{}, inds, aktifSambung,
			))
			continue
		}

		details := header.Details
		if details == nil {
			details = []models.NilaiTahfizDetail{}
		}
		sambungAyat := header.SambungAyat
		if sambungAyat == nil {
			sambungAyat = []models.NilaiTahfizSambungAyat{}
		}
		results = append(results, buildMasalResultEntry(
			ctx, siswa, riwayat, header, details, sambungAyat, inds, aktifSambung,
		))
	}

	response.JSON(w, http.StatusOK, results)
}
