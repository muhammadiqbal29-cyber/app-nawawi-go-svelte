package nilai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/konfigurasiTahsin"
	"siakad-nawawi-be/internal/logger"
	"siakad-nawawi-be/internal/models"
)

func setupTahsinTestDB() (models.Sekolah, models.TahunAjaran, models.Semester, models.Kelas, models.Siswa) {
	database.SetupTestDB()

	sekolah := models.Sekolah{NamaSekolah: "SMP Islam Imam Nawawi", LogoBase64: "large-logo-payload"}
	database.DB.Create(&sekolah)

	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	database.DB.Create(&ta)

	sem := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Ganjil", StatusAktif: true}
	database.DB.Create(&sem)

	kelas := models.Kelas{SekolahID: sekolah.ID, NamaKelas: "VII A", Tingkat: "VII", TingkatLevel: 1}
	database.DB.Create(&kelas)

	siswa := models.Siswa{
		SekolahID:   sekolah.ID,
		NamaLengkap: "Ahmad Fulan",
		NISN:        "1234567890",
	}
	database.DB.Create(&siswa)

	riwayat := models.RiwayatKelas{
		SiswaID:       siswa.ID,
		KelasID:       &kelas.ID,
		SekolahID:     sekolah.ID,
		TahunAjaranID: ta.ID,
		Rombel:        "A",
	}
	database.DB.Create(&riwayat)

	return sekolah, ta, sem, kelas, siswa
}

func withAdminContextTahsin(req *http.Request) *http.Request {
	ctx := context.WithValue(req.Context(), "role", "admin")
	return req.WithContext(ctx)
}

func TestGetNilaiTahsinBySiswaHandler(t *testing.T) {
	sekolah, ta, sem, _, siswa := setupTahsinTestDB()

	url := "/api/guru/siswa/" + strconv.Itoa(siswa.ID) + "/nilai-tahsin?tahun_ajaran_id=" + strconv.Itoa(ta.ID) + "&semester_id=" + strconv.Itoa(sem.ID)
	req, _ := http.NewRequest("GET", url, nil)
	req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	req = withAdminContextTahsin(req)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetNilaiTahsinBySiswaHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Status code diharapkan %d, didapat %d, body: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	var res map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("Gagal unmarshal response: %v", err)
	}

	// Indikator list dan jilid list harus terisi dari default template
	jilids, ok := res["jilid_list"].([]interface{})
	if !ok || len(jilids) != 6 {
		t.Errorf("Diharapkan 6 jilid, didapat %v", len(jilids))
	}
	sekolahResp, ok := res["sekolah"].(map[string]interface{})
	if !ok || sekolahResp["logo_base64"] != "" {
		t.Fatalf("logo sekolah harus kosong tanpa opt-in: %+v", res["sekolah"])
	}

	includeReq, _ := http.NewRequest("GET", url+"&include_logo=1", nil)
	includeReq = mux.SetURLVars(includeReq, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	includeReq = withAdminContextTahsin(includeReq)
	includeRR := httptest.NewRecorder()
	handler.ServeHTTP(includeRR, includeReq)
	var includeResp map[string]interface{}
	if err := json.Unmarshal(includeRR.Body.Bytes(), &includeResp); err != nil {
		t.Fatalf("Gagal unmarshal response include_logo: %v", err)
	}
	includeSchool, ok := includeResp["sekolah"].(map[string]interface{})
	if !ok || includeSchool["logo_base64"] != sekolah.LogoBase64 {
		t.Fatalf("include_logo harus mengembalikan logo sekolah: %+v", includeResp["sekolah"])
	}
}

