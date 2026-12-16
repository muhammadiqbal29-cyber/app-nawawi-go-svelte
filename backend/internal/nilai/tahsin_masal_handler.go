package nilai

import (
	"net/http"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
)

type tahsinScalePair struct {
	min  int
	maks int
}

type tahsinMasalAux struct {
	indikatorsBySekolah map[int][]models.IndikatorTahsin
	catatanBySiswa      map[int]string
	scaleBySekolah      map[int]tahsinScalePair
	kriteriaBySekolah   map[int][]models.KriteriaPenilaianItem
}

func loadTahsinMasalAux(ctx *tahfizMasalContext) (*tahsinMasalAux, error) {
	aux := &tahsinMasalAux{
		indikatorsBySekolah: make(map[int][]models.IndikatorTahsin, len(ctx.sekolahIDs)),
		catatanBySiswa:      make(map[int]string, len(ctx.siswaIDs)),
		scaleBySekolah:      make(map[int]tahsinScalePair, len(ctx.sekolahIDs)),
		kriteriaBySekolah:   make(map[int][]models.KriteriaPenilaianItem, len(ctx.sekolahIDs)),
	}
	if len(ctx.riwayatList) == 0 {
		return aux, nil
	}

	var allIndikators []models.IndikatorTahsin
	if err := database.DB.Where("sekolah_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", ctx.sekolahIDs, ctx.taID, ctx.semID, true).
		Order("jilid ASC, urutan ASC, id ASC").
		Find(&allIndikators).Error; err != nil {
		return nil, err
	}
	for _, ind := range allIndikators {
		aux.indikatorsBySekolah[ind.SekolahID] = append(aux.indikatorsBySekolah[ind.SekolahID], ind)
	}

	for _, skID := range ctx.sekolahIDs {
		_, minVal, maksVal := resolveSchoolAlquranConfigForPeriod(database.DB, skID, ctx.taID, ctx.semID)
		aux.scaleBySekolah[skID] = tahsinScalePair{min: minVal, maks: maksVal}
		aux.kriteriaBySekolah[skID] = GetKriteriaPenilaianFromDB(database.DB, skID, ctx.jenisPenilaian, ctx.taID, ctx.semID)
	}

	var catList []models.CatatanRapor
	if err := database.DB.Where("siswa_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_rapor = ?",
		ctx.siswaIDs, ctx.taID, ctx.semID, "tahsin").
		Order("id ASC").
		Find(&catList).Error; err != nil {
		return nil, err
	}
	for _, c := range catList {
		if _, exists := aux.catatanBySiswa[c.SiswaID]; !exists {
			aux.catatanBySiswa[c.SiswaID] = c.Catatan
		}
	}

	return aux, nil
}

func buildTahsinMasalEntry(
	ctx *tahfizMasalContext,
	aux *tahsinMasalAux,
	siswa models.Siswa,
	riwayat models.RiwayatKelas,
	header *models.NilaiTahsin,
	details []models.NilaiTahsinDetail,
	headerCatatan string,
) map[string]interface{} {
	indikators := aux.indikatorsBySekolah[riwayat.SekolahID]
	if indikators == nil {
		indikators = []models.IndikatorTahsin{}
	}
	catatanText := aux.catatanBySiswa[siswa.ID]
	if catatanText == "" && headerCatatan != "" {
		catatanText = headerCatatan
	}

	scale := aux.scaleBySekolah[riwayat.SekolahID]
	if scale.maks <= 0 {
		scale = tahsinScalePair{min: 1, maks: 100}
	}
	if header != nil && header.JumlahIndikator > 0 && header.SkorMaks > 0 {
		scale.min = header.SkorMin
		if scale.min <= 0 {
			scale.min = 1
		}
		scale.maks = header.SkorMaks
	}

	kriteria := aux.kriteriaBySekolah[riwayat.SekolahID]
	var nilaiPayload interface{}
	if header != nil {
		hCopy := *header
		hCopy.Predikat = expectedTahsinHeaderPredikat(hCopy.JumlahIndikator, hCopy.NilaiAkhir, kriteria)
		nilaiPayload = hCopy
	}

	return map[string]interface{}{
		"nilai":              nilaiPayload,
		"details":            details,
		"indikator_list":     indikators,
		"kriteria_penilaian": kriteria,
		"skor_min":           scale.min,
		"skor_maks":          scale.maks,
		"catatan":         catatanText,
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
	}
}

// GetNilaiTahsinMasalHandler mengambil nilai tahsin terpadu masal untuk seluruh siswa di satu rombel kelas secara bulk.
func GetNilaiTahsinMasalHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := loadMasalContextWithDefaultMapel(w, r, "Tahsin")
	if !ok {
		return
	}
	results := make([]map[string]interface{}, 0, len(ctx.riwayatList))
	if len(ctx.riwayatList) == 0 {
		response.JSON(w, http.StatusOK, results)
		return
	}

	aux, err := loadTahsinMasalAux(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data tahsin masal", err)
		return
	}

	var headers []models.NilaiTahsin
	if err := database.DB.Preload("Details", func(db *gorm.DB) *gorm.DB {
		return db.Order("jilid ASC, urutan ASC, id ASC")
	}).Where(
		"siswa_id IN ? AND sekolah_id IN ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		ctx.siswaIDs, ctx.sekolahIDs, ctx.taID, ctx.semID, ctx.jenisPenilaian, ctx.mapel,
	).Order("id ASC").Find(&headers).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil nilai tahsin masal", err)
		return
	}

	headerByKey := make(map[tahfizMasalKey]models.NilaiTahsin, len(headers))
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
		key := tahfizMasalKey{siswaID: siswa.ID, sekolahID: riwayat.SekolahID}
		header, foundHeader := headerByKey[key]
		if !foundHeader {
			results = append(results, buildTahsinMasalEntry(
				ctx, aux, siswa, riwayat, nil, []models.NilaiTahsinDetail{}, "",
			))
			continue
		}
		details := header.Details
		if details == nil {
			details = []models.NilaiTahsinDetail{}
		}
		results = append(results, buildTahsinMasalEntry(
			ctx, aux, siswa, riwayat, &header, details, header.Catatan,
		))
	}

	response.JSON(w, http.StatusOK, results)
}

func GetNilaiTahsinV2MasalHandler(w http.ResponseWriter, r *http.Request) {
	GetNilaiTahsinMasalHandler(w, r)
}
