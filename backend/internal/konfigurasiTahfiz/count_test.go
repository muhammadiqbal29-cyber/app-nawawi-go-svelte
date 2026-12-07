package konfigurasiTahfiz

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestGetKonfigurasiNilaiTahfizHandler_CountsKelulusan(t *testing.T) {
	setupTestDB()
	sekolahID := 1

	// Siswa 101, 102 (2 baris berbeda), 103 pada kelulusan sekolah 1 => distinct = 3.
	// Siswa 104 hanya semester, Siswa 105 sekolah 2 (tidak ikut terhitung).
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 101, SekolahID: sekolahID, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "kelulusan", MataPelajaran: "Tahfiz",
	})
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 102, SekolahID: sekolahID, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "kelulusan", MataPelajaran: "Tahfiz",
	})
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 102, SekolahID: sekolahID, TahunAjaranID: 2, SemesterID: 2,
		JenisPenilaian: "kelulusan", MataPelajaran: "Tahfiz",
	})
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 103, SekolahID: sekolahID, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "kelulusan", MataPelajaran: "Tahfiz",
	})
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 104, SekolahID: sekolahID, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "semester", MataPelajaran: "Tahfiz",
	})
	database.DB.Create(&models.NilaiTahfiz{
		SiswaID: 105, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1,
		JenisPenilaian: "kelulusan", MataPelajaran: "Tahfiz",
	})

	req, _ := http.NewRequest("GET", "/api/guru/sekolah/1/konfigurasi-nilai-tahfiz", nil)
	req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
	rr := httptest.NewRecorder()
	http.HandlerFunc(GetKonfigurasiNilaiTahfizHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if got := int(resp["total_siswa_kelulusan"].(float64)); got != 3 {
		t.Fatalf("expected total_siswa_kelulusan = 3 (distinct), got %d", got)
	}
}
