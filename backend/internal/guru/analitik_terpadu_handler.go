package guru

import (
	"encoding/json"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"gorm.io/gorm"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/nilai"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/tahunajaran"
)

type analitikContext struct {
	Sekolah        models.Sekolah
	TahunAjaranID  int
	SemesterID     int
	KelasID        int
	Rombel         string
	AllowedModules []string
	ModuleSet      map[string]bool
}

type analitikRosterRow struct {
	SiswaID      int    `gorm:"column:siswa_id"`
	NamaLengkap  string `gorm:"column:nama_lengkap"`
	NIS          string `gorm:"column:nis"`
	KelasID      int    `gorm:"column:kelas_id"`
	Tingkat      string `gorm:"column:tingkat"`
	TingkatLevel int    `gorm:"column:tingkat_level"`
	Rombel       string `gorm:"column:rombel"`
}

func (r analitikRosterRow) ClassLabel() string {
	t := strings.TrimSpace(r.Tingkat)
	rb := strings.TrimSpace(r.Rombel)
	if t == "" {
		t = "Belum ada Kelas"
	}
	if rb != "" && rb != "-" {
		return t + " " + rb
	}
	return t
}

type analitikRombelOption struct {
	Key          string `json:"key"`
	KelasID      int    `json:"kelas_id"`
	Tingkat      string `json:"tingkat"`
	TingkatLevel int    `json:"tingkat_level"`
	Rombel       string `json:"rombel"`
	Label        string `json:"label"`
	TotalSiswa   int    `json:"total_siswa"`
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func parseFiturStrings(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "[]" {
		return nil
	}
	var items []string
	if err := json.Unmarshal([]byte(trimmed), &items); err != nil {
		return nil
	}
	return items
}

func extractModuleSet(fiturList []string) map[string]bool {
	out := map[string]bool{
		"diniyah":    false,
		"tahsin":     false,
		"tahfiz":     false,
		"keseharian": false,
	}
	for _, item := range fiturList {
		lower := strings.ToLower(strings.TrimSpace(item))
		switch {
		case lower == "input_diniyah" || strings.Contains(lower, "diniyah"):
			out["diniyah"] = true
		case lower == "paket_alquran":
			out["tahsin"] = true
			out["tahfiz"] = true
		case lower == "input_tahsin" || lower == "input_tahsin_v2":
			out["tahsin"] = true
		case lower == "input_tahfiz" || lower == "input_tahfiz_v2" || lower == "input_tasmi" || lower == "input_tasmi_v2":
			out["tahfiz"] = true
		case lower == "rapor_keseharian" || strings.Contains(lower, "keseharian"):
			out["keseharian"] = true
		}
	}
	return out
}

func orderedAllowedModules(set map[string]bool) []string {
	order := []string{"diniyah", "tahsin", "tahfiz", "keseharian"}
	out := make([]string, 0, len(order))
	for _, key := range order {
		if set[key] {
			out = append(out, key)
		}
	}
	return out
}

func resolveGuruForAnalitik(r *http.Request) (models.Guru, bool) {
	var guru models.Guru
	if uid, ok := r.Context().Value("user_id").(int); ok && uid > 0 {
		if err := database.DB.Where("user_id = ?", uid).First(&guru).Error; err == nil {
			return guru, true
		}
	}
	if email, ok := r.Context().Value("email").(string); ok && strings.TrimSpace(email) != "" {
		var user models.User
		if err := database.DB.Where("LOWER(email) = LOWER(?)", strings.TrimSpace(email)).First(&user).Error; err == nil {
			if errG := database.DB.Where("user_id = ?", user.ID).First(&guru).Error; errG == nil {
				return guru, true
			}
		}
	}
	return guru, false
}

func resolveAnalitikRequestContext(w http.ResponseWriter, r *http.Request, requiredModule string) (analitikContext, bool) {
	vars := mux.Vars(r)
	sekolahID, err := strconv.Atoi(vars["sekolah_id"])
	if err != nil || sekolahID <= 0 {
		response.Error(w, http.StatusBadRequest, "ID jenjang sekolah tidak valid.", nil)
		return analitikContext{}, false
	}

	var sekolah models.Sekolah
	if err := database.DB.Select("id, nama_sekolah, jenjang, fitur").First(&sekolah, sekolahID).Error; err != nil {
		response.Error(w, http.StatusNotFound, "Data sekolah tidak ditemukan.", nil)
		return analitikContext{}, false
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Tahun ajaran atau semester aktif belum dipilih.", nil)
		return analitikContext{}, false
	}

	schoolModules := extractModuleSet(parseFiturStrings(sekolah.Fitur))
	effectiveModules := map[string]bool{}
	role, _ := r.Context().Value("role").(string)

	switch role {
	case "admin", "superadmin":
		effectiveModules = schoolModules
	case "guru":
		guruObj, found := resolveGuruForAnalitik(r)
		if !found {
			response.Error(w, http.StatusForbidden, "Profil guru Anda belum terhubung untuk mengakses analitik.", nil)
			return analitikContext{}, false
		}
		var aksesMap map[string][]string
		if err := json.Unmarshal([]byte(guruObj.AksesSekolah), &aksesMap); err != nil {
			response.Error(w, http.StatusForbidden, "Izin akses jenjang sekolah Anda belum diatur.", nil)
			return analitikContext{}, false
		}
		userFitur, exists := aksesMap[strconv.Itoa(sekolahID)]
		if !exists {
			response.Error(w, http.StatusForbidden, "Anda tidak memiliki izin akses untuk jenjang sekolah ini.", nil)
			return analitikContext{}, false
		}
		userModules := extractModuleSet(userFitur)
		for k, schoolHas := range schoolModules {
			effectiveModules[k] = schoolHas && userModules[k]
		}
	default:
		response.Error(w, http.StatusUnauthorized, "Sesi login tidak valid. Silakan masuk kembali.", nil)
		return analitikContext{}, false
	}

	hasRequired := requiredModule == ""
	if requiredModule == "alquran" {
		hasRequired = effectiveModules["tahsin"] && effectiveModules["tahfiz"]
	} else if requiredModule != "" {
		hasRequired = effectiveModules[requiredModule]
	}
	if !hasRequired {
		response.Error(w, http.StatusForbidden, "Modul analitik ini tidak aktif pada jenjang sekolah atau akun Anda.", nil)
		return analitikContext{}, false
	}

	kelasID := 0
	if rawKelas := strings.TrimSpace(r.URL.Query().Get("kelas_id")); rawKelas != "" {
		if parsed, convErr := strconv.Atoi(rawKelas); convErr == nil && parsed > 0 {
			kelasID = parsed
		}
	}
	rombel := strings.TrimSpace(r.URL.Query().Get("rombel"))
	if strings.EqualFold(rombel, "all") {
		rombel = ""
	}

	return analitikContext{
		Sekolah:        sekolah,
		TahunAjaranID:  taID,
		SemesterID:     semID,
		KelasID:        kelasID,
		Rombel:         rombel,
		AllowedModules: orderedAllowedModules(effectiveModules),
		ModuleSet:      effectiveModules,
	}, true
}

func loadAnalitikRoster(db *gorm.DB, sekolahID, taID, kelasID int, rombel string) ([]analitikRosterRow, error) {
	var raw []analitikRosterRow
	q := `
		SELECT
			s.id AS siswa_id,
			s.nama_lengkap AS nama_lengkap,
			COALESCE(s.nis, '') AS nis,
			COALESCE(rk.kelas_id, 0) AS kelas_id,
			COALESCE(k.tingkat, '') AS tingkat,
			COALESCE(k.tingkat_level, 0) AS tingkat_level,
			COALESCE(rk.rombel, '') AS rombel
		FROM riwayat_kelas rk
		INNER JOIN siswas s ON s.id = rk.siswa_id
		LEFT JOIN kelas k ON k.id = rk.kelas_id
		WHERE rk.tahun_ajaran_id = ?
		  AND (rk.sekolah_id = ? OR k.sekolah_id = ? OR s.sekolah_id = ?)
		  AND (s.status = 'Aktif' OR s.status = '' OR s.status IS NULL)
		  AND (s.deleted_at IS NULL OR s.deleted_at < '1970-01-02')
		ORDER BY COALESCE(k.tingkat_level, 0) ASC, COALESCE(k.tingkat, '') ASC, COALESCE(rk.rombel, '') ASC, s.nama_lengkap ASC
	`
	if err := db.Raw(q, taID, sekolahID, sekolahID, sekolahID).Scan(&raw).Error; err != nil {
		return nil, err
	}

	seen := make(map[int]bool, len(raw))
	out := make([]analitikRosterRow, 0, len(raw))
	for _, row := range raw {
		if seen[row.SiswaID] {
			continue
		}
		seen[row.SiswaID] = true
		if kelasID > 0 && row.KelasID != kelasID {
			continue
		}
		if rombel != "" {
			cleanRowRombel := strings.TrimSpace(row.Rombel)
			if rombel == "__kosong__" {
				if cleanRowRombel != "" && cleanRowRombel != "-" {
					continue
				}
			} else if !strings.EqualFold(cleanRowRombel, rombel) {
				continue
			}
		}
		out = append(out, row)
	}
	return out, nil
}

func buildRombelOptions(roster []analitikRosterRow) []analitikRombelOption {
	type bucket struct {
		opt analitikRombelOption
	}
	grouped := make(map[string]*bucket)
	for _, r := range roster {
		rb := strings.TrimSpace(r.Rombel)
		if rb == "-" {
			rb = ""
		}
		key := strconv.Itoa(r.KelasID) + ":" + rb
		if _, exists := grouped[key]; !exists {
			grouped[key] = &bucket{
				opt: analitikRombelOption{
					Key:          key,
					KelasID:      r.KelasID,
					Tingkat:      strings.TrimSpace(r.Tingkat),
					TingkatLevel: r.TingkatLevel,
					Rombel:       rb,
					Label:        r.ClassLabel(),
				},
			}
		}
		grouped[key].opt.TotalSiswa++
	}

	list := make([]analitikRombelOption, 0, len(grouped))
	for _, b := range grouped {
		list = append(list, b.opt)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].TingkatLevel != list[j].TingkatLevel {
			return list[i].TingkatLevel < list[j].TingkatLevel
		}
		if list[i].Tingkat != list[j].Tingkat {
			return list[i].Tingkat < list[j].Tingkat
		}
		return list[i].Rombel < list[j].Rombel
	})
	return list
}

