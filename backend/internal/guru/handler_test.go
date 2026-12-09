package guru

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/xuri/excelize/v2"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func setupTestDB() {
	database.SetupTestDB()
}

func seedGuruData() (int, int) {
	user := models.User{
		Email:    "budi@test.com",
		Password: "pass",
		Role:     "guru",
	}
	database.DB.Create(&user)

	nik := "12345"
	nohp := "081234"
	guru := models.Guru{
		UserID:       int(user.ID),
		NamaLengkap:  "Budi",
		NIK:          &nik,
		NoHP:         &nohp,
		JamMasuk:     "07:00",
		JamPulang:    "15:00",
		AksesFitur:   "[]",
		AksesSekolah: `{"1": ["Tahfiz", "Diniyah"]}`,
	}
	err := database.DB.Create(&guru).Error
	if err != nil {
		panic(fmt.Sprintf("GURU CREATE ERROR: %v", err))
	}

	return int(user.ID), int(guru.ID)
}

func setGuruContext(req *http.Request, email string) *http.Request {
	ctx := context.WithValue(req.Context(), "email", email)
	ctx = context.WithValue(ctx, "role", "guru")
	return req.WithContext(ctx)
}

func TestGetAllGuruHandler(t *testing.T) {
	setupTestDB()
	seedGuruData()

	req, _ := http.NewRequest("GET", "/api/guru", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetAllGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}
}

func TestGetGuruHandler(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()

	req, _ := http.NewRequest("GET", fmt.Sprintf("/api/guru/%d", guruID), nil)
	req = mux.SetURLVars(req, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}

	reqInvalid, _ := http.NewRequest("GET", "/api/guru/abc", nil)
	reqInvalid = mux.SetURLVars(reqInvalid, map[string]string{"id": "abc"})
	rrInvalid := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Errorf("invalid id status code: mendapat %d, diharapkan %d", rrInvalid.Code, http.StatusBadRequest)
	}

	reqNotFound, _ := http.NewRequest("GET", "/api/guru/999", nil)
	reqNotFound = mux.SetURLVars(reqNotFound, map[string]string{"id": "999"})
	rrNotFound := httptest.NewRecorder()
	handler.ServeHTTP(rrNotFound, reqNotFound)
	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("not found status code: mendapat %d, diharapkan %d", rrNotFound.Code, http.StatusNotFound)
	}

	_ = guruID
}

func TestGetMeProfileHandler(t *testing.T) {
	setupTestDB()
	seedGuruData()

	req, _ := http.NewRequest("GET", "/api/guru/me/profile", nil)
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(GetMeProfileHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}
}

func TestCreateGuruHandler(t *testing.T) {
	setupTestDB()

	body := map[string]interface{}{
		"email":         "newguru@test.com",
		"password":      "pass123",
		"nama_lengkap":  "Guru Baru",
		"nik":           "98765",
		"no_hp":         "081111",
		"jam_masuk":     "07:00",
		"jam_pulang":    "15:00",
		"akses_fitur":   "[]",
		"akses_sekolah": "[]",
		"status_aktif":  true,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/api/guru", bytes.NewBuffer(bodyBytes))
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(CreateGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusCreated)
	}

	reqInvalid, _ := http.NewRequest("POST", "/api/guru", bytes.NewBufferString("{invalid"))
	rrInvalid := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Errorf("invalid json status code: mendapat %d, diharapkan %d", rrInvalid.Code, http.StatusBadRequest)
	}
}

func TestUpdateGuruHandler(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()

	body := map[string]interface{}{
		"email":        "budi_updated@test.com",
		"nama_lengkap": "Budi Updated",
		"status_aktif": true,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("PUT", fmt.Sprintf("/api/guru/%d", guruID), bytes.NewBuffer(bodyBytes))
	req = mux.SetURLVars(req, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(UpdateGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}

	reqInvalid, _ := http.NewRequest("PUT", "/api/guru/1", bytes.NewBufferString("{invalid"))
	reqInvalid = mux.SetURLVars(reqInvalid, map[string]string{"id": "1"})
	rrInvalid := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Errorf("invalid json status code: mendapat %d, diharapkan %d", rrInvalid.Code, http.StatusBadRequest)
	}

	reqInvalidID, _ := http.NewRequest("PUT", "/api/guru/abc", bytes.NewBuffer(bodyBytes))
	reqInvalidID = mux.SetURLVars(reqInvalidID, map[string]string{"id": "abc"})
	rrInvalidID := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalidID, reqInvalidID)
	if rrInvalidID.Code != http.StatusBadRequest {
		t.Errorf("invalid id status code: mendapat %d, diharapkan %d", rrInvalidID.Code, http.StatusBadRequest)
	}

	reqNotFound, _ := http.NewRequest("PUT", "/api/guru/999", bytes.NewBuffer(bodyBytes))
	reqNotFound = mux.SetURLVars(reqNotFound, map[string]string{"id": "999"})
	rrNotFound := httptest.NewRecorder()
	handler.ServeHTTP(rrNotFound, reqNotFound)
	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("not found status code: mendapat %d, diharapkan %d", rrNotFound.Code, http.StatusNotFound)
	}

	_ = guruID
}

