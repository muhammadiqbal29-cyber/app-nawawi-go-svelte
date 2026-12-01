package nilai

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/middleware"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/tahunajaran"
	"siakad-nawawi-be/internal/utils"
	"sort"
)

func hasScoredTahfizV1Details(details []models.NilaiTahfizDetail) bool {
	for _, d := range details {
		if d.SkorHafalan != nil || d.SkorKelancaran != nil || d.SkorMad != nil || d.SkorTajwid != nil || d.SkorMakharijulHuruf != nil {
			return true
		}
	}
	return false
}

func hasScoredTahfizV2Data(details []models.NilaiTahfizDetailV2, sambung []models.NilaiTahfizSambungAyatV2) bool {
	for _, sa := range sambung {
		if sa.Nilai != nil || strings.TrimSpace(sa.Predikat) != "" {
			return true
		}
	}
	for _, d := range details {
		if d.SkorKelancaran != nil || d.SkorTajwid != nil || d.SkorMakharijulHuruf != nil {
			return true
		}
	}
	return false
}

func hasScoredTasmiV1Details(details []models.NilaiTasmiDetail) bool {
	for _, d := range details {
		if d.SkorHafalan != nil || d.SkorKelancaran != nil || d.SkorMad != nil || d.SkorTajwid != nil || d.SkorMakharijulHuruf != nil {
			return true
		}
	}
	return false
}

func hasScoredTasmiV2Details(details []models.NilaiTasmiDetailV2) bool {
	for _, d := range details {
		if d.SkorKelancaran != nil || d.SkorTajwid != nil || d.SkorMakharijulHuruf != nil {
			return true
		}
	}
	return false
}

func appendUniqueSortedInt(slice []int, val int) []int {
	for _, item := range slice {
		if item == val {
			return slice
		}
	}
	return append(slice, val)
}

func accumulateDinilaiStats(joinSQL, existsSQL string, sekolahID, taID, semID int, jenisPenilaian string, dinilaiMap map[string]int) {
	type dinilaiStat struct {
		KelasID int    `gorm:"column:kelas_id"`
		Rombel  string `gorm:"column:rombel"`
		Count   int    `gorm:"column:total_dinilai"`
	}
	var stats []dinilaiStat
	_ = database.DB.Table("riwayat_kelas AS rk").
		Select("rk.kelas_id, COALESCE(NULLIF(rk.rombel, ''), '__kosong__') AS rombel, COUNT(DISTINCT n.siswa_id) AS total_dinilai").
		Joins(joinSQL, sekolahID, taID, semID, jenisPenilaian).
		Where("rk.tahun_ajaran_id = ?", taID).
		Where(existsSQL).
		Group("rk.kelas_id, COALESCE(NULLIF(rk.rombel, ''), '__kosong__')").
		Scan(&stats).Error
	for _, s := range stats {
		k := fmt.Sprintf("%d_%s", s.KelasID, s.Rombel)
		if s.Count > dinilaiMap[k] {
			dinilaiMap[k] = s.Count
		}
	}
}