func loadActiveTahfizIndikatorsReadOnly(db *gorm.DB, sekolahID, taID, semID int, fitur string) []models.IndikatorTahfiz {
	var list []models.IndikatorTahfiz
	if semID > 0 {
		db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolahID, taID, semID, true).
			Order("urutan ASC, id ASC").
			Find(&list)
		if len(list) > 0 {
			return list
		}
	}
	db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND aktif = ?", sekolahID, taID, true).
		Order("semester_id DESC, urutan ASC, id ASC").
		Find(&list)
	if len(list) > 0 {
		return list
	}
	db.Where("sekolah_id = ? AND tahun_ajaran_id = 0 AND aktif = ?", sekolahID, true).
		Order("urutan ASC, id ASC").
		Find(&list)
	if len(list) > 0 {
		return list
	}

	isV1 := !strings.Contains(fitur, `"input_tahfiz_v2"`) && !strings.Contains(fitur, `"input_tasmi_v2"`)
	if isV1 {
		return []models.IndikatorTahfiz{
			{Kode: "hafalan", Nama: "Hafalan", SkorMin: 0, SkorMaks: 5, BobotPersen: 20, Urutan: 1, Aktif: true},
			{Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 5, BobotPersen: 20, Urutan: 2, Aktif: true},
			{Kode: "mad", Nama: "Mad", SkorMin: 0, SkorMaks: 5, BobotPersen: 20, Urutan: 3, Aktif: true},
			{Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 5, BobotPersen: 20, Urutan: 4, Aktif: true},
			{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", SkorMin: 0, SkorMaks: 5, BobotPersen: 20, Urutan: 5, Aktif: true},
		}
	}
	return []models.IndikatorTahfiz{
		{Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 100, BobotPersen: 33.33, Urutan: 1, Aktif: true},
		{Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 100, BobotPersen: 33.33, Urutan: 2, Aktif: true},
		{Kode: "makharijul_huruf", Nama: "Makharijul Huruf", SkorMin: 0, SkorMaks: 100, BobotPersen: 33.34, Urutan: 3, Aktif: true},
	}
}

func sortKriteriaDescending(kriteria []models.KriteriaPenilaianItem) []models.KriteriaPenilaianItem {
	sorted := make([]models.KriteriaPenilaianItem, len(kriteria))
	copy(sorted, kriteria)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Max != sorted[j].Max {
			return sorted[i].Max > sorted[j].Max
		}
		return sorted[i].Min > sorted[j].Min
	})
	return sorted
}

func formatKriteriaRangeLabel(k models.KriteriaPenilaianItem) string {
	name := strings.TrimSpace(k.Indo)
	if name == "" {
		name = strings.TrimSpace(k.Arab)
	}
	if k.Min == k.Max {
		return name + " (" + strconv.Itoa(k.Min) + ")"
	}
	return name + " (" + strconv.Itoa(k.Min) + "–" + strconv.Itoa(k.Max) + ")"
}

// GetAnalitikMetaHandler mengembalikan daftar modul analitik aktif sesuai paket, opsi rombel riil, dan konfigurasi skala sekolah.
func GetAnalitikMetaHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "")
	if !ok {
		return
	}
	if len(ctx.AllowedModules) == 0 {
		response.Error(w, http.StatusForbidden, "Tidak ada modul analitik yang aktif pada jenjang atau akun Anda.", nil)
		return
	}

	roster, err := loadAnalitikRoster(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, 0, "")
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat daftar rombel siswa.", err)
		return
	}

	aktifSambung, tahsinMin, tahsinMaks := nilai.ResolveSchoolAlquranConfig(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID)
	indikators := loadActiveTahfizIndikatorsReadOnly(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, ctx.Sekolah.Fitur)
	kriteria := sortKriteriaDescending(nilai.GetKriteriaPenilaianFromDB(database.DB, ctx.Sekolah.ID, nilai.JenisPenilaianKelulusan, ctx.TahunAjaranID, ctx.SemesterID))

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"sekolah": map[string]interface{}{
			"id":           ctx.Sekolah.ID,
			"nama_sekolah": ctx.Sekolah.NamaSekolah,
			"jenjang":      ctx.Sekolah.Jenjang,
		},
		"tahun_ajaran_id":   ctx.TahunAjaranID,
		"semester_id":       ctx.SemesterID,
		"allowed_modules":   ctx.AllowedModules,
		"combined_alquran":  ctx.ModuleSet["tahsin"] && ctx.ModuleSet["tahfiz"],
		"total_siswa_aktif": len(roster),
		"kelas_rombels":     buildRombelOptions(roster),
		"diniyah_kkm":       65,
		"tahsin_config": map[string]int{
			"skor_min":  tahsinMin,
			"skor_maks": tahsinMaks,
		},
		"tahfiz_config": map[string]interface{}{
			"aktif_sambung_ayat": aktifSambung,
			"indikators":         indikators,
			"kriteria":           kriteria,
		},
	})
}

