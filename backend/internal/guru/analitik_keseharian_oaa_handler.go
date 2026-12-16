package guru

import (
	"fmt"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/nilai"
	"siakad-nawawi-be/internal/response"
)

type pelanggaranJoinRow struct {
	SiswaID int     `gorm:"column:siswa_id"`
	Poin    float64 `gorm:"column:poin"`
	Nama    string  `gorm:"column:nama"`
}

type iqobJoinRow struct {
	SiswaID int     `gorm:"column:siswa_id"`
	Poin    float64 `gorm:"column:poin"`
	Nama    string  `gorm:"column:nama"`
}

func isPemutihanJenisNama(nama string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(nama)), "pemutihan")
}

// GetAnalitikKeseharianHandler mengembalikan agregasi indikator adab (0–100), pelanggaran, iqob, dan pemutihan.
func GetAnalitikKeseharianHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "keseharian")
	if !ok {
		return
	}

	roster, err := loadAnalitikRoster(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.KelasID, ctx.Rombel)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar siswa aktif.", err)
		return
	}
	rosterMap := make(map[int]analitikRosterRow, len(roster))
	for _, row := range roster {
		rosterMap[row.SiswaID] = row
	}

	var indikators []models.IndikatorKeseharian
	database.DB.Where("sekolah_id = ? AND aktif = ?", ctx.Sekolah.ID, true).
		Order("id ASC").Find(&indikators)

	var nilaiAdab []models.NilaiAkhirKeseharian
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
		Find(&nilaiAdab)

	type indAgg struct {
		ID             int
		Nama           string
		NilaiPengurang float64
		Sum            float64
		Count          int
	}
	indAggMap := make(map[int]*indAgg, len(indikators))
	for _, ind := range indikators {
		indAggMap[ind.ID] = &indAgg{
			ID:             ind.ID,
			Nama:           ind.Nama,
			NilaiPengurang: ind.NilaiPengurang,
		}
	}

	studentAdabSum := make(map[int]float64)
	studentAdabCnt := make(map[int]int)
	classMap, classKeyBySiswa := newClassBarMap(roster)
	totalAdabSum := 0.0
	totalAdabCnt := 0

	for _, na := range nilaiAdab {
		if _, exists := rosterMap[na.SiswaID]; !exists {
			continue
		}
		if agg, exists := indAggMap[na.IndikatorID]; exists {
			agg.Sum += na.PoinAkhir
			agg.Count++
		}
		studentAdabSum[na.SiswaID] += na.PoinAkhir
		studentAdabCnt[na.SiswaID]++
		totalAdabSum += na.PoinAkhir
		totalAdabCnt++
		if clsAgg := classMap[classKeyBySiswa[na.SiswaID]]; clsAgg != nil {
			clsAgg.sum += na.PoinAkhir
			clsAgg.cnt++
		}
	}
	for sid, adabCnt := range studentAdabCnt {
		if adabCnt > 0 {
			if clsAgg := classMap[classKeyBySiswa[sid]]; clsAgg != nil {
				clsAgg.SudahDinilai++
			}
		}
	}

	indBars := make([]map[string]interface{}, 0, len(indikators))
	var topInd, weakInd map[string]interface{}
	highestVal := -1.0
	lowestVal := 999.0

	for _, ind := range indikators {
		agg := indAggMap[ind.ID]
		avg := 0.0
		if agg.Count > 0 {
			avg = round2(agg.Sum / float64(agg.Count))
		}
		item := map[string]interface{}{
			"id":              agg.ID,
			"nama":            agg.Nama,
			"nilai_pengurang": agg.NilaiPengurang,
			"avg_poin":        avg,
			"sample_count":    agg.Count,
		}
		indBars = append(indBars, item)
		if agg.Count > 0 {
			if avg > highestVal {
				highestVal = avg
				topInd = item
			}
			if avg < lowestVal {
				lowestVal = avg
				weakInd = item
			}
		}
	}
	sort.Slice(indBars, func(i, j int) bool {
		ci := indBars[i]["sample_count"].(int)
		cj := indBars[j]["sample_count"].(int)
		if (ci > 0) != (cj > 0) {
			return ci > 0
		}
		return indBars[i]["avg_poin"].(float64) > indBars[j]["avg_poin"].(float64)
	})

	// Pelanggaran
	var pelanggaranRows []pelanggaranJoinRow
	database.DB.Table("catatan_pelanggarans cp").
		Select("cp.siswa_id, cp.poin, COALESCE(jp.nama, 'Pelanggaran Lain') AS nama").
		Joins("LEFT JOIN jenis_pelanggarans jp ON jp.id = cp.jenis_pelanggaran_id").
		Where("cp.sekolah_id = ? AND cp.tahun_ajaran_id = ? AND cp.semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
		Scan(&pelanggaranRows)

	type caseGroup struct {
		Nama      string  `json:"nama"`
		Count     int     `json:"count"`
		TotalPoin float64 `json:"total_poin"`
	}
	violGroups := make(map[string]*caseGroup)
	studentViolPoin := make(map[int]float64)
	studentViolCnt := make(map[int]int)
	totalPelanggaranKasus := 0
	totalPelanggaranPoin := 0.0

	for _, p := range pelanggaranRows {
		if _, exists := rosterMap[p.SiswaID]; !exists {
			continue
		}
		totalPelanggaranKasus++
		totalPelanggaranPoin += p.Poin
		studentViolPoin[p.SiswaID] += p.Poin
		studentViolCnt[p.SiswaID]++
		if clsAgg := classMap[classKeyBySiswa[p.SiswaID]]; clsAgg != nil {
			clsAgg.SecondaryCount++
		}
		g, okG := violGroups[p.Nama]
		if !okG {
			g = &caseGroup{Nama: p.Nama}
			violGroups[p.Nama] = g
		}
		g.Count++
		g.TotalPoin += p.Poin
	}

	// Iqob & Pemutihan (Pemutihan dicatat melalui jenis_iqobs bertipe 'pemutihan')
	var iqobRows []iqobJoinRow
	database.DB.Table("catatan_iqobs ci").
		Select("ci.siswa_id, ci.poin, COALESCE(ji.nama, 'Iqob Lain') AS nama").
		Joins("LEFT JOIN jenis_iqobs ji ON ji.id = ci.jenis_iqob_id").
		Where("ci.sekolah_id = ? AND ci.tahun_ajaran_id = ? AND ci.semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
		Scan(&iqobRows)

	iqobGroups := make(map[string]*caseGroup)
	studentIqobPoin := make(map[int]float64)
	studentIqobCnt := make(map[int]int)
	studentPemutihanCnt := make(map[int]int)
	totalIqobKasus := 0
	totalIqobPoin := 0.0
	totalPemutihanKasus := 0
	totalPemutihanPoin := 0.0

	for _, q := range iqobRows {
		if _, exists := rosterMap[q.SiswaID]; !exists {
			continue
		}
		studentIqobPoin[q.SiswaID] += q.Poin
		if isPemutihanJenisNama(q.Nama) {
			totalPemutihanKasus++
			totalPemutihanPoin += q.Poin
			studentPemutihanCnt[q.SiswaID]++
			continue
		}
		totalIqobKasus++
		totalIqobPoin += q.Poin
		studentIqobCnt[q.SiswaID]++
		if clsAgg := classMap[classKeyBySiswa[q.SiswaID]]; clsAgg != nil {
			clsAgg.TertiaryCount++
		}
		g, okG := iqobGroups[q.Nama]
		if !okG {
			g = &caseGroup{Nama: q.Nama}
			iqobGroups[q.Nama] = g
		}
		g.Count++
		g.TotalPoin += q.Poin
	}

	toSortedSlice := func(m map[string]*caseGroup) []caseGroup {
		out := make([]caseGroup, 0, len(m))
		for _, g := range m {
			g.TotalPoin = round2(g.TotalPoin)
			out = append(out, *g)
		}
		sort.Slice(out, func(i, j int) bool {
			if out[i].Count != out[j].Count {
				return out[i].Count > out[j].Count
			}
			return out[i].TotalPoin > out[j].TotalPoin
		})
		if len(out) > 6 {
			out = out[:6]
		}
		return out
	}

	type keseharianStudent struct {
		SiswaID         int     `json:"siswa_id"`
		Nama            string  `json:"nama"`
		KelasLabel      string  `json:"kelas_label"`
		AvgAdab         float64 `json:"avg_adab"`
		PelanggaranCnt  int     `json:"pelanggaran_count"`
		IqobCnt         int     `json:"iqob_count"`
		PemutihanCnt    int     `json:"pemutihan_count"`
		PoinPelanggaran float64 `json:"poin_pelanggaran"`
		PoinIqob        float64 `json:"poin_iqob"`
		SisaPoin        float64 `json:"sisa_poin"`
	}

	priorityStudents := make([]keseharianStudent, 0)
	for _, st := range roster {
		vp := studentViolPoin[st.SiswaID]
		ip := studentIqobPoin[st.SiswaID]
		vc := studentViolCnt[st.SiswaID]
		ic := studentIqobCnt[st.SiswaID]
		pc := studentPemutihanCnt[st.SiswaID]
		adabCnt := studentAdabCnt[st.SiswaID]
		if vc == 0 && adabCnt == 0 {
			continue
		}
		avgAdab := 0.0
		if adabCnt > 0 {
			avgAdab = round2(studentAdabSum[st.SiswaID] / float64(adabCnt))
		}
		sisa := math.Max(0, vp-ip)
		priorityStudents = append(priorityStudents, keseharianStudent{
			SiswaID:         st.SiswaID,
			Nama:            st.NamaLengkap,
			KelasLabel:      st.ClassLabel(),
			AvgAdab:         avgAdab,
			PelanggaranCnt:  vc,
			IqobCnt:         ic,
			PemutihanCnt:    pc,
			PoinPelanggaran: round2(vp),
			PoinIqob:        round2(ip),
			SisaPoin:        round2(sisa),
		})
	}
	sort.Slice(priorityStudents, func(i, j int) bool {
		if priorityStudents[i].PelanggaranCnt != priorityStudents[j].PelanggaranCnt {
			return priorityStudents[i].PelanggaranCnt > priorityStudents[j].PelanggaranCnt
		}
		if priorityStudents[i].AvgAdab != priorityStudents[j].AvgAdab {
			return priorityStudents[i].AvgAdab < priorityStudents[j].AvgAdab
		}
		return priorityStudents[i].Nama < priorityStudents[j].Nama
	})
	if len(priorityStudents) > 25 {
		priorityStudents = priorityStudents[:25]
	}

	avgKeseluruhan := 0.0
	if totalAdabCnt > 0 {
		avgKeseluruhan = round2(totalAdabSum / float64(totalAdabCnt))
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"kpi": map[string]interface{}{
			"total_siswa":             len(roster),
			"jumlah_indikator_aktif":  len(indikators),
			"rata_adab_keseluruhan":   avgKeseluruhan,
			"adab_tertinggi":          topInd,
			"adab_terlemah":           weakInd,
			"total_pelanggaran":       totalPelanggaranKasus,
			"total_poin_pelanggaran":  round2(totalPelanggaranPoin),
			"total_iqob":              totalIqobKasus,
			"total_poin_iqob":         round2(totalIqobPoin),
			"total_pemutihan":         totalPemutihanKasus,
			"total_poin_pemutihan":    round2(totalPemutihanPoin),
		},
		"indikator_bars":    indBars,
		"top_violations":    toSortedSlice(violGroups),
		"top_iqobs":         toSortedSlice(iqobGroups),
		"class_bars":        finalizeClassBars(classMap, 100),
		"priority_students": priorityStudents,
	})
}

