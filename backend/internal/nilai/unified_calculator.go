package nilai

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

// SkorPayloadItem merepresentasikan input nilai satu indikator dari frontend dinamis.
type SkorPayloadItem struct {
	IndikatorID   *int   `json:"indikator_id"`
	KodeIndikator string `json:"kode_indikator"`
	Skor          *int   `json:"skor"`
}

// SkorSnapshotSlot adalah slot nilai per indikator yang terikat pada snapshot detail ujian.
type SkorSnapshotSlot struct {
	IndikatorID   *int
	KodeIndikator string
	NamaIndikator string
	SkorMin       int
	SkorMaks      int
	BobotPersen   float64
	Urutan        int
	Skor          *int
}

type legacySkorFields struct {
	Hafalan         *int
	Kelancaran      *int
	Mad             *int
	Tajwid          *int
	MakharijulHuruf *int
}

type detailEvalResult struct {
	TotalPoin     int
	TotalMaksPoin int
	NilaiPersen   float64
	StatusSetor   string
	Legacy        legacySkorFields
}

type detailHeaderInput struct {
	TotalPoin     int
	TotalMaksPoin int
	NilaiPersen   float64
	ExactPct      float64
	StatusSetor   string
}

// ResolveSchoolAlquranConfig mengambil status sambung ayat dan skala nilai Tahsin aktif sekolah.
// Variadic periodIDs opsional menerima (taID) atau (taID, semID).
func ResolveSchoolAlquranConfig(db *gorm.DB, sekolahID int, periodIDs ...int) (aktifSambungAyat bool, tahsinMin int, tahsinMaks int) {
	taID := 0
	if len(periodIDs) > 0 {
		taID = periodIDs[0]
	}
	semID := 0
	if len(periodIDs) > 1 {
		semID = periodIDs[1]
	} else if taID > 0 && db != nil {
		semID = database.ResolveDefaultSemesterID(db, taID)
	}
	return resolveSchoolAlquranConfigForPeriod(db, sekolahID, taID, semID)
}

func resolveSchoolAlquranConfig(db *gorm.DB, sekolahID, taID int) (aktifSambungAyat bool, tahsinMin int, tahsinMaks int) {
	return resolveSchoolAlquranConfigForPeriod(db, sekolahID, taID, database.ResolveDefaultSemesterID(db, taID))
}

func resolveSchoolAlquranConfigForPeriod(db *gorm.DB, sekolahID, taID, semID int) (aktifSambungAyat bool, tahsinMin int, tahsinMaks int) {
	tahsinMin = 1
	tahsinMaks = 100
	if db == nil || sekolahID <= 0 {
		return false, tahsinMin, tahsinMaks
	}
	var konfig models.KonfigurasiNilaiTahfiz
	q := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ?", sekolahID, taID, JenisPenilaianKelulusan)
	if semID > 0 {
		if err := q.Where("semester_id = ?", semID).First(&konfig).Error; err == nil {
			aktifSambungAyat = konfig.AktifSambungAyat
			if konfig.TahsinSkorMin > 0 {
				tahsinMin = konfig.TahsinSkorMin
			}
			if konfig.TahsinSkorMaks > tahsinMin {
				tahsinMaks = konfig.TahsinSkorMaks
			}
			return aktifSambungAyat, tahsinMin, tahsinMaks
		}
	}
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND jenis_penilaian = ?", sekolahID, taID, JenisPenilaianKelulusan).
		Order("semester_id DESC, id DESC").First(&konfig).Error; err == nil {
		aktifSambungAyat = konfig.AktifSambungAyat
		if konfig.TahsinSkorMin > 0 {
			tahsinMin = konfig.TahsinSkorMin
		}
		if konfig.TahsinSkorMaks > tahsinMin {
			tahsinMaks = konfig.TahsinSkorMaks
		}
	}
	return aktifSambungAyat, tahsinMin, tahsinMaks
}

