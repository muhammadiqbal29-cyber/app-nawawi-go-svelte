package database

import (
	"errors"
	"log/slog"
	"strings"

	"gorm.io/gorm"
	"siakad-nawawi-be/internal/models"
)

type DefaultTahsinIndikatorData struct {
	Kode      string
	Indikator string
}

type DefaultTahsinJilidData struct {
	Jilid             int
	NamaJilid         string
	Fokus             string
	KriteriaKelulusan string
	IndikatorList     []DefaultTahsinIndikatorData
}

// GetDefaultTahsinTemplatesData mengembalikan template bawaan Jilid & Indikator Tahsin (Iqro 1-6).
func GetDefaultTahsinTemplatesData() []DefaultTahsinJilidData {
	return []DefaultTahsinJilidData{
		{
			Jilid:             1,
			NamaJilid:         "Jilid 1",
			Fokus:             "Pengenalan huruf hijaiyah tunggal berharakat fathah",
			KriteriaKelulusan: "Siswa mampu mengenal dan membunyikan seluruh huruf hijaiyah tunggal berharakat fathah dengan makhraj yang benar, mandiri, dan lancar.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J1.1", Indikator: "Mengenal dan melafalkan huruf hijaiyah tunggal berharakat fathah (Alif sampai Dzal)."},
				{Kode: "J1.2", Indikator: "Mengenal dan melafalkan huruf hijaiyah tunggal berharakat fathah (Ra sampai Qaf)."},
				{Kode: "J1.3", Indikator: "Mengenal dan melafalkan huruf hijaiyah tunggal berharakat fathah (Kaf sampai Ya)."},
				{Kode: "J1.4", Indikator: "Membedakan huruf-huruf yang bentuk dan makhrajnya serupa (misal: Ta-Tsa, Ha-Kha, Sa-Sya)."},
				{Kode: "J1.5", Indikator: "Membaca huruf berharakat fathah dengan tempo pendek (1 harakat, tidak memanjangkan)."},
			},
		},
		{
			Jilid:             2,
			NamaJilid:         "Jilid 2",
			Fokus:             "Pengenalan huruf bersambung dan mad asli (panjang-pendek)",
			KriteriaKelulusan: "Siswa mampu membaca huruf bersambung di semua posisi kata dan membedakan bacaan pendek (1 harakat) serta panjang (2 harakat) secara konsisten.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J2.1", Indikator: "Mengenal dan membaca bentuk huruf bersambung di awal, tengah, dan akhir kata."},
				{Kode: "J2.2", Indikator: "Menerapkan bacaan mad thabi'i / mad asli (panjang 2 harakat) dengan konsisten."},
				{Kode: "J2.3", Indikator: "Membedakan secara tepat bacaan pendek (1 harakat) dan panjang (2 harakat)."},
				{Kode: "J2.4", Indikator: "Menjaga kestabilan ketukan panjang mad asli tanpa terputus-putus."},
			},
		},
		{
			Jilid:             3,
			NamaJilid:         "Jilid 3",
			Fokus:             "Pengenalan harakat kasrah, dhammah, dan sukun pemula",
			KriteriaKelulusan: "Siswa lancar membaca kata dengan variasi harakat fathah, kasrah, dhammah, serta mad lin.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J3.1", Indikator: "Membaca huruf berharakat kasrah dan dhammah dengan pengucapan vokal yang jelas (i dan u murni)."},
				{Kode: "J3.2", Indikator: "Menerapkan bacaan mad thabi'i pada harakat kasrah (ya sukun) dan dhammah (waw sukun)."},
				{Kode: "J3.3", Indikator: "Membaca bentuk kasrah berdiri dan dhommah terbalik secara tepat."},
				{Kode: "J3.4", Indikator: "Membaca rangkaian kata sederhana secara lancar tanpa mengeja."},
			},
		},
		{
			Jilid:             4,
			NamaJilid:         "Jilid 4",
			Fokus:             "Pengenalan tanwin, sukun, dan qalqalah",
			KriteriaKelulusan: "Siswa mampu membaca tanwin dengan jelas, membaca sukun tanpa memantulkannya pada huruf non-qalqalah, dan memantulkan huruf qalqalah dengan tepat.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J4.1", Indikator: "Membaca fathatain, kasratain, dan dhammatain (tanwin) secara jelas dan konsisten."},
				{Kode: "J4.2", Indikator: "Membaca huruf berharakat sukun (mati) dengan makhraj yang benar."},
				{Kode: "J4.3", Indikator: "Menerapkan bacaan qalqalah sughra pada huruf qaf, tha, ba, jim, dan dal (ب ج د ط ق)."},
				{Kode: "J4.4", Indikator: "Menjaga bunyi sukun, dan tidak memberikan pantulan berlebihan pada huruf non-qalqalah."},
				{Kode: "J4.5", Indikator: "Membaca huruf lin (wau sukun dan ya sukun setelah fathah) dengan lembut."},
			},
		},
		{
			Jilid:             5,
			NamaJilid:         "Jilid 5",
			Fokus:             "Penerapan bacaan tajwid",
			KriteriaKelulusan: "Siswa mampu menerapkan pola bacaan tajwid yang dipelajari tanpa harus selalu diingatkan guru mengenai cara membacanya.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J5.1", Indikator: "Membaca alif lam qamariyah dengan benar."},
				{Kode: "J5.2", Indikator: "Membaca alif lam syamsiyah dengan benar."},
				{Kode: "J5.3", Indikator: "Membaca alif lam jalalah dengan benar."},
				{Kode: "J5.4", Indikator: "Menerapkan bacaan idgham bighunnah."},
				{Kode: "J5.5", Indikator: "Menerapkan bacaan idgham bilaghunnah."},
				{Kode: "J5.6", Indikator: "Membaca mad far'i sesuai contoh yang dipelajari."},
				{Kode: "J5.7", Indikator: "Menerapkan tanda waqaf ketika berhenti."},
				{Kode: "J5.8", Indikator: "Menjaga ketepatan bacaan ketika menyambungkan beberapa kata."},
			},
		},
		{
			Jilid:             6,
			NamaJilid:         "Jilid 6",
			Fokus:             "Penyempurnaan bacaan tajwid",
			KriteriaKelulusan: "Siswa mampu menerapkan hukum nun sukun/tanwin, waqaf musykilat, fawatihus suwar, dan menjaga ketepatan hukum tajwid dalam satu rangkaian bacaan.",
			IndikatorList: []DefaultTahsinIndikatorData{
				{Kode: "J6.1", Indikator: "Membaca nun sukun dan tanwin dengan hukum izhar halqi."},
				{Kode: "J6.2", Indikator: "Membaca nun sukun dan tanwin dengan idgham bighunnah."},
				{Kode: "J6.3", Indikator: "Membaca nun sukun dan tanwin dengan idgham bilaghunnah."},
				{Kode: "J6.4", Indikator: "Membaca nun sukun dan tanwin dengan iqlab."},
				{Kode: "J6.5", Indikator: "Membaca nun sukun dan tanwin dengan ikhfa haqiqi."},
				{Kode: "J6.6", Indikator: "Menerapkan tanda waqaf dengan benar."},
				{Kode: "J6.7", Indikator: "Membaca waqaf pada kata-kata musykilat (bacaan yang sulit)."},
				{Kode: "J6.8", Indikator: "Membaca huruf-huruf fawatihus suwar sesuai contoh."},
				{Kode: "J6.9", Indikator: "Membaca rangkaian bacaan dengan ketepatan makhraj."},
				{Kode: "J6.10", Indikator: "Menjaga ketepatan harakat, panjang-pendek, dan hukum tajwid dalam satu rangkaian bacaan."},
			},
		},
	}
}