func TestAutosaveNilaiTahsinDetailHandler_V1(t *testing.T) {
	sekolah, ta, sem, _, siswa := setupTahsinTestDB()
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID:      sekolah.ID,
		TahunAjaranID:  ta.ID,
		JenisPenilaian: "kelulusan",
		TahsinSkorMin:  1,
		TahsinSkorMaks: 5,
		Aktif:          true,
	})

	// Test 1: Simpan nilai valid 1-5
	skor5 := 4
	payload := tahsinDetailPayload{
		TahunAjaranID:  ta.ID,
		SemesterID:     sem.ID,
		JenisPenilaian: "semester",
		MataPelajaran:  "Tahsin",
		Jilid:          5,
		Kode:           "J5.1",
		Indikator:      "Membaca alif lam qamariyah dengan benar.",
		Urutan:         1,
		Nilai:          &skor5,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin/detail", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	req = withAdminContextTahsin(req)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(AutosaveNilaiTahsinDetailHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Autosave V1 diharapkan 200, didapat %d, body: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	_ = json.Unmarshal(rr.Body.Bytes(), &resp)
	headerMap, ok := resp["header"].(map[string]interface{})
	if !ok {
		t.Fatalf("Header tidak ditemukan dalam response")
	}
	if headerMap["nilai_akhir"].(float64) != 80 {
		t.Errorf("Nilai akhir V1 ternormalisasi diharapkan 80, didapat %v", headerMap["nilai_akhir"])
	}
	if headerMap["predikat"].(string) != "جَيِّد جِدًّا" {
		t.Errorf("Predikat V1 skor 80 diharapkan 'جَيِّد جِدًّا', didapat %v", headerMap["predikat"])
	}

	// Test 2: Simpan nilai di luar rentang 1-5 di V1 -> harus 400
	skorInvalid := 10
	payloadInvalid := payload
	payloadInvalid.Nilai = &skorInvalid
	bodyInvalid, _ := json.Marshal(payloadInvalid)

	reqInvalid, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin/detail", bytes.NewBuffer(bodyInvalid))
	reqInvalid = mux.SetURLVars(reqInvalid, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	reqInvalid = withAdminContextTahsin(reqInvalid)
	rrInvalid := httptest.NewRecorder()

	handler.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Errorf("Skor 10 di V1 diharapkan return 400, didapat %d", rrInvalid.Code)
	}
}

func TestAutosaveNilaiTahsinDetailV2Handler_V2(t *testing.T) {
	_, ta, sem, _, siswa := setupTahsinTestDB()

	// Test 1: Simpan nilai valid 1-100 di V2
	skor85 := 85
	payload := tahsinDetailPayload{
		TahunAjaranID:  ta.ID,
		SemesterID:     sem.ID,
		JenisPenilaian: "semester",
		MataPelajaran:  "Tahsin",
		Jilid:          5,
		Kode:           "J5.1",
		Indikator:      "Membaca alif lam qamariyah dengan benar.",
		Urutan:         1,
		Nilai:          &skor85,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin-v2/detail", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	req = withAdminContextTahsin(req)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(AutosaveNilaiTahsinDetailV2Handler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Autosave V2 diharapkan 200, didapat %d, body: %s", rr.Code, rr.Body.String())
	}

	var resp map[string]interface{}
	_ = json.Unmarshal(rr.Body.Bytes(), &resp)
	headerMap, ok := resp["header"].(map[string]interface{})
	if !ok {
		t.Fatalf("Header tidak ditemukan dalam response")
	}
	if headerMap["nilai_akhir"].(float64) != 85 {
		t.Errorf("Nilai akhir V2 diharapkan 85, didapat %v", headerMap["nilai_akhir"])
	}
	if headerMap["predikat"].(string) != "جَيِّد جِدًّا" {
		t.Errorf("Predikat V2 skor 85 diharapkan 'جَيِّد جِدًّا', didapat %v", headerMap["predikat"])
	}

	// Test 2: Simpan nilai di luar rentang 1-100 di V2 -> harus 400
	skorInvalid := 105
	payloadInvalid := payload
	payloadInvalid.Nilai = &skorInvalid
	bodyInvalid, _ := json.Marshal(payloadInvalid)

	reqInvalid, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin-v2/detail", bytes.NewBuffer(bodyInvalid))
	reqInvalid = mux.SetURLVars(reqInvalid, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	reqInvalid = withAdminContextTahsin(reqInvalid)
	rrInvalid := httptest.NewRecorder()

	handler.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Errorf("Skor 105 di V2 diharapkan return 400, didapat %d", rrInvalid.Code)
	}
}