func TestDeleteGuruHandler(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()

	req, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/guru/%d", guruID), nil)
	req = mux.SetURLVars(req, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(DeleteGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}

	reqInvalidID, _ := http.NewRequest("DELETE", "/api/guru/abc", nil)
	reqInvalidID = mux.SetURLVars(reqInvalidID, map[string]string{"id": "abc"})
	rrInvalidID := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalidID, reqInvalidID)
	if rrInvalidID.Code != http.StatusBadRequest {
		t.Errorf("invalid id status code: mendapat %d, diharapkan %d", rrInvalidID.Code, http.StatusBadRequest)
	}

	reqNotFound, _ := http.NewRequest("DELETE", "/api/guru/999", nil)
	reqNotFound = mux.SetURLVars(reqNotFound, map[string]string{"id": "999"})
	rrNotFound := httptest.NewRecorder()
	handler.ServeHTTP(rrNotFound, reqNotFound)
	if rrNotFound.Code != http.StatusNotFound {
		t.Errorf("not found delete status code: mendapat %d, diharapkan %d", rrNotFound.Code, http.StatusNotFound)
	}

	_ = guruID
}

func TestPresensiMasukHandler_Sukses(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.KonfigurasiPresensi{
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		BatasTelat:  15,
		Latitude:    -6.200000,
		Longitude:   106.816666,
		RadiusMeter: 50,
	})

	body := map[string]interface{}{
		"latitude":  -6.200000,
		"longitude": 106.816666,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/api/guru/me/presensi/masuk", bytes.NewBuffer(bodyBytes))
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(PresensiMasukHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
}

func TestPresensiMasukHandler_LuarRadius(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.KonfigurasiPresensi{
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		BatasTelat:  15,
		Latitude:    -6.200000,
		Longitude:   106.816666,
		RadiusMeter: 50,
	})

	body := map[string]interface{}{
		"latitude":  -6.300000,
		"longitude": 106.900000,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/api/guru/me/presensi/masuk", bytes.NewBuffer(bodyBytes))
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(PresensiMasukHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusForbidden, rr.Body.String())
	}
}

func TestPresensiPulangHandler(t *testing.T) {
	setupTestDB()
	userID, guruID := seedGuruData()

	_ = userID

	database.DB.Create(&models.KonfigurasiPresensi{
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		BatasTelat:  15,
		Latitude:    -6.200000,
		Longitude:   106.816666,
		RadiusMeter: 50,
	})

	waktuMasuk := "07:00"
	lokasiMasuk := "-6.200000,106.816666"
	database.DB.Create(&models.PresensiGuru{
		GuruID:      int(guruID),
		Tanggal:     time.Now().Format("2006-01-02"),
		WaktuMasuk:  &waktuMasuk,
		Status:      "Hadir",
		LokasiMasuk: lokasiMasuk,
	})

	body := map[string]interface{}{
		"latitude":  -6.200000,
		"longitude": 106.816666,
	}
	bodyBytes, _ := json.Marshal(body)

	req, _ := http.NewRequest("POST", "/api/guru/me/presensi/pulang", bytes.NewBuffer(bodyBytes))
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(PresensiPulangHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}

	// Test: no context -> 401
	reqNoCtx, _ := http.NewRequest("POST", "/api/guru/me/presensi/pulang", bytes.NewBuffer(bodyBytes))
	rrNoCtx := httptest.NewRecorder()
	handler.ServeHTTP(rrNoCtx, reqNoCtx)
	if rrNoCtx.Code != http.StatusUnauthorized {
		t.Errorf("no ctx: mendapat %d, diharapkan %d", rrNoCtx.Code, http.StatusUnauthorized)
	}

	// Test: invalid json -> 400
	reqInvalidJSON, _ := http.NewRequest("POST", "/api/guru/me/presensi/pulang", bytes.NewBufferString("{invalid"))
	reqInvalidJSON = setGuruContext(reqInvalidJSON, "budi@test.com")
	rrInvalidJSON := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalidJSON, reqInvalidJSON)
	if rrInvalidJSON.Code != http.StatusBadRequest {
		t.Errorf("invalid json: mendapat %d, diharapkan %d", rrInvalidJSON.Code, http.StatusBadRequest)
	}

	// Test: out of radius -> 403
	bodyFar := map[string]interface{}{
		"latitude":  1.0,
		"longitude": 1.0,
	}
	bodyFarBytes, _ := json.Marshal(bodyFar)
	reqFar, _ := http.NewRequest("POST", "/api/guru/me/presensi/pulang", bytes.NewBuffer(bodyFarBytes))
	reqFar = setGuruContext(reqFar, "budi@test.com")
	rrFar := httptest.NewRecorder()
	handler.ServeHTTP(rrFar, reqFar)
	if rrFar.Code != http.StatusForbidden {
		t.Errorf("far: mendapat %d, diharapkan %d", rrFar.Code, http.StatusForbidden)
	}
}

func TestGetPresensiHistoryHandler(t *testing.T) {
	setupTestDB()
	userID, guruID := seedGuruData()

	_ = userID
	_ = guruID

	req, _ := http.NewRequest("GET", "/api/guru/me/presensi", nil)
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(GetPresensiHistoryHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}

	// Test: no context -> 401
	reqNoCtx, _ := http.NewRequest("GET", "/api/guru/me/presensi", nil)
	rrNoCtx := httptest.NewRecorder()
	handler.ServeHTTP(rrNoCtx, reqNoCtx)
	if rrNoCtx.Code != http.StatusUnauthorized {
		t.Errorf("no ctx: mendapat %d, diharapkan %d", rrNoCtx.Code, http.StatusUnauthorized)
	}
}

