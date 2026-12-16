package nilai

import (
	"net/http"
	"strconv"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
)

func GetNilaiTasmiMasalHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := loadMasalContextWithDefaultMapel(w, r, "Ujian Tasmi")
	if !ok {
		return
	}
	tahap, _ := strconv.Atoi(r.URL.Query().Get("tahap"))
	if tahap == 0 {
		tahap = 1
	}

	results := make([]map[string]interface{}, 0, len(ctx.riwayatList))
	if len(ctx.riwayatList) == 0 {
		response.JSON(w, http.StatusOK, results)
		return
	}

	var headers []models.NilaiTasmi
	if err := database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("Details.Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where(
		"siswa_id IN ? AND sekolah_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ? AND tahap = ?",
		ctx.siswaIDs, ctx.sekolahIDs, ctx.taID, ctx.semID, ctx.jenisPenilaian, ctx.mapel, tahap,
	).Order("id ASC").Find(&headers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tasmi masal", err)
		return
	}

	syncTasmiListPredikats(database.DB, headers)
	indikatorsBySchool, _ := loadSchoolAlquranMasalMetadata(ctx.sekolahIDs, ctx.taID, ctx.semID)

	headerByKey := make(map[tahfizMasalKey]models.NilaiTasmi, len(headers))
	for _, h := range headers {
		key := tahfizMasalKey{siswaID: h.SiswaID, sekolahID: h.SekolahID}
		if _, exists := headerByKey[key]; !exists {
			headerByKey[key] = h
		}
	}

	for _, riwayat := range ctx.riwayatList {
		siswa, found := ctx.siswaByID[riwayat.SiswaID]
		if !found {
			continue
		}
		inds := indikatorsBySchool[riwayat.SekolahID]
		key := tahfizMasalKey{siswaID: siswa.ID, sekolahID: riwayat.SekolahID}
		header, foundHeader := headerByKey[key]

		var nilaiVal interface{}
		var detailsVal interface{} = []models.NilaiTasmiDetail{}
		if foundHeader {
			nilaiVal = header
			if header.Details != nil {
				detailsVal = header.Details
			}
		}

		results = append(results, map[string]interface{}{
			"nilai":           nilaiVal,
			"details":         detailsVal,
			"indikators":      inds,
			"siswa":           siswa,
			"riwayat":         riwayat,
			"sekolah":         ctx.sekolahByID[riwayat.SekolahID],
			"kelas":           ctx.kelas,
			"semester":        ctx.semester,
			"tahun_ajaran":    ctx.tahunAjaran,
			"sekolah_id":      riwayat.SekolahID,
			"tahun_ajaran_id": ctx.taID,
			"semester_id":     ctx.semID,
			"jenis_penilaian": ctx.jenisPenilaian,
			"mata_pelajaran":  ctx.mapel,
			"tahap":           tahap,
		})
	}

	response.JSON(w, http.StatusOK, results)
}
