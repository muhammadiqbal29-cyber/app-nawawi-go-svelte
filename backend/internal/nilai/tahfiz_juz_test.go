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

func TestNormalizeJuzSelectionList(t *testing.T) {
	ints, str, err := normalizeJuzSelectionList(" 30 , 29, 30 , 28 ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if str != "28,29,30" {
		t.Fatalf("expected '28,29,30', got %q", str)
	}
	if len(ints) != 3 || ints[0] != 28 || ints[2] != 30 {
		t.Fatalf("unexpected slice: %v", ints)
	}

	if _, _, err := normalizeJuzSelectionList(" , "); err == nil {
		t.Fatal("expected error for empty juz list")
	}
	if _, _, err := normalizeJuzSelectionList("31"); err == nil {
		t.Fatal("expected error for juz > 30")
	}
	if _, _, err := normalizeJuzSelectionList("0"); err == nil {
		t.Fatal("expected error for juz < 1")
	}
}

func TestSetJuzTahfizV2AndRecalculation(t *testing.T) {
	database.SetupTestDB()

	ta := models.TahunAjaran{TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	database.DB.Create(&ta)
	sem := models.Semester{TipeSemester: "Ganjil", StatusAktif: true, TahunAjaranID: ta.ID}
	database.DB.Create(&sem)

	sekolah := models.Sekolah{NamaSekolah: "SMP Test"}
	database.DB.Create(&sekolah)

	kelas := models.Kelas{SekolahID: sekolah.ID, NamaKelas: "VII A"}
	database.DB.Create(&kelas)

	siswa := models.Siswa{NamaLengkap: "Abas Akbar", SekolahID: sekolah.ID}
	database.DB.Create(&siswa)

	riwayat := models.RiwayatKelas{SiswaID: siswa.ID, SekolahID: sekolah.ID, KelasID: &kelas.ID, TahunAjaranID: ta.ID, Rombel: "A"}
	database.DB.Create(&riwayat)

	// Seed 2 surahs in Juz 29 and 3 surahs in Juz 30
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolah.ID, NamaMateri: "Al-Mulk", Juz: 29, Urutan: 1, Aktif: true})
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolah.ID, NamaMateri: "Al-Qalam", Juz: 29, Urutan: 2, Aktif: true})
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolah.ID, NamaMateri: "An-Naba", Juz: 30, Urutan: 3, Aktif: true})
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolah.ID, NamaMateri: "An-Nazi'at", Juz: 30, Urutan: 4, Aktif: true})
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolah.ID, NamaMateri: "Abasa", Juz: 30, Urutan: 5, Aktif: true})

	siswaIDStr := strconv.Itoa(siswa.ID)

	// 1. Set Juz 30 for semester exam
	payload := `{"juz_yang_diujikan":"30","jenis_penilaian":"semester"}`
	req := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2/juz", bytes.NewBufferString(payload))
	req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaIDStr})
	rr := httptest.NewRecorder()
	SetJuzTahfizV2Handler(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rr.Code, rr.Body.String())
	}

	var resp struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}
	if resp.Nilai.JuzYangDiujikan != "30" {
		t.Fatalf("expected juz_yang_diujikan='30', got %q", resp.Nilai.JuzYangDiujikan)
	}
	if resp.Nilai.PembaginYangDigunakan != 0 {
		t.Fatalf("expected pembagi=0 (follow submitted surahs) for semester tahfiz, got %d", resp.Nilai.PembaginYangDigunakan)
	}

	// 2. Autosave 1 surah in Juz 30 (score 90, 90, 90 -> total 270) -> divided by 1 submitted surah = 90
	detailPayload := `{"jenis_penilaian":"semester","nama_materi":"An-Naba","juz":30,"urutan":3,"skor_kelancaran":90,"skor_tajwid":90,"skor_makharijul_huruf":90}`
	req2 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2/detail", bytes.NewBufferString(detailPayload))
	req2 = mux.SetURLVars(req2, map[string]string{"siswa_id": siswaIDStr})
	rr2 := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailV2Handler(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("autosave expected 200 OK, got %d: %s", rr2.Code, rr2.Body.String())
	}
	var resp2 struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	_ = json.Unmarshal(rr2.Body.Bytes(), &resp2)
	if resp2.Nilai.JumlahMateri != 1 || resp2.Nilai.PembaginYangDigunakan != 0 || resp2.Nilai.NilaiAkhir != 90 {
		t.Fatalf("expected jumlah_materi=1, pembagi=0, nilai_akhir=90, got jumlah=%d pembagi=%d nilai=%v",
			resp2.Nilai.JumlahMateri, resp2.Nilai.PembaginYangDigunakan, resp2.Nilai.NilaiAkhir)
	}

	// 2b. Autosave 2nd surah in Juz 30 (score 60, 60, 60 -> total 180) -> (450 / 3) / 2 = 75
	detailPayload2 := `{"jenis_penilaian":"semester","nama_materi":"An-Nazi'at","juz":30,"urutan":4,"skor_kelancaran":60,"skor_tajwid":60,"skor_makharijul_huruf":60}`
	req2b := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2/detail", bytes.NewBufferString(detailPayload2))
	req2b = mux.SetURLVars(req2b, map[string]string{"siswa_id": siswaIDStr})
	rr2b := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailV2Handler(rr2b, req2b)
	if rr2b.Code != http.StatusOK {
		t.Fatalf("autosave 2nd surah expected 200 OK, got %d: %s", rr2b.Code, rr2b.Body.String())
	}
	var resp2b struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	_ = json.Unmarshal(rr2b.Body.Bytes(), &resp2b)
	if resp2b.Nilai.JumlahMateri != 2 || resp2b.Nilai.TotalPoin != 450 || resp2b.Nilai.NilaiAkhir != 75 {
		t.Fatalf("expected jumlah_materi=2, total_poin=450, nilai_akhir=75, got jumlah=%d poin=%d nilai=%v",
			resp2b.Nilai.JumlahMateri, resp2b.Nilai.TotalPoin, resp2b.Nilai.NilaiAkhir)
	}

	// 3. Reject overriding kelulusan juz via student endpoint
	kelulusanPayload := `{"juz_yang_diujikan":"30","jenis_penilaian":"kelulusan"}`
	req3 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2/juz", bytes.NewBufferString(kelulusanPayload))
	req3 = mux.SetURLVars(req3, map[string]string{"siswa_id": siswaIDStr})
	rr3 := httptest.NewRecorder()
	SetJuzTahfizV2Handler(rr3, req3)
	if rr3.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 BadRequest for kelulusan override, got %d", rr3.Code)
	}

	// 4. Unified SetJuzTahfizHandler normalizes juz without overriding divisor
	payloadV1 := `{"juz_yang_diujikan":"30,29","jenis_penilaian":"semester"}`
	req4 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz/juz", bytes.NewBufferString(payloadV1))
	req4 = mux.SetURLVars(req4, map[string]string{"siswa_id": siswaIDStr})
	rr4 := httptest.NewRecorder()
	SetJuzTahfizHandler(rr4, req4)
	if rr4.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rr4.Code, rr4.Body.String())
	}
	var resp4 struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	_ = json.Unmarshal(rr4.Body.Bytes(), &resp4)
	if resp4.Nilai.JuzYangDiujikan != "29,30" {
		t.Fatalf("expected sorted '29,30', got %q", resp4.Nilai.JuzYangDiujikan)
	}
	if resp4.Nilai.PembaginYangDigunakan != 0 {
		t.Fatalf("expected pembagi=0 for semester tahfiz, got %d", resp4.Nilai.PembaginYangDigunakan)
	}

	// 5. Simulate legacy stale semester divisor snapshot (e.g. 3) and verify GET + Repair fix it
	if err := database.DB.Model(&models.NilaiTahfiz{}).
		Where("id = ?", resp2b.Nilai.ID).
		Updates(map[string]interface{}{"pembagin_yang_digunakan": 3, "nilai_akhir": 50}).Error; err != nil {
		t.Fatalf("failed to seed stale divisor: %v", err)
	}
	reqGet := httptest.NewRequest("GET", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2?jenis_penilaian=semester", nil)
	reqGet = mux.SetURLVars(reqGet, map[string]string{"siswa_id": siswaIDStr})
	rrGet := httptest.NewRecorder()
	GetNilaiTahfizV2BySiswaHandler(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("GET expected 200 OK, got %d: %s", rrGet.Code, rrGet.Body.String())
	}
	var getResp struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	_ = json.Unmarshal(rrGet.Body.Bytes(), &getResp)
	if getResp.Nilai.PembaginYangDigunakan != 0 || getResp.Nilai.NilaiAkhir != 75 {
		t.Fatalf("expected GET auto-repair pembagi=0 and nilai_akhir=75, got pembagi=%d nilai=%v",
			getResp.Nilai.PembaginYangDigunakan, getResp.Nilai.NilaiAkhir)
	}

	// Verify startup bulk repair helper also fixes stale semester rows
	if err := database.DB.Model(&models.NilaiTahfiz{}).
		Where("id = ?", resp4.Nilai.ID).
		Update("pembagin_yang_digunakan", 5).Error; err != nil {
		t.Fatalf("failed to seed stale divisor: %v", err)
	}
	if err := RepairSemesterTahfizDivisors(database.DB); err != nil {
		t.Fatalf("RepairSemesterTahfizDivisors failed: %v", err)
	}
	var repaired models.NilaiTahfiz
	if err := database.DB.First(&repaired, resp4.Nilai.ID).Error; err != nil {
		t.Fatalf("failed to reload repaired header: %v", err)
	}
	if repaired.PembaginYangDigunakan != 0 {
		t.Fatalf("expected repaired pembagi=0, got %d", repaired.PembaginYangDigunakan)
	}

	// 6. Explicit zero (0) entered by teacher on a surah MUST stay saved, count in divisor, and appear in GET
	zeroDetailV2 := `{"jenis_penilaian":"semester","nama_materi":"Abasa","juz":30,"urutan":5,"skor_kelancaran":0,"skor_tajwid":0,"skor_makharijul_huruf":0}`
	reqZeroV2 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2/detail", bytes.NewBufferString(zeroDetailV2))
	reqZeroV2 = mux.SetURLVars(reqZeroV2, map[string]string{"siswa_id": siswaIDStr})
	rrZeroV2 := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailV2Handler(rrZeroV2, reqZeroV2)
	if rrZeroV2.Code != http.StatusOK {
		t.Fatalf("autosave explicit zero expected 200, got %d: %s", rrZeroV2.Code, rrZeroV2.Body.String())
	}

	reqGetAfterZero := httptest.NewRequest("GET", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahfiz-v2?jenis_penilaian=semester", nil)
	reqGetAfterZero = mux.SetURLVars(reqGetAfterZero, map[string]string{"siswa_id": siswaIDStr})
	rrGetAfterZero := httptest.NewRecorder()
	GetNilaiTahfizV2BySiswaHandler(rrGetAfterZero, reqGetAfterZero)
	if rrGetAfterZero.Code != http.StatusOK {
		t.Fatalf("GET after zero expected 200, got %d", rrGetAfterZero.Code)
	}
	var zeroGetResp struct {
		Nilai   models.NilaiTahfiz         `json:"nilai"`
		Details []models.NilaiTahfizDetail `json:"details"`
	}
	_ = json.Unmarshal(rrGetAfterZero.Body.Bytes(), &zeroGetResp)
	// 3 submitted surahs: 270 + 180 + 0 = 450; (450 / 300 * 100) / 3 = 50
	if zeroGetResp.Nilai.JumlahMateri != 3 || zeroGetResp.Nilai.NilaiAkhir != 50 {
		t.Fatalf("expected jumlah_materi=3 (including explicit 0 surah) and nilai_akhir=50, got jumlah=%d nilai=%v",
			zeroGetResp.Nilai.JumlahMateri, zeroGetResp.Nilai.NilaiAkhir)
	}
	if len(zeroGetResp.Details) != 3 {
		t.Fatalf("expected 3 details in rapor (including explicit 0 surah), got %d", len(zeroGetResp.Details))
	}
	foundAbasaZero := false
	for _, d := range zeroGetResp.Details {
		if d.NamaMateri == "Abasa" && d.StatusSetor == "selesai" && d.TotalPoin == 0 {
			foundAbasaZero = true
		}
	}
	if !foundAbasaZero {
		t.Fatalf("expected explicit 0 surah Abasa to remain selesai in details, got %+v", zeroGetResp.Details)
	}

	// SD-style 5-indicator school explicit zero surah only -> jumlah_materi=1, nilai_akhir=0, detail retained with 5 snapshot rows
	sekolahSD := models.Sekolah{NamaSekolah: "SD Test", NPSN: "SD-001", Jenjang: "SD", Fitur: `["input_tahfiz"]`}
	database.DB.Create(&sekolahSD)
	kelasSD := models.Kelas{SekolahID: sekolahSD.ID, NamaKelas: "I A"}
	database.DB.Create(&kelasSD)
	siswaSD := models.Siswa{NamaLengkap: "Zaid SD", NIS: "SD-NIS-1", SekolahID: sekolahSD.ID}
	database.DB.Create(&siswaSD)
	database.DB.Create(&models.RiwayatKelas{SiswaID: siswaSD.ID, SekolahID: sekolahSD.ID, KelasID: &kelasSD.ID, TahunAjaranID: ta.ID, Rombel: "A"})
	database.DB.Create(&models.MateriTahfiz{SekolahID: sekolahSD.ID, NamaMateri: "An-Naba", Juz: 30, Urutan: 1, Aktif: true})

	siswaSDStr := strconv.Itoa(siswaSD.ID)
	zeroDetailV1 := `{"jenis_penilaian":"semester","nama_materi":"An-Naba","juz":30,"urutan":1,"skor_hafalan":0,"skor_kelancaran":0,"skor_mad":0,"skor_tajwid":0,"skor_makharijul_huruf":0}`
	reqZeroV1 := httptest.NewRequest("POST", "/api/guru/siswa/"+siswaSDStr+"/nilai-tahfiz/detail", bytes.NewBufferString(zeroDetailV1))
	reqZeroV1 = mux.SetURLVars(reqZeroV1, map[string]string{"siswa_id": siswaSDStr})
	rrZeroV1 := httptest.NewRecorder()
	AutosaveNilaiTahfizDetailHandler(rrZeroV1, reqZeroV1)
	if rrZeroV1.Code != http.StatusOK {
		t.Fatalf("autosave explicit zero SD expected 200, got %d: %s", rrZeroV1.Code, rrZeroV1.Body.String())
	}
	var v1ZeroResp struct {
		Nilai models.NilaiTahfiz `json:"nilai"`
	}
	_ = json.Unmarshal(rrZeroV1.Body.Bytes(), &v1ZeroResp)
	if v1ZeroResp.Nilai.JumlahMateri != 1 || v1ZeroResp.Nilai.NilaiAkhir != 0 {
		t.Fatalf("expected SD jumlah_materi=1 and nilai_akhir=0, got jumlah=%d nilai=%v",
			v1ZeroResp.Nilai.JumlahMateri, v1ZeroResp.Nilai.NilaiAkhir)
	}
	var v1Details []models.NilaiTahfizDetail
	database.DB.Preload("Skors").Where("nilai_tahfiz_id = ?", v1ZeroResp.Nilai.ID).Find(&v1Details)
	if len(v1Details) != 1 || v1Details[0].StatusSetor != "selesai" || len(v1Details[0].Skors) != 5 {
		t.Fatalf("expected SD explicit zero surah preserved as selesai with 5 indicator snapshots, got %+v", v1Details)
	}
}