// SourceYearAlquranSummary merangkum konfigurasi yang tersedia di suatu periode (Tahun Ajaran & Semester) untuk opsi penyalinan.
type SourceYearAlquranSummary struct {
	TahunAjaranID       int    `json:"tahun_ajaran_id"`
	SemesterID          int    `json:"semester_id"`
	NamaTahun           string `json:"nama_tahun"`
	TipeSemester        string `json:"tipe_semester"`
	Status              string `json:"status"`
	IndikatorCount      int64  `json:"indikator_count"`
	MateriCount         int64  `json:"materi_count"`
	TahsinIndikatorCnt  int64  `json:"tahsin_indikator_count"`
	AktifSambungAyat    bool   `json:"aktif_sambung_ayat"`
	TahsinSkorMin       int    `json:"tahsin_skor_min"`
	TahsinSkorMaks      int    `json:"tahsin_skor_maks"`
}

// PrepareAlquranTahunAjaranIndexes menjatuhkan unique index lama sebelum AutoMigrate menambahkan kolom tahun_ajaran_id / semester_id.
func PrepareAlquranTahunAjaranIndexes(db *gorm.DB) {
	if db == nil {
		return
	}
	type idxDrop struct {
		model     interface{}
		table     string
		indexName string
	}
	targets := []idxDrop{
		{&models.KonfigurasiNilaiTahfiz{}, "konfigurasi_nilai_tahfizs", "idx_konfig_nilai_tahfiz"},
		{&models.IndikatorTahfiz{}, "indikator_tahfizs", "idx_indikator_tahfiz_kode"},
		{&models.MateriTahfiz{}, "materi_tahfizs", "idx_materi_tahfiz_scope"},
		{&models.JilidTahsin{}, "jilid_tahsins", "idx_jilid_tahsin_sekolah"},
		{&models.IndikatorTahsin{}, "indikator_tahsins", "idx_indikator_tahsin_kode"},
	}
	for _, tgt := range targets {
		if db.Migrator().HasTable(tgt.table) &&
			(!db.Migrator().HasColumn(tgt.model, "tahun_ajaran_id") || !db.Migrator().HasColumn(tgt.model, "semester_id")) {
			if db.Migrator().HasIndex(tgt.model, tgt.indexName) {
				if err := db.Migrator().DropIndex(tgt.model, tgt.indexName); err != nil {
					slog.Warn("Gagal menjatuhkan index lama sebelum ekspansi periode Al-Qur'an", "table", tgt.table, "index", tgt.indexName, "error", err)
				}
			}
		}
	}
}