func TestGetSekolahForGuruHandler(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.Sekolah{
		NamaSekolah: "Sekolah Test",
		LogoBase64:  "large-logo-payload",
	})

	req, _ := http.NewRequest("GET", "/api/guru/me/sekolah", nil)
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(GetSekolahForGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
	var defaultList struct {
		Data []models.Sekolah `json:"data"`
	}
	if err := json.NewDecoder(rr.Body).Decode(&defaultList); err != nil {
		t.Fatalf("gagal decode respons daftar sekolah: %v", err)
	}
	if len(defaultList.Data) != 1 || defaultList.Data[0].LogoBase64 != "" {
		t.Fatalf("logo harus dikosongkan pada daftar default: %+v", defaultList.Data)
	}

	reqWithLogo, _ := http.NewRequest("GET", "/api/guru/me/sekolah?include_logo=1", nil)
	reqWithLogo = setGuruContext(reqWithLogo, "budi@test.com")
	rrWithLogo := httptest.NewRecorder()
	handler.ServeHTTP(rrWithLogo, reqWithLogo)
	var optInList struct {
		Data []models.Sekolah `json:"data"`
	}
	if err := json.NewDecoder(rrWithLogo.Body).Decode(&optInList); err != nil {
		t.Fatalf("gagal decode respons include_logo: %v", err)
	}
	if len(optInList.Data) != 1 || optInList.Data[0].LogoBase64 != "large-logo-payload" {
		t.Fatalf("include_logo harus mengembalikan logo: %+v", optInList.Data)
	}

	// Test with filter match
	reqFitur, _ := http.NewRequest("GET", "/api/guru/me/sekolah?fitur=Tahfiz", nil)
	reqFitur = setGuruContext(reqFitur, "budi@test.com")
	rrFitur := httptest.NewRecorder()
	handler.ServeHTTP(rrFitur, reqFitur)
	if rrFitur.Code != http.StatusOK {
		t.Errorf("fitur match failed: %v", rrFitur.Code)
	}

	// Test with filter mismatch
	reqMiss, _ := http.NewRequest("GET", "/api/guru/me/sekolah?fitur=InvalidFitur", nil)
	reqMiss = setGuruContext(reqMiss, "budi@test.com")
	rrMiss := httptest.NewRecorder()
	handler.ServeHTTP(rrMiss, reqMiss)
	if rrMiss.Code != http.StatusOK {
		t.Errorf("fitur mismatch failed: %v", rrMiss.Code)
	}

	// Test with no context
	reqNoCtx, _ := http.NewRequest("GET", "/api/guru/me/sekolah", nil)
	rrNoCtx := httptest.NewRecorder()
	handler.ServeHTTP(rrNoCtx, reqNoCtx)
	if rrNoCtx.Code != http.StatusUnauthorized {
		t.Errorf("no ctx expected Unauthorized, got %v", rrNoCtx.Code)
	}
}

func TestGetDashboardTahfizHandler(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.Sekolah{
		NamaSekolah: "Sekolah Test",
	})
	database.DB.Create(&models.TahunAjaran{
		ID:     1,
		Status: "Active",
	})
	database.DB.Create(&models.Semester{
		TahunAjaranID: 1,
		StatusAktif:   true,
	})

	req, _ := http.NewRequest("GET", "/api/guru/me/dashboard/tahfiz/1", nil)
	req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(GetDashboardTahfizHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}

	reqInvalidID, _ := http.NewRequest("GET", "/api/guru/me/dashboard/tahfiz/abc", nil)
	reqInvalidID = mux.SetURLVars(reqInvalidID, map[string]string{"sekolah_id": "abc"})
	reqInvalidID = setGuruContext(reqInvalidID, "budi@test.com")
	rrInvalidID := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalidID, reqInvalidID)
	if rrInvalidID.Code != http.StatusBadRequest {
		t.Errorf("invalid id status code: mendapat %d, diharapkan %d", rrInvalidID.Code, http.StatusBadRequest)
	}
}

func TestGetDashboardDiniyahHandler(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.Sekolah{
		NamaSekolah: "Sekolah Test",
	})
	database.DB.Create(&models.TahunAjaran{
		ID:     1,
		Status: "Active",
	})
	database.DB.Create(&models.Semester{
		TahunAjaranID: 1,
		StatusAktif:   true,
	})

	req, _ := http.NewRequest("GET", "/api/guru/me/dashboard/diniyah/1", nil)
	req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
	req = setGuruContext(req, "budi@test.com")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(GetDashboardDiniyahHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}

	reqInvalidID, _ := http.NewRequest("GET", "/api/guru/me/dashboard/diniyah/abc", nil)
	reqInvalidID = mux.SetURLVars(reqInvalidID, map[string]string{"sekolah_id": "abc"})
	reqInvalidID = setGuruContext(reqInvalidID, "budi@test.com")
	rrInvalidID := httptest.NewRecorder()
	handler.ServeHTTP(rrInvalidID, reqInvalidID)
	if rrInvalidID.Code != http.StatusBadRequest {
		t.Errorf("invalid id status code: mendapat %d, diharapkan %d", rrInvalidID.Code, http.StatusBadRequest)
	}
}