// GetAnalitikTahsinHandler mengembalikan agregasi overview Tahsin & drilldown Jilid 1–6 per indikator dan predikat.
func GetAnalitikTahsinHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "tahsin")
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

	_, tahsinMin, tahsinMaks := nilai.ResolveSchoolAlquranConfig(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID)
	kriteria := sortKriteriaDescending(nilai.GetKriteriaPenilaianFromDB(database.DB, ctx.Sekolah.ID, nilai.JenisPenilaianKelulusan, ctx.TahunAjaranID, ctx.SemesterID))

	var allHeaders []models.NilaiTahsin
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
			ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, "semester").
		Find(&allHeaders).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai Tahsin.", err)
		return
	}

	headers := make([]models.NilaiTahsin, 0, len(allHeaders))
	headerByID := make(map[int]models.NilaiTahsin, len(allHeaders))
	headerIDs := make([]int, 0, len(allHeaders))
	for _, h := range allHeaders {
		if _, inRoster := rosterMap[h.SiswaID]; !inRoster {
			continue
		}
		headers = append(headers, h)
		headerByID[h.ID] = h
		headerIDs = append(headerIDs, h.ID)
	}

	// Kumpulkan detail Tahsin secara batch terpotong agar aman di MySQL & SQLite.
	var details []models.NilaiTahsinDetail
	for i := 0; i < len(headerIDs); i += 300 {
		end := i + 300
		if end > len(headerIDs) {
			end = len(headerIDs)
		}
		var chunk []models.NilaiTahsinDetail
		if err := database.DB.
			Where("nilai_tahsin_id IN ? AND nilai IS NOT NULL", headerIDs[i:end]).
			Find(&chunk).Error; err == nil {
			details = append(details, chunk...)
		}
	}

	// Metadata master Jilid & Indikator Tahsin sekolah.
	var masterJilids []models.JilidTahsin
	if ctx.SemesterID > 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
			Order("urutan ASC, jilid ASC").Find(&masterJilids)
	}
	if len(masterJilids) == 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID).
			Order("semester_id DESC, urutan ASC, jilid ASC").Find(&masterJilids)
	}
	if len(masterJilids) == 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = 0", ctx.Sekolah.ID).
			Order("urutan ASC, jilid ASC").Find(&masterJilids)
	}
	jilidMetaMap := make(map[int]models.JilidTahsin, 6)
	for _, j := range masterJilids {
		jilidMetaMap[j.Jilid] = j
	}
	for _, def := range database.GetDefaultTahsinTemplatesData() {
		if _, exists := jilidMetaMap[def.Jilid]; !exists {
			jilidMetaMap[def.Jilid] = models.JilidTahsin{
				Jilid:     def.Jilid,
				NamaJilid: def.NamaJilid,
				Fokus:     def.Fokus,
			}
		}
	}

	var masterIndikators []models.IndikatorTahsin
	if ctx.SemesterID > 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, true).
			Order("jilid ASC, urutan ASC, id ASC").Find(&masterIndikators)
	}
	if len(masterIndikators) == 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND aktif = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, true).
			Order("semester_id DESC, jilid ASC, urutan ASC, id ASC").Find(&masterIndikators)
	}
	if len(masterIndikators) == 0 {
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = 0 AND aktif = ?", ctx.Sekolah.ID, true).
			Order("jilid ASC, urutan ASC, id ASC").Find(&masterIndikators)
	}

	type tahsinIndAgg struct {
		Kode        string
		Nama        string
		Urutan      int
		BobotPersen float64
		Sum         float64
		Count       int
		WeakCount   int
		Classes     map[string]int
	}
	type tahsinPredBucket struct {
		Kode    string
		Indo    string
		Label   string
		Count   int
		Classes map[string]int
	}
	type tahsinStudentRow struct {
		SiswaID         int     `json:"siswa_id"`
		Nama            string  `json:"nama"`
		KelasLabel      string  `json:"kelas_label"`
		Jilid           int     `json:"jilid"`
		NilaiAkhir      float64 `json:"nilai_akhir"`
		Predikat        string  `json:"predikat"`
		JumlahIndikator int     `json:"jumlah_indikator"`
	}

	type jilidState struct {
		Jilid        int
		TotalTerdata int
		Assessed     int
		Unassessed   int
		SumNilai     float64
		Inds         map[string]*tahsinIndAgg
		Preds        map[string]*tahsinPredBucket
		Priority     []tahsinStudentRow
	}

	predOrder := make([]string, 0, len(kriteria)+1)
	predLabelMap := make(map[string]string, len(kriteria)+1)
	predIndoMap := make(map[string]string, len(kriteria)+1)
	for _, k := range kriteria {
		predOrder = append(predOrder, k.Arab)
		predLabelMap[k.Arab] = k.Arab + " — " + formatKriteriaRangeLabel(k)
		predIndoMap[k.Arab] = k.Indo
	}
	predOrder = append(predOrder, "-")
	predLabelMap["-"] = "Belum Dinilai (-)"
	predIndoMap["-"] = "Belum Dinilai"

	jilidMap := make(map[int]*jilidState, 6)
	for j := 1; j <= 6; j++ {
		preds := make(map[string]*tahsinPredBucket, len(predOrder))
		for _, pk := range predOrder {
			preds[pk] = &tahsinPredBucket{Kode: pk, Indo: predIndoMap[pk], Label: predLabelMap[pk], Classes: make(map[string]int)}
		}
		jilidMap[j] = &jilidState{
			Jilid: j,
			Inds:  make(map[string]*tahsinIndAgg),
			Preds: preds,
		}
	}

	for _, mi := range masterIndikators {
		if mi.Jilid < 1 || mi.Jilid > 6 {
			continue
		}
		st := jilidMap[mi.Jilid]
		if _, exists := st.Inds[mi.Kode]; !exists {
			st.Inds[mi.Kode] = &tahsinIndAgg{
				Kode:        mi.Kode,
				Nama:        mi.Indikator,
				Urutan:      mi.Urutan,
				BobotPersen: mi.BobotPersen,
				Classes:     make(map[string]int),
			}
		}
	}

	totalAssessed := 0
	classMap, classKeyBySiswa := newClassBarMap(roster)
	weakThreshold := 70.0
	weakThresholdLabel := "Skor < 70 (Skala 1–100)"
	if tahsinMaks <= 5 {
		weakThreshold = 3.0
		weakThresholdLabel = "Skor < 3 (Skala 1–5)"
	}

	for _, h := range headers {
		if h.Jilid < 1 || h.Jilid > 6 {
			continue
		}
		st := jilidMap[h.Jilid]
		st.TotalTerdata++
		student := rosterMap[h.SiswaID]
		clsLabel := student.ClassLabel()

		pred, isAssessed, score100 := evaluateTahsinHeaderForAnalitik(h, kriteria)

		clsAgg := classMap[classKeyBySiswa[h.SiswaID]]
		if isAssessed {
			totalAssessed++
			st.Assessed++
			st.SumNilai += score100
			if clsAgg != nil {
				clsAgg.SudahDinilai++
				clsAgg.sum += score100
				clsAgg.cnt++
			}
			if _, okB := st.Preds[pred]; !okB {
				pred = models.GetPredikatNilaiFloat(score100, kriteria)
			}
		} else {
			st.Unassessed++
		}

		bucket, okB := st.Preds[pred]
		if !okB {
			bucket = st.Preds["-"]
		}
		bucket.Count++
		bucket.Classes[clsLabel]++

		st.Priority = append(st.Priority, tahsinStudentRow{
			SiswaID:         h.SiswaID,
			Nama:            student.NamaLengkap,
			KelasLabel:      clsLabel,
			Jilid:           h.Jilid,
			NilaiAkhir:      score100,
			Predikat:        pred,
			JumlahIndikator: h.JumlahIndikator,
		})
	}

	for _, d := range details {
		if d.Nilai == nil {
			continue
		}
		h, okH := headerByID[d.NilaiTahsinID]
		if !okH || h.Jilid < 1 || h.Jilid > 6 {
			continue
		}
		st := jilidMap[h.Jilid]
		agg, exists := st.Inds[d.Kode]
		if !exists {
			agg = &tahsinIndAgg{
				Kode:        d.Kode,
				Nama:        d.Indikator,
				Urutan:      d.Urutan,
				BobotPersen: d.BobotPersen,
				Classes:     make(map[string]int),
			}
			st.Inds[d.Kode] = agg
		} else if agg.BobotPersen <= 0 && d.BobotPersen > 0 {
			agg.BobotPersen = d.BobotPersen
		}
		val := float64(*d.Nilai)
		agg.Sum += val
		agg.Count++

		localWeakThreshold := weakThreshold
		if d.SkorMaks > 0 {
			if d.SkorMaks <= 5 {
				localWeakThreshold = 3.0
			} else {
				localWeakThreshold = float64(d.SkorMaks) * 0.70
			}
		}
		if val < localWeakThreshold {
			agg.WeakCount++
			clsLabel := rosterMap[h.SiswaID].ClassLabel()
			agg.Classes[clsLabel]++
		}
	}

	overviewBars := make([]map[string]interface{}, 0, 6)
	jilidDetails := make(map[string]interface{}, 6)
	bestJilid := 6
	bestJilidCount := -1
	bestJilidAvg := 0.0

	for j := 1; j <= 6; j++ {
		st := jilidMap[j]
		meta := jilidMetaMap[j]
		namaJilid := strings.TrimSpace(meta.NamaJilid)
		if namaJilid == "" {
			namaJilid = "Jilid " + strconv.Itoa(j)
		}
		avgNilai := 0.0
		if st.Assessed > 0 {
			avgNilai = round2(st.SumNilai / float64(st.Assessed))
		}
		if st.Assessed > bestJilidCount {
			bestJilidCount = st.Assessed
			bestJilid = j
			bestJilidAvg = avgNilai
		}

		overviewBars = append(overviewBars, map[string]interface{}{
			"jilid":         j,
			"nama_jilid":    namaJilid,
			"fokus":         meta.Fokus,
			"total_terdata": st.TotalTerdata,
			"sudah_dinilai": st.Assessed,
			"belum_dinilai": st.Unassessed,
			"rata_nilai":    avgNilai,
		})

		indList := make([]map[string]interface{}, 0, len(st.Inds))
		for _, agg := range st.Inds {
			avgScore := 0.0
			if agg.Count > 0 {
				avgScore = round2(agg.Sum / float64(agg.Count))
			}
			indList = append(indList, map[string]interface{}{
				"kode":         agg.Kode,
				"nama":         agg.Nama,
				"urutan":       agg.Urutan,
				"bobot_persen": agg.BobotPersen,
				"avg_score":    avgScore,
				"filled_count": agg.Count,
				"weak_count":   agg.WeakCount,
				"classes":      agg.Classes,
			})
		}
		sort.Slice(indList, func(i, k int) bool {
			ci := indList[i]["filled_count"].(int)
			ck := indList[k]["filled_count"].(int)
			if (ci > 0) != (ck > 0) {
				return ci > 0
			}
			if ci > 0 && ck > 0 {
				ai := indList[i]["avg_score"].(float64)
				ak := indList[k]["avg_score"].(float64)
				if ai != ak {
					return ai < ak // Terlemah dulu
				}
			}
			return indList[i]["urutan"].(int) < indList[k]["urutan"].(int)
		})

		predList := make([]map[string]interface{}, 0, len(predOrder))
		for _, pk := range predOrder {
			b := st.Preds[pk]
			pct := 0.0
			if st.TotalTerdata > 0 {
				pct = round2((float64(b.Count) / float64(st.TotalTerdata)) * 100)
			}
			predList = append(predList, map[string]interface{}{
				"kode":    b.Kode,
				"indo":    b.Indo,
				"label":   b.Label,
				"count":   b.Count,
				"pct":     pct,
				"classes": b.Classes,
			})
		}

		sort.Slice(st.Priority, func(i, k int) bool {
			if (st.Priority[i].Predikat == "-") != (st.Priority[k].Predikat == "-") {
				return st.Priority[i].Predikat == "-"
			}
			if st.Priority[i].NilaiAkhir != st.Priority[k].NilaiAkhir {
				return st.Priority[i].NilaiAkhir < st.Priority[k].NilaiAkhir
			}
			return st.Priority[i].Nama < st.Priority[k].Nama
		})
		if len(st.Priority) > 25 {
			st.Priority = st.Priority[:25]
		}

		jilidDetails[strconv.Itoa(j)] = map[string]interface{}{
			"jilid":             j,
			"nama_jilid":        namaJilid,
			"fokus":             meta.Fokus,
			"total_terdata":     st.TotalTerdata,
			"sudah_dinilai":     st.Assessed,
			"belum_dinilai":     st.Unassessed,
			"rata_nilai":        avgNilai,
			"jumlah_indikator":  len(indList),
			"indicators":        indList,
			"predikats":         predList,
			"priority_students": st.Priority,
		}
	}

	totalRoster := len(roster)
	belumDinilai := totalRoster - totalAssessed
	if belumDinilai < 0 {
		belumDinilai = 0
	}

	var crossTrack map[string]interface{}
	if ctx.ModuleSet["tahfiz"] {
		tahsinSet := make(map[int]bool, totalAssessed)
		for _, h := range headers {
			if h.Jilid < 1 || h.Jilid > 6 {
				continue
			}
			if _, okA, _ := evaluateTahsinHeaderForAnalitik(h, kriteria); okA {
				tahsinSet[h.SiswaID] = true
			}
		}
		var tfHeaders []models.NilaiTahfiz
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
			ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, nilai.JenisPenilaianSemester).Find(&tfHeaders)
		tahfizSet := make(map[int]bool, len(tfHeaders))
		for _, tf := range tfHeaders {
			if _, inRoster := rosterMap[tf.SiswaID]; !inRoster {
				continue
			}
			if isTahfizHeaderAssessed(tf) {
				tahfizSet[tf.SiswaID] = true
			}
		}
		crossTrack = buildCrossTrackSummary(totalRoster, "Tahfiz", tahfizSet, tahsinSet)
	}

	payload := map[string]interface{}{
		"skor_min":             tahsinMin,
		"skor_maks":            tahsinMaks,
		"kriteria":             kriteria,
		"weak_threshold_label": weakThresholdLabel,
		"kpi": map[string]interface{}{
			"total_siswa":          totalRoster,
			"terdata_jilid":        len(headers),
			"belum_masuk_jilid":    maxInt(0, totalRoster-len(headers)),
			"sudah_dinilai":        totalAssessed,
			"belum_dinilai":        belumDinilai,
			"jilid_utama":          bestJilid,
			"rata_nilai_jilid":     bestJilidAvg,
		},
		"jilid_bars":    overviewBars,
		"jilid_details": jilidDetails,
		"class_bars":    finalizeClassBars(classMap, 100.0),
	}
	if crossTrack != nil {
		payload["cross_track"] = crossTrack
	}
	response.JSON(w, http.StatusOK, payload)
}

