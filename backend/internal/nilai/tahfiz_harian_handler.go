package nilai

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/utils"
)

type SetoranTahfizHarianReq struct {
	IDSiswa             int               `json:"id_siswa"`
	IDKelompok          *int              `json:"id_kelompok"`
	TahunAjaranID       int               `json:"tahun_ajaran_id"`
	SemesterID          int               `json:"semester_id"`
	Juz                 int               `json:"juz" validate:"gte=0,lte=30"`
	Surah               string            `json:"surah" validate:"required"`
	JenisSetoran        string            `json:"jenis_setoran" validate:"required"`
	Skors               []SkorPayloadItem `json:"skors"`
	SkorMap             map[string]*int   `json:"skor_map"`
	SkorHafalan         int               `json:"skor_hafalan" validate:"gte=0,lte=100"`
	SkorKelancaran      int               `json:"skor_kelancaran" validate:"gte=0,lte=100"`
	SkorMad             int               `json:"skor_mad" validate:"gte=0,lte=100"`
	SkorTajwid          int               `json:"skor_tajwid" validate:"gte=0,lte=100"`
	SkorMakharijulHuruf int               `json:"skor_makharijul_huruf" validate:"gte=0,lte=100"`
	TotalPoin           int               `json:"total_poin"`
	Predikat            string            `json:"predikat"`
	Catatan             string            `json:"catatan"`
}

func intPtrIfSet(val int, hasDynamic bool) *int {
	if hasDynamic {
		return nil
	}
	v := val
	return &v
}

func PostSetoranTahfizHarianHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	siswaID, err := strconv.Atoi(vars["siswa_id"])
	if err != nil {
		http.Error(w, "Invalid Siswa ID", http.StatusBadRequest)
		return
	}

	var req SetoranTahfizHarianReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid Request Body", http.StatusBadRequest)
		return
	}

	if err := utils.ValidateStruct(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	tanggal := time.Now().Format("2006-01-02")
	hasDynamic := len(req.Skors) > 0 || len(req.SkorMap) > 0

	var siswa models.Siswa
	var slots []SkorSnapshotSlot
	taID := database.ResolveTahunAjaranIDFromRequest(database.DB, req.TahunAjaranID)
	semID := database.ResolveSemesterIDFromRequest(database.DB, taID, req.SemesterID)
	if err := database.DB.Select("id, sekolah_id").First(&siswa, siswaID).Error; err == nil && siswa.SekolahID > 0 {
		fallbackV1 := shouldUseV1FallbackDefaults(database.DB, siswa.SekolahID, legacySkorFields{}, req.SkorHafalan > 0 || req.SkorMad > 0)
		if indikators, err := loadActiveIndikatorsForSekolahPeriod(database.DB, siswa.SekolahID, taID, semID, fallbackV1); err == nil && len(indikators) > 0 {
			legacy := legacySkorFields{
				Hafalan:         intPtrIfSet(req.SkorHafalan, hasDynamic),
				Kelancaran:      intPtrIfSet(req.SkorKelancaran, hasDynamic),
				Mad:             intPtrIfSet(req.SkorMad, hasDynamic),
				Tajwid:          intPtrIfSet(req.SkorTajwid, hasDynamic),
				MakharijulHuruf: intPtrIfSet(req.SkorMakharijulHuruf, hasDynamic),
			}
			resolvedSlots, slotErr := resolveDetailSkorSlots(indikators, req.Skors, req.SkorMap, legacy)
			if slotErr != nil {
				http.Error(w, slotErr.Error(), http.StatusBadRequest)
				return
			}
			slots = resolvedSlots
		}
	}

	totalPoin := req.TotalPoin
	totalMaks := 0
	var nilaiPersen float64
	predikat := strings.TrimSpace(req.Predikat)
	hafalan, kelancaran, mad, tajwid, makhraj := req.SkorHafalan, req.SkorKelancaran, req.SkorMad, req.SkorTajwid, req.SkorMakharijulHuruf

	if len(slots) > 0 {
		eval := evaluateDetailSlots(slots)
		totalPoin = eval.TotalPoin
		totalMaks = eval.TotalMaksPoin
		nilaiPersen = eval.NilaiPersen
		if eval.Legacy.Hafalan != nil {
			hafalan = *eval.Legacy.Hafalan
		}
		if eval.Legacy.Kelancaran != nil {
			kelancaran = *eval.Legacy.Kelancaran
		}
		if eval.Legacy.Mad != nil {
			mad = *eval.Legacy.Mad
		}
		if eval.Legacy.Tajwid != nil {
			tajwid = *eval.Legacy.Tajwid
		}
		if eval.Legacy.MakharijulHuruf != nil {
			makhraj = *eval.Legacy.MakharijulHuruf
		}
		if predikat == "" && siswa.SekolahID > 0 {
			predikat = models.GetPredikatNilaiFloat(nilaiPersen, GetKriteriaPenilaian(siswa.SekolahID, JenisPenilaianSemester, taID, semID))
		}
	}

	setoran := models.SetoranTahfizHarian{
		SiswaID:             siswaID,
		KelompokID:          req.IDKelompok,
		Tanggal:             tanggal,
		JenisSetoran:        req.JenisSetoran,
		Juz:                 req.Juz,
		Surah:               req.Surah,
		SkorHafalan:         hafalan,
		SkorKelancaran:      kelancaran,
		SkorMad:             mad,
		SkorTajwid:          tajwid,
		SkorMakharijulHuruf: makhraj,
		TotalPoin:           totalPoin,
		TotalMaksPoin:       totalMaks,
		NilaiPersen:         nilaiPersen,
		Predikat:            predikat,
		Catatan:             req.Catatan,
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&setoran).Error; err != nil {
			return err
		}
		for _, sl := range slots {
			val := 0
			if sl.Skor != nil {
				val = *sl.Skor
			}
			row := models.SetoranTahfizHarianSkor{
				SetoranTahfizHarianID: setoran.ID,
				IndikatorID:           sl.IndikatorID,
				KodeIndikator:         sl.KodeIndikator,
				NamaIndikator:         sl.NamaIndikator,
				SkorMin:               sl.SkorMin,
				SkorMaks:              sl.SkorMaks,
				BobotPersen:           sl.BobotPersen,
				Urutan:                sl.Urutan,
				Skor:                  val,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			setoran.Skors = append(setoran.Skors, row)
		}
		return nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Berhasil menyimpan setoran harian",
		"data":    setoran,
	})
}

func GetRiwayatTahfizHarianHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	siswaID, err := strconv.Atoi(vars["siswa_id"])
	if err != nil {
		http.Error(w, "Invalid Siswa ID", http.StatusBadRequest)
		return
	}

	var riwayat []models.SetoranTahfizHarian
	if err := database.DB.Preload("Skors", func(db *gorm.DB) *gorm.DB {
		return db.Order("urutan ASC, id ASC")
	}).Where("siswa_id = ?", siswaID).Order("tanggal desc, id desc").Limit(2000).Find(&riwayat).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"data": riwayat,
	})
}