func TestGetDashboardDiniyahHandler_ReadsAllValidStudentScopes(t *testing.T) {
	setupTestDB()
	seedGuruData()

	database.DB.Create(&models.Sekolah{ID: 1, NamaSekolah: "SMP Nawawi", NPSN: "11111111", Jenjang: "SMP", Status: "Swasta", Alamat: "Jl 1", Fitur: `["input_diniyah"]`})
	database.DB.Create(&models.Sekolah{ID: 2, NamaSekolah: "SD Nawawi", NPSN: "22222222", Jenjang: "SD", Status: "Swasta", Alamat: "Jl 2", Fitur: `["input_diniyah"]`})
	database.DB.Create(&models.TahunAjaran{ID: 1, TahunAwal: 2025, TahunAkhir: 2026, NamaTahun: "2025/2026", Status: "Active"})
	database.DB.Create(&models.Semester{ID: 1, TahunAjaranID: 1, TipeSemester: "Ganjil", StatusAktif: true})

	database.DB.Create(&models.Kelas{ID: 10, SekolahID: 1, Tingkat: "7", TingkatLevel: 1, NamaKelas: "7A"})
	database.DB.Create(&models.Kelas{ID: 20, SekolahID: 2, Tingkat: "1", TingkatLevel: 1, NamaKelas: "1A"})

	// Siswa 101: berasal dari sekolah master 2 (SD), status Lulus, dan deleted_at sentinel 0001-01-01 seperti data DB MySQL
	zeroSentinel := time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	database.DB.Create(&models.Siswa{ID: 101, NIS: "S101", NamaLengkap: "Ahmad Lulus", Status: "Lulus", JenisKelamin: "L", SekolahID: 2, DeletedAt: &zeroSentinel})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 101, SekolahID: 1, KelasID: intPtr(10), Rombel: "A", TahunAjaranID: 1, StatusAkhir: "Aktif"})

	// Siswa 102: nilai_rapor 0 di DB meskipun komponen terisi (harus dihitung otomatis oleh query)
	database.DB.Create(&models.Siswa{ID: 102, NIS: "S102", NamaLengkap: "Budi Aktif", Status: "Aktif", JenisKelamin: "L", SekolahID: 1})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 102, SekolahID: 1, KelasID: intPtr(10), Rombel: "B", TahunAjaranID: 1, StatusAkhir: "Aktif"})

	// Siswa 103: soft-deleted sungguhan dan siswa 104: placeholder nilai nol semua (tidak boleh tampil)
	deletedNow := time.Now()
	database.DB.Create(&models.Siswa{ID: 103, NIS: "S103", NamaLengkap: "Terhapus", Status: "Aktif", JenisKelamin: "L", SekolahID: 1, DeletedAt: &deletedNow})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 103, SekolahID: 1, KelasID: intPtr(10), Rombel: "A", TahunAjaranID: 1, StatusAkhir: "Aktif"})
	database.DB.Create(&models.Siswa{ID: 104, NIS: "S104", NamaLengkap: "Kosong", Status: "Aktif", JenisKelamin: "L", SekolahID: 1, DeletedAt: &zeroSentinel})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 104, SekolahID: 1, KelasID: intPtr(10), Rombel: "A", TahunAjaranID: 1, StatusAkhir: "Aktif"})

	// Siswa 201: milik Sekolah 2, tidak boleh bocor ke Sekolah 1
	database.DB.Create(&models.Siswa{ID: 201, NIS: "S201", NamaLengkap: "Cici SD", Status: "Aktif", JenisKelamin: "P", SekolahID: 2})
	database.DB.Create(&models.RiwayatKelas{SiswaID: 201, SekolahID: 2, KelasID: intPtr(20), Rombel: "A", TahunAjaranID: 1, StatusAkhir: "Aktif"})

	database.DB.Create(&models.MapelDiniyah{ID: 1, SekolahID: 1, NamaMapel: "Fiqih", Aktif: true})
	database.DB.Create(&models.MapelDiniyah{ID: 2, SekolahID: 2, NamaMapel: "Tauhid SD", Aktif: true})

	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 101, SekolahID: 1, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 1,
		UhScores: "[90]", RataUh: 90, MurniPts: 80, NaPts: 80, Pas: 90, NilaiRapor: 87,
	})
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 102, SekolahID: 1, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 1,
		UhScores: "[80]", RataUh: 80, MurniPts: 70, NaPts: 70, Pas: 90, NilaiRapor: 0,
	})
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 103, SekolahID: 1, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 1,
		UhScores: "[75]", RataUh: 75, MurniPts: 75, NaPts: 75, Pas: 75, NilaiRapor: 75,
	})
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 104, SekolahID: 1, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 1,
		UhScores: "[0,0,0,0]", RataUh: 0, MurniPts: 0, NaPts: 0, Pas: 0, NilaiRapor: 0,
	})
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 201, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 2,
		UhScores: "[95]", RataUh: 95, MurniPts: 90, NaPts: 90, Pas: 95, NilaiRapor: 93.5,
	})

	req, _ := http.NewRequest("GET", "/api/guru/sekolah/1/dashboard/diniyah?tahun_ajaran_id=1&semester_id=1", nil)
	req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
	req = setGuruContext(req, "budi@test.com")
	rr := httptest.NewRecorder()

	GetDashboardDiniyahHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d (%s)", rr.Code, rr.Body.String())
	}

	var rows []DashboardDiniyahStudentScore
	if err := json.Unmarshal(rr.Body.Bytes(), &rows); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 diniyah rows for sekolah 1, got %d (%+v)", len(rows), rows)
	}

	scoreByID := map[int]DashboardDiniyahStudentScore{}
	for _, r := range rows {
		scoreByID[r.SiswaID] = r
	}
	if scoreByID[101].Nilai != 87 || scoreByID[101].Mapel != "Fiqih" || scoreByID[101].Tingkat != "7" {
		t.Errorf("unexpected row for student 101: %+v", scoreByID[101])
	}
	// Fallback calc: (80*0.4) + (70*0.3) + (90*0.3) = 32 + 21 + 27 = 80
	if scoreByID[102].Nilai != 80 {
		t.Errorf("expected calculated fallback nilai 80 for student 102, got %v", scoreByID[102].Nilai)
	}
	if _, leaked := scoreByID[201]; leaked {
		t.Errorf("school 2 student leaked into school 1 dashboard")
	}
}

