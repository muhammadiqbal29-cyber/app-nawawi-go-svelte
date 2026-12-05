package nilai

import (
	"net/http"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
)

func computeTahfizV2MasalHeaderInMemory(
	header *models.NilaiTahfizV2,
	kriteriaCache map[kriteriaCacheKey][]models.KriteriaPenilaianItem,
) {
	kriteria := getCachedKriteria(database.DB, kriteriaCache, header.SekolahID, header.JenisPenilaian)
	if header.JenisPenilaian != JenisPenilaianKelulusan && header.PembaginYangDigunakan > 0 {
		header.PembaginYangDigunakan = 0
		details := header.Details
		if validSet := parseValidJuzSetInMemory(&header.JuzYangDiujikan); len(validSet) > 0 {
			filtered := make([]models.NilaiTahfizDetailV2, 0, len(details))
			for _, d := range details {
				if d.Juz == 0 || validSet[d.Juz] {
					filtered = append(filtered, d)
				}
			}
			details = filtered
		}
		calculateNilaiTahfizV2Header(header, details, kriteria)
		return
	}
	header.Predikat = expectedHeaderPredikat(header.JumlahMateri, header.NilaiAkhir, kriteria)
}

func GetNilaiTahfizV2MasalHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := loadTahfizMasalContext(w, r)
	if !ok {
		return
	}
	results := make([]map[string]interface{}, 0, len(ctx.riwayatList))
	if len(ctx.riwayatList) == 0 {
		response.JSON(w, http.StatusOK, results)
		return
	}

	var headers []models.NilaiTahfizV2
	if err := database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Preload("SambungAyat", func(db *gorm.DB) *gorm.DB {
		return db.Order("juz ASC, id ASC")
	}).Where(
		"siswa_id IN ? AND sekolah_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		ctx.siswaIDs, ctx.sekolahIDs, ctx.taID, ctx.semID, ctx.jenisPenilaian, ctx.mapel,
	).Order("id ASC").Find(&headers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tahfiz v2 masal", err)
		return
	}

	headerByKey := make(map[tahfizMasalKey]models.NilaiTahfizV2, len(headers))
	kriteriaCache := make(map[kriteriaCacheKey][]models.KriteriaPenilaianItem)
	for _, h := range headers {
		key := tahfizMasalKey{siswaID: h.SiswaID, sekolahID: h.SekolahID}
		if _, exists := headerByKey[key]; !exists {
			computeTahfizV2MasalHeaderInMemory(&h, kriteriaCache)
			headerByKey[key] = h
		}
	}

	for _, riwayat := range ctx.riwayatList {
		siswa, foundSiswa := ctx.siswaByID[riwayat.SiswaID]
		if !foundSiswa {
			continue
		}

		key := tahfizMasalKey{siswaID: siswa.ID, sekolahID: riwayat.SekolahID}
		header, foundHeader := headerByKey[key]
		if !foundHeader {
			results = append(results, buildMasalResultEntry(
				ctx, siswa, riwayat, nil, []models.NilaiTahfizDetailV2{}, []models.NilaiTahfizSambungAyatV2{}, true,
			))
			continue
		}

		details := header.Details
		if details == nil {
			details = []models.NilaiTahfizDetailV2{}
		}
		sambungAyat := header.SambungAyat
		if sambungAyat == nil {
			sambungAyat = []models.NilaiTahfizSambungAyatV2{}
		}
		results = append(results, buildMasalResultEntry(
			ctx, siswa, riwayat, header, details, sambungAyat, true,
		))
	}

	response.JSON(w, http.StatusOK, results)
}
