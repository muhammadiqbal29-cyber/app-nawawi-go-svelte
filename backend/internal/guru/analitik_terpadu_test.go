package guru

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func setAdminTestContext(req *http.Request) *http.Request {
	ctx := context.WithValue(req.Context(), "email", "admin@test.com")
	ctx = context.WithValue(ctx, "role", "admin")
	ctx = context.WithValue(ctx, "user_id", 999)
	return req.WithContext(ctx)
}

func seedTerpaduAnalyticsFixture(t *testing.T) {
	t.Helper()
	setupTestDB()

	database.DB.Create(&models.TahunAjaran{ID: 2, TahunAwal: 2026, TahunAkhir: 2027, NamaTahun: "2026/2027", Status: "Active"})
	database.DB.Create(&models.Semester{ID: 1, TahunAjaranID: 2, TipeSemester: "Ganjil", StatusAktif: true})

	// Sekolah 1: SMP (4 modul lengkap + Tahsin 1-100 + Sambung Ayat aktif)
	database.DB.Create(&models.Sekolah{
		ID:          1,
		NamaSekolah: "SMP Nawawi",
		NPSN:        "11111111",
		Jenjang:     "SMP",
		Status:      "Swasta",
		Alamat:      "Jl SMP",
		Fitur:       `["input_diniyah","rapor_keseharian","paket_alquran","input_tahfiz","input_tasmi","input_tahsin"]`,
	})
	// Sekolah 3: SD (hanya Paket Al-Qur'an, Tahsin 1-5, 5 indikator Tahfiz 0-5)
	database.DB.Create(&models.Sekolah{
		ID:          3,
		NamaSekolah: "SD Nawawi",
		NPSN:        "33333333",
		Jenjang:     "SD",
		Status:      "Swasta",
		Alamat:      "Jl SD",
		Fitur:       `["paket_alquran","input_tahfiz","input_tasmi","input_tahsin"]`,
	})

	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID: 1, TahunAjaranID: 2, JenisPenilaian: "kelulusan",
		AktifSambungAyat: true, TahsinSkorMin: 1, TahsinSkorMaks: 100,
		KriteriaPenilaian: `[{"min":90,"max":100,"arab":"مُمْتَاز","indo":"Mumtaz"},{"min":80,"max":89,"arab":"جَيِّد جِدًّا","indo":"Jayyid Jiddan"},{"min":0,"max":79,"arab":"مَقْبُول","indo":"Maqbul"}]`,
	})
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID: 3, TahunAjaranID: 2, JenisPenilaian: "kelulusan",
		AktifSambungAyat: false, TahsinSkorMin: 1, TahsinSkorMaks: 5,
		KriteriaPenilaian: `[{"min":100,"max":100,"arab":"مُمْتَاز","indo":"Mumtaz"},{"min":70,"max":99,"arab":"جَيِّد","indo":"Jayyid"},{"min":0,"max":69,"arab":"رَاسِب","indo":"Rasib"}]`,
	})

	database.DB.Create(&models.IndikatorTahfiz{SekolahID: 1, TahunAjaranID: 2, Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 100, Urutan: 1, Aktif: true})
	database.DB.Create(&models.IndikatorTahfiz{SekolahID: 1, TahunAjaranID: 2, Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 100, Urutan: 2, Aktif: true})

	database.DB.Create(&models.IndikatorTahfiz{SekolahID: 3, TahunAjaranID: 2, Kode: "hafalan", Nama: "Hafalan", SkorMin: 0, SkorMaks: 5, Urutan: 1, Aktif: true})
	database.DB.Create(&models.IndikatorTahfiz{SekolahID: 3, TahunAjaranID: 2, Kode: "mad", Nama: "Mad", SkorMin: 0, SkorMaks: 5, Urutan: 2, Aktif: true})

	database.DB.Create(&models.Kelas{ID: 1, SekolahID: 1, Tingkat: "VII", TingkatLevel: 1, NamaKelas: "VII"})
	database.DB.Create(&models.Kelas{ID: 14, SekolahID: 3, Tingkat: "I", TingkatLevel: 1, NamaKelas: "I"})

	database.DB.Create(&models.Siswa{ID: 10, NIS: "1001", NamaLengkap: "Ahmad SMP", Status: "Aktif", SekolahID: 1, JenisKelamin: "L"})
	database.DB.Create(&models.Siswa{ID: 11, NIS: "1002", NamaLengkap: "Zaki SMP", Status: "Aktif", SekolahID: 1, JenisKelamin: "L"})
	database.DB.Create(&models.Siswa{ID: 30, NIS: "3001", NamaLengkap: "Ali SD", Status: "Aktif", SekolahID: 3, JenisKelamin: "L"})

	database.DB.Create(&models.RiwayatKelas{SiswaID: 10, SekolahID: 1, KelasID: intPtr(1), Rombel: "A", TahunAjaranID: 2})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 11, SekolahID: 1, KelasID: intPtr(1), Rombel: "B", TahunAjaranID: 2})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 30, SekolahID: 3, KelasID: intPtr(14), Rombel: "A", TahunAjaranID: 2})

	// Guru khusus paket_alquran di SMP & SD
	uAlq := models.User{ID: 50, Email: "alq@test.com", Password: "x", Role: "guru"}
	database.DB.Create(&uAlq)
	database.DB.Create(&models.Guru{
		UserID: uAlq.ID, NamaLengkap: "Ust Quran",
		AksesSekolah: `{"1":["paket_alquran"],"3":["paket_alquran"]}`,
		StatusAktif:  true,
	})

	// Seed Tahsin SMP (1 dinilai, 1 belum)
	indT := models.IndikatorTahsin{ID: 201, SekolahID: 1, TahunAjaranID: 2, Jilid: 6, Kode: "j6_waqaf", Indikator: "Tanda Waqaf", Urutan: 1, Aktif: true}
	database.DB.Create(&indT)
	nt1 := models.NilaiTahsin{ID: 501, SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, JenisPenilaian: "semester", MataPelajaran: "Tahsin", Jilid: 6, SkorMin: 1, SkorMaks: 100, JumlahIndikator: 1, TotalPoin: 65, TotalMaksPoin: 100, NilaiAkhir: 65, Predikat: "D"}
	nt2 := models.NilaiTahsin{ID: 502, SiswaID: 11, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, JenisPenilaian: "semester", MataPelajaran: "Tahsin", Jilid: 6, SkorMin: 1, SkorMaks: 100, JumlahIndikator: 0, TotalPoin: 0, TotalMaksPoin: 0, NilaiAkhir: 0, Predikat: "-"}
	database.DB.Create(&nt1)
	database.DB.Create(&nt2)
	val65 := 65
	database.DB.Create(&models.NilaiTahsinDetail{NilaiTahsinID: 501, IndikatorTahsinID: &indT.ID, Jilid: 6, Kode: "j6_waqaf", Indikator: "Tanda Waqaf", Urutan: 1, SkorMin: 1, SkorMaks: 100, Nilai: &val65})

	// Seed Tahfiz SMP + Sambung Ayat + Tasmi
	tf1 := models.NilaiTahfiz{ID: 601, SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, JenisPenilaian: "semester", MataPelajaran: "Tahfiz", JumlahMateri: 2, TotalPoin: 170, TotalMaksPoin: 200, NilaiAkhir: 85, Predikat: "جَيِّد جِدًّا"}
	database.DB.Create(&tf1)
	det1 := models.NilaiTahfizDetail{ID: 701, NilaiTahfizID: 601, NamaMateri: "An-Naba", Juz: 30, Urutan: 1, TotalPoin: 170, TotalMaksPoin: 200, NilaiPersen: 85, StatusSetor: "selesai"}
	database.DB.Create(&det1)
	s90, s80 := 90, 80
	database.DB.Create(&models.NilaiTahfizDetailSkor{NilaiTahfizDetailID: 701, KodeIndikator: "kelancaran", NamaIndikator: "Kelancaran", SkorMin: 0, SkorMaks: 100, Urutan: 1, Skor: &s90})
	database.DB.Create(&models.NilaiTahfizDetailSkor{NilaiTahfizDetailID: 701, KodeIndikator: "tajwid", NamaIndikator: "Tajwid", SkorMin: 0, SkorMaks: 100, Urutan: 2, Skor: &s80})
	sa88 := 88
	database.DB.Create(&models.NilaiTahfizSambungAyat{NilaiTahfizID: 601, Juz: 30, Nilai: &sa88})
	database.DB.Create(&models.NilaiTasmi{ID: 801, SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, JenisPenilaian: "semester", MataPelajaran: "Tasmi", Tahap: 2, JumlahMateri: 1, NilaiAkhir: 92, Predikat: "مُمْتَاز"})

	// Seed Diniyah & Keseharian SMP
	database.DB.Create(&models.MapelDiniyah{ID: 901, SekolahID: 1, NamaMapel: "Fikih", Urutan: 1, Aktif: true})
	database.DB.Create(&models.NilaiDiniyah{SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, MapelDiniyahID: 901, UhScores: "[85]", RataUh: 85, MurniPts: 80, NaPts: 80, Pas: 82, NilaiRapor: 82.6})

	database.DB.Create(&models.IndikatorKeseharian{ID: 1001, SekolahID: 1, Nama: "Sholat 5 waktu", NilaiPengurang: 1, Aktif: true})
	database.DB.Create(&models.NilaiAkhirKeseharian{SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, IndikatorID: 1001, PoinMurni: 95, PoinAkhir: 95})

	database.DB.Create(&models.JenisPelanggaran{ID: 1101, SekolahID: 1, Nama: "Tabdzir", Poin: 30, Aktif: true})
	database.DB.Create(&models.CatatanPelanggaran{SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, GuruID: 1, JenisPelanggaranID: 1101, Tanggal: time.Now(), Poin: 30})
	database.DB.Create(&models.JenisIqob{ID: 1201, SekolahID: 1, Nama: "Bersih Masjid", Poin: 10, Aktif: true})
	database.DB.Create(&models.JenisIqob{ID: 1202, SekolahID: 1, Nama: "Pemutihan", Poin: 0, Aktif: true})
	database.DB.Create(&models.CatatanIqob{SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, GuruID: 1, JenisIqobID: 1201, Tanggal: time.Now(), Poin: 10})
	database.DB.Create(&models.CatatanIqob{SiswaID: 10, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1, GuruID: 1, JenisIqobID: 1202, Tanggal: time.Now(), Poin: 5})
}

