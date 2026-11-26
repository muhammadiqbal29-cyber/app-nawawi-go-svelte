package sekolah

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/cache"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestUpdateRaporLogoHandler_InvalidatesCache(t *testing.T) {
	database.SetupTestDB()
	cache.Instance.Delete("sekolah_1")

	initialKop := `{"lines":[],"spacing_top":0,"spacing_bottom":16,"divider_spacing_bottom":24,"tampilkan_rombel":true}`
	s := models.Sekolah{
		NamaSekolah: "SMP Islam Imam Nawawi",
		NPSN:        "12345678",
		Jenjang:     "SMP",
		Status:      "Swasta",
		Alamat:      "Palangka Raya",
		KopSurat:    initialKop,
	}
	if err := database.DB.Create(&s).Error; err != nil {
		t.Fatalf("gagal membuat sekolah: %v", err)
	}

	// Hangatkan cache lewat GET /api/sekolah/1
	getReq, _ := http.NewRequest("GET", "/api/sekolah/1", nil)
	getReq = mux.SetURLVars(getReq, map[string]string{"id": "1"})
	getRR := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahByIDHandler).ServeHTTP(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("GET awal gagal: %d", getRR.Code)
	}

	updatedKop := `{"lines":[],"spacing_top":0,"spacing_bottom":16,"divider_spacing_bottom":24,"tampilkan_rombel":false}`
	body, _ := json.Marshal(map[string]interface{}{
		"logo_x":            600,
		"logo_y":            20,
		"logo_size":         80,
		"divider_thickness": 3,
		"kop_surat":         updatedKop,
	})
	putReq, _ := http.NewRequest("PUT", "/api/guru/sekolah/1/rapor-logo", bytes.NewBuffer(body))
	putReq = mux.SetURLVars(putReq, map[string]string{"sekolah_id": "1"})
	putRR := httptest.NewRecorder()
	http.HandlerFunc(UpdateRaporLogoHandler).ServeHTTP(putRR, putReq)
	if putRR.Code != http.StatusOK {
		t.Fatalf("PUT rapor-logo gagal: %d %s", putRR.Code, putRR.Body.String())
	}

	// Cache harus sudah terhapus sehingga GET berikutnya langsung mengembalikan kop_surat terbaru
	getAfterReq, _ := http.NewRequest("GET", "/api/sekolah/1", nil)
	getAfterReq = mux.SetURLVars(getAfterReq, map[string]string{"id": "1"})
	getAfterRR := httptest.NewRecorder()
	http.HandlerFunc(GetSekolahByIDHandler).ServeHTTP(getAfterRR, getAfterReq)
	if getAfterRR.Code != http.StatusOK {
		t.Fatalf("GET setelah update gagal: %d", getAfterRR.Code)
	}

	var got models.Sekolah
	if err := json.Unmarshal(getAfterRR.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal decode response sekolah: %v", err)
	}
	if got.KopSurat != updatedKop {
		t.Fatalf("expected updated kop_surat %s, got %s (cache stale?)", updatedKop, got.KopSurat)
	}
}
