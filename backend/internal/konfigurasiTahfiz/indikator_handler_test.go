package konfigurasiTahfiz

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestIndikatorTahfizCRUDAndSnapshotSafety(t *testing.T) {
	setupTestDB()

	sd := models.Sekolah{NamaSekolah: "SD Imam Nawawi", NPSN: "SD-01", Jenjang: "SD", Fitur: `["input_tahfiz"]`}
	sma := models.Sekolah{NamaSekolah: "SMA Imam Nawawi", NPSN: "SMA-02", Jenjang: "SMA", Fitur: `["input_tahfiz_v2"]`}
	database.DB.Create(&sd)
	database.DB.Create(&sma)

	// 1. GET auto-seeds SD (5 indicators 0-5, sambung ayat OFF, tahsin 1-5) and SMA (3 indicators 0-100, sambung ayat ON, tahsin 1-100)
	reqSD := httptest.NewRequest("GET", "/api/guru/sekolah/"+strconv.Itoa(sd.ID)+"/tahfiz/indikator", nil)
	reqSD = reqSD.WithContext(context.WithValue(reqSD.Context(), "role", "admin"))
	reqSD = mux.SetURLVars(reqSD, map[string]string{"sekolah_id": strconv.Itoa(sd.ID)})
	rrSD := httptest.NewRecorder()
	GetIndikatorTahfizHandler(rrSD, reqSD)
	if rrSD.Code != http.StatusOK {
		t.Fatalf("expected 200 for SD indikator, got %d: %s", rrSD.Code, rrSD.Body.String())
	}
	var sdResp struct {
		Indikator       []models.IndikatorTahfiz `json:"indikator"`
		TotalMaks       int                      `json:"total_skor_maks_per_materi"`
		AktifSambung    bool                     `json:"aktif_sambung_ayat"`
		TahsinSkorMin   int                      `json:"tahsin_skor_min"`
		TahsinSkorMaks  int                      `json:"tahsin_skor_maks"`
	}
	_ = json.Unmarshal(rrSD.Body.Bytes(), &sdResp)
	if len(sdResp.Indikator) != 5 || sdResp.TotalMaks != 25 || sdResp.AktifSambung {
		t.Fatalf("unexpected SD defaults: count=%d totalMaks=%d sambung=%v", len(sdResp.Indikator), sdResp.TotalMaks, sdResp.AktifSambung)
	}

	// 2. Create custom weighted indicator on SMA
	smaIDStr := strconv.Itoa(sma.ID)
	reqCreate := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaIDStr+"/tahfiz/indikator",
		bytes.NewBufferString(`{"nama":"Adab Tilawah","skor_min":0,"skor_maks":50}`))
	reqCreate = mux.SetURLVars(reqCreate, map[string]string{"sekolah_id": smaIDStr})
	rrCreate := httptest.NewRecorder()
	CreateIndikatorTahfizHandler(rrCreate, reqCreate)
	if rrCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rrCreate.Code, rrCreate.Body.String())
	}
	var created models.IndikatorTahfiz
	_ = json.Unmarshal(rrCreate.Body.Bytes(), &created)
	if created.Kode != "adab_tilawah" || created.SkorMaks != 50 {
		t.Fatalf("unexpected created indicator: %+v", created)
	}

	// 3. Reject invalid range (skor_maks <= skor_min)
	reqInvalid := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaIDStr+"/tahfiz/indikator",
		bytes.NewBufferString(`{"nama":"Salah","skor_min":10,"skor_maks":5}`))
	reqInvalid = mux.SetURLVars(reqInvalid, map[string]string{"sekolah_id": smaIDStr})
	rrInvalid := httptest.NewRecorder()
	CreateIndikatorTahfizHandler(rrInvalid, reqInvalid)
	if rrInvalid.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid skor range, got %d", rrInvalid.Code)
	}

	// 4. Delete indicator preserves snapshot on NilaiTahfizDetailSkor by detaching indikator_id -> NULL
	skorVal := 45
	indIDCopy := created.ID
	snap := models.NilaiTahfizDetailSkor{
		NilaiTahfizDetailID: 999,
		IndikatorID:         &indIDCopy,
		KodeIndikator: created.Kode,
		NamaIndikator: created.Nama,
		SkorMin:       created.SkorMin,
		SkorMaks:      created.SkorMaks,
		Urutan:        created.Urutan,
		Skor:          &skorVal,
	}
	database.DB.Create(&snap)

	reqDel := httptest.NewRequest("DELETE", "/api/admin/tahfiz/indikator/"+strconv.Itoa(created.ID), nil)
	reqDel = mux.SetURLVars(reqDel, map[string]string{"id": strconv.Itoa(created.ID)})
	rrDel := httptest.NewRecorder()
	DeleteIndikatorTahfizHandler(rrDel, reqDel)
	if rrDel.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting non-last indicator, got %d: %s", rrDel.Code, rrDel.Body.String())
	}

	var reloadedSnap models.NilaiTahfizDetailSkor
	database.DB.First(&reloadedSnap, snap.ID)
	if reloadedSnap.IndikatorID != nil || reloadedSnap.NamaIndikator != "Adab Tilawah" || reloadedSnap.SkorMaks != 50 || reloadedSnap.Skor == nil || *reloadedSnap.Skor != 45 {
		t.Fatalf("expected snapshot preserved cleanly after indicator deletion, got %+v", reloadedSnap)
	}

	// 5. Update Alquran Pengaturan (toggle Sambung Ayat OFF + custom Tahsin scale)
	reqSet := httptest.NewRequest("PUT", "/api/admin/sekolah/"+smaIDStr+"/alquran/pengaturan",
		bytes.NewBufferString(`{"aktif_sambung_ayat":false,"tahsin_skor_min":1,"tahsin_skor_maks":10}`))
	reqSet = mux.SetURLVars(reqSet, map[string]string{"sekolah_id": smaIDStr})
	rrSet := httptest.NewRecorder()
	UpdateAlquranPengaturanAdminHandler(rrSet, reqSet)
	if rrSet.Code != http.StatusOK {
		t.Fatalf("expected 200 updating alquran settings, got %d: %s", rrSet.Code, rrSet.Body.String())
	}
	var setResp map[string]interface{}
	_ = json.Unmarshal(rrSet.Body.Bytes(), &setResp)
	if setResp["aktif_sambung_ayat"] != false || int(setResp["tahsin_skor_maks"].(float64)) != 10 {
		t.Fatalf("unexpected updated settings: %+v", setResp)
	}

	// 6. Block deactivating/deleting the last active indicator
	var smaActive []models.IndikatorTahfiz
	database.DB.Where("sekolah_id = ? AND aktif = ?", sma.ID, true).Find(&smaActive)
	for i := 0; i < len(smaActive)-1; i++ {
		reqD := httptest.NewRequest("DELETE", "/api/admin/tahfiz/indikator/"+strconv.Itoa(smaActive[i].ID), nil)
		reqD = mux.SetURLVars(reqD, map[string]string{"id": strconv.Itoa(smaActive[i].ID)})
		rrD := httptest.NewRecorder()
		DeleteIndikatorTahfizHandler(rrD, reqD)
		if rrD.Code != http.StatusOK {
			t.Fatalf("failed deleting indicator %d: %d", smaActive[i].ID, rrD.Code)
		}
	}
	last := smaActive[len(smaActive)-1]
	reqDelLast := httptest.NewRequest("DELETE", "/api/admin/tahfiz/indikator/"+strconv.Itoa(last.ID), nil)
	reqDelLast = mux.SetURLVars(reqDelLast, map[string]string{"id": strconv.Itoa(last.ID)})
	rrDelLast := httptest.NewRecorder()
	DeleteIndikatorTahfizHandler(rrDelLast, reqDelLast)
	if rrDelLast.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when deleting last active indicator, got %d", rrDelLast.Code)
	}
}

