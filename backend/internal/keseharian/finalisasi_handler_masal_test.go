package keseharian

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestGetRaporKeseharianMasalHandler(t *testing.T) {
	database.SetupTestDB()

	// Create required models
	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	database.DB.Create(&ta)
	sem := models.Semester{TipeSemester: "Ganjil", StatusAktif: true, TahunAjaranID: ta.ID}
	database.DB.Create(&sem)

	sekolah := models.Sekolah{NamaSekolah: "Test", LogoBase64: "large-logo-payload"}
	database.DB.Create(&sekolah)

	kelas := models.Kelas{SekolahID: sekolah.ID, NamaKelas: "1A"}
	database.DB.Create(&kelas)

	siswa := models.Siswa{NamaLengkap: "Siswa 1", SekolahID: sekolah.ID}
	database.DB.Create(&siswa)

	riwayat := models.RiwayatKelas{SiswaID: siswa.ID, SekolahID: sekolah.ID, KelasID: &kelas.ID, TahunAjaranID: ta.ID, Rombel: "A"}
	database.DB.Create(&riwayat)

	req, _ := http.NewRequest("GET", "/api/rapor-masal/1?rombel=A", nil)
	req = mux.SetURLVars(req, map[string]string{"kelas_id": "1"})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetRaporKeseharianMasalHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}

	var results []struct {
		Sekolah     models.Sekolah      `json:"sekolah"`
		Kelas       models.Kelas        `json:"kelas"`
		Riwayat     models.RiwayatKelas `json:"riwayat"`
		Semester    models.Semester     `json:"semester"`
		TahunAjaran models.TahunAjaran  `json:"tahun_ajaran"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &results); err != nil {
		t.Fatalf("gagal decode response masal: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("diharapkan 1 rapor, mendapat %d", len(results))
	}
	if results[0].Kelas.NamaKelas != "1A" {
		t.Errorf("kelas.nama_kelas: mendapat %q, diharapkan '1A'", results[0].Kelas.NamaKelas)
	}
	if results[0].Sekolah.LogoBase64 != "" {
		t.Errorf("logo_base64 pada rapor masal harus kosong, mendapat %q", results[0].Sekolah.LogoBase64)
	}
	if results[0].Riwayat.Rombel != "A" {
		t.Errorf("riwayat.rombel: mendapat %q, diharapkan 'A'", results[0].Riwayat.Rombel)
	}
	if results[0].Semester.TipeSemester != "Ganjil" {
		t.Errorf("semester.tipe_semester: mendapat %q, diharapkan 'Ganjil'", results[0].Semester.TipeSemester)
	}
	if results[0].TahunAjaran.NamaTahun != "2026/2027" {
		t.Errorf("tahun_ajaran.nama_tahun: mendapat %q, diharapkan '2026/2027'", results[0].TahunAjaran.NamaTahun)
	}
}

func TestGetRaporKeseharianMasalHandler_InvalidKelasID(t *testing.T) {
	database.SetupTestDB()

	req, _ := http.NewRequest("GET", "/api/rapor-masal/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"kelas_id": "abc"})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetRaporKeseharianMasalHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusBadRequest)
	}
}

func TestGetRaporKeseharianMasalHandler_NoActiveTA(t *testing.T) {
	db := database.SetupTestDB()
	db.Where("status = ?", "Active").Delete(&models.TahunAjaran{})

	req, _ := http.NewRequest("GET", "/api/rapor-masal/1", nil)
	req = mux.SetURLVars(req, map[string]string{"kelas_id": "1"})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetRaporKeseharianMasalHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusBadRequest)
	}
}
