package database

import (
	"testing"

	"siakad-nawawi-be/internal/models"
)

func intPtr(v int) *int {
	return &v
}

func TestMigrateUnifiedAlquranData(t *testing.T) {
	db := SetupTestDB()

	// Seed 2 schools: SD (V1) and SMA (V2)
	sd := models.Sekolah{
		ID: 1, NamaSekolah: "SD Imam Nawawi", NPSN: "1001", Jenjang: "SD",
		Fitur: `["paket_alquran","input_tahfiz","input_tasmi","input_tahsin"]`,
	}
	sma := models.Sekolah{
		ID: 2, NamaSekolah: "SMA Imam Nawawi", NPSN: "1002", Jenjang: "SMA",
		Fitur: `["paket_alquran","input_tahfiz_v2","input_tasmi_v2","input_tahsin_v2"]`,
	}
	db.Create(&sd)
	db.Create(&sma)

	db.Create(&models.KonfigurasiNilaiTahfiz{SekolahID: 1, JenisPenilaian: "kelulusan", Pembagi: 48, JuzKelulusan: "29,30"})
	db.Create(&models.KonfigurasiNilaiTahfiz{SekolahID: 2, JenisPenilaian: "kelulusan", Pembagi: 57, JuzKelulusan: "28,29,30"})

	// V1 Tahfiz (SD)
	hSD := models.NilaiTahfiz{
		SiswaID: 10, SekolahID: 1, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "semester", MataPelajaran: "Tahfiz", JuzYangDiujikan: "30",
		JumlahMateri: 1, TotalPoin: 20, NilaiAkhir: 80, Predikat: "جَيِّد جِدًّا", Catatan: "Bagus SD",
	}
	db.Create(&hSD)
	db.Create(&models.NilaiTahfizDetail{
		NilaiTahfizID: hSD.ID, NamaMateri: "An-Naba", Juz: 30, Urutan: 1,
		SkorHafalan: intPtr(4), SkorKelancaran: intPtr(4), SkorMad: intPtr(4), SkorTajwid: intPtr(4), SkorMakharijulHuruf: intPtr(4),
		TotalPoin: 20, StatusSetor: "selesai",
	})

	// V2 Tahfiz + Sambung Ayat (SMA)
	hSMA := models.NilaiTahfizV2{
		SiswaID: 20, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "semester", MataPelajaran: "Tahfiz", JuzYangDiujikan: "29",
		JumlahMateri: 1, TotalPoin: 281, NilaiAkhir: 93.67, Predikat: "مُمْتَاز", Catatan: "Mumtaz SMA",
	}
	db.Create(&hSMA)
	db.Create(&models.NilaiTahfizDetailV2{
		NilaiTahfizV2ID: hSMA.ID, NamaMateri: "Al-Mulk", Juz: 29, Urutan: 1,
		SkorKelancaran: intPtr(96), SkorTajwid: intPtr(95), SkorMakharijulHuruf: intPtr(90),
		TotalPoin: 281, StatusSetor: "selesai",
	})
	db.Create(&models.NilaiTahfizSambungAyatV2{
		NilaiTahfizV2ID: hSMA.ID, Juz: 28, Nilai: intPtr(92), Predikat: "A",
	})

	// V2 Tasmi & V2 Tahsin (SMA)
	tSMA := models.NilaiTasmiV2{
		SiswaID: 20, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "semester", MataPelajaran: "Ujian Tasmi", Tahap: 2, JuzYangDiujikan: "29",
		JumlahMateri: 1, TotalPoin: 270, NilaiAkhir: 90, Predikat: "مُمْتَاز",
	}
	db.Create(&tSMA)
	db.Create(&models.NilaiTasmiDetailV2{
		NilaiTasmiV2ID: tSMA.ID, NamaMateri: "Al-Mulk", Juz: 29, Urutan: 1,
		SkorKelancaran: intPtr(90), SkorTajwid: intPtr(90), SkorMakharijulHuruf: intPtr(90),
		TotalPoin: 270, StatusSetor: "selesai",
	})

	thSMA := models.NilaiTahsinV2{
		SiswaID: 20, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "semester", MataPelajaran: "Tahsin", Jilid: 6,
		JumlahIndikator: 1, TotalPoin: 92, NilaiAkhir: 92, Predikat: "A",
	}
	db.Create(&thSMA)
	db.Create(&models.NilaiTahsinDetailV2{
		NilaiTahsinV2ID: thSMA.ID, Jilid: 6, Kode: "J6.1", Indikator: "Test", Urutan: 1, Nilai: intPtr(92),
	})

	db.Create(&models.CatatanRapor{
		SiswaID: 20, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1, JenisRapor: "tahfiz_v2", Catatan: "Mantap",
	})

	// Jalankan migrasi pertama
	if err := MigrateUnifiedAlquranData(db); err != nil {
		t.Fatalf("migrasi pertama gagal: %v", err)
	}

	// Cek Indikator SD (5 x 0..5) dan SMA (3 x 0..100)
	var sdInds, smaInds []models.IndikatorTahfiz
	db.Where("sekolah_id = ?", 1).Order("urutan ASC").Find(&sdInds)
	db.Where("sekolah_id = ?", 2).Order("urutan ASC").Find(&smaInds)
	if len(sdInds) != 5 || sdInds[0].SkorMaks != 5 {
		t.Fatalf("indikator SD tidak sesuai: %+v", sdInds)
	}
	if len(smaInds) != 3 || smaInds[0].SkorMaks != 100 {
		t.Fatalf("indikator SMA tidak sesuai: %+v", smaInds)
	}

	// Cek konfigurasi sekolah SD & SMA
	var sdCfg, smaCfg models.KonfigurasiNilaiTahfiz
	db.Where("sekolah_id = ? AND jenis_penilaian = 'kelulusan'", 1).First(&sdCfg)
	db.Where("sekolah_id = ? AND jenis_penilaian = 'kelulusan'", 2).First(&smaCfg)
	if sdCfg.AktifSambungAyat || sdCfg.TahsinSkorMaks != 5 {
		t.Fatalf("config SD keliru: %+v", sdCfg)
	}
	if !smaCfg.AktifSambungAyat || smaCfg.TahsinSkorMaks != 100 {
		t.Fatalf("config SMA keliru: %+v", smaCfg)
	}

	// Cek data nilai SMA termigrasi ke tabel terpadu
	var migratedSMA models.NilaiTahfiz
	if err := db.Preload("Details.Skors").Preload("SambungAyat").
		Where("siswa_id = ? AND sekolah_id = ?", 20, 2).First(&migratedSMA).Error; err != nil {
		t.Fatalf("nilai SMA tidak termigrasi: %v", err)
	}
	if migratedSMA.NilaiAkhir != 93.67 || migratedSMA.TotalMaksPoin != 300 || len(migratedSMA.Details) != 1 || len(migratedSMA.SambungAyat) != 1 {
		t.Fatalf("detail SMA termigrasi tidak utuh: %+v", migratedSMA)
	}
	if len(migratedSMA.Details[0].Skors) != 3 || migratedSMA.Details[0].TotalMaksPoin != 300 {
		t.Fatalf("skor detail SMA tidak termigrasi: %+v", migratedSMA.Details[0])
	}

	// Cek data SD termigrasi ke Skors
	var migratedSD models.NilaiTahfiz
	db.Preload("Details.Skors").Where("siswa_id = ? AND sekolah_id = ?", 10, 1).First(&migratedSD)
	if len(migratedSD.Details[0].Skors) != 5 || migratedSD.Details[0].TotalMaksPoin != 25 || migratedSD.TotalMaksPoin != 25 {
		t.Fatalf("skor detail SD tidak terisi: %+v", migratedSD.Details[0])
	}

	// Cek Tasmi & Tahsin SMA
	var migratedTasmi models.NilaiTasmi
	db.Preload("Details.Skors").Where("siswa_id = ? AND sekolah_id = ?", 20, 2).First(&migratedTasmi)
	if migratedTasmi.Tahap != 2 || migratedTasmi.NilaiAkhir != 90 || len(migratedTasmi.Details[0].Skors) != 3 {
		t.Fatalf("tasmi SMA tidak termigrasi: %+v", migratedTasmi)
	}

	var migratedTahsin models.NilaiTahsin
	db.Preload("Details").Where("siswa_id = ? AND sekolah_id = ?", 20, 2).First(&migratedTahsin)
	if migratedTahsin.SkorMaks != 100 || migratedTahsin.NilaiAkhir != 92 || len(migratedTahsin.Details) != 1 {
		t.Fatalf("tahsin SMA tidak termigrasi: %+v", migratedTahsin)
	}

	// Cek normalisasi fitur sekolah & catatan rapor
	var smaAfter models.Sekolah
	db.First(&smaAfter, 2)
	if smaAfter.Fitur != `["paket_alquran","input_tahfiz","input_tasmi","input_tahsin"]` {
		t.Fatalf("fitur sekolah SMA belum ternormalisasi: %s", smaAfter.Fitur)
	}
	var cat models.CatatanRapor
	db.Where("siswa_id = 20 AND sekolah_id = 2").First(&cat)
	if cat.JenisRapor != "tahfiz" {
		t.Fatalf("catatan_rapors belum ternormalisasi: %s", cat.JenisRapor)
	}

	// Simulasi Admin mematikan sambung ayat SMA, lalu jalankan migrasi kedua kalinya -> tidak boleh tertimpa/duplikat!
	db.Model(&models.KonfigurasiNilaiTahfiz{}).Where("id = ?", smaCfg.ID).Update("aktif_sambung_ayat", false)
	if err := MigrateUnifiedAlquranData(db); err != nil {
		t.Fatalf("migrasi kedua gagal: %v", err)
	}
	db.First(&smaCfg, smaCfg.ID)
	if smaCfg.AktifSambungAyat {
		t.Fatalf("pengaturan admin tertimpa saat migrasi ulang")
	}
}