func TestMultiYearAlquranCopyAndIsolationHandler(t *testing.T) {
	setupTestDB()

	taOld := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Non-Aktif"}
	taNew := models.TahunAjaran{NamaTahun: "2027/2028", TahunAwal: 2027, TahunAkhir: 2028, Status: "Active"}
	taThird := models.TahunAjaran{NamaTahun: "2028/2029", TahunAwal: 2028, TahunAkhir: 2029, Status: "Non-Aktif"}
	database.DB.Create(&taOld)
	database.DB.Create(&taNew)
	database.DB.Create(&taThird)

	sma := models.Sekolah{NamaSekolah: "SMA Nawawi", NPSN: "SMA-MULTI", Jenjang: "SMA"}
	database.DB.Create(&sma)
	if err := database.InitDefaultAlquranConfigForYear(database.DB, sma.ID, taOld.ID); err != nil {
		t.Fatalf("gagal init taOld: %v", err)
	}

	smaStr := strconv.Itoa(sma.ID)
	taOldStr := strconv.Itoa(taOld.ID)
	taNewStr := strconv.Itoa(taNew.ID)
	taThirdStr := strconv.Itoa(taThird.ID)

	// 1. GET tahun baru (taNew) harus kosong (is_configured=false) & tidak auto-seed
	reqEmpty := httptest.NewRequest("GET", "/api/guru/sekolah/"+smaStr+"/tahfiz/indikator?tahun_ajaran_id="+taNewStr, nil)
	reqEmpty = mux.SetURLVars(reqEmpty, map[string]string{"sekolah_id": smaStr})
	reqEmpty = reqEmpty.WithContext(context.WithValue(reqEmpty.Context(), "role", "admin"))
	rrEmpty := httptest.NewRecorder()
	GetIndikatorTahfizHandler(rrEmpty, reqEmpty)
	if rrEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200 GET empty new year, got %d: %s", rrEmpty.Code, rrEmpty.Body.String())
	}
	var emptyResp struct {
		IsConfigured         bool                                `json:"is_configured"`
		Indikator            []models.IndikatorTahfiz            `json:"indikator"`
		AvailableSourceYears []database.SourceYearAlquranSummary `json:"available_source_years"`
	}
	_ = json.Unmarshal(rrEmpty.Body.Bytes(), &emptyResp)
	if emptyResp.IsConfigured || len(emptyResp.Indikator) != 0 {
		t.Fatalf("expected unconfigured empty new year, got %+v", emptyResp)
	}
	if len(emptyResp.AvailableSourceYears) != 1 || emptyResp.AvailableSourceYears[0].TahunAjaranID != taOld.ID {
		t.Fatalf("expected 1 available source year (taOld=%d), got %+v", taOld.ID, emptyResp.AvailableSourceYears)
	}

	// 2. Salin eksplisit taOld -> taNew
	copyBody, _ := json.Marshal(map[string]interface{}{
		"source_tahun_ajaran_id": taOld.ID,
		"target_tahun_ajaran_id": taNew.ID,
	})
	reqCopy := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaStr+"/alquran/salin", bytes.NewBuffer(copyBody))
	reqCopy = mux.SetURLVars(reqCopy, map[string]string{"sekolah_id": smaStr})
	rrCopy := httptest.NewRecorder()
	CopyAlquranConfigHandler(rrCopy, reqCopy)
	if rrCopy.Code != http.StatusOK {
		t.Fatalf("expected 200 copying config, got %d: %s", rrCopy.Code, rrCopy.Body.String())
	}

	// 3. Salin kedua kali tanpa replace_existing harus ditolak (409)
	reqCopyDup := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaStr+"/alquran/salin", bytes.NewBuffer(copyBody))
	reqCopyDup = mux.SetURLVars(reqCopyDup, map[string]string{"sekolah_id": smaStr})
	rrCopyDup := httptest.NewRecorder()
	CopyAlquranConfigHandler(rrCopyDup, reqCopyDup)
	if rrCopyDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate copy without replace_existing, got %d", rrCopyDup.Code)
	}

	// 4. Tambah indikator custom di taNew -> taOld tetap punya jumlah asli (3 indikator)
	createBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": taNew.ID,
		"nama":            "Khusus TA Baru",
		"skor_min":        0,
		"skor_maks":       25,
	})
	reqAdd := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaStr+"/tahfiz/indikator", bytes.NewBuffer(createBody))
	reqAdd = mux.SetURLVars(reqAdd, map[string]string{"sekolah_id": smaStr})
	rrAdd := httptest.NewRecorder()
	CreateIndikatorTahfizHandler(rrAdd, reqAdd)
	if rrAdd.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating indicator in taNew, got %d: %s", rrAdd.Code, rrAdd.Body.String())
	}

	reqOld := httptest.NewRequest("GET", "/api/guru/sekolah/"+smaStr+"/tahfiz/indikator?tahun_ajaran_id="+taOldStr, nil)
	reqOld = mux.SetURLVars(reqOld, map[string]string{"sekolah_id": smaStr})
	reqOld = reqOld.WithContext(context.WithValue(reqOld.Context(), "role", "admin"))
	rrOld := httptest.NewRecorder()
	GetIndikatorTahfizHandler(rrOld, reqOld)
	var oldResp struct {
		Indikator []models.IndikatorTahfiz `json:"indikator"`
	}
	_ = json.Unmarshal(rrOld.Body.Bytes(), &oldResp)
	if len(oldResp.Indikator) != 3 {
		t.Fatalf("taOld indicators mutated unexpectedly, expected 3, got %d", len(oldResp.Indikator))
	}

	// 5. Pakai Template Standar di taThird
	tplBody, _ := json.Marshal(map[string]interface{}{"tahun_ajaran_id": taThird.ID})
	reqTpl := httptest.NewRequest("POST", "/api/admin/sekolah/"+smaStr+"/alquran/template", bytes.NewBuffer(tplBody))
	reqTpl = mux.SetURLVars(reqTpl, map[string]string{"sekolah_id": smaStr})
	rrTpl := httptest.NewRecorder()
	InitTemplateAlquranYearHandler(rrTpl, reqTpl)
	if rrTpl.Code != http.StatusOK {
		t.Fatalf("expected 200 init template on taThird (%s), got %d: %s", taThirdStr, rrTpl.Code, rrTpl.Body.String())
	}
}