// GetAnalitikOAAListHandler mengembalikan daftar ringan siswa untuk pencarian drawer OAA.
func GetAnalitikOAAListHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "")
	if !ok {
		return
	}
	if len(ctx.AllowedModules) == 0 {
		response.Error(w, http.StatusForbidden, "Tidak ada modul analitik aktif.", nil)
		return
	}

	roster, err := loadAnalitikRoster(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.KelasID, ctx.Rombel)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar siswa.", err)
		return
	}

	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	limit := 40
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		if parsed, convErr := strconv.Atoi(rawLimit); convErr == nil && parsed > 0 && parsed <= 120 {
			limit = parsed
		}
	}

	items := make([]map[string]interface{}, 0, limit)
	for _, st := range roster {
		if q != "" {
			haystack := strings.ToLower(st.NamaLengkap + " " + st.NIS + " " + st.ClassLabel())
			if !strings.Contains(haystack, q) {
				continue
			}
		}
		items = append(items, map[string]interface{}{
			"siswa_id":    st.SiswaID,
			"nama":        st.NamaLengkap,
			"nis":         st.NIS,
			"kelas_id":    st.KelasID,
			"kelas_label": st.ClassLabel(),
			"rombel":      st.Rombel,
		})
		if len(items) >= limit {
			break
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"students": items,
		"total":    len(roster),
	})
}