func evaluateTahsinHeaderForAnalitik(h models.NilaiTahsin, kriteria []models.KriteriaPenilaianItem) (pred string, isAssessed bool, score100 float64) {
	pred = strings.TrimSpace(h.Predikat)
	if pred == "" {
		pred = "-"
	}
	isAssessed = pred != "-" && (h.JumlahIndikator > 0 || h.NilaiAkhir > 0)
	score100 = round2(h.NilaiAkhir)
	if isAssessed && h.TotalBobot <= 0 && h.SkorMaks > 0 && h.SkorMaks < 100 && h.NilaiAkhir <= float64(h.SkorMaks) {
		score100 = round2((h.NilaiAkhir / float64(h.SkorMaks)) * 100.0)
	}
	if !isAssessed {
		return "-", false, score100
	}
	if resolved := models.GetPredikatNilaiFloat(score100, kriteria); resolved != "" && (pred == "" || pred == "-") {
		pred = resolved
	}
	return pred, true, score100
}

func isTahfizHeaderAssessed(h models.NilaiTahfiz) bool {
	return h.JumlahMateri > 0 || h.NilaiAkhir > 0
}

func buildCrossTrackSummary(totalRoster int, otherLabel string, otherSet, currentSet map[int]bool) map[string]interface{} {
	unionSet := make(map[int]bool, len(currentSet)+len(otherSet))
	gandaCount := 0
	for id := range currentSet {
		unionSet[id] = true
		if otherSet[id] {
			gandaCount++
		}
	}
	for id := range otherSet {
		unionSet[id] = true
	}
	combinedAssessed := len(unionSet)
	return map[string]interface{}{
		"other_label":         otherLabel,
		"other_assessed":      len(otherSet),
		"combined_assessed":   combinedAssessed,
		"combined_unassessed": maxInt(0, totalRoster-combinedAssessed),
		"ganda_count":         gandaCount,
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

type classBarAgg struct {
	KelasID        int     `json:"kelas_id"`
	Tingkat        string  `json:"tingkat"`
	TingkatLevel   int     `json:"tingkat_level"`
	Rombel         string  `json:"rombel"`
	Label          string  `json:"label"`
	TotalSiswa     int     `json:"total_siswa"`
	SudahDinilai   int     `json:"sudah_dinilai"`
	BelumDinilai   int     `json:"belum_dinilai"`
	AvgNilai       float64 `json:"avg_nilai"`
	AvgPct         float64 `json:"avg_pct"`
	SecondaryCount int     `json:"secondary_count"`
	TertiaryCount  int     `json:"tertiary_count"`
	sum            float64
	cnt            int
}

func newClassBarMap(roster []analitikRosterRow) (map[string]*classBarAgg, map[int]string) {
	byKey := make(map[string]*classBarAgg)
	keyBySiswa := make(map[int]string, len(roster))
	for _, r := range roster {
		rb := strings.TrimSpace(r.Rombel)
		if rb == "-" {
			rb = ""
		}
		key := strconv.Itoa(r.KelasID) + ":" + rb
		keyBySiswa[r.SiswaID] = key
		agg, exists := byKey[key]
		if !exists {
			agg = &classBarAgg{
				KelasID:      r.KelasID,
				Tingkat:      strings.TrimSpace(r.Tingkat),
				TingkatLevel: r.TingkatLevel,
				Rombel:       rb,
				Label:        r.ClassLabel(),
			}
			byKey[key] = agg
		}
		agg.TotalSiswa++
	}
	return byKey, keyBySiswa
}

func finalizeClassBars(byKey map[string]*classBarAgg, scaleMax float64) []classBarAgg {
	out := make([]classBarAgg, 0, len(byKey))
	for _, agg := range byKey {
		agg.BelumDinilai = maxInt(0, agg.TotalSiswa-agg.SudahDinilai)
		if agg.cnt > 0 {
			agg.AvgNilai = round2(agg.sum / float64(agg.cnt))
			if scaleMax > 0 {
				agg.AvgPct = round2(math.Min(100, math.Max(0, (agg.AvgNilai/scaleMax)*100)))
			}
		}
		out = append(out, *agg)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TingkatLevel != out[j].TingkatLevel {
			return out[i].TingkatLevel < out[j].TingkatLevel
		}
		if out[i].Tingkat != out[j].Tingkat {
			return out[i].Tingkat < out[j].Tingkat
		}
		return out[i].Rombel < out[j].Rombel
	})
	return out
}

type tahfizBarBucket struct {
	Kode     string
	Nama     string
	SkorMin  int
	SkorMaks int
	Urutan   int
	SumRaw   float64
	Count    int
}

func addSkorToBucket(buckets map[string]*tahfizBarBucket, kode, nama string, sMin, sMaks, urutan int, val int) {
	b, exists := buckets[kode]
	if !exists {
		if sMaks <= sMin {
			sMaks = 100
		}
		b = &tahfizBarBucket{
			Kode:     kode,
			Nama:     nama,
			SkorMin:  sMin,
			SkorMaks: sMaks,
			Urutan:   urutan,
		}
		buckets[kode] = b
	}
	if sMaks > b.SkorMaks {
		b.SkorMaks = sMaks
	}
	b.SumRaw += float64(val)
	b.Count++
}

func addLegacySkorFields(buckets map[string]*tahfizBarBucket, hafalan, lancar, mad, tajwid, makhraj *int) {
	legacy := []struct {
		kode string
		nama string
		ptr  *int
	}{
		{"hafalan", "Hafalan", hafalan},
		{"kelancaran", "Kelancaran", lancar},
		{"mad", "Mad", mad},
		{"tajwid", "Tajwid", tajwid},
		{"makharijul_huruf", "Makharijul Huruf", makhraj},
	}
	for idx, l := range legacy {
		if l.ptr != nil {
			addSkorToBucket(buckets, l.kode, l.nama, 0, 5, idx+1, *l.ptr)
		}
	}
}

func finalizeTahfizBars(buckets map[string]*tahfizBarBucket) []map[string]interface{} {
	list := make([]*tahfizBarBucket, 0, len(buckets))
	for _, b := range buckets {
		list = append(list, b)
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Urutan != list[j].Urutan {
			return list[i].Urutan < list[j].Urutan
		}
		return list[i].Nama < list[j].Nama
	})

	out := make([]map[string]interface{}, 0, len(list))
	for _, b := range list {
		avgRaw := 0.0
		avgPct := 0.0
		if b.Count > 0 {
			avgRaw = round2(b.SumRaw / float64(b.Count))
			if b.SkorMaks > 0 {
				avgPct = round2(math.Min(100, math.Max(0, (avgRaw/float64(b.SkorMaks))*100)))
			}
		}
		out = append(out, map[string]interface{}{
			"kode":         b.Kode,
			"nama":         b.Nama,
			"skor_min":     b.SkorMin,
			"skor_maks":    b.SkorMaks,
			"avg_raw":      avgRaw,
			"avg_pct":      avgPct,
			"sample_count": b.Count,
		})
	}
	return out
}