func TestAnalitikTerpaduPackageGatingAndEndpoints(t *testing.T) {
	seedTerpaduAnalyticsFixture(t)

	t.Run("Meta SD hanya menampilkan tahsin & tahfiz sesuai paket SD", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/api/guru/sekolah/3/analitik/meta?tahun_ajaran_id=2&semester_id=1", nil)
		req = mux.SetURLVars(req, map[string]string{"sekolah_id": "3"})
		req = setAdminTestContext(req)
		rr := httptest.NewRecorder()

		GetAnalitikMetaHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200, body = %s", rr.Code, rr.Body.String())
		}
		var body map[string]interface{}
		_ = json.Unmarshal(rr.Body.Bytes(), &body)
		mods, _ := body["allowed_modules"].([]interface{})
		if len(mods) != 2 || mods[0] != "tahsin" || mods[1] != "tahfiz" {
			t.Fatalf("SD allowed_modules = %v, want [tahsin tahfiz]", mods)
		}
	})

	t.Run("Guru hanya paket_alquran di SMP ditolak di keseharian & diizinkan di tahfiz", func(t *testing.T) {
		reqDeny, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/keseharian?tahun_ajaran_id=2&semester_id=1", nil)
		reqDeny = mux.SetURLVars(reqDeny, map[string]string{"sekolah_id": "1"})
		ctx := context.WithValue(reqDeny.Context(), "role", "guru")
		ctx = context.WithValue(ctx, "user_id", 50)
		reqDeny = reqDeny.WithContext(ctx)
		rrDeny := httptest.NewRecorder()

		GetAnalitikKeseharianHandler(rrDeny, reqDeny)
		if rrDeny.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden for guru without keseharian permission, got %d", rrDeny.Code)
		}

		reqAllow, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/tahfiz?tahun_ajaran_id=2&semester_id=1&submodul=semester", nil)
		reqAllow = mux.SetURLVars(reqAllow, map[string]string{"sekolah_id": "1"})
		ctxA := context.WithValue(reqAllow.Context(), "role", "guru")
		ctxA = context.WithValue(ctxA, "user_id", 50)
		reqAllow = reqAllow.WithContext(ctxA)
		rrAllow := httptest.NewRecorder()

		GetAnalitikTahfizHandler(rrAllow, reqAllow)
		if rrAllow.Code != http.StatusOK {
			t.Fatalf("expected 200 OK for tahfiz, got %d: %s", rrAllow.Code, rrAllow.Body.String())
		}
		var body map[string]interface{}
		_ = json.Unmarshal(rrAllow.Body.Bytes(), &body)
		bars, _ := body["indikator_bars"].([]interface{})
		if len(bars) != 3 {
			t.Fatalf("expected 3 bars (kelancaran, tajwid, sambung_ayat), got %d (%v)", len(bars), bars)
		}
	})

	t.Run("Tahsin aggregation & Keseharian pemutihan split & OAA 4-pillar", func(t *testing.T) {
		// Tahsin
		reqT, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/tahsin?tahun_ajaran_id=2&semester_id=1", nil)
		reqT = mux.SetURLVars(reqT, map[string]string{"sekolah_id": "1"})
		reqT = setAdminTestContext(reqT)
		rrT := httptest.NewRecorder()
		GetAnalitikTahsinHandler(rrT, reqT)
		if rrT.Code != http.StatusOK {
			t.Fatalf("tahsin status = %d", rrT.Code)
		}
		var tBody map[string]interface{}
		_ = json.Unmarshal(rrT.Body.Bytes(), &tBody)
		kpiT := tBody["kpi"].(map[string]interface{})
		if int(kpiT["sudah_dinilai"].(float64)) != 1 || int(kpiT["belum_dinilai"].(float64)) != 1 {
			t.Fatalf("unexpected tahsin kpi: %v", kpiT)
		}

		// Keseharian
		reqK, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/keseharian?tahun_ajaran_id=2&semester_id=1", nil)
		reqK = mux.SetURLVars(reqK, map[string]string{"sekolah_id": "1"})
		reqK = setAdminTestContext(reqK)
		rrK := httptest.NewRecorder()
		GetAnalitikKeseharianHandler(rrK, reqK)
		if rrK.Code != http.StatusOK {
			t.Fatalf("keseharian status = %d", rrK.Code)
		}
		var kBody map[string]interface{}
		_ = json.Unmarshal(rrK.Body.Bytes(), &kBody)
		kpiK := kBody["kpi"].(map[string]interface{})
		if int(kpiK["total_pelanggaran"].(float64)) != 1 || int(kpiK["total_iqob"].(float64)) != 1 || int(kpiK["total_pemutihan"].(float64)) != 1 {
			t.Fatalf("expected 1 pelanggaran, 1 iqob, 1 pemutihan, got %v", kpiK)
		}
		classBarsK := kBody["class_bars"].([]interface{})
		if len(classBarsK) != 2 {
			t.Fatalf("expected 2 class_bars (VII A, VII B) for SMP keseharian, got %d", len(classBarsK))
		}
		prioK := kBody["priority_students"].([]interface{})
		if len(prioK) == 0 {
			t.Fatalf("expected priority_students populated")
		}
		firstK := prioK[0].(map[string]interface{})
		if int(firstK["iqob_count"].(float64)) != 1 || int(firstK["pemutihan_count"].(float64)) != 1 {
			t.Fatalf("expected iqob_count=1 and pemutihan_count=1, got %v", firstK)
		}

		// OAA Siswa 10
		reqO, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/oaa-siswa/10?tahun_ajaran_id=2&semester_id=1", nil)
		reqO = mux.SetURLVars(reqO, map[string]string{"sekolah_id": "1", "siswa_id": "10"})
		reqO = setAdminTestContext(reqO)
		rrO := httptest.NewRecorder()
		GetAnalitikOAASiswaHandler(rrO, reqO)
		if rrO.Code != http.StatusOK {
			t.Fatalf("OAA status = %d: %s", rrO.Code, rrO.Body.String())
		}
		var oBody map[string]interface{}
		_ = json.Unmarshal(rrO.Body.Bytes(), &oBody)
		axes := oBody["axes"].([]interface{})
		if len(axes) != 4 {
			t.Fatalf("expected 4 axes for SMP, got %d", len(axes))
		}
		// Sisa poin = 30 - (10+5) = 15 -> Disiplin score = 100 - 15 = 85
		disiplin := oBody["detail"].(map[string]interface{})["disiplin"].(map[string]interface{})
		if disiplin["skor_disiplin"].(float64) != 85 {
			t.Fatalf("expected skor_disiplin = 85, got %v", disiplin)
		}
	})

	t.Run("Al-Quran gabungan menghitung union Tahsin & Tahfiz, status sempurna, siswa kosong & siswa ganda", func(t *testing.T) {
		// Tambah 3 siswa di SMP (total 5 siswa aktif: 10=ganda, 11=draft tahsin, 12=tahfiz only, 13=tahsin only, 14=kosong)
		database.DB.Create(&models.Siswa{ID: 12, NIS: "1003", NamaLengkap: "Budi Tahfiz", Status: "Aktif", SekolahID: 1, JenisKelamin: "L"})
		database.DB.Create(&models.Siswa{ID: 13, NIS: "1004", NamaLengkap: "Candra Tahsin", Status: "Aktif", SekolahID: 1, JenisKelamin: "L"})
		database.DB.Create(&models.Siswa{ID: 14, NIS: "1005", NamaLengkap: "Dedi Kosong", Status: "Aktif", SekolahID: 1, JenisKelamin: "L"})
		database.DB.Create(&models.RiwayatKelas{SiswaID: 12, SekolahID: 1, KelasID: intPtr(1), Rombel: "A", TahunAjaranID: 2})
		database.DB.Create(&models.RiwayatKelas{SiswaID: 13, SekolahID: 1, KelasID: intPtr(1), Rombel: "A", TahunAjaranID: 2})
		database.DB.Create(&models.RiwayatKelas{SiswaID: 14, SekolahID: 1, KelasID: intPtr(1), Rombel: "B", TahunAjaranID: 2})

		database.DB.Create(&models.NilaiTahfiz{
			ID: 602, SiswaID: 12, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1,
			JenisPenilaian: "semester", MataPelajaran: "Tahfiz", JumlahMateri: 3, NilaiAkhir: 92, Predikat: "مُمْتَاز",
		})
		database.DB.Create(&models.NilaiTahsin{
			ID: 503, SiswaID: 13, SekolahID: 1, TahunAjaranID: 2, SemesterID: 1,
			JenisPenilaian: "semester", MataPelajaran: "Tahsin", Jilid: 6, SkorMin: 1, SkorMaks: 100,
			JumlahIndikator: 3, NilaiAkhir: 84, Predikat: "جَيِّد جِدًّا",
		})

		// Cek seluruh sekolah SMP: 5 siswa (3 dinilai gabungan: 10 ganda, 12 tahfiz, 13 tahsin; 2 belum dinilai: 11 draft, 14 kosong)
		reqAll, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/alquran?tahun_ajaran_id=2&semester_id=1", nil)
		reqAll = mux.SetURLVars(reqAll, map[string]string{"sekolah_id": "1"})
		reqAll = setAdminTestContext(reqAll)
		rrAll := httptest.NewRecorder()
		GetAnalitikAlquranGabunganHandler(rrAll, reqAll)
		if rrAll.Code != http.StatusOK {
			t.Fatalf("alquran gabungan status = %d: %s", rrAll.Code, rrAll.Body.String())
		}

		var body map[string]interface{}
		_ = json.Unmarshal(rrAll.Body.Bytes(), &body)
		kpi := body["kpi"].(map[string]interface{})
		if int(kpi["total_siswa"].(float64)) != 5 ||
			int(kpi["sudah_dinilai"].(float64)) != 3 ||
			int(kpi["belum_dinilai"].(float64)) != 2 ||
			int(kpi["tahsin_only_count"].(float64)) != 1 ||
			int(kpi["tahfiz_only_count"].(float64)) != 1 ||
			int(kpi["ganda_count"].(float64)) != 1 {
			t.Fatalf("unexpected combined KPI: %+v", kpi)
		}
		if kpi["is_sempurna"].(bool) {
			t.Fatalf("expected is_sempurna=false when 2 students unassessed")
		}
		unassessed := body["unassessed_students"].([]interface{})
		if len(unassessed) != 2 {
			t.Fatalf("expected 2 unassessed_students, got %d", len(unassessed))
		}
		overlaps := body["overlap_students"].([]interface{})
		if len(overlaps) != 1 || int(overlaps[0].(map[string]interface{})["siswa_id"].(float64)) != 10 {
			t.Fatalf("expected overlap_students=[10], got %+v", overlaps)
		}

		// Cek VII A saja -> ke-3 siswa (10, 12, 13) sudah dinilai -> 100% Sempurna!
		req7A, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/alquran?tahun_ajaran_id=2&semester_id=1&kelas_id=1&rombel=A", nil)
		req7A = mux.SetURLVars(req7A, map[string]string{"sekolah_id": "1"})
		req7A = setAdminTestContext(req7A)
		rr7A := httptest.NewRecorder()
		GetAnalitikAlquranGabunganHandler(rr7A, req7A)
		var body7A map[string]interface{}
		_ = json.Unmarshal(rr7A.Body.Bytes(), &body7A)
		kpi7A := body7A["kpi"].(map[string]interface{})
		if !kpi7A["is_sempurna"].(bool) || int(kpi7A["sudah_dinilai"].(float64)) != 3 || int(kpi7A["belum_dinilai"].(float64)) != 0 {
			t.Fatalf("expected VII A is_sempurna=true (3/3), got %+v", kpi7A)
		}

		// Cek cross_track pada Tahsin & Tahfiz semester
		reqTS, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/tahsin?tahun_ajaran_id=2&semester_id=1", nil)
		reqTS = mux.SetURLVars(reqTS, map[string]string{"sekolah_id": "1"})
		reqTS = setAdminTestContext(reqTS)
		rrTS := httptest.NewRecorder()
		GetAnalitikTahsinHandler(rrTS, reqTS)
		var tsBody map[string]interface{}
		_ = json.Unmarshal(rrTS.Body.Bytes(), &tsBody)
		crossTS := tsBody["cross_track"].(map[string]interface{})
		if int(crossTS["other_assessed"].(float64)) != 2 || int(crossTS["combined_assessed"].(float64)) != 3 || int(crossTS["combined_unassessed"].(float64)) != 2 {
			t.Fatalf("unexpected tahsin cross_track: %+v", crossTS)
		}

		// Guru yang hanya punya izin input_tahsin (tanpa paket_alquran / tahfiz) ditolak pada /analitik/alquran
		uOnlyTahsin := models.User{ID: 51, Email: "onlytahsin@test.com", Password: "x", Role: "guru"}
		database.DB.Create(&uOnlyTahsin)
		database.DB.Create(&models.Guru{
			UserID: uOnlyTahsin.ID, NamaLengkap: "Ust Tahsin Saja",
			AksesSekolah: `{"1":["input_tahsin"]}`, StatusAktif: true,
		})
		reqDeny, _ := http.NewRequest("GET", "/api/guru/sekolah/1/analitik/alquran?tahun_ajaran_id=2&semester_id=1", nil)
		reqDeny = mux.SetURLVars(reqDeny, map[string]string{"sekolah_id": "1"})
		ctxDeny := context.WithValue(reqDeny.Context(), "role", "guru")
		ctxDeny = context.WithValue(ctxDeny, "user_id", uOnlyTahsin.ID)
		reqDeny = reqDeny.WithContext(ctxDeny)
		rrDeny := httptest.NewRecorder()
		GetAnalitikAlquranGabunganHandler(rrDeny, reqDeny)
		if rrDeny.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden for tahsin-only guru on /analitik/alquran, got %d", rrDeny.Code)
		}
	})
}
