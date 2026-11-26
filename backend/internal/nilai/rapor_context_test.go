package nilai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestSingleRaporHandlersIncludeStudentAndPeriodMetadata(t *testing.T) {
	database.SetupTestDB()

	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	database.DB.Create(&ta)
	sem := models.Semester{TipeSemester: "Ganjil", StatusAktif: true, TahunAjaranID: ta.ID}
	database.DB.Create(&sem)

	sekolah := models.Sekolah{NamaSekolah: "SMP Test"}
	database.DB.Create(&sekolah)
	kelas := models.Kelas{SekolahID: sekolah.ID, Tingkat: "VII", NamaKelas: "VII (Tujuh)"}
	database.DB.Create(&kelas)
	siswa := models.Siswa{NamaLengkap: "Zaid Abdullah", NIS: "24001", NISN: "0123456789", SekolahID: sekolah.ID, JenisKelamin: "L", Status: "Aktif"}
	database.DB.Create(&siswa)
	database.DB.Create(&models.RiwayatKelas{SiswaID: siswa.ID, SekolahID: sekolah.ID, KelasID: &kelas.ID, TahunAjaranID: ta.ID, Rombel: "A", StatusAkhir: "Aktif"})

	cases := []struct {
		name    string
		url     string
		handler http.HandlerFunc
	}{
		{"Tahfiz V1", "/api/guru/siswa/1/nilai-tahfiz?sekolah_id=1", GetNilaiTahfizBySiswaHandler},
		{"Tahfiz V2", "/api/guru/siswa/1/nilai-tahfiz-v2?sekolah_id=1", GetNilaiTahfizV2BySiswaHandler},
		{"Tasmi V1", "/api/guru/siswa/1/nilai-tasmi?sekolah_id=1", GetNilaiTasmiBySiswaHandler},
		{"Tasmi V2", "/api/guru/siswa/1/nilai-tasmi-v2?sekolah_id=1", GetNilaiTasmiV2BySiswaHandler},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tc.url, nil)
			req = mux.SetURLVars(req, map[string]string{"siswa_id": "1"})
			rr := httptest.NewRecorder()
			tc.handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("expected 200, got %d (%s)", rr.Code, rr.Body.String())
			}

			var body struct {
				Siswa       models.Siswa       `json:"siswa"`
				Kelas       models.Kelas       `json:"kelas"`
				Riwayat     models.RiwayatKelas `json:"riwayat"`
				Semester    models.Semester    `json:"semester"`
				TahunAjaran models.TahunAjaran `json:"tahun_ajaran"`
			}
			if err := json.Unmarshal(rr.Body.Bytes(), &body); err != nil {
				t.Fatalf("unmarshal failed: %v", err)
			}
			if body.Siswa.NIS != "24001" || body.Siswa.NISN != "0123456789" {
				t.Errorf("unexpected siswa metadata: %+v", body.Siswa)
			}
			if body.Kelas.NamaKelas != "VII (Tujuh)" || body.Riwayat.Rombel != "A" {
				t.Errorf("unexpected kelas/riwayat metadata: %+v / %+v", body.Kelas, body.Riwayat)
			}
			if body.Semester.TipeSemester != "Ganjil" || body.TahunAjaran.NamaTahun != "2026/2027" {
				t.Errorf("unexpected semester/ta metadata: %+v / %+v", body.Semester, body.TahunAjaran)
			}
		})
	}
}