func buildPredikatDistribution(scores []float64, storedPreds []string, kriteria []models.KriteriaPenilaianItem) []map[string]interface{} {
	sortedKriteria := sortKriteriaDescending(kriteria)
	countsByArab := make(map[string]int, len(sortedKriteria))
	unassessedCount := 0
	totalValid := 0

	for i, val := range scores {
		stored := ""
		if i < len(storedPreds) {
			stored = strings.TrimSpace(storedPreds[i])
		}
		if stored == "" && val <= 0 {
			unassessedCount++
			continue
		}
		arab := stored
		if arab == "" {
			arab = models.GetPredikatNilaiFloat(val, sortedKriteria)
		}
		if arab == "" {
			arab = models.GetPredikatNilaiFloat(val, models.GetDefaultKriteria())
		}
		matched := false
		for _, k := range sortedKriteria {
			if k.Arab == arab {
				countsByArab[k.Arab]++
				matched = true
				totalValid++
				break
			}
		}
		if !matched {
			resolved := models.GetPredikatNilaiFloat(val, sortedKriteria)
			if resolved != "" {
				countsByArab[resolved]++
				totalValid++
			}
		}
	}

	out := make([]map[string]interface{}, 0, len(sortedKriteria)+1)
	for _, k := range sortedKriteria {
		cnt := countsByArab[k.Arab]
		pct := 0.0
		if totalValid > 0 {
			pct = round2((float64(cnt) / float64(totalValid)) * 100)
		}
		out = append(out, map[string]interface{}{
			"arab":  k.Arab,
			"indo":  k.Indo,
			"min":   k.Min,
			"max":   k.Max,
			"label": formatKriteriaRangeLabel(k),
			"count": cnt,
			"pct":   pct,
		})
	}
	if unassessedCount > 0 {
		out = append(out, map[string]interface{}{
			"arab":  "-",
			"indo":  "Belum Dinilai",
			"min":   0,
			"max":   0,
			"label": "Belum Dinilai (-)",
			"count": unassessedCount,
			"pct":   0.0,
		})
	}
	return out
}