// ResolveDefaultTahunAjaranID mengambil ID Tahun Ajaran aktif (atau terbaru bila belum ada yang berstatus Active).
func ResolveDefaultTahunAjaranID(db *gorm.DB) int {
	if db == nil {
		return 0
	}
	var ta models.TahunAjaran
	if err := db.Where("status = ?", "Active").Order("id DESC").First(&ta).Error; err == nil && ta.ID > 0 {
		return ta.ID
	}
	if err := db.Order("tahun_awal DESC, id DESC").First(&ta).Error; err == nil && ta.ID > 0 {
		return ta.ID
	}
	return 0
}

// ResolveTahunAjaranIDFromRequest memilih tahun_ajaran_id eksplisit bila dikirim (>0), atau fallback ke TA aktif.
func ResolveTahunAjaranIDFromRequest(db *gorm.DB, explicitID int) int {
	if explicitID > 0 {
		return explicitID
	}
	return ResolveDefaultTahunAjaranID(db)
}

// ResolveDefaultSemesterID mengambil ID Semester aktif (atau Ganjil/pertama) untuk tahun ajaran tertentu.
func ResolveDefaultSemesterID(db *gorm.DB, taID int) int {
	if db == nil {
		return 0
	}
	if taID <= 0 {
		taID = ResolveDefaultTahunAjaranID(db)
	}
	if taID <= 0 {
		return 0
	}
	var sem models.Semester
	if err := db.Where("tahun_ajaran_id = ? AND status_aktif = ?", taID, true).Order("id ASC").First(&sem).Error; err == nil && sem.ID > 0 {
		return sem.ID
	}
	if err := db.Where("tahun_ajaran_id = ?", taID).
		Order("CASE WHEN LOWER(tipe_semester) = 'ganjil' THEN 0 ELSE 1 END, id ASC").
		First(&sem).Error; err == nil && sem.ID > 0 {
		return sem.ID
	}
	return 0
}

// ResolveSemesterIDFromRequest memilih semester_id eksplisit bila valid untuk taID, atau fallback ke semester default TA tersebut.
func ResolveSemesterIDFromRequest(db *gorm.DB, taID, explicitSemID int) int {
	if explicitSemID > 0 {
		if db != nil && taID > 0 {
			var sem models.Semester
			if err := db.First(&sem, explicitSemID).Error; err == nil && sem.TahunAjaranID > 0 && sem.TahunAjaranID != taID {
				return ResolveDefaultSemesterID(db, taID)
			}
		}
		return explicitSemID
	}
	return ResolveDefaultSemesterID(db, taID)
}

// SchoolHasAnyAlquranConfig memeriksa apakah sekolah sudah memiliki konfigurasi Al-Qur'an di minimal satu tahun ajaran.
func SchoolHasAnyAlquranConfig(db *gorm.DB, sekolahID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	for _, mdl := range []interface{}{
		&models.IndikatorTahfiz{},
		&models.KonfigurasiNilaiTahfiz{},
		&models.IndikatorTahsin{},
		&models.JilidTahsin{},
	} {
		var cnt int64
		if db.Model(mdl).Where("sekolah_id = ?", sekolahID).Count(&cnt); cnt > 0 {
			return true
		}
	}
	return false
}

// SchoolHasAlquranConfigInOtherPeriods memeriksa apakah sekolah sudah memiliki konfigurasi Al-Qur'an di periode lain selain (excludeTaID, excludeSemID).
func SchoolHasAlquranConfigInOtherPeriods(db *gorm.DB, sekolahID, excludeTaID, excludeSemID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	for _, mdl := range []interface{}{
		&models.IndikatorTahfiz{},
		&models.KonfigurasiNilaiTahfiz{},
		&models.IndikatorTahsin{},
		&models.JilidTahsin{},
	} {
		var cnt int64
		if db.Model(mdl).
			Where("sekolah_id = ? AND NOT (tahun_ajaran_id = ? AND (semester_id = ? OR semester_id = 0))", sekolahID, excludeTaID, excludeSemID).
			Count(&cnt); cnt > 0 {
			return true
		}
	}
	return false
}