func intPtr(v int) *int {
	return &v
}

func TestDownloadTemplateGuruHandler(t *testing.T) {
	setupTestDB()

	// Seed sekolah to test fitur
	database.DB.Create(&models.Sekolah{
		NamaSekolah: "SMP Test",
		NPSN:        "12345678",
		Jenjang:     "SMP",
		Status:      "Negeri",
		Alamat:      "Test",
		Fitur:       `["fitur1", "fitur2"]`,
	})
	database.DB.Create(&models.Sekolah{
		NamaSekolah: "SMA Test",
		NPSN:        "87654321",
		Jenjang:     "SMA",
		Status:      "Negeri",
		Alamat:      "Test",
		Fitur:       "",
	})

	req, _ := http.NewRequest("GET", "/api/guru/template", nil)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(DownloadTemplateGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
}

func TestImportGuruExcelHandler(t *testing.T) {
	setupTestDB()

	req, _ := http.NewRequest("POST", "/api/guru/import", nil)
	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportGuruExcelHandler)
	handler.ServeHTTP(rr, req)

	// Since there is no file, it will return Bad Request
	if rr.Code != http.StatusBadRequest {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusBadRequest, rr.Body.String())
	}
}

func TestGetAllGuruHandlerWithParams(t *testing.T) {
	setupTestDB()
	seedGuruData()

	req, _ := http.NewRequest("GET", "/api/guru?page=1&limit=10&search=Budi&status=aktif", nil)
	rr := httptest.NewRecorder()

	handler := http.HandlerFunc(GetAllGuruHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d", rr.Code, http.StatusOK)
	}
}

func TestImportGuruExcelHandler_Success(t *testing.T) {
	setupTestDB()

	// Generate excel file in memory
	f := excelize.NewFile()
	sheetName := "Data Guru"
	_ = f.SetSheetName("Sheet1", sheetName)

	// Headers
	headers := []string{"Nama Lengkap", "Email", "Password", "NIK", "No HP", "Jam Masuk (HH:MM)", "Jam Pulang (HH:MM)", "Status Aktif (Ya/Tidak)"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheetName, cell, header)
	}

	// Data
	data := []interface{}{"Guru A", "gurua@test.com", "pass123", "123", "081", "07:00", "15:00", "Ya"}
	for i, val := range data {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = f.SetCellValue(sheetName, cell, val)
	}

	var buf bytes.Buffer
	_ = f.Write(&buf)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("excel_file", "test.xlsx")
	_, _ = io.Copy(part, &buf)
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/guru/import", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(ImportGuruExcelHandler)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("status code: mendapat %d, diharapkan %d, body: %s", rr.Code, http.StatusOK, rr.Body.String())
	}
}