// GetAnalitikOAASiswaHandler menyusun profil holistik "OAA" (Tanpa AI) per siswa sesuai modul aktif sekolah.
func GetAnalitikOAASiswaHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "")
	if !ok {
		return
	}
	if len(ctx.AllowedModules) == 0 {
		response.Error(w, http.StatusForbidden, "Tidak ada modul analitik aktif.", nil)
		return
	}

	vars := mux.Vars(r)
	siswaID, err := strconv.Atoi(vars["siswa_id"])
	if err != nil || siswaID <= 0 {
		response.Error(w, http.StatusBadRequest, "ID siswa tidak valid.", nil)
		return
	}

	roster, err := loadAnalitikRoster(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, 0, "")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data siswa.", err)
		return
	}
	var studentInfo *analitikRosterRow
	for i := range roster {
		if roster[i].SiswaID == siswaID {
			studentInfo = &roster[i]
			break
		}
	}
	if studentInfo == nil {
		response.Error(w, http.StatusNotFound, "Siswa tidak ditemukan pada jenjang dan tahun ajaran aktif ini.", nil)
		return
	}

	type oaaAxis struct {
		Key       string  `json:"key"`
		Label     string  `json:"label"`
		Score     float64 `json:"score"`
		Available bool    `json:"available"`
		Subtitle  string  `json:"subtitle"`
	}

	axes := make([]oaaAxis, 0, 4)
	var summaryNotes []string
	var alquranDetail, diniyahDetail, adabDetail, disiplinDetail map[string]interface{}

	// 1. Pilar Al-Qur'an (Tahfiz + Sambung Ayat + Tasmi' + Tahsin)
	if ctx.ModuleSet["tahfiz"] || ctx.ModuleSet["tahsin"] {
		var alqParts []float64
		var subDetails []string
		var tahfizVal, sambungVal, tasmiVal, tahsinRaw, tahsinPct float64
		var tahfizSurah, tahsinJilid int
		var tahsinSkalaMaks int
		var tahsinPred, tahfizPred string

		if ctx.ModuleSet["tahfiz"] {
			var thSemester models.NilaiTahfiz
			if errH := database.DB.Where(
				"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
				siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, nilai.JenisPenilaianSemester,
			).First(&thSemester).Error; errH == nil && (thSemester.JumlahMateri > 0 || thSemester.NilaiAkhir > 0) {
				tahfizVal = round2(thSemester.NilaiAkhir)
				tahfizSurah = thSemester.JumlahMateri
				tahfizPred = thSemester.Predikat
				alqParts = append(alqParts, tahfizVal)
				subDetails = append(subDetails, fmt.Sprintf("Tahfiz %.1f (%d materi)", tahfizVal, tahfizSurah))

				var saRows []models.NilaiTahfizSambungAyat
				database.DB.Where("nilai_tahfiz_id = ? AND nilai IS NOT NULL", thSemester.ID).Find(&saRows)
				if len(saRows) > 0 {
					saSum := 0.0
					for _, sa := range saRows {
						saSum += float64(*sa.Nilai)
					}
					sambungVal = round2(saSum / float64(len(saRows)))
					alqParts = append(alqParts, sambungVal)
					subDetails = append(subDetails, fmt.Sprintf("Sambung Ayat %.1f", sambungVal))
				}
			}

			var tasmis []models.NilaiTasmi
			database.DB.Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?",
				siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
				Order("tahap ASC").Find(&tasmis)
			tasmiSum := 0.0
			tasmiCnt := 0
			for _, tm := range tasmis {
				if tm.JumlahMateri > 0 || tm.NilaiAkhir > 0 {
					tasmiSum += tm.NilaiAkhir
					tasmiCnt++
				}
			}
			if tasmiCnt > 0 {
				tasmiVal = round2(tasmiSum / float64(tasmiCnt))
				alqParts = append(alqParts, tasmiVal)
				subDetails = append(subDetails, fmt.Sprintf("Tasmi' %.1f (%d tahap)", tasmiVal, tasmiCnt))
			}
		}

		if ctx.ModuleSet["tahsin"] {
			_, _, configMaks := nilai.ResolveSchoolAlquranConfig(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID)
			tahsinSkalaMaks = configMaks
			var ts models.NilaiTahsin
			if errT := database.DB.Where(
				"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
				siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, "semester",
			).First(&ts).Error; errT == nil && ts.Predikat != "-" && (ts.JumlahIndikator > 0 || ts.NilaiAkhir > 0) {
				tahsinJilid = ts.Jilid
				tahsinRaw = round2(ts.NilaiAkhir)
				tahsinPred = ts.Predikat
				if ts.SkorMaks > 0 {
					tahsinSkalaMaks = ts.SkorMaks
				}
				if ts.TotalBobot > 0 || tahsinSkalaMaks >= 100 || (tahsinSkalaMaks > 0 && tahsinRaw > float64(tahsinSkalaMaks)) {
					tahsinPct = round2(math.Min(100, math.Max(0, tahsinRaw)))
					alqParts = append(alqParts, tahsinPct)
					subDetails = append(subDetails, fmt.Sprintf("Tahsin Jilid %d: %.2f (%s)", tahsinJilid, tahsinPct, tahsinPred))
				} else if tahsinSkalaMaks > 0 {
					tahsinPct = round2(math.Min(100, (tahsinRaw/float64(tahsinSkalaMaks))*100))
					alqParts = append(alqParts, tahsinPct)
					subDetails = append(subDetails, fmt.Sprintf("Tahsin Jilid %d: %.2f/%d (%s)", tahsinJilid, tahsinRaw, tahsinSkalaMaks, tahsinPred))
				}
			}
		}

		alqScore := 0.0
		if len(alqParts) > 0 {
			s := 0.0
			for _, v := range alqParts {
				s += v
			}
			alqScore = round2(s / float64(len(alqParts)))
		}
		subtitle := "Belum ada nilai Al-Qur'an di semester ini"
		if len(subDetails) > 0 {
			subtitle = strings.Join(subDetails, " • ")
		}
		axes = append(axes, oaaAxis{
			Key:       "alquran",
			Label:     "Al-Qur'an",
			Score:     alqScore,
			Available: len(alqParts) > 0,
			Subtitle:  subtitle,
		})
		alquranDetail = map[string]interface{}{
			"skor_gabungan":     alqScore,
			"tahfiz_nilai":      tahfizVal,
			"tahfiz_surah":      tahfizSurah,
			"tahfiz_predikat":   tahfizPred,
			"sambung_ayat":      sambungVal,
			"tasmi_nilai":       tasmiVal,
			"tahsin_jilid":      tahsinJilid,
			"tahsin_nilai_asli": tahsinRaw,
			"tahsin_skala_maks": tahsinSkalaMaks,
			"tahsin_persen":     tahsinPct,
			"tahsin_predikat":   tahsinPred,
		}
		if len(subDetails) > 0 {
			summaryNotes = append(summaryNotes, "Al-Qur'an: "+strings.Join(subDetails, ", ")+".")
		} else {
			summaryNotes = append(summaryNotes, "Al-Qur'an: Belum ada nilai yang masuk di semester aktif.")
		}
	}

	// 2. Pilar Diniyah
	if ctx.ModuleSet["diniyah"] {
		type diniyahRow struct {
			NamaMapel  string  `gorm:"column:nama_mapel"`
			RataUh     float64 `gorm:"column:rata_uh"`
			MurniPts   int     `gorm:"column:murni_pts"`
			NaPts      int     `gorm:"column:na_pts"`
			Pas        int     `gorm:"column:pas"`
			NilaiRapor float64 `gorm:"column:nilai_rapor"`
		}
		var dRows []diniyahRow
		database.DB.Table("nilai_diniyahs nd").
			Select("m.nama_mapel, nd.rata_uh, nd.murni_pts, nd.na_pts, nd.pas, CASE WHEN COALESCE(nd.nilai_rapor, 0) > 0 THEN nd.nilai_rapor ELSE ROUND((nd.rata_uh*0.4)+(nd.na_pts*0.3)+(nd.pas*0.3), 2) END AS nilai_rapor").
			Joins("INNER JOIN mapel_diniyahs m ON m.id = nd.mapel_diniyah_id AND m.sekolah_id = ?", ctx.Sekolah.ID).
			Where("nd.siswa_id = ? AND nd.tahun_ajaran_id = ? AND nd.semester_id = ?", siswaID, ctx.TahunAjaranID, ctx.SemesterID).
			Where("(nd.rata_uh > 0 OR nd.murni_pts > 0 OR nd.na_pts > 0 OR nd.pas > 0 OR nd.nilai_rapor > 0)").
			Order("nilai_rapor ASC, m.urutan ASC").
			Scan(&dRows)

		sumRapor := 0.0
		belowKKM := 0
		mapels := make([]map[string]interface{}, 0, len(dRows))
		for _, dr := range dRows {
			sumRapor += dr.NilaiRapor
			if dr.NilaiRapor < 65 {
				belowKKM++
			}
			mapels = append(mapels, map[string]interface{}{
				"mapel":       dr.NamaMapel,
				"rata_uh":     round2(dr.RataUh),
				"murni_pts":   dr.MurniPts,
				"na_pts":      dr.NaPts,
				"pas":         dr.Pas,
				"nilai_rapor": round2(dr.NilaiRapor),
			})
		}
		avgDiniyah := 0.0
		subtitle := "Belum ada nilai Diniyah di semester ini"
		var strongestMapel, weakestMapel interface{}
		if len(dRows) > 0 {
			avgDiniyah = round2(sumRapor / float64(len(dRows)))
			weakestMapel = mapels[0]
			strongestMapel = mapels[len(mapels)-1]
			subtitle = fmt.Sprintf("Rata-rata %.1f dari %d mapel (%d di bawah KKM 65)", avgDiniyah, len(dRows), belowKKM)
			summaryNotes = append(summaryNotes, fmt.Sprintf("Diniyah: Rata-rata %.1f (%d mapel; terlemah %s %.1f).", avgDiniyah, len(dRows), dRows[0].NamaMapel, dRows[0].NilaiRapor))
		}
		axes = append(axes, oaaAxis{
			Key:       "diniyah",
			Label:     "Diniyah",
			Score:     avgDiniyah,
			Available: len(dRows) > 0,
			Subtitle:  subtitle,
		})
		diniyahDetail = map[string]interface{}{
			"rata_rapor":     avgDiniyah,
			"jumlah_mapel":   len(dRows),
			"di_bawah_kkm":   belowKKM,
			"mapel_terlemah": weakestMapel,
			"mapel_terkuat":  strongestMapel,
			"daftar_mapel":   mapels,
		}
	}

	// 3. Pilar Keseharian (Adab & Disiplin)
	if ctx.ModuleSet["keseharian"] {
		type adabRow struct {
			Nama      string  `gorm:"column:nama"`
			PoinAkhir float64 `gorm:"column:poin_akhir"`
		}
		var aRows []adabRow
		database.DB.Table("nilai_akhir_keseharians nak").
			Select("COALESCE(ik.nama, 'Indikator') AS nama, nak.poin_akhir").
			Joins("LEFT JOIN indikator_keseharians ik ON ik.id = nak.indikator_id").
			Where("nak.siswa_id = ? AND nak.sekolah_id = ? AND nak.tahun_ajaran_id = ? AND nak.semester_id = ?", siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
			Order("nak.poin_akhir ASC").
			Scan(&aRows)

		adabAvg := 0.0
		subtitleAdab := "Belum ada catatan sesi adab keseharian"
		var topAdab, weakAdab interface{}
		if len(aRows) > 0 {
			s := 0.0
			for _, ar := range aRows {
				s += ar.PoinAkhir
			}
			adabAvg = round2(s / float64(len(aRows)))
			weakAdab = map[string]interface{}{"nama": aRows[0].Nama, "poin": round2(aRows[0].PoinAkhir)}
			topAdab = map[string]interface{}{"nama": aRows[len(aRows)-1].Nama, "poin": round2(aRows[len(aRows)-1].PoinAkhir)}
			subtitleAdab = fmt.Sprintf("Rata-rata %.1f (%d indikator • terendah: %s %.1f)", adabAvg, len(aRows), aRows[0].Nama, aRows[0].PoinAkhir)
			summaryNotes = append(summaryNotes, fmt.Sprintf("Adab: Rata-rata %.1f; fokus pembinaan pada '%s' (%.1f).", adabAvg, aRows[0].Nama, aRows[0].PoinAkhir))
		}
		axes = append(axes, oaaAxis{
			Key:       "adab",
			Label:     "Adab",
			Score:     adabAvg,
			Available: len(aRows) > 0,
			Subtitle:  subtitleAdab,
		})
		adabDetail = map[string]interface{}{
			"rata_poin":           adabAvg,
			"jumlah_indikator":    len(aRows),
			"indikator_terlemah":  weakAdab,
			"indikator_tertinggi": topAdab,
		}

		var pelanggaranRows []pelanggaranJoinRow
		database.DB.Table("catatan_pelanggarans cp").
			Select("cp.siswa_id, cp.poin, COALESCE(jp.nama, 'Pelanggaran') AS nama").
			Joins("LEFT JOIN jenis_pelanggarans jp ON jp.id = cp.jenis_pelanggaran_id").
			Where("cp.siswa_id = ? AND cp.sekolah_id = ? AND cp.tahun_ajaran_id = ? AND cp.semester_id = ?", siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
			Scan(&pelanggaranRows)

		var iqobRows []iqobJoinRow
		database.DB.Table("catatan_iqobs ci").
			Select("ci.siswa_id, ci.poin, COALESCE(ji.nama, 'Iqob') AS nama").
			Joins("LEFT JOIN jenis_iqobs ji ON ji.id = ci.jenis_iqob_id").
			Where("ci.siswa_id = ? AND ci.sekolah_id = ? AND ci.tahun_ajaran_id = ? AND ci.semester_id = ?", siswaID, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
			Scan(&iqobRows)

		totPelPoin := 0.0
		for _, p := range pelanggaranRows {
			totPelPoin += p.Poin
		}
		totIqobPoin := 0.0
		iqobRegularCnt := 0
		pemutihanCnt := 0
		for _, q := range iqobRows {
			totIqobPoin += q.Poin
			if isPemutihanJenisNama(q.Nama) {
				pemutihanCnt++
			} else {
				iqobRegularCnt++
			}
		}
		sisaPoin := math.Max(0, totPelPoin-totIqobPoin)
		disiplinScore := round2(math.Max(0, 100.0-sisaPoin))
		subtitleDisiplin := fmt.Sprintf("%d pelanggaran (%.0f poin) • Tebusan/Iqob %.0f poin • Sisa %.0f", len(pelanggaranRows), totPelPoin, totIqobPoin, sisaPoin)
		if len(pelanggaranRows) == 0 {
			subtitleDisiplin = "Nihil pelanggaran pada semester ini (Skor sempurna 100)"
		} else if sisaPoin > 0 {
			summaryNotes = append(summaryNotes, fmt.Sprintf("Disiplin: Tersisa %.0f poin pelanggaran belum ditebus (%d kasus).", sisaPoin, len(pelanggaranRows)))
		}
		axes = append(axes, oaaAxis{
			Key:       "disiplin",
			Label:     "Disiplin",
			Score:     disiplinScore,
			Available: true,
			Subtitle:  subtitleDisiplin,
		})
		disiplinDetail = map[string]interface{}{
			"skor_disiplin":     disiplinScore,
			"pelanggaran_count": len(pelanggaranRows),
			"poin_pelanggaran":  round2(totPelPoin),
			"iqob_count":        iqobRegularCnt,
			"pemutihan_count":   pemutihanCnt,
			"poin_iqob":         round2(totIqobPoin),
			"sisa_poin":         round2(sisaPoin),
		}
	}

	// Hitung Indeks OAA hanya dari sumbu yang memiliki data aktual agar jenjang SD/SMP tetap adil.
	sumOAA := 0.0
	cntOAA := 0
	weakestAxisLabel := ""
	weakestAxisScore := 999.0
	for _, ax := range axes {
		if ax.Available {
			sumOAA += ax.Score
			cntOAA++
			if ax.Score < weakestAxisScore {
				weakestAxisScore = ax.Score
				weakestAxisLabel = ax.Label
			}
		}
	}
	indeksOAA := 0.0
	if cntOAA > 0 {
		indeksOAA = round2(sumOAA / float64(cntOAA))
	}

	predikatOAA := "Belum Ada Data"
	if cntOAA > 0 {
		switch {
		case indeksOAA >= 90:
			predikatOAA = "Mumtaz (Sangat Baik)"
		case indeksOAA >= 80:
			predikatOAA = "Jayyid Jiddan (Baik Sekali)"
		case indeksOAA >= 70:
			predikatOAA = "Jayyid (Baik)"
		case indeksOAA >= 60:
			predikatOAA = "Perlu Pendampingan"
		default:
			predikatOAA = "Prioritas Pembinaan"
		}
	}

	rekomendasi := "Lanjutkan pemantauan berkala; belum cukup data nilai untuk menyusun rekomendasi prioritas."
	if cntOAA > 0 {
		if weakestAxisScore >= 85 {
			rekomendasi = "Performa lintas pilar sudah stabil di level tinggi. Pertahankan konsistensi hafalan/adab dan arahkan untuk pengayaan atau pendampingan sebaya."
		} else {
			rekomendasi = fmt.Sprintf("Prioritas pembinaan terdekat ada pada pilar %s (skor %.1f). Jadwalkan evaluasi terarah bersama pengampu terkait.", weakestAxisLabel, weakestAxisScore)
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"siswa": map[string]interface{}{
			"siswa_id":    studentInfo.SiswaID,
			"nama":        studentInfo.NamaLengkap,
			"nis":         studentInfo.NIS,
			"kelas_label": studentInfo.ClassLabel(),
			"jenjang":     ctx.Sekolah.Jenjang,
		},
		"allowed_modules": ctx.AllowedModules,
		"indeks_oaa":      indeksOAA,
		"predikat_oaa":    predikatOAA,
		"axes":            axes,
		"ringkasan":       summaryNotes,
		"rekomendasi":     rekomendasi,
		"detail": map[string]interface{}{
			"alquran":  alquranDetail,
			"diniyah":  diniyahDetail,
			"adab":     adabDetail,
			"disiplin": disiplinDetail,
		},
	})
}
