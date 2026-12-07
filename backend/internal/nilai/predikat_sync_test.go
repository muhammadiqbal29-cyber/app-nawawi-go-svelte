package nilai

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestSyncSchoolPredikatsAndTasmiReadSync(t *testing.T) {
	setupTestDB()
	sekolahID, siswaID, userID := seedNilaiData()

	customKriteria := []models.KriteriaPenilaianItem{
		{Min: 100, Max: 100, Arab: "مُمْتَاز", Indo: "Mumtaz"},
		{Min: 90, Max: 99, Arab: "جَيِّد جِدًّا", Indo: "Jayyid Jiddan"},
		{Min: 70, Max: 89, Arab: "جَيِّد", Indo: "Jayyid"},
		{Min: 50, Max: 69, Arab: "مَقْبُول", Indo: "Maqbul"},
		{Min: 0, Max: 49, Arab: "رَاسِب", Indo: "Rasib"},
	}
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID:         sekolahID,
		TahunAjaranID:     1,
		JenisPenilaian:    "kelulusan",
		JuzKelulusan:      "30",
		Pembagi:           1,
		KriteriaPenilaian: models.EncodeKriteria(customKriteria),
		Aktif:             true,
	})

	// Tahap 1: 84.43 saved with stale predicate "جَيِّد جِدًّا" before config changed
	tahap1 := models.NilaiTasmi{
		SiswaID:        siswaID,
		SekolahID:      sekolahID,
		TahunAjaranID:  1,
		SemesterID:     1,
		JenisPenilaian: "semester",
		MataPelajaran:  "Ujian Tasmi",
		Tahap:          1,
		JuzYangDiujikan: "30",
		JumlahMateri:   37,
		NilaiAkhir:     84.43,
		Predikat:       "جَيِّد جِدًّا",
	}
	// Tahap 2: unscored row (JumlahMateri=0, NilaiAkhir=0) must remain empty
	tahap2 := models.NilaiTasmi{
		SiswaID:        siswaID,
		SekolahID:      sekolahID,
		TahunAjaranID:  1,
		SemesterID:     1,
		JenisPenilaian: "semester",
		MataPelajaran:  "Ujian Tasmi",
		Tahap:          2,
		JuzYangDiujikan: "30",
		JumlahMateri:   0,
		NilaiAkhir:     0,
		Predikat:       "",
	}
	// Tahap 3: intentional 0 score (JumlahMateri=1, NilaiAkhir=0) must become "رَاسِب"
	tahap3 := models.NilaiTasmi{
		SiswaID:        siswaID,
		SekolahID:      sekolahID,
		TahunAjaranID:  1,
		SemesterID:     1,
		JenisPenilaian: "semester",
		MataPelajaran:  "Ujian Tasmi",
		Tahap:          3,
		JuzYangDiujikan: "30",
		JumlahMateri:   1,
		NilaiAkhir:     0,
		Predikat:       "جَيِّد",
	}
	// Tahap 4: boundary decimal 89.60 rounds to 90 -> "جَيِّد جِدًّا"
	tahap4 := models.NilaiTasmi{
		SiswaID:        siswaID,
		SekolahID:      sekolahID,
		TahunAjaranID:  1,
		SemesterID:     1,
		JenisPenilaian: "semester",
		MataPelajaran:  "Ujian Tasmi",
		Tahap:          4,
		JuzYangDiujikan: "30",
		JumlahMateri:   10,
		NilaiAkhir:     89.60,
		Predikat:       "",
	}
	for _, item := range []*models.NilaiTasmi{&tahap1, &tahap2, &tahap3, &tahap4} {
		if err := database.DB.Create(item).Error; err != nil {
			t.Fatalf("failed to create NilaiTasmi tahap %d: %v", item.Tahap, err)
		}
	}

	siswaStr := strconv.Itoa(siswaID)
	req, _ := http.NewRequest("GET", "/api/guru/siswa/"+siswaStr+"/riwayat-tasmi?sekolah_id=1", nil)
	req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaStr})
	req = setGuruContext(req, userID)
	rr := httptest.NewRecorder()
	http.HandlerFunc(GetRiwayatTasmiBySiswaHandler).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 from GetRiwayatTasmiBySiswaHandler, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Riwayat []models.NilaiTasmi `json:"riwayat"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	byTahap := make(map[int]models.NilaiTasmi)
	for _, r := range resp.Riwayat {
		byTahap[r.Tahap] = r
	}

	if byTahap[1].NilaiAkhir != 84.43 {
		t.Fatalf("expected tahap 1 NilaiAkhir 84.43, got %v", byTahap[1].NilaiAkhir)
	}
	if byTahap[1].Predikat != "جَيِّد" {
		t.Fatalf("expected tahap 1 Predikat synced to Jayyid, got %q", byTahap[1].Predikat)
	}
	if byTahap[2].Predikat != "" {
		t.Fatalf("expected unscored tahap 2 Predikat empty, got %q", byTahap[2].Predikat)
	}
	if byTahap[3].Predikat != "رَاسِب" {
		t.Fatalf("expected intentional-zero tahap 3 Predikat Rasib, got %q", byTahap[3].Predikat)
	}
	if byTahap[4].Predikat != "جَيِّد جِدًّا" {
		t.Fatalf("expected 89.60 tahap 4 Predikat Jayyid Jiddan, got %q", byTahap[4].Predikat)
	}

	// Verify DB row was also updated so subsequent single-rapor reads match.
	var stored models.NilaiTasmi
	if err := database.DB.First(&stored, tahap1.ID).Error; err != nil {
		t.Fatalf("failed to reload tahap 1: %v", err)
	}
	if stored.Predikat != "جَيِّد" {
		t.Fatalf("expected persisted DB predikat 'جَيِّد', got %q", stored.Predikat)
	}
}