// GetNilaiByKelasHandler mengambil semua nilai siswa di suatu kelas untuk TA dan semester tertentu
func GetNilaiByKelasHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	kelasID, err := strconv.Atoi(vars["kelas_id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Kelas tidak valid", err)
		return
	}

	mapel := r.URL.Query().Get("mata_pelajaran")
	rombel := r.URL.Query().Get("rombel")
	jenisPenilaian := normalizeJenisPenilaian(r.URL.Query().Get("jenis_penilaian"))
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Ambil daftar siswa yang ada di kelas ini (via riwayat_kelas)
	type SiswaInfo struct {
		SiswaID     int    `json:"siswa_id"`
		NamaLengkap string `json:"nama_lengkap"`
		NISN        string `json:"nisn"`
	}
	var siswaList []SiswaInfo
	siswaQuery := `
		SELECT rk.siswa_id, s.nama_lengkap, s.nisn
		FROM riwayat_kelas rk
		JOIN siswas s ON s.id = rk.siswa_id
		WHERE rk.kelas_id = ? AND rk.tahun_ajaran_id = ?
	`
	siswaArgs := []interface{}{kelasID, taID}
	if rombel == "__kosong__" {
		siswaQuery += " AND (rk.rombel IS NULL OR rk.rombel = '')"
	} else if rombel != "" {
		siswaQuery += " AND rk.rombel = ?"
		siswaArgs = append(siswaArgs, rombel)
	}
	siswaQuery += " ORDER BY s.nama_lengkap ASC"
	if err := database.DB.Raw(siswaQuery, siswaArgs...).Scan(&siswaList).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar siswa", err)
		return
	}

	var siswaIDs []int
	for _, s := range siswaList {
		siswaIDs = append(siswaIDs, s.SiswaID)
	}

	// Buat map untuk lookup cepat
	nilaiMap := make(map[string]interface{})
	versi := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("versi")))

	if len(siswaIDs) > 0 {
		if mapel == "Ujian Tahfiz" || mapel == "Tahfiz" {
			if versi != "v2" {
				var tahfizList []models.NilaiTahfiz
				if err := database.DB.Preload("Details").
					Where("tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND siswa_id IN ?", taID, semID, jenisPenilaian, siswaIDs).
					Find(&tahfizList).Error; err == nil {
					for i := range tahfizList {
						n := &tahfizList[i]
						if !hasScoredTahfizV1Details(n.Details) {
							continue
						}
						_ = syncSemesterTahfizHeaderIfStale(database.DB, n)
						key := strconv.Itoa(n.SiswaID) + "_" + n.MataPelajaran
						nilaiMap[key] = *n
						nilaiMap[strconv.Itoa(n.SiswaID)+"_TahfizV1"] = *n
					}
				}
			}

			if versi != "v1" {
				var tahfizV2List []models.NilaiTahfizV2
				if err := database.DB.Preload("Details").Preload("SambungAyat").
					Where("tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND siswa_id IN ?", taID, semID, jenisPenilaian, siswaIDs).
					Find(&tahfizV2List).Error; err == nil {
					for i := range tahfizV2List {
						n := &tahfizV2List[i]
						if !hasScoredTahfizV2Data(n.Details, n.SambungAyat) {
							continue
						}
						_ = syncSemesterTahfizV2HeaderIfStale(database.DB, n)
						nilaiMap[strconv.Itoa(n.SiswaID)+"_TahfizV2"] = *n
					}
				}
			}
		} else if mapel == "Ujian Tasmi" || mapel == "Tasmi" {
			type TasmiStatus struct {
				TahapV1 []int `json:"tahap_v1"`
				TahapV2 []int `json:"tahap_v2"`
			}
			statusMap := make(map[string]*TasmiStatus)

			if versi != "v2" {
				var tasmi1 []models.NilaiTasmi
				database.DB.Preload("Details").
					Where("tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND siswa_id IN ?", taID, semID, jenisPenilaian, siswaIDs).
					Find(&tasmi1)

				for _, t := range tasmi1 {
					if !hasScoredTasmiV1Details(t.Details) {
						continue
					}
					key := strconv.Itoa(t.SiswaID) + "_" + mapel
					if statusMap[key] == nil {
						statusMap[key] = &TasmiStatus{TahapV1: []int{}, TahapV2: []int{}}
					}
					statusMap[key].TahapV1 = appendUniqueSortedInt(statusMap[key].TahapV1, t.Tahap)
				}
			}

			if versi != "v1" {
				var tasmi2 []models.NilaiTasmiV2
				database.DB.Preload("Details").
					Where("tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND siswa_id IN ?", taID, semID, jenisPenilaian, siswaIDs).
					Find(&tasmi2)

				for _, t := range tasmi2 {
					if !hasScoredTasmiV2Details(t.Details) {
						continue
					}
					key := strconv.Itoa(t.SiswaID) + "_" + mapel
					if statusMap[key] == nil {
						statusMap[key] = &TasmiStatus{TahapV1: []int{}, TahapV2: []int{}}
					}
					statusMap[key].TahapV2 = appendUniqueSortedInt(statusMap[key].TahapV2, t.Tahap)
				}
			}

			for k, v := range statusMap {
				sort.Ints(v.TahapV1)
				sort.Ints(v.TahapV2)
				nilaiMap[k] = v
			}
		} else {
			var nilaiList []models.Nilai
			query := database.DB.Where("tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND siswa_id IN ?", taID, semID, jenisPenilaian, siswaIDs)
			if mapel != "" {
				query = query.Where("mata_pelajaran = ?", mapel)
			}
			if err := query.Find(&nilaiList).Error; err != nil {
				response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai", err)
				return
			}
			for _, n := range nilaiList {
				key := strconv.Itoa(n.SiswaID) + "_" + n.MataPelajaran
				nilaiMap[key] = n
			}
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"siswa":           siswaList,
		"nilai_map":       nilaiMap,
		"tahun_ajaran_id": taID,
		"semester_id":     semID,
		"jenis_penilaian": jenisPenilaian,
	})
}