func TestSaveTahsinJilidHandler(t *testing.T) {
	_, ta, sem, _, siswa := setupTahsinTestDB()

	payload := setJilidTahsinPayload{
		TahunAjaranID:  ta.ID,
		SemesterID:     sem.ID,
		JenisPenilaian: "semester",
		MataPelajaran:  "Tahsin",
		Jilid:          6,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin/jilid", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	req = withAdminContextTahsin(req)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(SaveTahsinJilidHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Save jilid diharapkan 200, didapat %d", rr.Code)
	}

	var header models.NilaiTahsin
	database.DB.Where("siswa_id = ?", siswa.ID).First(&header)
	if header.Jilid != 6 {
		t.Errorf("Jilid siswa diharapkan 6, didapat %d", header.Jilid)
	}
}

func TestGetNilaiTahsinMasalHandler(t *testing.T) {
	_, ta, sem, kelas, _ := setupTahsinTestDB()

	url := "/api/guru/kelas/" + strconv.Itoa(kelas.ID) + "/tahsin-masal?tahun_ajaran_id=" + strconv.Itoa(ta.ID) + "&semester_id=" + strconv.Itoa(sem.ID) + "&rombel=A"
	req, _ := http.NewRequest("GET", url, nil)
	req = mux.SetURLVars(req, map[string]string{"kelas_id": strconv.Itoa(kelas.ID)})
	req = withAdminContextTahsin(req)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetNilaiTahsinMasalHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Masal V1 status code diharapkan 200, didapat %d", rr.Code)
	}

	var list []map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &list); err != nil {
		t.Fatalf("Gagal unmarshal response masal: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("Jumlah siswa masal diharapkan 1, didapat %d", len(list))
	}
}