// SchoolHasAlquranConfigInOtherYears memeriksa apakah sekolah sudah memiliki konfigurasi di tahun ajaran lain selain excludeTaID.
func SchoolHasAlquranConfigInOtherYears(db *gorm.DB, sekolahID, excludeTaID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	for _, mdl := range []interface{}{
		&models.IndikatorTahfiz{},
		&models.KonfigurasiNilaiTahfiz{},
		&models.IndikatorTahsin{},
		&models.JilidTahsin{},
	} {
		var cnt int64
		if db.Model(mdl).Where("sekolah_id = ? AND tahun_ajaran_id != ?", sekolahID, excludeTaID).Count(&cnt); cnt > 0 {
			return true
		}
	}
	return false
}

// SchoolHasMateriInOtherPeriods memeriksa apakah sekolah sudah memiliki MateriTahfiz di periode lain selain (excludeTaID, excludeSemID).
func SchoolHasMateriInOtherPeriods(db *gorm.DB, sekolahID, excludeTaID, excludeSemID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	var cnt int64
	db.Model(&models.MateriTahfiz{}).
		Where("sekolah_id = ? AND NOT (tahun_ajaran_id = ? AND (semester_id = ? OR semester_id = 0))", sekolahID, excludeTaID, excludeSemID).
		Count(&cnt)
	return cnt > 0
}

// SchoolHasMateriInOtherYears memeriksa apakah sekolah sudah memiliki MateriTahfiz di tahun ajaran lain selain excludeTaID.
func SchoolHasMateriInOtherYears(db *gorm.DB, sekolahID, excludeTaID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	var cnt int64
	db.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id != ?", sekolahID, excludeTaID).Count(&cnt)
	return cnt > 0
}

// SchoolHasAnyMateriTahfiz memeriksa apakah sekolah pernah memiliki data MateriTahfiz di tahun ajaran manapun.
func SchoolHasAnyMateriTahfiz(db *gorm.DB, sekolahID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	var cnt int64
	db.Model(&models.MateriTahfiz{}).Where("sekolah_id = ?", sekolahID).Count(&cnt)
	return cnt > 0
}