func TestPresensiAutoApkFlow(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()

	database.DB.Create(&models.KonfigurasiPresensi{
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		BatasTelat:  15,
		Latitude:    -6.200000,
		Longitude:   106.816666,
		RadiusMeter: 100,
	})

	origNow := presensiNowWIB
	defer func() { presensiNowWIB = origNow }()
	loc, _ := time.LoadLocation("Asia/Jakarta")

	// 1. Auto-pulang sebelum pernah absen masuk -> 409 Conflict
	presensiNowWIB = func() time.Time {
		return time.Date(2026, 11, 27, 15, 5, 0, 0, loc)
	}
	farPayload, _ := json.Marshal(map[string]interface{}{
		"latitude":  -6.250000,
		"longitude": 106.850000,
		"accuracy":  12.0,
		"speed":     1.5,
		"is_mocked": false,
		"source":    "auto_apk",
	})
	reqNoMasuk, _ := http.NewRequest("POST", "/api/guru/me/presensi/auto-pulang", bytes.NewBuffer(farPayload))
	reqNoMasuk = setGuruContext(reqNoMasuk, "budi@test.com")
	rrNoMasuk := httptest.NewRecorder()
	http.HandlerFunc(PresensiAutoPulangHandler).ServeHTTP(rrNoMasuk, reqNoMasuk)
	if rrNoMasuk.Code != http.StatusConflict {
		t.Fatalf("expected 409 when no check-in exists, got %d: %s", rrNoMasuk.Code, rrNoMasuk.Body.String())
	}

	// 2. Masuk otomatis (source: auto_apk) saat pagi dalam radius -> 200 OK
	presensiNowWIB = func() time.Time {
		return time.Date(2026, 11, 27, 7, 12, 0, 0, loc)
	}
	inPayload, _ := json.Marshal(map[string]interface{}{
		"latitude":  -6.200100,
		"longitude": 106.816700,
		"accuracy":  10.0,
		"speed":     0.4,
		"is_mocked": false,
		"source":    "auto_apk",
	})
	reqIn, _ := http.NewRequest("POST", "/api/guru/me/presensi/masuk", bytes.NewBuffer(inPayload))
	reqIn = setGuruContext(reqIn, "budi@test.com")
	rrIn := httptest.NewRecorder()
	http.HandlerFunc(PresensiMasukHandler).ServeHTTP(rrIn, reqIn)
	if rrIn.Code != http.StatusOK {
		t.Fatalf("expected 200 on auto check-in, got %d: %s", rrIn.Code, rrIn.Body.String())
	}

	// 3. Auto-pulang sebelum jam_pulang (14:00 < 15:00) -> 403 Forbidden
	presensiNowWIB = func() time.Time {
		return time.Date(2026, 11, 27, 14, 0, 0, 0, loc)
	}
	reqEarly, _ := http.NewRequest("POST", "/api/guru/me/presensi/auto-pulang", bytes.NewBuffer(farPayload))
	reqEarly = setGuruContext(reqEarly, "budi@test.com")
	rrEarly := httptest.NewRecorder()
	http.HandlerFunc(PresensiAutoPulangHandler).ServeHTTP(rrEarly, reqEarly)
	if rrEarly.Code != http.StatusForbidden {
		t.Fatalf("expected 403 before jam_pulang, got %d: %s", rrEarly.Code, rrEarly.Body.String())
	}

	// 4. Auto-pulang di luar radius setelah jam_pulang (15:05) -> 200 OK
	presensiNowWIB = func() time.Time {
		return time.Date(2026, 11, 27, 15, 5, 0, 0, loc)
	}
	reqOut, _ := http.NewRequest("POST", "/api/guru/me/presensi/auto-pulang", bytes.NewBuffer(farPayload))
	reqOut = setGuruContext(reqOut, "budi@test.com")
	rrOut := httptest.NewRecorder()
	http.HandlerFunc(PresensiAutoPulangHandler).ServeHTTP(rrOut, reqOut)
	if rrOut.Code != http.StatusOK {
		t.Fatalf("expected 200 after jam_pulang outside radius, got %d: %s", rrOut.Code, rrOut.Body.String())
	}

	var saved models.PresensiGuru
	if err := database.DB.Where("guru_id = ? AND tanggal = ?", guruID, "2026-11-27").First(&saved).Error; err != nil {
		t.Fatalf("failed loading saved record: %v", err)
	}
	if saved.SumberMasuk != "auto_apk" || saved.SumberPulang != "auto_apk" {
		t.Fatalf("expected auto_apk sources, got masuk=%q pulang=%q", saved.SumberMasuk, saved.SumberPulang)
	}
	if saved.WaktuMasuk == nil || *saved.WaktuMasuk != "07:12:00" {
		t.Fatalf("unexpected waktu_masuk: %v", saved.WaktuMasuk)
	}
	if saved.WaktuPulang == nil || *saved.WaktuPulang != "15:05:00" {
		t.Fatalf("unexpected waktu_pulang: %v", saved.WaktuPulang)
	}
}

