package siswa

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"

	"github.com/gorilla/mux"
	"github.com/xuri/excelize/v2"
)

func TestCheckNISHandler_IgnoresPlaceholderNIS(t *testing.T) {
	setupTestDB()
	seedSiswaData()

	// Create a student whose NIS was stored as 00000 (auto-converted to TMP-*) or legacy 00000 directly in DB.
	legacy := models.Siswa{
		SekolahID:    2,
		NIS:          "00000",
		NamaLengkap:  "Legacy Placeholder",
		JenisKelamin: "L",
		Status:       "Lulus",
	}
	if err := database.DB.Create(&legacy).Error; err != nil {
		t.Fatalf("seed legacy 00000 failed: %v", err)
	}

	for _, queryNIS := range []string{"00000", "TMP-ABCD1234", "tmp-abcd1234"} {
		req, _ := http.NewRequest("GET", "/api/siswa/check/"+queryNIS, nil)
		req = mux.SetURLVars(req, map[string]string{"nis": queryNIS})
		req.Header.Set("X-Sekolah-ID", "1")
		rr := httptest.NewRecorder()

		http.HandlerFunc(CheckNISHandler).ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Errorf("CheckNISHandler(%q) status = %d, want 404 (body=%s)", queryNIS, rr.Code, rr.Body.String())
		}
	}
}

func TestUpdateSiswaHandler_PlaceholderNISTransitions(t *testing.T) {
	setupTestDB()
	seedSiswaData()

	// 1. Create student without NIS -> gets TMP-*
	createReq, _ := http.NewRequest("POST", "/api/siswa", bytes.NewBufferString(`{"nama_lengkap":"Siswa Tanpa NIS","jenis_kelamin":"L"}`))
	createReq.Header.Set("X-Sekolah-ID", "1")
	createRR := httptest.NewRecorder()
	http.HandlerFunc(CreateSiswaHandler).ServeHTTP(createRR, createReq)
	if createRR.Code != http.StatusCreated {
		t.Fatalf("create without NIS status = %d, want 201: %s", createRR.Code, createRR.Body.String())
	}

	var created models.Siswa
	if err := json.Unmarshal(createRR.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal create resp failed: %v (body=%s)", err, createRR.Body.String())
	}
	if !strings.HasPrefix(created.NIS, "TMP-") {
		t.Fatalf("expected auto-generated TMP- NIS, got %q (body=%s)", created.NIS, createRR.Body.String())
	}

	// 2. Edit profile while leaving NIS empty -> preserves existing TMP-* without error
	idStr := strconv.Itoa(created.ID)
	updKeepReq, _ := http.NewRequest("PUT", "/api/siswa/"+idStr, bytes.NewBufferString(`{"nama_lengkap":"Siswa Tanpa NIS Edited","jenis_kelamin":"L","nis":""}`))
	updKeepReq = mux.SetURLVars(updKeepReq, map[string]string{"id": idStr})
	updKeepReq.Header.Set("X-Sekolah-ID", "1")
	updKeepRR := httptest.NewRecorder()
	http.HandlerFunc(UpdateSiswaHandler).ServeHTTP(updKeepRR, updKeepReq)
	if updKeepRR.Code != http.StatusOK {
		t.Fatalf("update keeping empty NIS status = %d, want 200: %s", updKeepRR.Code, updKeepRR.Body.String())
	}

	var updatedKeep models.Siswa
	if err := database.DB.First(&updatedKeep, created.ID).Error; err != nil {
		t.Fatalf("reload siswa failed: %v", err)
	}
	if updatedKeep.NIS != created.NIS {
		t.Errorf("expected existing temp NIS %q to be preserved, got %q", created.NIS, updatedKeep.NIS)
	}
	if updatedKeep.NamaLengkap != "Siswa Tanpa NIS Edited" {
		t.Errorf("expected updated nama, got %q", updatedKeep.NamaLengkap)
	}

	// 3. Edit student later with official NIS -> replaces TMP-*
	updRealReq, _ := http.NewRequest("PUT", "/api/siswa/"+idStr, bytes.NewBufferString(`{"nama_lengkap":"Siswa Sudah Ada NIS","jenis_kelamin":"L","nis":"20260777"}`))
	updRealReq = mux.SetURLVars(updRealReq, map[string]string{"id": idStr})
	updRealReq.Header.Set("X-Sekolah-ID", "1")
	updRealRR := httptest.NewRecorder()
	http.HandlerFunc(UpdateSiswaHandler).ServeHTTP(updRealRR, updRealReq)
	if updRealRR.Code != http.StatusOK {
		t.Fatalf("update with official NIS status = %d, want 200: %s", updRealRR.Code, updRealRR.Body.String())
	}

	var updatedReal models.Siswa
	if err := database.DB.First(&updatedReal, created.ID).Error; err != nil {
		t.Fatalf("reload siswa failed: %v", err)
	}
	if updatedReal.NIS != "20260777" {
		t.Errorf("expected official NIS 20260777, got %q", updatedReal.NIS)
	}

	// 4. Clearing/setting 00000 on update -> regenerates fresh TMP-* instead of storing 00000
	updZeroReq, _ := http.NewRequest("PUT", "/api/siswa/"+idStr, bytes.NewBufferString(`{"nama_lengkap":"Siswa Reset NIS","jenis_kelamin":"L","nis":"00000"}`))
	updZeroReq = mux.SetURLVars(updZeroReq, map[string]string{"id": idStr})
	updZeroReq.Header.Set("X-Sekolah-ID", "1")
	updZeroRR := httptest.NewRecorder()
	http.HandlerFunc(UpdateSiswaHandler).ServeHTTP(updZeroRR, updZeroReq)
	if updZeroRR.Code != http.StatusOK {
		t.Fatalf("update with 00000 NIS status = %d, want 200: %s", updZeroRR.Code, updZeroRR.Body.String())
	}

	var updatedZero models.Siswa
	if err := database.DB.First(&updatedZero, created.ID).Error; err != nil {
		t.Fatalf("reload siswa failed: %v", err)
	}
	if !strings.HasPrefix(updatedZero.NIS, "TMP-") {
		t.Errorf("expected regenerated TMP- NIS when 00000 submitted, got %q", updatedZero.NIS)
	}
}