// SchoolHasConfiguredAlquranPeriod memeriksa apakah periode (tahun_ajaran_id, semester_id) sudah memiliki konfigurasi untuk sekolah tsb.
func SchoolHasConfiguredAlquranPeriod(db *gorm.DB, sekolahID, taID, semID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	var indCnt int64
	db.Model(&models.IndikatorTahfiz{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Count(&indCnt)
	return indCnt > 0
}

// SchoolHasConfiguredAlquranYear memeriksa apakah tahun ajaran tertentu sudah memiliki konfigurasi untuk sekolah tsb.
func SchoolHasConfiguredAlquranYear(db *gorm.DB, sekolahID, taID int) bool {
	if db == nil || sekolahID <= 0 {
		return false
	}
	if semID := ResolveDefaultSemesterID(db, taID); semID > 0 {
		return SchoolHasConfiguredAlquranPeriod(db, sekolahID, taID, semID)
	}
	var indCnt int64
	db.Model(&models.IndikatorTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ?", sekolahID, taID).Count(&indCnt)
	return indCnt > 0
}

// BackfillAlquranConfigPeriod memindahkan baris konfigurasi lama (tahun_ajaran_id = 0 atau semester_id = 0) ke periode aktif masing-masing.
func BackfillAlquranConfigPeriod(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	defaultTA := ResolveDefaultTahunAjaranID(db)
	tables := []string{
		"konfigurasi_nilai_tahfizs",
		"indikator_tahfizs",
		"materi_tahfizs",
		"jilid_tahsins",
		"indikator_tahsins",
	}
	return db.Transaction(func(tx *gorm.DB) error {
		for _, tbl := range tables {
			if !tx.Migrator().HasTable(tbl) {
				continue
			}
			if defaultTA > 0 {
				if err := tx.Table(tbl).Where("tahun_ajaran_id = 0").Update("tahun_ajaran_id", defaultTA).Error; err != nil {
					return err
				}
			}
			var taIDs []int
			if err := tx.Table(tbl).Distinct("tahun_ajaran_id").Where("semester_id = 0 AND tahun_ajaran_id > 0").Pluck("tahun_ajaran_id", &taIDs).Error; err != nil {
				return err
			}
			for _, taID := range taIDs {
				semID := ResolveDefaultSemesterID(tx, taID)
				if semID > 0 {
					if err := tx.Table(tbl).
						Where("tahun_ajaran_id = ? AND semester_id = 0", taID).
						Update("semester_id", semID).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

// BackfillAlquranConfigTahunAjaran memindahkan baris konfigurasi lama ke Tahun Ajaran dan Semester aktif.
func BackfillAlquranConfigTahunAjaran(db *gorm.DB) error {
	return BackfillAlquranConfigPeriod(db)
}

// EnsureDefaultTahsinForPeriod mengisi template Jilid & Indikator Tahsin standar untuk periode (taID, semID) bila belum ada.
func EnsureDefaultTahsinForPeriod(db *gorm.DB, sekolahID, taID, semID int) error {
	if db == nil || sekolahID <= 0 {
		return nil
	}
	var count int64
	db.Model(&models.JilidTahsin{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Count(&count)
	if count > 0 {
		return nil
	}

	for _, t := range GetDefaultTahsinTemplatesData() {
		jilid := models.JilidTahsin{
			SekolahID:         sekolahID,
			TahunAjaranID:     taID,
			SemesterID:        semID,
			Jilid:             t.Jilid,
			NamaJilid:         t.NamaJilid,
			Fokus:             t.Fokus,
			KriteriaKelulusan: t.KriteriaKelulusan,
			Urutan:            t.Jilid,
		}
		if err := db.Create(&jilid).Error; err != nil {
			return err
		}
		weights := models.EqualWeightsForCount(len(t.IndikatorList))
		for idx, ind := range t.IndikatorList {
			bobot := 0.0
			if idx < len(weights) {
				bobot = weights[idx]
			}
			item := models.IndikatorTahsin{
				SekolahID:     sekolahID,
				TahunAjaranID: taID,
				SemesterID:    semID,
				Jilid:         t.Jilid,
				Kode:          ind.Kode,
				Indikator:     ind.Indikator,
				BobotPersen:   bobot,
				Urutan:        idx + 1,
				Aktif:         true,
			}
			if err := db.Create(&item).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// EnsureDefaultTahsinForYear mengisi template Jilid & Indikator Tahsin standar untuk tahun ajaran tertentu (semester default).
func EnsureDefaultTahsinForYear(db *gorm.DB, sekolahID, taID int) error {
	return EnsureDefaultTahsinForPeriod(db, sekolahID, taID, ResolveDefaultSemesterID(db, taID))
}

// SeedMasterMateriTahfizForPeriod memastikan daftar 30 juz terpasang pada periode (sekolah_id, tahun_ajaran_id, semester_id).
func SeedMasterMateriTahfizForPeriod(db *gorm.DB, sekolahID, taID, semID int) error {
	if db == nil || sekolahID <= 0 {
		return nil
	}
	var existingMateri []models.MateriTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, taID, semID).
		Find(&existingMateri).Error; err != nil {
		return err
	}

	existingMap := make(map[string]models.MateriTahfiz, len(existingMateri))
	for _, m := range existingMateri {
		existingMap[normalizeSurahKey(m.NamaMateri)] = m
	}

	for _, item := range masterQuran114 {
		normKey := normalizeSurahKey(item.Name)
		if existing, ok := existingMap[normKey]; ok {
			if existing.Urutan != item.Number {
				_ = db.Model(&models.MateriTahfiz{}).Where("id = ?", existing.ID).Update("urutan", item.Number).Error
			}
			continue
		}
		newMateri := models.MateriTahfiz{
			SekolahID:     sekolahID,
			TahunAjaranID: taID,
			SemesterID:    semID,
			NamaMateri:    item.Name,
			Juz:           item.Juz,
			Urutan:        item.Number,
			Aktif:         true,
		}
		if err := db.Create(&newMateri).Error; err != nil {
			return err
		}
		existingMap[normKey] = newMateri
	}
	return nil
}

// SeedMasterMateriTahfizForSchoolYear memastikan daftar 30 juz terpasang pada (sekolah_id, tahun_ajaran_id, semester default).
func SeedMasterMateriTahfizForSchoolYear(db *gorm.DB, sekolahID, taID int) error {
	return SeedMasterMateriTahfizForPeriod(db, sekolahID, taID, ResolveDefaultSemesterID(db, taID))
}

// ListAvailableSourcePeriodsForSchool mendaftar semua periode (Tahun Ajaran & Semester) yang sudah memiliki konfigurasi Al-Qur'an untuk disalin.
func ListAvailableSourcePeriodsForSchool(db *gorm.DB, sekolahID, excludeTaID, excludeSemID int) []SourceYearAlquranSummary {
	if db == nil || sekolahID <= 0 {
		return []SourceYearAlquranSummary{}
	}
	var tas []models.TahunAjaran
	if err := db.Order("tahun_awal DESC, id DESC").Find(&tas).Error; err != nil {
		return []SourceYearAlquranSummary{}
	}

	var allSemesters []models.Semester
	_ = db.Order("id DESC").Find(&allSemesters).Error
	semByTA := make(map[int][]models.Semester)
	for _, s := range allSemesters {
		semByTA[s.TahunAjaranID] = append(semByTA[s.TahunAjaranID], s)
	}

	buildSummary := func(ta models.TahunAjaran, semID int, tipeSem, statusStr string) (SourceYearAlquranSummary, bool) {
		if ta.ID == excludeTaID && semID == excludeSemID {
			return SourceYearAlquranSummary{}, false
		}
		var indCnt, materiCnt, tahsinIndCnt int64
		db.Model(&models.IndikatorTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, ta.ID, semID).
			Count(&indCnt)
		db.Model(&models.MateriTahfiz{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, ta.ID, semID).
			Count(&materiCnt)
		db.Model(&models.IndikatorTahsin{}).
			Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, ta.ID, semID).
			Count(&tahsinIndCnt)

		var konfig models.KonfigurasiNilaiTahfiz
		hasKonfig := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolahID, ta.ID, semID, "kelulusan").
			First(&konfig).Error == nil
		if indCnt == 0 && !hasKonfig && tahsinIndCnt == 0 && materiCnt == 0 {
			return SourceYearAlquranSummary{}, false
		}
		tMin := konfig.TahsinSkorMin
		if tMin <= 0 {
			tMin = 1
		}
		tMaks := konfig.TahsinSkorMaks
		if tMaks <= tMin {
			tMaks = 100
		}
		return SourceYearAlquranSummary{
			TahunAjaranID:      ta.ID,
			SemesterID:         semID,
			NamaTahun:          ta.NamaTahun,
			TipeSemester:       tipeSem,
			Status:             statusStr,
			IndikatorCount:     indCnt,
			MateriCount:        materiCnt,
			TahsinIndikatorCnt: tahsinIndCnt,
			AktifSambungAyat:   konfig.AktifSambungAyat,
			TahsinSkorMin:      tMin,
			TahsinSkorMaks:     tMaks,
		}, true
	}

	out := make([]SourceYearAlquranSummary, 0, len(tas)*2)
	for _, ta := range tas {
		sems := semByTA[ta.ID]
		if len(sems) == 0 {
			if item, ok := buildSummary(ta, 0, "", ta.Status); ok {
				out = append(out, item)
			}
			continue
		}
		for _, sem := range sems {
			statusStr := ta.Status
			if sem.StatusAktif {
				statusStr = "Aktif"
			}
			if item, ok := buildSummary(ta, sem.ID, sem.TipeSemester, statusStr); ok {
				out = append(out, item)
			}
		}
	}
	return out
}

// ListAvailableSourceYearsForSchool mendaftar Tahun Ajaran/periode yang sudah memiliki konfigurasi Al-Qur'an untuk disalin.
func ListAvailableSourceYearsForSchool(db *gorm.DB, sekolahID, excludeTaID int) []SourceYearAlquranSummary {
	return ListAvailableSourcePeriodsForSchool(db, sekolahID, excludeTaID, ResolveDefaultSemesterID(db, excludeTaID))
}

// InitDefaultAlquranConfigForPeriod mengisi template standar awal untuk satu (sekolah_id, tahun_ajaran_id, semester_id) atas pilihan eksplisit Admin.
func InitDefaultAlquranConfigForPeriod(db *gorm.DB, sekolahID, taID, semID int) error {
	if db == nil || sekolahID <= 0 || taID <= 0 {
		return errors.New("sekolah atau tahun ajaran tidak valid")
	}
	var ta models.TahunAjaran
	if err := db.First(&ta, taID).Error; err != nil {
		return errors.New("tahun ajaran target tidak ditemukan")
	}
	var school models.Sekolah
	if err := db.First(&school, sekolahID).Error; err != nil {
		return errors.New("sekolah tidak ditemukan")
	}

	useV1 := ResolveDefaultUseV1ScaleForSekolah(db, sekolahID)
	jenjangUpper := strings.ToUpper(school.Jenjang)
	defaultJuz := "26,27,28,29,30"
	defaultTingkat := "[3]"
	if strings.Contains(jenjangUpper, "SMA") || strings.Contains(jenjangUpper, "MA") {
		defaultJuz = "28,29,30"
		defaultTingkat = "[3]"
	} else if strings.Contains(jenjangUpper, "SD") || strings.Contains(jenjangUpper, "MI") {
		defaultJuz = "29,30"
		defaultTingkat = "[6]"
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if _, err := EnsureDefaultIndikatorTahfizForPeriod(tx, sekolahID, taID, semID, useV1); err != nil {
			return err
		}
		if err := SeedMasterMateriTahfizForPeriod(tx, sekolahID, taID, semID); err != nil {
			return err
		}
		if err := EnsureDefaultTahsinForPeriod(tx, sekolahID, taID, semID); err != nil {
			return err
		}

		var existingKonfig models.KonfigurasiNilaiTahfiz
		err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolahID, taID, semID, "kelulusan").
			First(&existingKonfig).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			validJuz := strings.Split(defaultJuz, ",")
			var surahCount int64
			tx.Model(&models.MateriTahfiz{}).
				Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND juz IN ? AND aktif = ?", sekolahID, taID, semID, validJuz, true).
				Count(&surahCount)
			pembagi := int(surahCount)
			if pembagi <= 0 {
				pembagi = 1
			}
			tahsinMaks := 100
			if useV1 {
				tahsinMaks = 5
			}
			konfig := models.KonfigurasiNilaiTahfiz{
				SekolahID:             sekolahID,
				TahunAjaranID:         taID,
				SemesterID:            semID,
				JenisPenilaian:        "kelulusan",
				Pembagi:               pembagi,
				JuzKelulusan:          defaultJuz,
				TingkatLevelKelulusan: defaultTingkat,
				KriteriaPenilaian:     models.EncodeKriteria(models.GetDefaultKriteria()),
				Aktif:                 true,
				AktifSambungAyat:      !useV1,
				TahsinSkorMin:         1,
				TahsinSkorMaks:        tahsinMaks,
			}
			if err := tx.Create(&konfig).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		return nil
	})
}

// InitDefaultAlquranConfigForYear mengisi template standar awal untuk (sekolah_id, tahun_ajaran_id, semester default).
func InitDefaultAlquranConfigForYear(db *gorm.DB, sekolahID, taID int) error {
	return InitDefaultAlquranConfigForPeriod(db, sekolahID, taID, ResolveDefaultSemesterID(db, taID))
}

// CopyAlquranConfigBetweenPeriods menyalin konfigurasi Al-Qur'an secara eksplisit antar periode (Tahun Ajaran & Semester).
func CopyAlquranConfigBetweenPeriods(db *gorm.DB, sekolahID, sourceTA, sourceSem, targetTA, targetSem int, replaceExisting bool) error {
	if db == nil || sekolahID <= 0 || sourceTA <= 0 || targetTA <= 0 {
		return errors.New("parameter sekolah atau tahun ajaran tidak valid")
	}
	if sourceTA == targetTA && sourceSem == targetSem {
		return errors.New("periode sumber dan tujuan tidak boleh sama")
	}

	var srcYear, dstYear models.TahunAjaran
	if err := db.First(&srcYear, sourceTA).Error; err != nil {
		return errors.New("tahun ajaran sumber tidak ditemukan")
	}
	if err := db.First(&dstYear, targetTA).Error; err != nil {
		return errors.New("tahun ajaran tujuan tidak ditemukan")
	}
	if sourceSem > 0 {
		var sSem models.Semester
		if err := db.First(&sSem, sourceSem).Error; err != nil {
			return errors.New("semester sumber tidak ditemukan")
		}
		if sSem.TahunAjaranID != sourceTA {
			return errors.New("semester sumber tidak sesuai tahun ajaran")
		}
	}
	if targetSem > 0 {
		var dSem models.Semester
		if err := db.First(&dSem, targetSem).Error; err != nil {
			return errors.New("semester tujuan tidak ditemukan")
		}
		if dSem.TahunAjaranID != targetTA {
			return errors.New("semester tujuan tidak sesuai tahun ajaran")
		}
	}

	var srcInds []models.IndikatorTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, sourceTA, sourceSem).
		Order("urutan ASC, id ASC").Find(&srcInds).Error; err != nil {
		return err
	}
	var srcKonfigs []models.KonfigurasiNilaiTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, sourceTA, sourceSem).
		Find(&srcKonfigs).Error; err != nil {
		return err
	}
	var srcJilids []models.JilidTahsin
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, sourceTA, sourceSem).
		Order("jilid ASC").Find(&srcJilids).Error; err != nil {
		return err
	}
	var srcTahsinInds []models.IndikatorTahsin
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, sourceTA, sourceSem).
		Order("jilid ASC, urutan ASC, id ASC").Find(&srcTahsinInds).Error; err != nil {
		return err
	}
	var srcMateri []models.MateriTahfiz
	if err := db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, sourceTA, sourceSem).
		Order("juz ASC, urutan ASC, id ASC").Find(&srcMateri).Error; err != nil {
		return err
	}

	if len(srcInds) == 0 && len(srcKonfigs) == 0 && len(srcTahsinInds) == 0 && len(srcMateri) == 0 {
		return errors.New("periode sumber belum memiliki konfigurasi Al-Qur'an untuk disalin")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		if !replaceExisting && SchoolHasConfiguredAlquranPeriod(tx, sekolahID, targetTA, targetSem) {
			return errors.New("periode tujuan sudah memiliki konfigurasi indikator")
		}

		if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, targetTA, targetSem).Delete(&models.IndikatorTahfiz{}).Error; err != nil {
			return err
		}
		if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, targetTA, targetSem).Delete(&models.KonfigurasiNilaiTahfiz{}).Error; err != nil {
			return err
		}
		if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, targetTA, targetSem).Delete(&models.IndikatorTahsin{}).Error; err != nil {
			return err
		}
		if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, targetTA, targetSem).Delete(&models.JilidTahsin{}).Error; err != nil {
			return err
		}
		if len(srcMateri) > 0 {
			if err := tx.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", sekolahID, targetTA, targetSem).Delete(&models.MateriTahfiz{}).Error; err != nil {
				return err
			}
		}

		for _, item := range srcInds {
			copyItem := models.IndikatorTahfiz{
				SekolahID:     sekolahID,
				TahunAjaranID: targetTA,
				SemesterID:    targetSem,
				Kode:          item.Kode,
				Nama:          item.Nama,
				SkorMin:       item.SkorMin,
				SkorMaks:      item.SkorMaks,
				BobotPersen:   item.BobotPersen,
				Urutan:        item.Urutan,
				Aktif:         item.Aktif,
			}
			if err := tx.Create(&copyItem).Error; err != nil {
				return err
			}
		}

		for _, cfg := range srcKonfigs {
			copyCfg := models.KonfigurasiNilaiTahfiz{
				SekolahID:             sekolahID,
				TahunAjaranID:         targetTA,
				SemesterID:            targetSem,
				JenisPenilaian:        cfg.JenisPenilaian,
				Pembagi:               cfg.Pembagi,
				JuzKelulusan:          cfg.JuzKelulusan,
				TingkatLevelKelulusan: cfg.TingkatLevelKelulusan,
				KriteriaPenilaian:     cfg.KriteriaPenilaian,
				Aktif:                 cfg.Aktif,
				AktifSambungAyat:      cfg.AktifSambungAyat,
				TahsinSkorMin:         cfg.TahsinSkorMin,
				TahsinSkorMaks:        cfg.TahsinSkorMaks,
			}
			if err := tx.Create(&copyCfg).Error; err != nil {
				return err
			}
		}

		for _, j := range srcJilids {
			copyJ := models.JilidTahsin{
				SekolahID:         sekolahID,
				TahunAjaranID:     targetTA,
				SemesterID:        targetSem,
				Jilid:             j.Jilid,
				NamaJilid:         j.NamaJilid,
				Fokus:             j.Fokus,
				KriteriaKelulusan: j.KriteriaKelulusan,
				Urutan:            j.Urutan,
			}
			if err := tx.Create(&copyJ).Error; err != nil {
				return err
			}
		}

		for _, ti := range srcTahsinInds {
			copyTI := models.IndikatorTahsin{
				SekolahID:     sekolahID,
				TahunAjaranID: targetTA,
				SemesterID:    targetSem,
				Jilid:         ti.Jilid,
				Kode:          ti.Kode,
				Indikator:     ti.Indikator,
				BobotPersen:   ti.BobotPersen,
				Urutan:        ti.Urutan,
				Aktif:         ti.Aktif,
			}
			if err := tx.Create(&copyTI).Error; err != nil {
				return err
			}
		}

		for _, m := range srcMateri {
			copyM := models.MateriTahfiz{
				SekolahID:     sekolahID,
				TahunAjaranID: targetTA,
				SemesterID:    targetSem,
				NamaMateri:    m.NamaMateri,
				Juz:           m.Juz,
				Urutan:        m.Urutan,
				Aktif:         m.Aktif,
			}
			if err := tx.Create(&copyM).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// CopyAlquranConfigBetweenYears menyalin konfigurasi Al-Qur'an antar tahun ajaran menggunakan semester default masing-masing.
func CopyAlquranConfigBetweenYears(db *gorm.DB, sekolahID, sourceTA, targetTA int, replaceExisting bool) error {
	return CopyAlquranConfigBetweenPeriods(
		db,
		sekolahID,
		sourceTA,
		ResolveDefaultSemesterID(db, sourceTA),
		targetTA,
		ResolveDefaultSemesterID(db, targetTA),
		replaceExisting,
	)
}