func TestBulkUpdateAksesAPISiswaHandler(t *testing.T) {
	setupTestDB()
	_, guru1ID := seedGuruData()

	user2 := models.User{Email: "ani@test.com", Password: "pass", Role: "guru"}
	database.DB.Create(&user2)
	guru2 := models.Guru{
		UserID:       user2.ID,
		NamaLengkap:  "Ani",
		AksesFitur:   "[]",
		AksesSekolah: "{}",
		StatusAktif:  true,
	}
	database.DB.Create(&guru2)

	// 1. Grant ke guru1 saja
	grantBody, _ := json.Marshal(map[string]interface{}{
		"guru_ids":        []int{guru1ID, guru1ID},
		"akses_api_siswa": true,
	})
	req, _ := http.NewRequest("PUT", "/api/guru/akses-api-siswa", bytes.NewBuffer(grantBody))
	rr := httptest.NewRecorder()
	http.HandlerFunc(BulkUpdateAksesAPISiswaHandler).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("grant expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	var g1, g2 models.Guru
	database.DB.First(&g1, guru1ID)
	database.DB.First(&g2, guru2.ID)
	if !g1.AksesAPISiswa {
		t.Fatalf("expected guru1 AksesAPISiswa=true after bulk grant")
	}
	if g2.AksesAPISiswa {
		t.Fatalf("expected guru2 AksesAPISiswa=false")
	}

	// 2. Revoke dari guru1
	revokeBody, _ := json.Marshal(map[string]interface{}{
		"guru_ids":        []int{guru1ID},
		"akses_api_siswa": false,
	})
	reqRev, _ := http.NewRequest("PUT", "/api/guru/akses-api-siswa", bytes.NewBuffer(revokeBody))
	rrRev := httptest.NewRecorder()
	http.HandlerFunc(BulkUpdateAksesAPISiswaHandler).ServeHTTP(rrRev, reqRev)
	if rrRev.Code != http.StatusOK {
		t.Fatalf("revoke expected 200, got %d: %s", rrRev.Code, rrRev.Body.String())
	}
	database.DB.First(&g1, guru1ID)
	if g1.AksesAPISiswa {
		t.Fatalf("expected guru1 AksesAPISiswa=false after bulk revoke")
	}

	// 3. Empty IDs -> 400
	emptyBody, _ := json.Marshal(map[string]interface{}{"guru_ids": []int{}, "akses_api_siswa": true})
	reqEmpty, _ := http.NewRequest("PUT", "/api/guru/akses-api-siswa", bytes.NewBuffer(emptyBody))
	rrEmpty := httptest.NewRecorder()
	http.HandlerFunc(BulkUpdateAksesAPISiswaHandler).ServeHTTP(rrEmpty, reqEmpty)
	if rrEmpty.Code != http.StatusBadRequest {
		t.Fatalf("empty ids expected 400, got %d", rrEmpty.Code)
	}
}

func TestUpdateGuruPreservesAndUpdatesAksesAPISiswa(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()
	database.DB.Model(&models.Guru{}).Where("id = ?", guruID).Update("akses_api_siswa", true)

	// PUT tanpa field akses_api_siswa -> tetap true
	bodyOmitted, _ := json.Marshal(map[string]interface{}{
		"email":        "budi@test.com",
		"nama_lengkap": "Budi Tetap",
		"status_aktif": true,
	})
	req1, _ := http.NewRequest("PUT", fmt.Sprintf("/api/guru/%d", guruID), bytes.NewBuffer(bodyOmitted))
	req1 = mux.SetURLVars(req1, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rr1 := httptest.NewRecorder()
	http.HandlerFunc(UpdateGuruHandler).ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("update omitted expected 200, got %d: %s", rr1.Code, rr1.Body.String())
	}

	var g models.Guru
	database.DB.First(&g, guruID)
	if !g.AksesAPISiswa {
		t.Fatalf("expected AksesAPISiswa preserved when omitted in PUT")
	}

	// PUT eksplisit false -> berubah false
	bodyExplicit, _ := json.Marshal(map[string]interface{}{
		"email":           "budi@test.com",
		"nama_lengkap":    "Budi Dicabut",
		"status_aktif":    true,
		"akses_api_siswa": false,
	})
	req2, _ := http.NewRequest("PUT", fmt.Sprintf("/api/guru/%d", guruID), bytes.NewBuffer(bodyExplicit))
	req2 = mux.SetURLVars(req2, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rr2 := httptest.NewRecorder()
	http.HandlerFunc(UpdateGuruHandler).ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("update explicit expected 200, got %d", rr2.Code)
	}
	database.DB.First(&g, guruID)
	if g.AksesAPISiswa {
		t.Fatalf("expected AksesAPISiswa=false when explicitly disabled in PUT")
	}
}

func TestGetSekolahForGuruHandler_APISiswa(t *testing.T) {
	setupTestDB()
	_, guruID := seedGuruData()

	s1 := models.Sekolah{NamaSekolah: "SD Imam Nawawi", NPSN: "11111111", Jenjang: "SD", Status: "Swasta", Alamat: "Jl A"}
	s2 := models.Sekolah{NamaSekolah: "SMP Imam Nawawi", NPSN: "22222222", Jenjang: "SMP", Status: "Swasta", Alamat: "Jl B"}
	database.DB.Create(&s1)
	database.DB.Create(&s2)

	// 1. Tanpa akses_api_siswa -> 403 saat fitur=api_siswa
	reqDenied, _ := http.NewRequest("GET", "/api/guru/sekolah?fitur=api_siswa", nil)
	reqDenied = setGuruContext(reqDenied, "budi@test.com")
	rrDenied := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahForGuruHandler).ServeHTTP(rrDenied, reqDenied)
	if rrDenied.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without akses_api_siswa, got %d: %s", rrDenied.Code, rrDenied.Body.String())
	}

	// 2. Berikan akses_api_siswa + kosongkan akses_sekolah -> tetap dapat seluruh sekolah saat fitur=api_siswa
	database.DB.Model(&models.Guru{}).Where("id = ?", guruID).Updates(map[string]interface{}{
		"akses_api_siswa": true,
		"akses_sekolah":   "{}",
		"status_aktif":    true,
	})
	reqGranted, _ := http.NewRequest("GET", "/api/guru/sekolah?fitur=api_siswa", nil)
	reqGranted = setGuruContext(reqGranted, "budi@test.com")
	rrGranted := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahForGuruHandler).ServeHTTP(rrGranted, reqGranted)
	if rrGranted.Code != http.StatusOK {
		t.Fatalf("expected 200 with akses_api_siswa, got %d: %s", rrGranted.Code, rrGranted.Body.String())
	}
	var payload struct {
		Data []models.Sekolah `json:"data"`
	}
	if err := json.Unmarshal(rrGranted.Body.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if len(payload.Data) != 2 {
		t.Fatalf("expected 2 sekolah returned for api_siswa, got %d", len(payload.Data))
	}

	// 3. Guru yang punya akses_sekolah {"1":["paket_alquran"]} memanggil tanpa ?fitur tetap hanya dapat sekolah 1 (web isolation)
	database.DB.Model(&models.Guru{}).Where("id = ?", guruID).Update("akses_sekolah", fmt.Sprintf(`{"%d":["paket_alquran"]}`, s1.ID))
	reqWeb, _ := http.NewRequest("GET", "/api/guru/sekolah", nil)
	reqWeb = setGuruContext(reqWeb, "budi@test.com")
	rrWeb := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahForGuruHandler).ServeHTTP(rrWeb, reqWeb)
	if rrWeb.Code != http.StatusOK {
		t.Fatalf("expected 200 for web call, got %d", rrWeb.Code)
	}
	var webPayload struct {
		Data []models.Sekolah `json:"data"`
	}
	_ = json.Unmarshal(rrWeb.Body.Bytes(), &webPayload)
	if len(webPayload.Data) != 1 || webPayload.Data[0].ID != s1.ID {
		t.Fatalf("expected only school 1 for normal web call, got %+v", webPayload.Data)
	}

	// 4. Guru nonaktif -> 403 meski akses_api_siswa=true
	database.DB.Model(&models.Guru{}).Where("id = ?", guruID).Update("status_aktif", false)
	reqInactive, _ := http.NewRequest("GET", "/api/guru/sekolah?fitur=api_siswa", nil)
	reqInactive = setGuruContext(reqInactive, "budi@test.com")
	rrInactive := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahForGuruHandler).ServeHTTP(rrInactive, reqInactive)
	if rrInactive.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for inactive guru, got %d", rrInactive.Code)
	}
}

