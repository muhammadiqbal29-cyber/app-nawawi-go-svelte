package nilai

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestUnifiedCalculator_CustomWeightsAndMixedSnapshotBuckets(t *testing.T) {
	kriteria := models.GetDefaultKriteria()

	// Surah 1: 3 indikator lama (maks 300), total poin 240 -> 80.0
	// Surah 2: 3 indikator berbobot custom 40/30/30 (maks 100), total poin 90 -> 90.0
	// Rata-rata ternormalisasi: (80 + 90) / 2 = 85.0
	jml, totPoin, totMaks, akhir, pred := calculateUnifiedHeaderFromDetails([]detailHeaderInput{
		{TotalPoin: 240, TotalMaksPoin: 300, StatusSetor: "selesai"},
		{TotalPoin: 90, TotalMaksPoin: 100, StatusSetor: "selesai"},
		{TotalPoin: 10, TotalMaksPoin: 100, StatusSetor: "draft"}, // draft tidak ikut pembagi
	}, 0, false, 3, kriteria)

	if jml != 2 || totPoin != 330 || totMaks != 400 || akhir != 85 {
		t.Fatalf("unexpected mixed-snapshot result: jml=%d poin=%d maks=%d akhir=%v", jml, totPoin, totMaks, akhir)
	}
	if pred == "" {
		t.Fatal("expected non-empty predikat")
	}
}

func TestUnifiedAutosave_MidSemesterIndicatorChangePreservesExistingSnapshot(t *testing.T) {
	database.SetupTestDB()

	ta := models.TahunAjaran{TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	database.DB.Create(&ta)
	sem := models.Semester{TipeSemester: "Ganjil", StatusAktif: true, TahunAjaranID: ta.ID}
	database.DB.Create(&sem)

	sekolah := models.Sekolah{NamaSekolah: "SMA Nawawi", NPSN: "SMA-SNAP-1", Jenjang: "SMA"}
	database.DB.Create(&sekolah)
	kelas := models.Kelas{SekolahID: sekolah.ID, NamaKelas: "X A"}
	database.DB.Create(&kelas)
	siswa := models.Siswa{NamaLengkap: "Umar", NIS: "SMA-001", SekolahID: sekolah.ID}
	database.DB.Create(&siswa)
	database.DB.Create(&models.RiwayatKelas{SiswaID: siswa.ID, SekolahID: sekolah.ID, KelasID: &kelas.ID, TahunAjaranID: ta.ID, Rombel: "A"})

	// Indikator awal SMA: Kelancaran (0..100), Tajwid (0..100) => total maks 200
	ind1 := models.IndikatorTahfiz{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 100, Urutan: 1, Aktif: true}
	ind2 := models.IndikatorTahfiz{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 100, Urutan: 2, Aktif: true}
	database.DB.Create(&ind1)
	database.DB.Create(&ind2)

	siswaStr := strconv.Itoa(siswa.ID)

	// 1. Nilai Surah 1 (An-Naba) memakai indikator awal (160 / 200 = 80%)
	payload1, _ := json.Marshal(map[string]interface{}{
		"jenis_penilaian": "semester",
		"nama_materi":     "An-Naba",
		"juz":             30,
		"urutan":          1,
		"skors": []map[string]interface{}{
			{"indikator_id": ind1.ID, "kode_indikator": "kelancaran", "skor": 80},
			{"indikator_id": ind2.ID, "kode_indikator": "tajwid", "skor": 80},
		},
	})
	req1 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tahfiz/detail", bytes.NewBuffer(payload1))
	req1 = mux.SetURLVars(req1, map[string]string{"siswa_id": siswaStr})
	rr1 := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailHandler(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("expected 200 saving surah 1, got %d: %s", rr1.Code, rr1.Body.String())
	}

	// 2. Tengah semester Admin mengubah bobot indikator & menambah indikator baru: Kelancaran maks 40, Tajwid maks 30, Adab maks 30
	database.DB.Model(&ind1).Update("skor_maks", 40)
	database.DB.Model(&ind2).Update("skor_maks", 30)
	ind3 := models.IndikatorTahfiz{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "adab", Nama: "Adab", SkorMin: 0, SkorMaks: 30, Urutan: 3, Aktif: true}
	database.DB.Create(&ind3)

	// Validasi skor > 40 pada indikator Kelancaran yang baru harus ditolak (400)
	badPayload, _ := json.Marshal(map[string]interface{}{
		"jenis_penilaian": "semester",
		"nama_materi":     "Abasa",
		"juz":             30,
		"urutan":          2,
		"skors": []map[string]interface{}{
			{"indikator_id": ind1.ID, "skor": 90},
			{"indikator_id": ind2.ID, "skor": 25},
			{"indikator_id": ind3.ID, "skor": 25},
		},
	})
	reqBad := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tahfiz/detail", bytes.NewBuffer(badPayload))
	reqBad = mux.SetURLVars(reqBad, map[string]string{"siswa_id": siswaStr})
	rrBad := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailHandler(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when score exceeds new max 40, got %d", rrBad.Code)
	}

	// 3. Simpan Surah 2 (Abasa) dengan bobot baru 40/30/30 -> 36 + 27 + 27 = 90 / 100 = 90%
	payload2, _ := json.Marshal(map[string]interface{}{
		"jenis_penilaian": "semester",
		"nama_materi":     "Abasa",
		"juz":             30,
		"urutan":          2,
		"skors": []map[string]interface{}{
			{"indikator_id": ind1.ID, "skor": 36},
			{"indikator_id": ind2.ID, "skor": 27},
			{"indikator_id": ind3.ID, "skor": 27},
		},
	})
	req2 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tahfiz/detail", bytes.NewBuffer(payload2))
	req2 = mux.SetURLVars(req2, map[string]string{"siswa_id": siswaStr})
	rr2 := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailHandler(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 saving surah 2, got %d: %s", rr2.Code, rr2.Body.String())
	}

	var resp2 struct {
		Nilai   models.NilaiTahfiz         `json:"nilai"`
		Details []models.NilaiTahfizDetail `json:"details"`
	}
	_ = json.Unmarshal(rr2.Body.Bytes(), &resp2)
	// Rata-rata nilai_persen: (80 + 90) / 2 = 85
	if resp2.Nilai.NilaiAkhir != 85 {
		t.Fatalf("expected combined nilai_akhir=85 across snapshots, got %v", resp2.Nilai.NilaiAkhir)
	}

	// Pastikan Surah 1 tetap mempertahankan snapshot TotalMaksPoin=200 & 2 indikator lama
	for _, d := range resp2.Details {
		if d.NamaMateri == "An-Naba" {
			if d.TotalMaksPoin != 200 || len(d.Skors) != 2 || d.Skors[0].SkorMaks != 100 || *d.Skors[0].Skor != 80 {
				t.Fatalf("expected An-Naba historical snapshot intact (maks=200, skor=80), got maks=%d skors=%+v", d.TotalMaksPoin, d.Skors)
			}
		}
		if d.NamaMateri == "Abasa" {
			if d.TotalMaksPoin != 100 || len(d.Skors) != 3 || d.NilaiPersen != 90 {
				t.Fatalf("expected Abasa new snapshot (maks=100, 3 skors, 90%%), got maks=%d len=%d persen=%v", d.TotalMaksPoin, len(d.Skors), d.NilaiPersen)
			}
		}
	}
}