// GetNilaiBySiswaHandler mengambil nilai siswa untuk mapel pada TA dan semester aktif.
func GetNilaiBySiswaHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	siswaID, err := strconv.Atoi(vars["siswa_id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	mapel := r.URL.Query().Get("mata_pelajaran")
	jenisPenilaian := normalizeJenisPenilaian(r.URL.Query().Get("jenis_penilaian"))
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	if mapel == "" {
		response.Error(w, http.StatusBadRequest, "Mata Pelajaran wajib diisi", nil)
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	var nilai models.Nilai
	err = database.DB.Where(
		"siswa_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		siswaID, taID, semID, jenisPenilaian, mapel,
	).First(&nilai).Error
	if err != nil {
		response.JSON(w, http.StatusOK, map[string]interface{}{
			"nilai":           nil,
			"tahun_ajaran_id": taID,
			"semester_id":     semID,
			"jenis_penilaian": jenisPenilaian,
		})
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"nilai":           nilai,
		"tahun_ajaran_id": taID,
		"semester_id":     semID,
		"jenis_penilaian": jenisPenilaian,
	})
}

// CreateNilaiHandler menyimpan nilai baru
func CreateNilaiHandler(w http.ResponseWriter, r *http.Request) {
	var input models.Nilai
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if err := utils.ValidateStruct(&input); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, input.SekolahID) {
		return
	}

	// Isi TahunAjaran dan Semester aktif jika belum diisi
	if input.TahunAjaranID == 0 || input.SemesterID == 0 {
		taID, semID, err := tahunajaran.ResolveActivePeriod(r)
		if err != nil {
			response.Error(w, http.StatusBadRequest, err.Error(), err)
			return
		}
		if input.TahunAjaranID == 0 {
			input.TahunAjaranID = taID
		}
		if input.SemesterID == 0 {
			input.SemesterID = semID
		}
	}

	kriteria := GetKriteriaPenilaian(input.SekolahID, input.JenisPenilaian)
	if err := calculateNilaiTahfiz(&input, kriteria); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Cek apakah sudah ada (upsert)
	var existing models.Nilai
	err := database.DB.Where(
		"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
		input.SiswaID, input.SekolahID, input.TahunAjaranID, input.SemesterID, input.JenisPenilaian, input.MataPelajaran,
	).First(&existing).Error

	if err == nil {
		// Update
		existing.Skor1 = input.Skor1
		existing.Skor2 = input.Skor2
		existing.Skor3 = input.Skor3
		existing.Skor4 = input.Skor4
		existing.Skor5 = input.Skor5
		existing.JenisPenilaian = input.JenisPenilaian
		existing.NilaiAkhir = input.NilaiAkhir
		existing.Predikat = input.Predikat
		existing.Catatan = input.Catatan
		if err := database.DB.Save(&existing).Error; err != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal mengupdate nilai", err)
			return
		}
		response.JSON(w, http.StatusOK, existing)
		return
	}

	// Create baru
	if err := database.DB.Create(&input).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan nilai", err)
		return
	}

	response.JSON(w, http.StatusCreated, input)
}