func shouldUseV1FallbackDefaults(db *gorm.DB, sekolahID int, legacy legacySkorFields, forceV1Hint bool) bool {
	if forceV1Hint || legacy.Hafalan != nil || legacy.Mad != nil {
		return true
	}
	// Jika ada nilai > 5 berarti jelas skala V2 (0-100)
	for _, ptr := range []*int{legacy.Kelancaran, legacy.Tajwid, legacy.MakharijulHuruf} {
		if ptr != nil && *ptr > 5 {
			return false
		}
	}
	if db != nil && sekolahID > 0 {
		var school models.Sekolah
		if err := db.Select("fitur").First(&school, sekolahID).Error; err == nil && school.Fitur != "" {
			if strings.Contains(school.Fitur, `"input_tahfiz_v2"`) || strings.Contains(school.Fitur, `"input_tasmi_v2"`) {
				return false
			}
			if strings.Contains(school.Fitur, `"input_tahfiz"`) || strings.Contains(school.Fitur, `"input_tasmi"`) {
				return true
			}
		}
	}
	return false
}

// loadActiveIndikatorsForSekolahPeriod memuat indikator aktif sekolah pada periode (taID, semID),
// atau membuat bawaan hanya bila sekolah belum punya konfigurasi di periode manapun.
func loadActiveIndikatorsForSekolahPeriod(db *gorm.DB, sekolahID, taID, semID int, fallbackV1 bool) ([]models.IndikatorTahfiz, error) {
	if db == nil || sekolahID <= 0 {
		return nil, errors.New("sekolah tidak valid")
	}
	var active []models.IndikatorTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolahID, taID, semID, true).
		Order("urutan ASC, id ASC").
		Find(&active).Error; err != nil {
		return nil, err
	}
	if len(active) > 0 {
		return active, nil
	}
	if semID > 0 {
		if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = 0 AND aktif = ?", sekolahID, taID, true).
			Order("urutan ASC, id ASC").
			Find(&active).Error; err != nil {
			return nil, err
		}
		if len(active) > 0 {
			return active, nil
		}
	}

	var anyCount int64
	db.Model(&models.IndikatorTahfiz{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND (semester_id = ? OR semester_id = 0)", sekolahID, taID, semID).
		Count(&anyCount)
	if anyCount == 0 && !database.SchoolHasAlquranConfigInOtherPeriods(db, sekolahID, taID, semID) {
		seeded, err := database.EnsureDefaultIndikatorTahfizForPeriod(db, sekolahID, taID, semID, fallbackV1)
		if err != nil {
			return nil, err
		}
		for _, item := range seeded {
			if item.Aktif {
				active = append(active, item)
			}
		}
	}
	return active, nil
}

// loadActiveIndikatorsForSekolah memuat indikator aktif sekolah pada tahun ajaran tertentu (semester default).
func loadActiveIndikatorsForSekolah(db *gorm.DB, sekolahID, taID int, fallbackV1 bool) ([]models.IndikatorTahfiz, error) {
	return loadActiveIndikatorsForSekolahPeriod(db, sekolahID, taID, database.ResolveDefaultSemesterID(db, taID), fallbackV1)
}

func resolveDetailSkorSlots(
	indikators []models.IndikatorTahfiz,
	skors []SkorPayloadItem,
	skorMap map[string]*int,
	legacy legacySkorFields,
) ([]SkorSnapshotSlot, error) {
	if len(indikators) == 0 {
		return nil, errors.New("belum ada indikator penilaian aktif pada sekolah ini")
	}

	hasDynamicInput := len(skors) > 0 || len(skorMap) > 0
	byID := make(map[int]*int, len(skors))
	byKode := make(map[string]*int, len(skors)+len(skorMap))

	if len(skorMap) > 0 {
		for k, v := range skorMap {
			byKode[strings.TrimSpace(strings.ToLower(k))] = v
		}
	}
	for _, s := range skors {
		if s.IndikatorID != nil && *s.IndikatorID > 0 {
			byID[*s.IndikatorID] = s.Skor
		}
		if kode := strings.TrimSpace(strings.ToLower(s.KodeIndikator)); kode != "" {
			byKode[kode] = s.Skor
		}
	}

	legacyByKode := map[string]*int{
		"hafalan":          legacy.Hafalan,
		"kelancaran":       legacy.Kelancaran,
		"mad":              legacy.Mad,
		"tajwid":           legacy.Tajwid,
		"makharijul_huruf": legacy.MakharijulHuruf,
	}

	slots := make([]SkorSnapshotSlot, 0, len(indikators))
	for _, ind := range indikators {
		var val *int
		kodeNorm := strings.TrimSpace(strings.ToLower(ind.Kode))
		if hasDynamicInput {
			if ptr, ok := byID[ind.ID]; ok {
				val = ptr
			} else if ptr, ok := byKode[kodeNorm]; ok {
				val = ptr
			}
		} else if ptr, ok := legacyByKode[kodeNorm]; ok {
			val = ptr
		}

		if val != nil {
			if *val < ind.SkorMin || *val > ind.SkorMaks {
				return nil, fmt.Errorf("skor %s harus berada pada rentang %d sampai %d", ind.Nama, ind.SkorMin, ind.SkorMaks)
			}
		}

		indIDCopy := ind.ID
		slots = append(slots, SkorSnapshotSlot{
			IndikatorID:   &indIDCopy,
			KodeIndikator: ind.Kode,
			NamaIndikator: ind.Nama,
			SkorMin:       ind.SkorMin,
			SkorMaks:      ind.SkorMaks,
			BobotPersen:   ind.BobotPersen,
			Urutan:        ind.Urutan,
			Skor:          val,
		})
	}
	return slots, nil
}

func evaluateDetailSlots(slots []SkorSnapshotSlot) detailEvalResult {
	res := detailEvalResult{}
	filled := 0
	items := make([]models.WeightedScoreItem, 0, len(slots))
	for _, sl := range slots {
		items = append(items, models.WeightedScoreItem{
			Skor:        sl.Skor,
			SkorMaks:    sl.SkorMaks,
			BobotPersen: sl.BobotPersen,
		})
		if sl.Skor != nil {
			filled++
		}
		switch strings.ToLower(strings.TrimSpace(sl.KodeIndikator)) {
		case "hafalan":
			res.Legacy.Hafalan = sl.Skor
		case "kelancaran":
			res.Legacy.Kelancaran = sl.Skor
		case "mad":
			res.Legacy.Mad = sl.Skor
		case "tajwid":
			res.Legacy.Tajwid = sl.Skor
		case "makharijul_huruf":
			res.Legacy.MakharijulHuruf = sl.Skor
		}
	}

	eval := models.EvaluateWeightedItems(items, 0)
	res.TotalPoin = eval.TotalPoin
	res.TotalMaksPoin = eval.TotalMaksPoin

	if filled == 0 {
		res.StatusSetor = "kosong"
	} else if len(slots) > 0 && filled == len(slots) {
		res.StatusSetor = "selesai"
		res.NilaiPersen = eval.NilaiPersen
	} else {
		res.StatusSetor = "draft"
	}
	return res
}

// calculateUnifiedHeaderFromDetails menghitung TotalPoin, TotalMaksPoin, NilaiAkhir (skala 0-100), dan Predikat
// dengan menggabungkan tiap surah selesai sesuai bobot & skala snapshot-nya masing-masing.
func calculateUnifiedHeaderFromDetails(
	details []detailHeaderInput,
	pembagiOverride int,
	useDetailsLenAsDefaultPembagi bool,
	totalDetailsCount int,
	kriteria []models.KriteriaPenilaianItem,
) (jumlahMateri int, totalPoin int, totalMaksPoin int, nilaiAkhir float64, predikat string) {
	sumNormalized100 := 0.0

	for _, d := range details {
		if d.StatusSetor != "selesai" {
			continue
		}
		rowMaks := d.TotalMaksPoin
		if rowMaks <= 0 {
			// Fallback defensif apabila snapshot max poin kosong (seharusnya sudah terisi oleh migrasi)
			rowMaks = 25
		}
		totalPoin += d.TotalPoin
		totalMaksPoin += rowMaks
		jumlahMateri++

		if d.ExactPct > 0 {
			sumNormalized100 += d.ExactPct
		} else if d.NilaiPersen > 0 {
			sumNormalized100 += d.NilaiPersen
		} else if rowMaks > 0 && d.TotalPoin > 0 {
			sumNormalized100 += (float64(d.TotalPoin) * 100.0) / float64(rowMaks)
		}
	}

	if jumlahMateri == 0 {
		return 0, 0, 0, 0, ""
	}

	pembagi := jumlahMateri
	if useDetailsLenAsDefaultPembagi && totalDetailsCount > 0 {
		pembagi = totalDetailsCount
	}
	if pembagiOverride > 0 {
		pembagi = pembagiOverride
	}
	if pembagi <= 0 {
		pembagi = 1
	}

	raw := sumNormalized100 / float64(pembagi)
	nilaiAkhir = math.Round(raw*100) / 100
	predikat = models.GetPredikatNilaiFloat(nilaiAkhir, kriteria)
	return jumlahMateri, totalPoin, totalMaksPoin, nilaiAkhir, predikat
}

func detailTahfizToHeaderInput(d models.NilaiTahfizDetail) detailHeaderInput {
	maks := d.TotalMaksPoin
	if maks <= 0 && len(d.Skors) > 0 {
		for _, sk := range d.Skors {
			maks += sk.SkorMaks
		}
	}
	if maks <= 0 {
		// Fallback untuk data lama tanpa child skors
		if d.SkorHafalan != nil || d.SkorMad != nil {
			maks = 25
		} else {
			maks = 300
		}
	}
	status := d.StatusSetor
	if status == "" {
		if len(d.Skors) > 0 {
			allFilled := true
			for _, sk := range d.Skors {
				if sk.Skor == nil {
					allFilled = false
					break
				}
			}
			if allFilled {
				status = "selesai"
			} else {
				status = "draft"
			}
		} else if isTahfizDetailComplete(d) {
			status = "selesai"
		}
	}
	exactPct := 0.0
	if len(d.Skors) > 0 {
		items := make([]models.WeightedScoreItem, 0, len(d.Skors))
		for _, sk := range d.Skors {
			items = append(items, models.WeightedScoreItem{
				Skor:        sk.Skor,
				SkorMaks:    sk.SkorMaks,
				BobotPersen: sk.BobotPersen,
			})
		}
		ev := models.EvaluateWeightedItems(items, 0)
		exactPct = ev.ExactPct
	} else if d.NilaiPersen > 0 {
		exactPct = d.NilaiPersen
	} else if maks > 0 {
		exactPct = float64(d.TotalPoin) * 100.0 / float64(maks)
	}
	return detailHeaderInput{
		TotalPoin:     d.TotalPoin,
		TotalMaksPoin: maks,
		NilaiPersen:   d.NilaiPersen,
		ExactPct:      exactPct,
		StatusSetor:   status,
	}
}

func detailTasmiToHeaderInput(d models.NilaiTasmiDetail) detailHeaderInput {
	maks := d.TotalMaksPoin
	if maks <= 0 && len(d.Skors) > 0 {
		for _, sk := range d.Skors {
			maks += sk.SkorMaks
		}
	}
	if maks <= 0 {
		if d.SkorHafalan != nil || d.SkorMad != nil {
			maks = 25
		} else {
			maks = 300
		}
	}
	status := d.StatusSetor
	if status == "" {
		if len(d.Skors) > 0 {
			allFilled := true
			for _, sk := range d.Skors {
				if sk.Skor == nil {
					allFilled = false
					break
				}
			}
			if allFilled {
				status = "selesai"
			} else {
				status = "draft"
			}
		} else if isTasmiDetailComplete(d) {
			status = "selesai"
		}
	}
	exactPct := 0.0
	if len(d.Skors) > 0 {
		items := make([]models.WeightedScoreItem, 0, len(d.Skors))
		for _, sk := range d.Skors {
			items = append(items, models.WeightedScoreItem{
				Skor:        sk.Skor,
				SkorMaks:    sk.SkorMaks,
				BobotPersen: sk.BobotPersen,
			})
		}
		ev := models.EvaluateWeightedItems(items, 0)
		exactPct = ev.ExactPct
	} else if d.NilaiPersen > 0 {
		exactPct = d.NilaiPersen
	} else if maks > 0 {
		exactPct = float64(d.TotalPoin) * 100.0 / float64(maks)
	}
	return detailHeaderInput{
		TotalPoin:     d.TotalPoin,
		TotalMaksPoin: maks,
		NilaiPersen:   d.NilaiPersen,
		ExactPct:      exactPct,
		StatusSetor:   status,
	}
}