func TestImportSiswaExcelHandler_EmptyAndZeroNIS(t *testing.T) {
	setupTestDB()
	seedSiswaData()

	f := excelize.NewFile()
	sheetName := "Sheet1"
	headers := []string{"Nama Lengkap", "NISN", "NIS", "Jenis Kelamin", "Agama", "Tempat Lahir", "Tanggal Lahir", "Status"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheetName, cell, h)
	}

	rows := [][]interface{}{
		{"Siswa Excel Kosong", "3201110001", "", "L", "Islam", "Palangka Raya", "2019-08-19", "Aktif"},
		{"Siswa Excel Nol", "3201110002", "00000", "P", "Islam", "Palangka Raya", "2019-09-20", "Aktif"},
		{"Siswa Excel Resmi", "3201110003", "20260999", "L", "Islam", "Palangka Raya", "2019-10-21", "Aktif"},
	}
	for rIdx, row := range rows {
		for cIdx, val := range row {
			cell, _ := excelize.CoordinatesToCellName(cIdx+1, rIdx+2)
			_ = f.SetCellValue(sheetName, cell, val)
		}
	}

	var buf bytes.Buffer
	_ = f.Write(&buf)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("excel_file", "siswa_optional_nis.xlsx")
	_, _ = io.Copy(part, &buf)
	writer.Close()

	req, _ := http.NewRequest("POST", "/api/siswa/import/1", body)
	req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-Sekolah-ID", "1")

	rr := httptest.NewRecorder()
	http.HandlerFunc(ImportSiswaExcelHandler).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("import status = %d, want 200, body: %s", rr.Code, rr.Body.String())
	}

	var importResp struct {
		Data struct {
			Berhasil int `json:"berhasil"`
			Dilewati int `json:"dilewati"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &importResp); err != nil {
		t.Fatalf("unmarshal import resp failed: %v", err)
	}
	if importResp.Data.Berhasil != 3 || importResp.Data.Dilewati != 0 {
		t.Fatalf("unexpected import counts: berhasil=%d dilewati=%d (body=%s)", importResp.Data.Berhasil, importResp.Data.Dilewati, rr.Body.String())
	}

	var s1, s2, s3 models.Siswa
	if err := database.DB.Where("nama_lengkap = ?", "Siswa Excel Kosong").First(&s1).Error; err != nil {
		t.Fatalf("query s1 failed: %v", err)
	}
	if err := database.DB.Where("nama_lengkap = ?", "Siswa Excel Nol").First(&s2).Error; err != nil {
		t.Fatalf("query s2 failed: %v", err)
	}
	if err := database.DB.Where("nama_lengkap = ?", "Siswa Excel Resmi").First(&s3).Error; err != nil {
		t.Fatalf("query s3 failed: %v", err)
	}

	if !strings.HasPrefix(s1.NIS, "TMP-") || !strings.HasPrefix(s2.NIS, "TMP-") {
		t.Errorf("expected TMP- prefixes on empty/zero rows, got s1=%q s2=%q", s1.NIS, s2.NIS)
	}
	if s1.NIS == s2.NIS {
		t.Errorf("expected unique temp NIS across batch rows, both got %q", s1.NIS)
	}
	if s3.NIS != "20260999" {
		t.Errorf("expected official NIS 20260999, got %q", s3.NIS)
	}
}