func TestAutosaveNilaiTahsinV2ConcurrentNoDuplicateOrDeadlock(t *testing.T) {
	sekolah, ta, sem, _, siswa := setupTahsinTestDB()
	_ = konfigurasiTahsin.EnsureDefaultTahsinTemplate(sekolah.ID)

	var indikators []models.IndikatorTahsin
	database.DB.Where("sekolah_id = ? AND jilid = ? AND aktif = ?", sekolah.ID, 3, true).
		Order("urutan ASC").
		Find(&indikators)
	if len(indikators) == 0 {
		t.Fatal("Indikator default jilid 3 tidak ditemukan")
	}

	handler := http.HandlerFunc(AutosaveNilaiTahsinDetailV2Handler)

	var wg sync.WaitGroup
	start := make(chan struct{})
	errCh := make(chan string, len(indikators)+2)

	for i, ind := range indikators {
		wg.Add(1)
		go func(idx int, item models.IndikatorTahsin) {
			defer wg.Done()
			<-start
			score := 80 + (idx % 20)
			payload := tahsinDetailPayload{
				TahunAjaranID:  ta.ID,
				SemesterID:     sem.ID,
				JenisPenilaian: "semester",
				MataPelajaran:  "Tahsin",
				Jilid:          3,
				Kode:           item.Kode,
				Indikator:      item.Indikator,
				Urutan:         item.Urutan,
				Nilai:          &score,
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin-v2/detail", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
			req = withAdminContextTahsin(req)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				errCh <- "status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
			}
		}(i, ind)
	}

	// Tambahkan tulis ganda konkuren pada indikator pertama untuk menguji atomic detail upsert
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		score := 95
		payload := tahsinDetailPayload{
			TahunAjaranID:  ta.ID,
			SemesterID:     sem.ID,
			JenisPenilaian: "semester",
			MataPelajaran:  "Tahsin",
			Jilid:          3,
			Kode:           indikators[0].Kode,
			Indikator:      indikators[0].Indikator,
			Urutan:         indikators[0].Urutan,
			Nilai:          &score,
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin-v2/detail", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "duplicate status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	close(start)
	wg.Wait()
	close(errCh)

	for errMsg := range errCh {
		t.Errorf("request konkuren gagal: %s", errMsg)
	}

	var headers []models.NilaiTahsin
	database.DB.Where("siswa_id = ?", siswa.ID).Find(&headers)
	if len(headers) != 1 {
		t.Fatalf("diharapkan tepat 1 header nilai_tahsin, didapat %d", len(headers))
	}
	if headers[0].JumlahIndikator != len(indikators) {
		t.Errorf("diharapkan jumlah_indikator = %d, didapat %d", len(indikators), headers[0].JumlahIndikator)
	}
	if headers[0].Jilid != 3 {
		t.Errorf("diharapkan jilid = 3, didapat %d", headers[0].Jilid)
	}
}

func TestResetAndMasalTahsinV2Consistency(t *testing.T) {
	sekolah, ta, sem, kelas, siswa := setupTahsinTestDB()
	_ = konfigurasiTahsin.EnsureDefaultTahsinTemplate(sekolah.ID)

	// Reset saat siswa belum punya header harus tetap 200 OK tanpa error
	resetBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem.ID,
		"jenis_penilaian": "semester",
		"mata_pelajaran":  "Tahsin",
	})
	reqReset, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin-v2/reset", bytes.NewBuffer(resetBody))
	reqReset = mux.SetURLVars(reqReset, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	reqReset = withAdminContextTahsin(reqReset)
	rrReset := httptest.NewRecorder()
	http.HandlerFunc(ResetNilaiTahsinV2Handler).ServeHTTP(rrReset, reqReset)
	if rrReset.Code != http.StatusOK {
		t.Fatalf("Reset kosong diharapkan 200, didapat %d: %s", rrReset.Code, rrReset.Body.String())
	}

	// Masal V2 endpoint
	url := "/api/guru/kelas/" + strconv.Itoa(kelas.ID) + "/tahsin-v2-masal?tahun_ajaran_id=" + strconv.Itoa(ta.ID) + "&semester_id=" + strconv.Itoa(sem.ID) + "&rombel=A"
	reqMasal, _ := http.NewRequest("GET", url, nil)
	reqMasal = mux.SetURLVars(reqMasal, map[string]string{"kelas_id": strconv.Itoa(kelas.ID)})
	reqMasal = withAdminContextTahsin(reqMasal)
	rrMasal := httptest.NewRecorder()
	http.HandlerFunc(GetNilaiTahsinV2MasalHandler).ServeHTTP(rrMasal, reqMasal)
	if rrMasal.Code != http.StatusOK {
		t.Fatalf("Masal V2 status code diharapkan 200, didapat %d: %s", rrMasal.Code, rrMasal.Body.String())
	}

	var list []map[string]interface{}
	if err := json.Unmarshal(rrMasal.Body.Bytes(), &list); err != nil {
		t.Fatalf("Gagal unmarshal response masal V2: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("Jumlah siswa masal V2 diharapkan 1, didapat %d", len(list))
	}
	inds, ok := list[0]["indikator_list"].([]interface{})
	if !ok || len(inds) == 0 {
		t.Errorf("indikator_list pada masal V2 seharusnya terisi")
	}
}

func TestTahsinWeightedScoringAndArabicPredicateBothScales(t *testing.T) {
	sekolah, ta, sem, _, siswa := setupTahsinTestDB()
	if err := database.EnsureDefaultTahsinForPeriod(database.DB, sekolah.ID, ta.ID, sem.ID); err != nil {
		t.Fatalf("gagal init tahsin: %v", err)
	}

	// Siapkan 4 indikator Jilid 3 dengan bobot 10%, 15%, 10%, 65%
	var j3Inds []models.IndikatorTahsin
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jilid = ?", sekolah.ID, ta.ID, sem.ID, 3).
		Order("urutan ASC, id ASC").Find(&j3Inds)
	if len(j3Inds) > 4 {
		extra := j3Inds[4:]
		database.DB.Delete(&extra)
		j3Inds = j3Inds[:4]
	} else {
		for len(j3Inds) < 4 {
			extra := models.IndikatorTahsin{
				SekolahID: sekolah.ID, TahunAjaranID: ta.ID, SemesterID: sem.ID,
				Jilid: 3, Kode: "J3.E" + strconv.Itoa(len(j3Inds)+1),
				Indikator: "Indikator J3 Tambahan", Urutan: len(j3Inds) + 1, Aktif: true,
			}
			database.DB.Create(&extra)
			j3Inds = append(j3Inds, extra)
		}
	}
	weights := []float64{10, 15, 10, 65}
	for i := range j3Inds {
		database.DB.Model(&j3Inds[i]).Update("bobot_persen", weights[i])
	}

	// Skala 1: input 1-5 (1, 1, 1, 5) -> 20%*10% + 20%*15% + 20%*10% + 100%*65% = 72.0 ("جَيِّد")
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID: sekolah.ID, TahunAjaranID: ta.ID, SemesterID: sem.ID,
		JenisPenilaian: JenisPenilaianKelulusan, Pembagi: 1, KriteriaPenilaian: models.EncodeKriteria(models.GetDefaultKriteria()),
		TahsinSkorMin: 1, TahsinSkorMaks: 5, Aktif: true,
	})

	siswaIDStr := strconv.Itoa(siswa.ID)
	skor1To5 := []int{1, 1, 1, 5}
	for i, ind := range j3Inds {
		v := skor1To5[i]
		body, _ := json.Marshal(map[string]interface{}{
			"siswa_id":        siswa.ID,
			"tahun_ajaran_id": ta.ID,
			"semester_id":     sem.ID,
			"jenis_penilaian": "semester",
			"mata_pelajaran":  "Tahsin",
			"jilid":           3,
			"kode":            ind.Kode,
			"indikator":       ind.Indikator,
			"urutan":          ind.Urutan,
			"nilai":           v,
		})
		req := httptest.NewRequest("PUT", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahsin/detail", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaIDStr})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		AutosaveNilaiTahsinDetailHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("autosave tahsin 1-5 ind %d failed (%d): %s", i, rr.Code, rr.Body.String())
		}
	}

	var h1 models.NilaiTahsin
	database.DB.Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", siswa.ID, sekolah.ID, ta.ID, sem.ID).First(&h1)
	if math.Abs(h1.NilaiAkhir-72.0) > 0.05 {
		t.Fatalf("expected weighted 1-5 nilai_akhir=72.0, got %.2f", h1.NilaiAkhir)
	}
	if h1.Predikat != "جَيِّد" {
		t.Fatalf("expected Arabic predikat جَيِّد for 72.0, got %q", h1.Predikat)
	}

	// Verifikasi GET endpoint menyertakan kriteria_penilaian & bobot_persen
	reqGet := httptest.NewRequest("GET", "/api/guru/siswa/"+siswaIDStr+"/nilai-tahsin?tahun_ajaran_id="+strconv.Itoa(ta.ID)+"&semester_id="+strconv.Itoa(sem.ID), nil)
	reqGet = mux.SetURLVars(reqGet, map[string]string{"siswa_id": siswaIDStr})
	reqGet = withAdminContextTahsin(reqGet)
	rrGet := httptest.NewRecorder()
	GetNilaiTahsinBySiswaHandler(rrGet, reqGet)
	var getResp map[string]interface{}
	_ = json.Unmarshal(rrGet.Body.Bytes(), &getResp)
	if _, ok := getResp["kriteria_penilaian"].([]interface{}); !ok {
		t.Fatalf("expected kriteria_penilaian in GET /nilai-tahsin response")
	}

	// Skala 2: siswa baru dengan skala 1-100 (100, 100, 100, 80) -> 35 + 52 = 87.0 ("جَيِّد جِدًّا")
	database.DB.Model(&models.KonfigurasiNilaiTahfiz{}).
		Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND jenis_penilaian = ?", sekolah.ID, ta.ID, sem.ID, JenisPenilaianKelulusan).
		Updates(map[string]interface{}{"tahsin_skor_min": 1, "tahsin_skor_maks": 100})

	var kelas models.Kelas
	database.DB.First(&kelas)
	siswa2 := models.Siswa{SekolahID: sekolah.ID, NamaLengkap: "Budi Santoso", NIS: "2026999", NISN: "9876543210"}
	database.DB.Create(&siswa2)
	database.DB.Create(&models.RiwayatKelas{
		SiswaID: siswa2.ID, KelasID: &kelas.ID, SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Rombel: "A",
	})
	siswa2IDStr := strconv.Itoa(siswa2.ID)

	skor1To100 := []int{100, 100, 100, 80}
	for i, ind := range j3Inds {
		v := skor1To100[i]
		body, _ := json.Marshal(map[string]interface{}{
			"siswa_id":        siswa2.ID,
			"tahun_ajaran_id": ta.ID,
			"semester_id":     sem.ID,
			"jenis_penilaian": "semester",
			"mata_pelajaran":  "Tahsin",
			"jilid":           3,
			"kode":            ind.Kode,
			"indikator":       ind.Indikator,
			"urutan":          ind.Urutan,
			"nilai":           v,
		})
		req := httptest.NewRequest("PUT", "/api/guru/siswa/"+siswa2IDStr+"/nilai-tahsin/detail", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": siswa2IDStr})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		AutosaveNilaiTahsinDetailHandler(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("autosave tahsin 1-100 ind %d failed (%d): %s", i, rr.Code, rr.Body.String())
		}
	}

	var h2 models.NilaiTahsin
	database.DB.Where("siswa_id = ? AND sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ?", siswa2.ID, sekolah.ID, ta.ID, sem.ID).First(&h2)
	if math.Abs(h2.NilaiAkhir-87.0) > 0.05 {
		t.Fatalf("expected weighted 1-100 nilai_akhir=87.0, got %.2f", h2.NilaiAkhir)
	}
	if h2.Predikat != "جَيِّد جِدًّا" {
		t.Fatalf("expected Arabic predikat جَيِّد جِدًّا for 87.0, got %q", h2.Predikat)
	}
}

