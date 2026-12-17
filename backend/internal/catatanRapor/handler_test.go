package catatanRapor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestUpsertCatatanRaporLogsGuruActivity(t *testing.T) {
	database.SetupTestDB()

	sekolah := models.Sekolah{NamaSekolah: "SD Islam Imam Nawawi"}
	if err := database.DB.Create(&sekolah).Error; err != nil {
		t.Fatalf("create sekolah: %v", err)
	}
	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	if err := database.DB.Create(&ta).Error; err != nil {
		t.Fatalf("create ta: %v", err)
	}
	sem := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Ganjil", StatusAktif: true}
	if err := database.DB.Create(&sem).Error; err != nil {
		t.Fatalf("create sem: %v", err)
	}
	user := models.User{Email: "umikalsum@test.id", Password: "x", Role: "guru"}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	guru := models.Guru{UserID: user.ID, NamaLengkap: "Umi Kalsum", StatusAktif: true, AksesSekolah: fmt.Sprintf(`{"%d":["paket_alquran"]}`, sekolah.ID)}
	if err := database.DB.Create(&guru).Error; err != nil {
		t.Fatalf("create guru: %v", err)
	}
	siswa1 := models.Siswa{SekolahID: sekolah.ID, NamaLengkap: "Siswa Satu", NIS: "N001", NISN: "001"}
	siswa2 := models.Siswa{SekolahID: sekolah.ID, NamaLengkap: "Siswa Dua", NIS: "N002", NISN: "002"}
	if err := database.DB.Create(&siswa1).Error; err != nil {
		t.Fatalf("create siswa1: %v", err)
	}
	if err := database.DB.Create(&siswa2).Error; err != nil {
		t.Fatalf("create siswa2: %v", err)
	}

	// Pre-populate siswa2 note as saved by partner guru
	seedPartner := models.CatatanRapor{
		SiswaID:       siswa2.ID,
		SekolahID:     sekolah.ID,
		TahunAjaranID: ta.ID,
		SemesterID:    sem.ID,
		JenisRapor:    "tahsin",
		Catatan:       "Catatan partner lama",
	}
	if err := database.DB.Create(&seedPartner).Error; err != nil {
		t.Fatalf("seed catatan partner: %v", err)
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"sekolah_id":      sekolah.ID,
		"tahun_ajaran_id": ta.ID,
		"semester_id":     sem.ID,
		"jenis_rapor":     "tahsin",
		"data": []map[string]interface{}{
			{"siswa_id": siswa1.ID, "catatan": "Bacaan Jilid 2 sudah baik"},
		},
	})

	req, _ := http.NewRequest("POST", "/api/guru/catatan-rapor", bytes.NewBuffer(payload))
	req.Header.Set("Content-Type", "application/json")
	ctx := context.WithValue(req.Context(), "role", "guru")
	ctx = context.WithValue(ctx, "user_id", user.ID)
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	http.HandlerFunc(UpsertCatatanRaporHandler).ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	// Verify siswa1 updated AND siswa2 untouched
	var c1, c2 models.CatatanRapor
	if err := database.DB.Where("siswa_id = ? AND jenis_rapor = ?", siswa1.ID, "tahsin").First(&c1).Error; err != nil || c1.Catatan != "Bacaan Jilid 2 sudah baik" {
		t.Fatalf("expected siswa1 catatan persisted, got %+v err=%v", c1, err)
	}
	if err := database.DB.Where("siswa_id = ? AND jenis_rapor = ?", siswa2.ID, "tahsin").First(&c2).Error; err != nil || c2.Catatan != "Catatan partner lama" {
		t.Fatalf("expected siswa2 catatan untouched, got %+v err=%v", c2, err)
	}

	// Verify LogAktivitasGuru recorded
	var logs []models.LogAktivitasGuru
	if err := database.DB.Where("guru_id = ? AND modul = ?", guru.ID, "Catatan Rapor").Find(&logs).Error; err != nil {
		t.Fatalf("query logs: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 Catatan Rapor log row, got %d", len(logs))
	}
	if logs[0].Aksi != "Simpan" || logs[0].SekolahID != sekolah.ID {
		t.Fatalf("unexpected log entry: %+v", logs[0])
	}
}

func TestUpsertCatatanRaporConcurrentDiniyahSaves(t *testing.T) {
	database.SetupTestDB()

	sekolah := models.Sekolah{NamaSekolah: "SMP Islam Imam Nawawi"}
	if err := database.DB.Create(&sekolah).Error; err != nil {
		t.Fatalf("create sekolah: %v", err)
	}
	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	if err := database.DB.Create(&ta).Error; err != nil {
		t.Fatalf("create ta: %v", err)
	}
	sem := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Ganjil", StatusAktif: true}
	if err := database.DB.Create(&sem).Error; err != nil {
		t.Fatalf("create sem: %v", err)
	}

	s1 := models.Siswa{SekolahID: sekolah.ID, NamaLengkap: "Santri A", NIS: "D001", NISN: "1001"}
	s2 := models.Siswa{SekolahID: sekolah.ID, NamaLengkap: "Santri B", NIS: "D002", NISN: "1002"}
	if err := database.DB.Create(&s1).Error; err != nil {
		t.Fatalf("create s1: %v", err)
	}
	if err := database.DB.Create(&s2).Error; err != nil {
		t.Fatalf("create s2: %v", err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	// Concurrent saves targeting distinct and identical students simultaneously.
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			target := s1.ID
			text := "Catatan Santri A"
			if idx%2 == 1 {
				target = s2.ID
				text = "Catatan Santri B"
			}
			body, _ := json.Marshal(map[string]interface{}{
				"sekolah_id":      sekolah.ID,
				"tahun_ajaran_id": ta.ID,
				"semester_id":     sem.ID,
				"jenis_rapor":     "diniyah",
				"data": []map[string]interface{}{
					{"siswa_id": target, "catatan": text},
				},
			})
			req, _ := http.NewRequest("POST", "/api/guru/catatan-rapor", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()
			http.HandlerFunc(UpsertCatatanRaporHandler).ServeHTTP(rr, req)
			if rr.Code != http.StatusOK {
				errs <- fmt.Errorf("goroutine %d status=%d body=%s", idx, rr.Code, rr.Body.String())
			}
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Fatalf("concurrent upsert error: %v", err)
	}

	var c1, c2 models.CatatanRapor
	if err := database.DB.Where("siswa_id = ? AND jenis_rapor = ?", s1.ID, "diniyah").First(&c1).Error; err != nil || c1.Catatan != "Catatan Santri A" {
		t.Fatalf("expected s1 diniyah catatan, got %+v err=%v", c1, err)
	}
	if err := database.DB.Where("siswa_id = ? AND jenis_rapor = ?", s2.ID, "diniyah").First(&c2).Error; err != nil || c2.Catatan != "Catatan Santri B" {
		t.Fatalf("expected s2 diniyah catatan, got %+v err=%v", c2, err)
	}
}