func TestDeleteGuruSoftDeleteAndCreateAutoRecover(t *testing.T) {
	setupTestDB()
	userID, guruID := seedGuruData()

	// 1. DeleteGuruHandler melakukan soft-delete (deleted_at terisi, users tetap ada)
	reqDel, _ := http.NewRequest("DELETE", fmt.Sprintf("/api/guru/%d", guruID), nil)
	reqDel = mux.SetURLVars(reqDel, map[string]string{"id": fmt.Sprintf("%d", guruID)})
	rrDel := httptest.NewRecorder()
	http.HandlerFunc(DeleteGuruHandler).ServeHTTP(rrDel, reqDel)
	if rrDel.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete guru, got %d: %s", rrDel.Code, rrDel.Body.String())
	}

	var activeCheck models.Guru
	if err := database.DB.First(&activeCheck, guruID).Error; err == nil {
		t.Fatalf("expected soft-deleted guru hidden from default query")
	}
	var trashedCheck models.Guru
	if err := database.DB.Unscoped().First(&trashedCheck, guruID).Error; err != nil {
		t.Fatalf("expected soft-deleted guru still present in unscoped query: %v", err)
	}
	if !trashedCheck.DeletedAt.Valid {
		t.Fatalf("expected DeletedAt.Valid=true after soft delete")
	}

	// 2. CreateGuruHandler dengan email yang masih ada di Bak Sampah -> 409 Conflict
	bodyTrash, _ := json.Marshal(map[string]interface{}{
		"email":        "budi@test.com",
		"nama_lengkap": "Budi Duplikat",
		"status_aktif": true,
	})
	reqTrash, _ := http.NewRequest("POST", "/api/guru", bytes.NewBuffer(bodyTrash))
	rrTrash := httptest.NewRecorder()
	http.HandlerFunc(CreateGuruHandler).ServeHTTP(rrTrash, reqTrash)
	if rrTrash.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for trashed guru email, got %d: %s", rrTrash.Code, rrTrash.Body.String())
	}

	// 3. Simulasi profil gurus terhapus permanen sementara baris users masih yatim -> auto-recover
	if err := database.DB.Unscoped().Delete(&models.Guru{}, guruID).Error; err != nil {
		t.Fatalf("failed hard deleting test guru row: %v", err)
	}
	bodyRecover, _ := json.Marshal(map[string]interface{}{
		"email":        "budi@test.com",
		"nama_lengkap": "Budi Dipulihkan",
		"jam_masuk":    "07:00",
		"jam_pulang":   "16:00",
		"status_aktif": true,
	})
	reqRecover, _ := http.NewRequest("POST", "/api/guru", bytes.NewBuffer(bodyRecover))
	rrRecover := httptest.NewRecorder()
	http.HandlerFunc(CreateGuruHandler).ServeHTTP(rrRecover, reqRecover)
	if rrRecover.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on orphan user auto-recovery, got %d: %s", rrRecover.Code, rrRecover.Body.String())
	}

	var recoveredGuru models.Guru
	if err := database.DB.Where("user_id = ?", userID).First(&recoveredGuru).Error; err != nil {
		t.Fatalf("expected recovered guru linked to user_id=%d: %v", userID, err)
	}
	if recoveredGuru.NamaLengkap != "Budi Dipulihkan" {
		t.Fatalf("unexpected NamaLengkap after recovery: %q", recoveredGuru.NamaLengkap)
	}

	// 4. CreateGuruHandler dengan email guru yang masih aktif -> 409 Conflict
	reqActive, _ := http.NewRequest("POST", "/api/guru", bytes.NewBuffer(bodyTrash))
	rrActive := httptest.NewRecorder()
	http.HandlerFunc(CreateGuruHandler).ServeHTTP(rrActive, reqActive)
	if rrActive.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for active guru email, got %d: %s", rrActive.Code, rrActive.Body.String())
	}
}