func TestAutosaveAndSaveCatatanTahsinLogsActivity(t *testing.T) {
	sekolah, ta, sem, _, siswa := setupTahsinTestDB()
	user := models.User{Email: "guru-tahsin@test.id", Password: "x", Role: "guru"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	guru := models.Guru{UserID: user.ID, NamaLengkap: "Ustadzah Tahsin", StatusAktif: true, AksesSekolah: fmt.Sprintf(`{"%d":["paket_alquran"]}`, sekolah.ID)}
	if err := database.DB.Create(&guru).Error; err != nil {
		t.Fatalf("create guru: %v", err)
	}

	withGuruCtx := func(req *http.Request) *http.Request {
		ctx := context.WithValue(req.Context(), "role", "guru")
		ctx = context.WithValue(ctx, "user_id", user.ID)
		return req.WithContext(ctx)
	}

	jilidBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem.ID,
		"jenis_penilaian": "semester",
		"mata_pelajaran":  "Tahsin",
		"jilid":           2,
	})
	reqJ := httptest.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin/jilid", bytes.NewBuffer(jilidBody))
	reqJ = mux.SetURLVars(reqJ, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	reqJ = withGuruCtx(reqJ)
	rrJ := httptest.NewRecorder()
	SaveTahsinJilidHandler(rrJ, reqJ)
	if rrJ.Code != http.StatusOK {
		t.Fatalf("SaveTahsinJilidHandler failed (%d): %s", rrJ.Code, rrJ.Body.String())
	}

	catatanBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem.ID,
		"jenis_penilaian": "semester",
		"mata_pelajaran":  "Tahsin",
		"catatan":         "Bagus",
	})
	reqC := httptest.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahsin/catatan", bytes.NewBuffer(catatanBody))
	reqC = mux.SetURLVars(reqC, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
	reqC = withGuruCtx(reqC)
	rrC := httptest.NewRecorder()
	SaveCatatanTahsinHandler(rrC, reqC)
	if rrC.Code != http.StatusOK {
		t.Fatalf("SaveCatatanTahsinHandler failed (%d): %s", rrC.Code, rrC.Body.String())
	}

	if ok := logger.FlushAutosaveLogs(2 * time.Second); !ok {
		t.Fatalf("timeout waiting autosave logs flush")
	}

	var logs []models.LogAktivitasGuru
	if err := database.DB.Where("guru_id = ? AND modul = ?", guru.ID, "Penilaian Tahsin").Find(&logs).Error; err != nil {
		t.Fatalf("query tahsin logs: %v", err)
	}
	if len(logs) < 2 {
		t.Fatalf("expected at least 2 Penilaian Tahsin logs, got %d (%+v)", len(logs), logs)
	}
}