func TestTahfizBobotBatchValidationAndPeriodIsolation(t *testing.T) {
	setupTestDB()

	ta := models.TahunAjaran{NamaTahun: "2027/2028", TahunAwal: 2027, TahunAkhir: 2028, Status: "Active"}
	database.DB.Create(&ta)
	sem1 := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Ganjil", StatusAktif: true}
	sem2 := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Genap", StatusAktif: false}
	database.DB.Create(&sem1)
	database.DB.Create(&sem2)

	sekolah := models.Sekolah{NamaSekolah: "SD Imam Nawawi Weight Test", NPSN: "SD-WGT-1", Jenjang: "SD"}
	database.DB.Create(&sekolah)
	sidStr := strconv.Itoa(sekolah.ID)

	// 1. Inisialisasi Semester Ganjil memakai template standar (4-5 indikator)
	tplBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem1.ID,
	})
	reqTpl := httptest.NewRequest("POST", "/api/sekolah/"+sidStr+"/alquran/template", bytes.NewBuffer(tplBody))
	reqTpl = mux.SetURLVars(reqTpl, map[string]string{"sekolah_id": sidStr})
	rrTpl := httptest.NewRecorder()
	InitTemplateAlquranYearHandler(rrTpl, reqTpl)
	if rrTpl.Code != http.StatusOK {
		t.Fatalf("expected 200 init template sem1, got %d: %s", rrTpl.Code, rrTpl.Body.String())
	}

	var inds []models.IndikatorTahfiz
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolah.ID, ta.ID, sem1.ID, true).
		Order("urutan ASC, id ASC").Find(&inds)
	// Sesuaikan agar tepat 4 indikator aktif untuk uji bobot 10/15/10/65
	if len(inds) > 4 {
		extra := inds[4:]
		database.DB.Delete(&extra)
		inds = inds[:4]
	}

	// 2. Validasi menolak jumlah bobot != 100%
	badWeights := []map[string]interface{}{
		{"id": inds[0].ID, "bobot_persen": 10},
		{"id": inds[1].ID, "bobot_persen": 15},
		{"id": inds[2].ID, "bobot_persen": 10},
		{"id": inds[3].ID, "bobot_persen": 60}, // total 95%
	}
	badBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem1.ID,
		"weights":         badWeights,
	})
	reqBad := httptest.NewRequest("PUT", "/api/sekolah/"+sidStr+"/tahfiz/indikator/bobot", bytes.NewBuffer(badBody))
	reqBad = mux.SetURLVars(reqBad, map[string]string{"sekolah_id": sidStr})
	rrBad := httptest.NewRecorder()
	UpdateTahfizIndikatorBobotBatchHandler(rrBad, reqBad)
	if rrBad.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when weights sum to 95%%, got %d: %s", rrBad.Code, rrBad.Body.String())
	}

	// 3. Simpan bobot 10%, 15%, 10%, 65% pada Semester Ganjil
	goodWeights := []map[string]interface{}{
		{"id": inds[0].ID, "bobot_persen": 10},
		{"id": inds[1].ID, "bobot_persen": 15},
		{"id": inds[2].ID, "bobot_persen": 10},
		{"id": inds[3].ID, "bobot_persen": 65},
	}
	goodBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem1.ID,
		"weights":         goodWeights,
	})
	reqGood := httptest.NewRequest("PUT", "/api/sekolah/"+sidStr+"/tahfiz/indikator/bobot", bytes.NewBuffer(goodBody))
	reqGood = mux.SetURLVars(reqGood, map[string]string{"sekolah_id": sidStr})
	rrGood := httptest.NewRecorder()
	UpdateTahfizIndikatorBobotBatchHandler(rrGood, reqGood)
	if rrGood.Code != http.StatusOK {
		t.Fatalf("expected 200 saving custom 10/15/10/65 weights, got %d: %s", rrGood.Code, rrGood.Body.String())
	}

	// 4. Semester Genap belum dikonfigurasi sebelum disalin secara sadar
	reqSem2Empty := httptest.NewRequest("GET", "/api/guru/sekolah/"+sidStr+"/tahfiz/indikator?tahun_ajaran_id="+strconv.Itoa(ta.ID)+"&semester_id="+strconv.Itoa(sem2.ID), nil)
	reqSem2Empty = mux.SetURLVars(reqSem2Empty, map[string]string{"sekolah_id": sidStr})
	reqSem2Empty = reqSem2Empty.WithContext(context.WithValue(reqSem2Empty.Context(), "role", "admin"))
	rrSem2Empty := httptest.NewRecorder()
	GetIndikatorTahfizHandler(rrSem2Empty, reqSem2Empty)
	var sem2EmptyResp struct {
		IsConfigured bool `json:"is_configured"`
	}
	_ = json.Unmarshal(rrSem2Empty.Body.Bytes(), &sem2EmptyResp)
	if sem2EmptyResp.IsConfigured {
		t.Fatalf("expected sem2 is_configured=false before explicit copy")
	}

	// 5. Salin eksplisit (ta, sem1) -> (ta, sem2)
	copyBody, _ := json.Marshal(map[string]interface{}{
		"source_tahun_ajaran_id": ta.ID,
		"source_semester_id":     sem1.ID,
		"target_tahun_ajaran_id": ta.ID,
		"target_semester_id":     sem2.ID,
	})
	reqCopy := httptest.NewRequest("POST", "/api/sekolah/"+sidStr+"/alquran/salin", bytes.NewBuffer(copyBody))
	reqCopy = mux.SetURLVars(reqCopy, map[string]string{"sekolah_id": sidStr})
	rrCopy := httptest.NewRecorder()
	CopyAlquranConfigHandler(rrCopy, reqCopy)
	if rrCopy.Code != http.StatusOK {
		t.Fatalf("expected 200 copying sem1 -> sem2, got %d: %s", rrCopy.Code, rrCopy.Body.String())
	}

	// 6. Auto-balance Semester Genap menjadi 25/25/25/25 tidak mengubah Semester Ganjil (10/15/10/65)
	balBody, _ := json.Marshal(map[string]interface{}{
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem2.ID,
		"auto_balance":    true,
	})
	reqBal := httptest.NewRequest("PUT", "/api/sekolah/"+sidStr+"/tahfiz/indikator/bobot", bytes.NewBuffer(balBody))
	reqBal = mux.SetURLVars(reqBal, map[string]string{"sekolah_id": sidStr})
	rrBal := httptest.NewRecorder()
	UpdateTahfizIndikatorBobotBatchHandler(rrBal, reqBal)
	if rrBal.Code != http.StatusOK {
		t.Fatalf("expected 200 auto_balance sem2, got %d: %s", rrBal.Code, rrBal.Body.String())
	}

	var sem1After, sem2After []models.IndikatorTahfiz
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolah.ID, ta.ID, sem1.ID, true).
		Order("urutan ASC, id ASC").Find(&sem1After)
	database.DB.Where("sekolah_id = ? AND tahun_ajaran_id = ? AND semester_id = ? AND aktif = ?", sekolah.ID, ta.ID, sem2.ID, true).
		Order("urutan ASC, id ASC").Find(&sem2After)

	if len(sem1After) != 4 || sem1After[0].BobotPersen != 10 || sem1After[3].BobotPersen != 65 {
		t.Fatalf("sem1 weights mutated unexpectedly: %+v", sem1After)
	}
	if len(sem2After) != 4 || sem2After[0].BobotPersen != 25 || sem2After[3].BobotPersen != 25 {
		t.Fatalf("expected sem2 weights 25%% each, got: %+v", sem2After)
	}
}