// UpdateNilaiHandler mengupdate nilai yang sudah ada berdasarkan ID
func UpdateNilaiHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID tidak valid", err)
		return
	}

	var existing models.Nilai
	if err := database.DB.First(&existing, id).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Nilai tidak ditemukan", err)
		return
	}

	if !middleware.VerifyGuruAccessJSON(w, r, existing.SekolahID) {
		return
	}

	var input models.Nilai
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	// Because we only decode skor & catatan to update, it's safer to validate specific fields,
	// but models.Nilai requires SiswaID, SekolahID, and MataPelajaran which might not be sent.
	// Since UpdateNilaiHandler uses `existing`, we can merge input into `existing` and then validate.
	existing.Skor1 = input.Skor1
	existing.Skor2 = input.Skor2
	existing.Skor3 = input.Skor3
	existing.Skor4 = input.Skor4
	existing.Skor5 = input.Skor5
	existing.Catatan = input.Catatan

	if input.JenisPenilaian != "" {
		existing.JenisPenilaian = input.JenisPenilaian
	}

	if err := utils.ValidateStruct(&existing); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	kriteria := GetKriteriaPenilaian(existing.SekolahID, existing.JenisPenilaian)
	if err := calculateNilaiTahfiz(&existing, kriteria); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	if err := database.DB.Save(&existing).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengupdate nilai", err)
		return
	}

	response.JSON(w, http.StatusOK, existing)
}

