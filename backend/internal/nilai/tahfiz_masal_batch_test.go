package nilai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func setupMasalBatchTestData(t *testing.T) {
	t.Helper()
	database.DB.Create(&models.Sekolah{ID: 1, NamaSekolah: "SD Nawawi", NPSN: "12345678", Jenjang: "SD", Status: "Swasta", Alamat: "Jl. Nawawi"})
	database.DB.Create(&models.TahunAjaran{ID: 1, TahunAwal: 2026, TahunAkhir: 2027, NamaTahun: "2026/2027", Status: "Active"})
	database.DB.Create(&models.Semester{ID: 1, TahunAjaranID: 1, TipeSemester: "Ganjil", StatusAktif: true})
	database.DB.Create(&models.Kelas{ID: 1, SekolahID: 1, Tingkat: "1", TingkatLevel: 1, NamaKelas: "Kelas 1"})
	database.DB.Create(&models.Siswa{ID: 1, NIS: "001", NamaLengkap: "Ahmad", JenisKelamin: "L"})
	database.DB.Create(&models.Siswa{ID: 2, NIS: "002", NamaLengkap: "Budi", JenisKelamin: "L"})
	kelasID := 1
	database.DB.Create(&models.RiwayatKelas{ID: 1, SiswaID: 1, SekolahID: 1, TahunAjaranID: 1, KelasID: &kelasID, Rombel: "A"})
	database.DB.Create(&models.RiwayatKelas{ID: 2, SiswaID: 2, SekolahID: 1, TahunAjaranID: 1, KelasID: &kelasID, Rombel: "A"})
}

func TestGetNilaiTahfizMasalHandlers_BatchAndReadOnly(t *testing.T) {
	oldDB := database.DB
	database.DB = database.SetupTestDB()
	defer func() { database.DB = oldDB }()

	setupMasalBatchTestData(t)

	// V1 header dengan pembagin_yang_digunakan basi (=3) pada mode semester
	v1Header := models.NilaiTahfiz{
		SiswaID:               1,
		SekolahID:             1,
		TahunAjaranID:         1,
		SemesterID:            1,
		JenisPenilaian:        JenisPenilaianSemester,
		MataPelajaran:         "Tahfiz",
		JuzYangDiujikan:       "30",
		PembaginYangDigunakan: 3,
	}
	database.DB.Create(&v1Header)
	s5 := 5
	database.DB.Create(&models.NilaiTahfizDetail{
		NilaiTahfizID:       v1Header.ID,
		NamaMateri:          "An-Naba",
		Juz:                 30,
		Urutan:              1,
		SkorHafalan:         &s5,
		SkorKelancaran:      &s5,
		SkorMad:             &s5,
		SkorTajwid:          &s5,
		SkorMakharijulHuruf: &s5,
		TotalPoin:           25,
		StatusSetor:         "selesai",
	})

	// V2 header dengan pembagin_yang_digunakan basi (=3) + SambungAyat
	v2Header := models.NilaiTahfizV2{
		SiswaID:               1,
		SekolahID:             1,
		TahunAjaranID:         1,
		SemesterID:            1,
		JenisPenilaian:        JenisPenilaianSemester,
		MataPelajaran:         "Tahfiz",
		JuzYangDiujikan:       "30",
		PembaginYangDigunakan: 3,
	}
	database.DB.Create(&v2Header)
	s80 := 80
	s90 := 90
	database.DB.Create(&models.NilaiTahfizDetailV2{
		NilaiTahfizV2ID:     v2Header.ID,
		NamaMateri:          "An-Naba",
		Juz:                 30,
		Urutan:              1,
		SkorKelancaran:      &s80,
		SkorTajwid:          &s90,
		SkorMakharijulHuruf: &s80,
		TotalPoin:           250,
		StatusSetor:         "selesai",
	})
	s88 := 88
	database.DB.Create(&models.NilaiTahfizSambungAyatV2{
		NilaiTahfizV2ID: v2Header.ID,
		Juz:             30,
		Nilai:           &s88,
	})

	t.Run("V1 batch computes in-memory without writing to DB", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/guru/kelas/1/tahfiz-masal?rombel=A", nil)
		req = mux.SetURLVars(req, map[string]string{"kelas_id": "1"})
		rr := httptest.NewRecorder()
		GetNilaiTahfizMasalHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
		}

		var res []map[string]interface{}
		if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(res) != 2 {
			t.Fatalf("expected 2 entries, got %d", len(res))
		}

		// Cek siswa 1 sudah dihitung ulang in-memory (pembagi 0, nilai akhir 100)
		nilaiObj, ok := res[0]["nilai"].(map[string]interface{})
		if !ok {
			t.Fatalf("expected student 1 nilai map, got %T", res[0]["nilai"])
		}
		if int(nilaiObj["pembagi_yang_digunakan"].(float64)) != 0 {
			t.Fatalf("expected in-memory pembagi_yang_digunakan=0, got %v", nilaiObj["pembagi_yang_digunakan"])
		}
		if nilaiObj["nilai_akhir"].(float64) != 100 {
			t.Fatalf("expected nilai_akhir=100, got %v", nilaiObj["nilai_akhir"])
		}
		if res[1]["nilai"] != nil {
			t.Fatalf("expected student 2 nilai=nil, got %v", res[1]["nilai"])
		}

		// Pastikan GET tidak menulis/mengubah DB (tetap 3)
		var dbHeader models.NilaiTahfiz
		database.DB.First(&dbHeader, v1Header.ID)
		if dbHeader.PembaginYangDigunakan != 3 {
			t.Fatalf("expected DB row untouched (3), got %d", dbHeader.PembaginYangDigunakan)
		}
	})

	t.Run("V2 batch loads details & sambung_ayat without writing to DB", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/guru/kelas/1/tahfiz-v2-masal?rombel=A", nil)
		req = mux.SetURLVars(req, map[string]string{"kelas_id": "1"})
		rr := httptest.NewRecorder()
		GetNilaiTahfizV2MasalHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
		}

		var res []map[string]interface{}
		if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(res) != 2 {
			t.Fatalf("expected 2 entries, got %d", len(res))
		}

		saList, ok := res[0]["sambung_ayat"].([]interface{})
		if !ok || len(saList) != 1 {
			t.Fatalf("expected 1 sambung_ayat item for student 1, got %v", res[0]["sambung_ayat"])
		}

		var dbHeader models.NilaiTahfizV2
		database.DB.First(&dbHeader, v2Header.ID)
		if dbHeader.PembaginYangDigunakan != 3 {
			t.Fatalf("expected V2 DB row untouched (3), got %d", dbHeader.PembaginYangDigunakan)
		}
	})

	t.Run("concurrent masal reads succeed cleanly", func(t *testing.T) {
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				req := httptest.NewRequest("GET", "/api/guru/kelas/1/tahfiz-masal?rombel=A", nil)
				req = mux.SetURLVars(req, map[string]string{"kelas_id": "1"})
				rr := httptest.NewRecorder()
				if idx%2 == 0 {
					GetNilaiTahfizMasalHandler(rr, req)
				} else {
					GetNilaiTahfizV2MasalHandler(rr, req)
				}
				if rr.Code != http.StatusOK {
					t.Errorf("concurrent request %d failed with %d", idx, rr.Code)
				}
			}(i)
		}
		wg.Wait()
	})
}