// GetAnalitikTahfizHandler mengembalikan agregasi Tahfiz Semester, Ujian Kelulusan, Sambung Ayat, dan Tasmi' Tahap 1–5.
func GetAnalitikTahfizHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "tahfiz")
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

	submodul := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("submodul")))
	if submodul == "" {
		submodul = "semester"
	}
	if submodul != "semester" && submodul != "kelulusan" && submodul != "sambung_ayat" && submodul != "tasmi" {
		response.Error(w, http.StatusBadRequest, "Sub-modul Tahfiz tidak valid.", nil)
		return
	}
	tahapFilter, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("tahap")))

	aktifSambung, _, _ := nilai.ResolveSchoolAlquranConfig(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID)
	indikators := loadActiveTahfizIndikatorsReadOnly(database.DB, ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, ctx.Sekolah.Fitur)

	kriteriaMode := nilai.JenisPenilaianSemester
	if submodul == "kelulusan" {
		kriteriaMode = nilai.JenisPenilaianKelulusan
	}
	kriteria := nilai.GetKriteriaPenilaianFromDB(database.DB, ctx.Sekolah.ID, kriteriaMode, ctx.TahunAjaranID, ctx.SemesterID)

	// Muat seluruh header Tahfiz, Sambung Ayat, & Tasmi' untuk menghitung badge counts real sekaligus data tab aktif.
	var allTahfizHeaders []models.NilaiTahfiz
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
		Find(&allTahfizHeaders)

	semesterHeaders := make([]models.NilaiTahfiz, 0)
	kelulusanHeaders := make([]models.NilaiTahfiz, 0)
	allTahfizHeaderIDs := make([]int, 0, len(allTahfizHeaders))
	tahfizHeaderMap := make(map[int]models.NilaiTahfiz, len(allTahfizHeaders))
	for _, h := range allTahfizHeaders {
		if _, exists := rosterMap[h.SiswaID]; !exists {
			continue
		}
		tahfizHeaderMap[h.ID] = h
		allTahfizHeaderIDs = append(allTahfizHeaderIDs, h.ID)
		if h.JenisPenilaian == nilai.JenisPenilaianKelulusan {
			kelulusanHeaders = append(kelulusanHeaders, h)
		} else {
			semesterHeaders = append(semesterHeaders, h)
		}
	}

	var allSambungRows []models.NilaiTahfizSambungAyat
	for i := 0; i < len(allTahfizHeaderIDs); i += 300 {
		end := i + 300
		if end > len(allTahfizHeaderIDs) {
			end = len(allTahfizHeaderIDs)
		}
		var chunk []models.NilaiTahfizSambungAyat
		if err := database.DB.Where("nilai_tahfiz_id IN ? AND nilai IS NOT NULL", allTahfizHeaderIDs[i:end]).
			Find(&chunk).Error; err == nil {
			allSambungRows = append(allSambungRows, chunk...)
		}
	}

	var allTasmiHeaders []models.NilaiTasmi
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID).
		Find(&allTasmiHeaders)

	tasmiHeaders := make([]models.NilaiTasmi, 0, len(allTasmiHeaders))
	tasmiByTahapCount := make(map[string]int)
	tasmiSumAll := 0.0
	tasmiFilledCount := 0
	for _, th := range allTasmiHeaders {
		if _, exists := rosterMap[th.SiswaID]; !exists {
			continue
		}
		tasmiHeaders = append(tasmiHeaders, th)
		if th.JumlahMateri > 0 || th.NilaiAkhir > 0 {
			key := strconv.Itoa(th.Tahap)
			tasmiByTahapCount[key]++
			tasmiSumAll += th.NilaiAkhir
			tasmiFilledCount++
		}
	}

	sambungSum := 0.0
	for _, sa := range allSambungRows {
		if sa.Nilai != nil {
			sambungSum += float64(*sa.Nilai)
		}
	}
	sambungAvg := 0.0
	if len(allSambungRows) > 0 {
		sambungAvg = round2(sambungSum / float64(len(allSambungRows)))
	}
	tasmiAvg := 0.0
	if tasmiFilledCount > 0 {
		tasmiAvg = round2(tasmiSumAll / float64(tasmiFilledCount))
	}

	countsPayload := map[string]interface{}{
		"semester":        len(semesterHeaders),
		"kelulusan":       len(kelulusanHeaders),
		"sambung_ayat":    len(allSambungRows),
		"tasmi":           tasmiFilledCount,
		"tasmi_by_tahap":  tasmiByTahapCount,
	}

	// Susun bucket indikator awal dari master IndikatorTahfiz agar urutan & skala konsisten.
	buckets := make(map[string]*tahfizBarBucket, len(indikators)+1)
	for _, ind := range indikators {
		buckets[ind.Kode] = &tahfizBarBucket{
			Kode:     ind.Kode,
			Nama:     ind.Nama,
			SkorMin:  ind.SkorMin,
			SkorMaks: ind.SkorMaks,
			Urutan:   ind.Urutan,
		}
	}

	type studentPriority struct {
		SiswaID      int     `json:"siswa_id"`
		Nama         string  `json:"nama"`
		KelasLabel   string  `json:"kelas_label"`
		NilaiAkhir   float64 `json:"nilai_akhir"`
		Predikat     string  `json:"predikat"`
		JumlahMateri int     `json:"jumlah_materi"`
		Tahap        int     `json:"tahap,omitempty"`
	}

	priorityStudents := make([]studentPriority, 0)
	classMap, classKeyBySiswa := newClassBarMap(roster)
	var bars []map[string]interface{}
	var predikats []map[string]interface{}
	rataNilai := 0.0
	rataMateri := 0.0
	assessedCount := 0
	detailCount := 0

	switch submodul {
	case "semester", "kelulusan":
		targetHeaders := semesterHeaders
		if submodul == "kelulusan" {
			targetHeaders = kelulusanHeaders
		}
		targetIDs := make([]int, 0, len(targetHeaders))
		scores := make([]float64, 0, len(targetHeaders))
		storedPreds := make([]string, 0, len(targetHeaders))
		sumNilai := 0.0
		sumMateri := 0

		for _, h := range targetHeaders {
			targetIDs = append(targetIDs, h.ID)
			scores = append(scores, h.NilaiAkhir)
			storedPreds = append(storedPreds, h.Predikat)
			if h.JumlahMateri > 0 || h.NilaiAkhir > 0 {
				assessedCount++
				sumNilai += h.NilaiAkhir
				sumMateri += h.JumlahMateri
				if clsAgg := classMap[classKeyBySiswa[h.SiswaID]]; clsAgg != nil {
					clsAgg.SudahDinilai++
					clsAgg.sum += h.NilaiAkhir
					clsAgg.cnt++
				}
			}
			st := rosterMap[h.SiswaID]
			priorityStudents = append(priorityStudents, studentPriority{
				SiswaID:      h.SiswaID,
				Nama:         st.NamaLengkap,
				KelasLabel:   st.ClassLabel(),
				NilaiAkhir:   round2(h.NilaiAkhir),
				Predikat:     strings.TrimSpace(h.Predikat),
				JumlahMateri: h.JumlahMateri,
			})
		}
		if assessedCount > 0 {
			rataNilai = round2(sumNilai / float64(assessedCount))
			rataMateri = round2(float64(sumMateri) / float64(assessedCount))
		}

		// Ambil details & skors untuk agregasi indikator dinamis.
		var detRows []models.NilaiTahfizDetail
		detIDs := make([]int, 0)
		for i := 0; i < len(targetIDs); i += 300 {
			end := i + 300
			if end > len(targetIDs) {
				end = len(targetIDs)
			}
			var chunk []models.NilaiTahfizDetail
			if err := database.DB.Where("nilai_tahfiz_id IN ?", targetIDs[i:end]).Find(&chunk).Error; err == nil {
				for _, d := range chunk {
					detRows = append(detRows, d)
					detIDs = append(detIDs, d.ID)
				}
			}
		}
		detailCount = len(detRows)

		skorMapByDetID := make(map[int][]models.NilaiTahfizDetailSkor, len(detIDs))
		for i := 0; i < len(detIDs); i += 300 {
			end := i + 300
			if end > len(detIDs) {
				end = len(detIDs)
			}
			var chunk []models.NilaiTahfizDetailSkor
			if err := database.DB.Where("nilai_tahfiz_detail_id IN ? AND skor IS NOT NULL", detIDs[i:end]).Find(&chunk).Error; err == nil {
				for _, s := range chunk {
					skorMapByDetID[s.NilaiTahfizDetailID] = append(skorMapByDetID[s.NilaiTahfizDetailID], s)
				}
			}
		}

		for _, d := range detRows {
			skors := skorMapByDetID[d.ID]
			if len(skors) > 0 {
				for _, s := range skors {
					if s.Skor != nil {
						addSkorToBucket(buckets, s.KodeIndikator, s.NamaIndikator, s.SkorMin, s.SkorMaks, s.Urutan, *s.Skor)
					}
				}
				continue
			}
			// Fallback untuk baris detail lama sebelum tabel detail_skors penuh terisi.
			addLegacySkorFields(buckets, d.SkorHafalan, d.SkorKelancaran, d.SkorMad, d.SkorTajwid, d.SkorMakharijulHuruf)
		}
		if aktifSambung && len(allSambungRows) > 0 && submodul == "semester" {
			for _, sa := range allSambungRows {
				if sa.Nilai != nil {
					addSkorToBucket(buckets, "sambung_ayat", "Sambung Ayat", 0, 100, 99, *sa.Nilai)
				}
			}
		}

		bars = finalizeTahfizBars(buckets)
		predikats = buildPredikatDistribution(scores, storedPreds, kriteria)

	case "sambung_ayat":
		byJuz := make(map[int]*tahfizBarBucket)
		scores := make([]float64, 0, len(allSambungRows))
		storedPreds := make([]string, 0, len(allSambungRows))
		perStudentSum := make(map[int]float64)
		perStudentCnt := make(map[int]int)
		detailCount = len(allSambungRows)

		for _, sa := range allSambungRows {
			if sa.Nilai == nil {
				continue
			}
			h := tahfizHeaderMap[sa.NilaiTahfizID]
			kode := "juz_" + strconv.Itoa(sa.Juz)
			nama := "Juz " + strconv.Itoa(sa.Juz)
			if _, okB := byJuz[sa.Juz]; !okB {
				byJuz[sa.Juz] = &tahfizBarBucket{Kode: kode, Nama: nama, SkorMin: 0, SkorMaks: 100, Urutan: 100 - sa.Juz}
			}
			byJuz[sa.Juz].SumRaw += float64(*sa.Nilai)
			byJuz[sa.Juz].Count++

			scores = append(scores, float64(*sa.Nilai))
			storedPreds = append(storedPreds, "")
			perStudentSum[h.SiswaID] += float64(*sa.Nilai)
			perStudentCnt[h.SiswaID]++
		}

		juzBuckets := make(map[string]*tahfizBarBucket, len(byJuz))
		for _, b := range byJuz {
			juzBuckets[b.Kode] = b
		}
		bars = finalizeTahfizBars(juzBuckets)
		predikats = buildPredikatDistribution(scores, storedPreds, kriteria)
		rataNilai = sambungAvg
		assessedCount = len(perStudentSum)
		for sid, sum := range perStudentSum {
			cnt := perStudentCnt[sid]
			avg := round2(sum / float64(cnt))
			if clsAgg := classMap[classKeyBySiswa[sid]]; clsAgg != nil {
				clsAgg.SudahDinilai++
				clsAgg.sum += avg
				clsAgg.cnt++
			}
			st := rosterMap[sid]
			priorityStudents = append(priorityStudents, studentPriority{
				SiswaID:      sid,
				Nama:         st.NamaLengkap,
				KelasLabel:   st.ClassLabel(),
				NilaiAkhir:   avg,
				Predikat:     models.GetPredikatNilaiFloat(avg, kriteria),
				JumlahMateri: cnt,
			})
		}

	case "tasmi":
		filtered := make([]models.NilaiTasmi, 0, len(tasmiHeaders))
		filteredIDs := make([]int, 0, len(tasmiHeaders))
		scores := make([]float64, 0, len(tasmiHeaders))
		storedPreds := make([]string, 0, len(tasmiHeaders))
		sumNilai := 0.0
		sumMateri := 0

		for _, th := range tasmiHeaders {
			if tahapFilter > 0 && th.Tahap != tahapFilter {
				continue
			}
			filtered = append(filtered, th)
			filteredIDs = append(filteredIDs, th.ID)
			scores = append(scores, th.NilaiAkhir)
			storedPreds = append(storedPreds, th.Predikat)
			if th.JumlahMateri > 0 || th.NilaiAkhir > 0 {
				assessedCount++
				sumNilai += th.NilaiAkhir
				sumMateri += th.JumlahMateri
				if clsAgg := classMap[classKeyBySiswa[th.SiswaID]]; clsAgg != nil {
					clsAgg.SudahDinilai++
					clsAgg.sum += th.NilaiAkhir
					clsAgg.cnt++
				}
			}
			st := rosterMap[th.SiswaID]
			priorityStudents = append(priorityStudents, studentPriority{
				SiswaID:      th.SiswaID,
				Nama:         st.NamaLengkap,
				KelasLabel:   st.ClassLabel(),
				NilaiAkhir:   round2(th.NilaiAkhir),
				Predikat:     strings.TrimSpace(th.Predikat),
				JumlahMateri: th.JumlahMateri,
				Tahap:        th.Tahap,
			})
		}
		if assessedCount > 0 {
			rataNilai = round2(sumNilai / float64(assessedCount))
			rataMateri = round2(float64(sumMateri) / float64(assessedCount))
		}

		var tasmiDetails []models.NilaiTasmiDetail
		tasmiDetIDs := make([]int, 0)
		for i := 0; i < len(filteredIDs); i += 300 {
			end := i + 300
			if end > len(filteredIDs) {
				end = len(filteredIDs)
			}
			var chunk []models.NilaiTasmiDetail
			if err := database.DB.Where("nilai_tasmi_id IN ?", filteredIDs[i:end]).Find(&chunk).Error; err == nil {
				for _, d := range chunk {
					tasmiDetails = append(tasmiDetails, d)
					tasmiDetIDs = append(tasmiDetIDs, d.ID)
				}
			}
		}
		detailCount = len(tasmiDetails)

		tasmiSkorMap := make(map[int][]models.NilaiTasmiDetailSkor, len(tasmiDetIDs))
		for i := 0; i < len(tasmiDetIDs); i += 300 {
			end := i + 300
			if end > len(tasmiDetIDs) {
				end = len(tasmiDetIDs)
			}
			var chunk []models.NilaiTasmiDetailSkor
			if err := database.DB.Where("nilai_tasmi_detail_id IN ? AND skor IS NOT NULL", tasmiDetIDs[i:end]).Find(&chunk).Error; err == nil {
				for _, s := range chunk {
					tasmiSkorMap[s.NilaiTasmiDetailID] = append(tasmiSkorMap[s.NilaiTasmiDetailID], s)
				}
			}
		}

		for _, d := range tasmiDetails {
			skors := tasmiSkorMap[d.ID]
			if len(skors) > 0 {
				for _, s := range skors {
					if s.Skor != nil {
						addSkorToBucket(buckets, s.KodeIndikator, s.NamaIndikator, s.SkorMin, s.SkorMaks, s.Urutan, *s.Skor)
					}
				}
				continue
			}
			addLegacySkorFields(buckets, d.SkorHafalan, d.SkorKelancaran, d.SkorMad, d.SkorTajwid, d.SkorMakharijulHuruf)
		}

		bars = finalizeTahfizBars(buckets)
		predikats = buildPredikatDistribution(scores, storedPreds, kriteria)
	}

	sort.Slice(priorityStudents, func(i, j int) bool {
		if (priorityStudents[i].JumlahMateri == 0) != (priorityStudents[j].JumlahMateri == 0) {
			return priorityStudents[i].JumlahMateri > 0
		}
		if priorityStudents[i].NilaiAkhir != priorityStudents[j].NilaiAkhir {
			return priorityStudents[i].NilaiAkhir < priorityStudents[j].NilaiAkhir
		}
		return priorityStudents[i].Nama < priorityStudents[j].Nama
	})
	if len(priorityStudents) > 25 {
		priorityStudents = priorityStudents[:25]
	}

	var weakestInd map[string]interface{}
	lowestPct := 999.0
	for _, b := range bars {
		cnt := b["sample_count"].(int)
		pct := b["avg_pct"].(float64)
		if cnt > 0 && pct < lowestPct {
			lowestPct = pct
			weakestInd = b
		}
	}

	var crossTrack map[string]interface{}
	if submodul == "semester" && ctx.ModuleSet["tahsin"] {
		tahfizSet := make(map[int]bool, len(semesterHeaders))
		for _, h := range semesterHeaders {
			if isTahfizHeaderAssessed(h) {
				tahfizSet[h.SiswaID] = true
			}
		}
		var tsHeaders []models.NilaiTahsin
		database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
			ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, nilai.JenisPenilaianSemester).Find(&tsHeaders)
		tahsinSet := make(map[int]bool, len(tsHeaders))
		for _, ts := range tsHeaders {
			if _, inRoster := rosterMap[ts.SiswaID]; !inRoster || ts.Jilid < 1 || ts.Jilid > 6 {
				continue
			}
			if _, okA, _ := evaluateTahsinHeaderForAnalitik(ts, kriteria); okA {
				tahsinSet[ts.SiswaID] = true
			}
		}
		crossTrack = buildCrossTrackSummary(len(roster), "Tahsin", tahsinSet, tahfizSet)
	}

	payload := map[string]interface{}{
		"submodul":           submodul,
		"tahap":              tahapFilter,
		"aktif_sambung_ayat": aktifSambung,
		"counts":             countsPayload,
		"detail_count":       detailCount,
		"kpi": map[string]interface{}{
			"total_siswa":        len(roster),
			"sudah_dinilai":      assessedCount,
			"rata_nilai":         rataNilai,
			"rata_jumlah_materi": rataMateri,
			"sambung_ayat_avg":   sambungAvg,
			"sambung_ayat_count": len(allSambungRows),
			"tasmi_avg":          tasmiAvg,
			"tasmi_count":        tasmiFilledCount,
			"weakest_indikator":  weakestInd,
		},
		"indikator_bars":    bars,
		"predikats":         predikats,
		"class_bars":        finalizeClassBars(classMap, 100),
		"priority_students": priorityStudents,
	}
	if crossTrack != nil {
		payload["cross_track"] = crossTrack
	}
	response.JSON(w, http.StatusOK, payload)
}