// GetKelasBySekolahForGuruHandler mengambil daftar kelas di sekolah untuk guru.
func GetKelasBySekolahForGuruHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sekolahID, err := strconv.Atoi(vars["sekolah_id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}
	jenisPenilaian := normalizeJenisPenilaian(r.URL.Query().Get("jenis_penilaian"))
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	type KelasGuruInfo struct {
		models.Kelas
		Rombel        string `json:"rombel"`
		JumlahSiswa   int    `json:"jumlah_siswa"`
		JumlahDinilai int    `json:"jumlah_dinilai"`
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}
	if qTa := r.URL.Query().Get("tahun_ajaran_id"); qTa != "" {
		if val, err := strconv.Atoi(qTa); err == nil && val > 0 {
			taID = val
		}
	}
	if qSem := r.URL.Query().Get("semester_id"); qSem != "" {
		if val, err := strconv.Atoi(qSem); err == nil && val > 0 {
			semID = val
		}
	}

	var kelasList []KelasGuruInfo
	query := database.DB.Table("riwayat_kelas AS rk").
		Select(`
			k.id,
			k.sekolah_id,
			k.tingkat,
			k.tingkat_level,
			k.nama_kelas,
			k.created_at,
			k.updated_at,
			COALESCE(NULLIF(rk.rombel, ''), '__kosong__') AS rombel,
			COUNT(DISTINCT rk.siswa_id) AS jumlah_siswa
		`).
		Joins("JOIN kelas AS k ON k.id = rk.kelas_id").
		Where("k.sekolah_id = ?", sekolahID).
		Where("rk.tahun_ajaran_id = ?", taID)

	query = query.Group("k.id, k.sekolah_id, k.tingkat, k.tingkat_level, k.nama_kelas, k.created_at, k.updated_at, COALESCE(NULLIF(rk.rombel, ''), '__kosong__')").
		Order("k.tingkat_level ASC, k.nama_kelas ASC, rombel ASC")

	if jenisPenilaian == JenisPenilaianKelulusan {
		var konfig models.KonfigurasiNilaiTahfiz
		err := database.DB.Where(
			"sekolah_id = ? AND jenis_penilaian = ? AND aktif = ?",
			sekolahID, JenisPenilaianKelulusan, true,
		).First(&konfig).Error
		if err != nil {
			response.JSON(w, http.StatusOK, []KelasGuruInfo{})
			return
		}

		tingkatLevels := decodeTingkatLevelKelulusan(konfig.TingkatLevelKelulusan)
		if len(tingkatLevels) == 0 {
			response.JSON(w, http.StatusOK, []KelasGuruInfo{})
			return
		}
		query = query.Where("k.tingkat_level IN ?", tingkatLevels)
	}

	if err := query.Find(&kelasList).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data kelas", err)
		return
	}

	mapel := strings.TrimSpace(r.URL.Query().Get("mata_pelajaran"))
	versi := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("versi")))
	isTasmi := strings.Contains(strings.ToLower(mapel), "tasmi")
	isTahsin := strings.Contains(strings.ToLower(mapel), "tahsin")
	includeV1 := versi != "v2"
	includeV2 := versi != "v1"

	dinilaiMap := make(map[string]int)

	if isTahsin {
		if includeV2 {
			accumulateDinilaiStats(
				"JOIN nilai_tahsin_v2 AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"EXISTS (SELECT 1 FROM nilai_tahsin_detail_v2 d WHERE d.nilai_tahsin_v2_id = n.id AND d.nilai IS NOT NULL)",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
		if includeV1 {
			accumulateDinilaiStats(
				"JOIN nilai_tahsins AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"EXISTS (SELECT 1 FROM nilai_tahsin_details d WHERE d.nilai_tahsin_id = n.id AND d.nilai IS NOT NULL)",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
	} else if isTasmi {
		if includeV2 {
			accumulateDinilaiStats(
				"JOIN nilai_tasmi_v2 AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"EXISTS (SELECT 1 FROM nilai_tasmi_detail_v2 d WHERE d.nilai_tasmi_v2_id = n.id AND (d.skor_kelancaran IS NOT NULL OR d.skor_tajwid IS NOT NULL OR d.skor_makharijul_huruf IS NOT NULL))",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
		if includeV1 {
			accumulateDinilaiStats(
				"JOIN nilai_tasmis AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"EXISTS (SELECT 1 FROM nilai_tasmi_details d WHERE d.nilai_tasmi_id = n.id AND (d.skor_hafalan IS NOT NULL OR d.skor_kelancaran IS NOT NULL OR d.skor_mad IS NOT NULL OR d.skor_tajwid IS NOT NULL OR d.skor_makharijul_huruf IS NOT NULL))",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
	} else {
		if includeV2 {
			accumulateDinilaiStats(
				"JOIN nilai_tahfiz_v2 AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"(EXISTS (SELECT 1 FROM nilai_tahfiz_detail_v2 d WHERE d.nilai_tahfiz_v2_id = n.id AND (d.skor_kelancaran IS NOT NULL OR d.skor_tajwid IS NOT NULL OR d.skor_makharijul_huruf IS NOT NULL)) OR EXISTS (SELECT 1 FROM nilai_tahfiz_sambung_ayat_v2 sa WHERE sa.nilai_tahfiz_v2_id = n.id AND (sa.nilai IS NOT NULL OR TRIM(COALESCE(sa.predikat, '')) <> '')))",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
		if includeV1 {
			accumulateDinilaiStats(
				"JOIN nilai_tahfizs AS n ON n.siswa_id = rk.siswa_id AND n.sekolah_id = ? AND n.tahun_ajaran_id = ? AND n.semester_id = ? AND n.jenis_penilaian = ?",
				"EXISTS (SELECT 1 FROM nilai_tahfiz_details d WHERE d.nilai_tahfiz_id = n.id AND (d.skor_hafalan IS NOT NULL OR d.skor_kelancaran IS NOT NULL OR d.skor_mad IS NOT NULL OR d.skor_tajwid IS NOT NULL OR d.skor_makharijul_huruf IS NOT NULL))",
				sekolahID, taID, semID, jenisPenilaian, dinilaiMap,
			)
		}
	}

	for i := range kelasList {
		key := fmt.Sprintf("%d_%s", kelasList[i].ID, kelasList[i].Rombel)
		kelasList[i].JumlahDinilai = dinilaiMap[key]
	}

	response.JSON(w, http.StatusOK, kelasList)
}

func decodeTingkatLevelKelulusan(raw string) []int {
	if raw == "" {
		return []int{}
	}
	var levels []int
	if err := json.Unmarshal([]byte(raw), &levels); err != nil {
		return []int{}
	}
	return levels
}

// SaveNilaiCatatanHandler updates the Catatan field for a student's exam score
func SaveNilaiCatatanHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		SiswaID        int    `json:"siswa_id"`
		MataPelajaran  string `json:"mata_pelajaran"`
		JenisPenilaian string `json:"jenis_penilaian"`
		Catatan        string `json:"catatan"`
	}

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.Error(w, http.StatusBadRequest, "Data tidak valid", err)
		return
	}

	if input.SiswaID == 0 || input.MataPelajaran == "" {
		response.Error(w, http.StatusBadRequest, "siswa_id dan mata_pelajaran wajib diisi", nil)
		return
	}

	var riwayat models.RiwayatKelas
	if err := database.DB.Where("siswa_id = ?", input.SiswaID).Order("created_at DESC").First(&riwayat).Error; err != nil {
		response.Error(w, http.StatusBadRequest, "Siswa tidak memiliki riwayat kelas", err)
		return
	}
	sekolahID := riwayat.SekolahID

	if !middleware.VerifyGuruAccessJSON(w, r, sekolahID) {
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	jenisPenilaian := normalizeJenisPenilaian(input.JenisPenilaian)
	if err := validateJenisPenilaian(jenisPenilaian); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	tx := database.DB.Begin()

	// Special handling for Ujian Tahfiz since it goes to NilaiTahfiz table
	if input.MataPelajaran == "Ujian Tahfiz" || input.MataPelajaran == "Tahfiz" {
		var header models.NilaiTahfiz
		err = tx.Where(
			"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND (mata_pelajaran = 'Tahfiz' OR mata_pelajaran = 'Ujian Tahfiz')",
			input.SiswaID, sekolahID, taID, semID, jenisPenilaian,
		).First(&header).Error

		if err != nil {
			// Create header if not exists
			header = models.NilaiTahfiz{
				SiswaID:        input.SiswaID,
				SekolahID:      sekolahID,
				TahunAjaranID:  taID,
				SemesterID:     semID,
				JenisPenilaian: jenisPenilaian,
				MataPelajaran:  input.MataPelajaran,
				Catatan:        input.Catatan,
			}
			if err := tx.Create(&header).Error; err != nil {
				tx.Rollback()
				response.Error(w, http.StatusInternalServerError, "Gagal membuat nilai tahfiz", err)
				return
			}
		} else {
			header.Catatan = input.Catatan
			if err := tx.Save(&header).Error; err != nil {
				tx.Rollback()
				response.Error(w, http.StatusInternalServerError, "Gagal mengupdate catatan tahfiz", err)
				return
			}
		}
	} else {
		// Normal Nilai table for Tasmi / Kelulusan (other than Tahfiz)
		var existing models.Nilai
		err = tx.Where(
			"siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ? AND mata_pelajaran = ?",
			input.SiswaID, sekolahID, taID, semID, jenisPenilaian, input.MataPelajaran,
		).First(&existing).Error

		if err != nil {
			// Create new Nilai if not exists
			existing = models.Nilai{
				SiswaID:        input.SiswaID,
				SekolahID:      sekolahID,
				TahunAjaranID:  taID,
				SemesterID:     semID,
				JenisPenilaian: jenisPenilaian,
				MataPelajaran:  input.MataPelajaran,
				Catatan:        input.Catatan,
			}
			if err := tx.Create(&existing).Error; err != nil {
				tx.Rollback()
				response.Error(w, http.StatusInternalServerError, "Gagal membuat nilai", err)
				return
			}
		} else {
			existing.Catatan = input.Catatan
			if err := tx.Save(&existing).Error; err != nil {
				tx.Rollback()
				response.Error(w, http.StatusInternalServerError, "Gagal mengupdate catatan", err)
				return
			}
		}
	}

	tx.Commit()
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message": "Catatan berhasil disimpan",
	})
}