func TestCopyAlquranConfigBetweenYearsAndNoAutoInherit(t *testing.T) {
	db := SetupTestDB()

	taOld := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Non-Aktif"}
	taNew := models.TahunAjaran{NamaTahun: "2027/2028", TahunAwal: 2027, TahunAkhir: 2028, Status: "Active"}
	if err := db.Create(&taOld).Error; err != nil {
		t.Fatalf("gagal buat taOld: %v", err)
	}
	if err := db.Create(&taNew).Error; err != nil {
		t.Fatalf("gagal buat taNew: %v", err)
	}
	sma := models.Sekolah{NamaSekolah: "SMA Test", Jenjang: "SMA", Fitur: `["paket_alquran"]`}
	if err := db.Create(&sma).Error; err != nil {
		t.Fatalf("gagal buat sekolah: %v", err)
	}

	if err := InitDefaultAlquranConfigForYear(db, sma.ID, taOld.ID); err != nil {
		t.Fatalf("gagal init taOld: %v", err)
	}

	// Tahun baru harus tetap kosong sampai user eksplisit menyalin / init template
	DB = db
	SeedMasterMateriTahfiz30Juz()
	SeedDefaultKonfigurasiTahfizKelulusan()

	if SchoolHasConfiguredAlquranYear(db, sma.ID, taNew.ID) {
		t.Fatalf("tahun baru tidak boleh terisi otomatis oleh seeder ketika tahun lama sudah terkonfigurasi")
	}
	var newMateriCnt int64
	db.Model(&models.MateriTahfiz{}).Where("sekolah_id = ? AND tahun_ajaran_id = ?", sma.ID, taNew.ID).Count(&newMateriCnt)
	if newMateriCnt != 0 {
		t.Fatalf("materi tahun baru harus tetap 0 sebelum disalin, dapat %d", newMateriCnt)
	}

	sources := ListAvailableSourceYearsForSchool(db, sma.ID, taNew.ID)
	if len(sources) != 1 || sources[0].TahunAjaranID != taOld.ID {
		t.Fatalf("sumber salin tidak sesuai: %+v", sources)
	}

	// Salin eksplisit dari taOld -> taNew, lalu ubah indikator di taNew
	if err := CopyAlquranConfigBetweenYears(db, sma.ID, taOld.ID, taNew.ID, false); err != nil {
		t.Fatalf("gagal menyalin konfigurasi antar tahun: %v", err)
	}
	if !SchoolHasConfiguredAlquranYear(db, sma.ID, taNew.ID) {
		t.Fatalf("tahun baru seharusnya sudah terkonfigurasi setelah disalin")
	}

	// Ubah nama indikator pada taNew dan pastikan taOld tetap utuh
	if err := db.Model(&models.IndikatorTahfiz{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND kode = ?", sma.ID, taNew.ID, "kelancaran").
		Update("nama", "Kelancaran Khusus 2027").Error; err != nil {
		t.Fatalf("gagal update indikator taNew: %v", err)
	}
	var oldInd, newInd models.IndikatorTahfiz
	db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND kode = ?", sma.ID, taOld.ID, "kelancaran").First(&oldInd)
	db.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND kode = ?", sma.ID, taNew.ID, "kelancaran").First(&newInd)
	if oldInd.Nama == "Kelancaran Khusus 2027" || newInd.Nama != "Kelancaran Khusus 2027" {
		t.Fatalf("perubahan tahun baru tidak boleh mengubah tahun lama! old=%q new=%q", oldInd.Nama, newInd.Nama)
	}
}