type combinedClassAgg struct {
	KelasID         int     `json:"kelas_id"`
	Tingkat         string  `json:"tingkat"`
	TingkatLevel    int     `json:"tingkat_level"`
	Rombel          string  `json:"rombel"`
	Label           string  `json:"label"`
	TotalSiswa      int     `json:"total_siswa"`
	SudahDinilai    int     `json:"sudah_dinilai"`
	BelumDinilai    int     `json:"belum_dinilai"`
	PersenTuntas    float64 `json:"persen_tuntas"`
	IsSempurna      bool    `json:"is_sempurna"`
	TahsinCount     int     `json:"tahsin_count"`
	TahfizCount     int     `json:"tahfiz_count"`
	TahsinOnlyCount int     `json:"tahsin_only_count"`
	TahfizOnlyCount int     `json:"tahfiz_only_count"`
	GandaCount      int     `json:"ganda_count"`
	AvgNilai        float64 `json:"avg_nilai"`
	AvgPct          float64 `json:"avg_pct"`
	sumNilai        float64
}

type combinedUnassessedRow struct {
	SiswaID     int    `json:"siswa_id"`
	Nama        string `json:"nama"`
	NIS         string `json:"nis"`
	KelasLabel  string `json:"kelas_label"`
	StatusDraft string `json:"status_draft"`
}

type combinedOverlapRow struct {
	SiswaID        int     `json:"siswa_id"`
	Nama           string  `json:"nama"`
	NIS            string  `json:"nis"`
	KelasLabel     string  `json:"kelas_label"`
	TahsinJilid    int     `json:"tahsin_jilid"`
	TahsinNilai    float64 `json:"tahsin_nilai"`
	TahsinPredikat string  `json:"tahsin_predikat"`
	TahfizNilai    float64 `json:"tahfiz_nilai"`
	TahfizPredikat string  `json:"tahfiz_predikat"`
	TahfizMateri   int     `json:"tahfiz_materi"`
}

// GetAnalitikAlquranGabunganHandler menghitung ketuntasan & capaian gabungan Tahsin Semester U Tahfiz Semester per siswa dan per kelas.
func GetAnalitikAlquranGabunganHandler(w http.ResponseWriter, r *http.Request) {
	ctx, ok := resolveAnalitikRequestContext(w, r, "alquran")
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

	kriteria := sortKriteriaDescending(nilai.GetKriteriaPenilaianFromDB(database.DB, ctx.Sekolah.ID, nilai.JenisPenilaianSemester, ctx.TahunAjaranID, ctx.SemesterID))

	var tahsinRows []models.NilaiTahsin
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
			ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, nilai.JenisPenilaianSemester).
		Order("id ASC").
		Find(&tahsinRows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai Tahsin.", err)
		return
	}

	var tahfizRows []models.NilaiTahfiz
	if err := database.DB.
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?",
			ctx.Sekolah.ID, ctx.TahunAjaranID, ctx.SemesterID, nilai.JenisPenilaianSemester).
		Order("id ASC").
		Find(&tahfizRows).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data nilai Tahfiz.", err)
		return
	}

	type studentTrackState struct {
		tahsinAssessed bool
		tahsinJilid    int
		tahsinNilai    float64
		tahsinPred     string
		tahsinDraft    int

		tahfizAssessed bool
		tahfizNilai    float64
		tahfizPred     string
		tahfizMateri   int
		tahfizDraft    bool
	}

	bySiswa := make(map[int]*studentTrackState, len(roster))
	for _, r := range roster {
		bySiswa[r.SiswaID] = &studentTrackState{}
	}

	for _, h := range tahsinRows {
		st, inRoster := bySiswa[h.SiswaID]
		if !inRoster {
			continue
		}
		if h.Jilid >= 1 && h.Jilid <= 6 {
			pred, isAssessed, score100 := evaluateTahsinHeaderForAnalitik(h, kriteria)
			if isAssessed {
				st.tahsinAssessed = true
				st.tahsinJilid = h.Jilid
				st.tahsinNilai = score100
				st.tahsinPred = pred
			} else if !st.tahsinAssessed && h.Jilid > 0 {
				st.tahsinDraft = h.Jilid
			}
		} else if !st.tahsinAssessed && h.Jilid > 0 {
			st.tahsinDraft = h.Jilid
		}
	}

	for _, h := range tahfizRows {
		st, inRoster := bySiswa[h.SiswaID]
		if !inRoster {
			continue
		}
		if isTahfizHeaderAssessed(h) {
			score := round2(h.NilaiAkhir)
			pred := strings.TrimSpace(h.Predikat)
			if pred == "" || pred == "-" {
				pred = models.GetPredikatNilaiFloat(score, kriteria)
			}
			st.tahfizAssessed = true
			st.tahfizNilai = score
			st.tahfizPred = pred
			st.tahfizMateri = h.JumlahMateri
		} else if !st.tahfizAssessed {
			st.tahfizDraft = true
		}
	}

	classAggMap := make(map[string]*combinedClassAgg)
	scores := make([]float64, 0, len(roster))
	storedPreds := make([]string, 0, len(roster))
	unassessedList := make([]combinedUnassessedRow, 0)
	overlapList := make([]combinedOverlapRow, 0)

	tahsinCount := 0
	tahfizCount := 0
	tahsinOnlyCount := 0
	tahfizOnlyCount := 0
	gandaCount := 0
	assessedCount := 0
	sumCombined := 0.0
	sumTahsin := 0.0
	sumTahfiz := 0.0

	for _, row := range roster {
		rb := strings.TrimSpace(row.Rombel)
		if rb == "-" {
			rb = ""
		}
		clsKey := strconv.Itoa(row.KelasID) + ":" + rb
		clsAgg, exists := classAggMap[clsKey]
		if !exists {
			clsAgg = &combinedClassAgg{
				KelasID:      row.KelasID,
				Tingkat:      strings.TrimSpace(row.Tingkat),
				TingkatLevel: row.TingkatLevel,
				Rombel:       rb,
				Label:        row.ClassLabel(),
			}
			classAggMap[clsKey] = clsAgg
		}
		clsAgg.TotalSiswa++

		st := bySiswa[row.SiswaID]
		if st.tahsinAssessed {
			tahsinCount++
			sumTahsin += st.tahsinNilai
			clsAgg.TahsinCount++
		}
		if st.tahfizAssessed {
			tahfizCount++
			sumTahfiz += st.tahfizNilai
			clsAgg.TahfizCount++
		}

		switch {
		case st.tahsinAssessed && st.tahfizAssessed:
			gandaCount++
			assessedCount++
			avg := round2((st.tahsinNilai + st.tahfizNilai) / 2.0)
			sumCombined += avg
			clsAgg.SudahDinilai++
			clsAgg.GandaCount++
			clsAgg.sumNilai += avg

			pred := models.GetPredikatNilaiFloat(avg, kriteria)
			scores = append(scores, avg)
			storedPreds = append(storedPreds, pred)
			overlapList = append(overlapList, combinedOverlapRow{
				SiswaID:        row.SiswaID,
				Nama:           row.NamaLengkap,
				NIS:            row.NIS,
				KelasLabel:     row.ClassLabel(),
				TahsinJilid:    st.tahsinJilid,
				TahsinNilai:    st.tahsinNilai,
				TahsinPredikat: st.tahsinPred,
				TahfizNilai:    st.tahfizNilai,
				TahfizPredikat: st.tahfizPred,
				TahfizMateri:   st.tahfizMateri,
			})
		case st.tahsinAssessed:
			tahsinOnlyCount++
			assessedCount++
			sumCombined += st.tahsinNilai
			clsAgg.SudahDinilai++
			clsAgg.TahsinOnlyCount++
			clsAgg.sumNilai += st.tahsinNilai

			pred := st.tahsinPred
			if resolved := models.GetPredikatNilaiFloat(st.tahsinNilai, kriteria); resolved != "" && (pred == "" || pred == "-") {
				pred = resolved
			}
			scores = append(scores, st.tahsinNilai)
			storedPreds = append(storedPreds, pred)
		case st.tahfizAssessed:
			tahfizOnlyCount++
			assessedCount++
			sumCombined += st.tahfizNilai
			clsAgg.SudahDinilai++
			clsAgg.TahfizOnlyCount++
			clsAgg.sumNilai += st.tahfizNilai

			scores = append(scores, st.tahfizNilai)
			storedPreds = append(storedPreds, st.tahfizPred)
		default:
			draftLabel := "Belum ada nilai Tahsin maupun Tahfiz"
			switch {
			case st.tahsinDraft > 0 && st.tahfizDraft:
				draftLabel = "Draft Tahsin Jilid " + strconv.Itoa(st.tahsinDraft) + " & Tahfiz (belum ada skor)"
			case st.tahsinDraft > 0:
				draftLabel = "Draft Tahsin Jilid " + strconv.Itoa(st.tahsinDraft) + " (belum ada skor)"
			case st.tahfizDraft:
				draftLabel = "Draft Tahfiz (belum ada materi/skor)"
			}
			scores = append(scores, 0)
			storedPreds = append(storedPreds, "")
			unassessedList = append(unassessedList, combinedUnassessedRow{
				SiswaID:     row.SiswaID,
				Nama:        row.NamaLengkap,
				NIS:         row.NIS,
				KelasLabel:  row.ClassLabel(),
				StatusDraft: draftLabel,
			})
		}
	}

	classBars := make([]combinedClassAgg, 0, len(classAggMap))
	kelasSempurnaCount := 0
	for _, agg := range classAggMap {
		agg.BelumDinilai = maxInt(0, agg.TotalSiswa-agg.SudahDinilai)
		if agg.TotalSiswa > 0 {
			agg.PersenTuntas = round2((float64(agg.SudahDinilai) / float64(agg.TotalSiswa)) * 100.0)
			agg.IsSempurna = agg.BelumDinilai == 0
			if agg.IsSempurna {
				kelasSempurnaCount++
			}
		}
		if agg.SudahDinilai > 0 {
			agg.AvgNilai = round2(agg.sumNilai / float64(agg.SudahDinilai))
			agg.AvgPct = round2(math.Min(100, math.Max(0, agg.AvgNilai)))
		}
		classBars = append(classBars, *agg)
	}
	sort.Slice(classBars, func(i, j int) bool {
		if classBars[i].TingkatLevel != classBars[j].TingkatLevel {
			return classBars[i].TingkatLevel < classBars[j].TingkatLevel
		}
		if classBars[i].Tingkat != classBars[j].Tingkat {
			return classBars[i].Tingkat < classBars[j].Tingkat
		}
		return classBars[i].Rombel < classBars[j].Rombel
	})

	totalSiswa := len(roster)
	belumDinilai := maxInt(0, totalSiswa-assessedCount)
	persenTuntas := 0.0
	if totalSiswa > 0 {
		persenTuntas = round2((float64(assessedCount) / float64(totalSiswa)) * 100.0)
	}
	rataNilai := 0.0
	if assessedCount > 0 {
		rataNilai = round2(sumCombined / float64(assessedCount))
	}
	rataTahsin := 0.0
	if tahsinCount > 0 {
		rataTahsin = round2(sumTahsin / float64(tahsinCount))
	}
	rataTahfiz := 0.0
	if tahfizCount > 0 {
		rataTahfiz = round2(sumTahfiz / float64(tahfizCount))
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"kpi": map[string]interface{}{
			"total_siswa":          totalSiswa,
			"sudah_dinilai":        assessedCount,
			"belum_dinilai":        belumDinilai,
			"persen_tuntas":        persenTuntas,
			"is_sempurna":          totalSiswa > 0 && belumDinilai == 0,
			"tahsin_count":         tahsinCount,
			"tahfiz_count":         tahfizCount,
			"tahsin_only_count":    tahsinOnlyCount,
			"tahfiz_only_count":    tahfizOnlyCount,
			"ganda_count":          gandaCount,
			"rata_nilai":           rataNilai,
			"rata_tahsin":          rataTahsin,
			"rata_tahfiz":          rataTahfiz,
			"kelas_sempurna_count": kelasSempurnaCount,
			"total_kelas":          len(classBars),
		},
		"kriteria":            kriteria,
		"predikats":           buildPredikatDistribution(scores, storedPreds, kriteria),
		"class_bars":          classBars,
		"unassessed_students": unassessedList,
		"overlap_students":    overlapList,
	})
}
