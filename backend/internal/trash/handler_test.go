package trash

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func seedTrashGuru(t *testing.T) (models.User, models.Guru) {
	t.Helper()
	database.SetupTestDB()

	user := models.User{
		Email:    "trash.guru@test.com",
		Password: "hashed-password",
		Role:     "guru",
	}
	if err := database.DB.Create(&user).Error; err != nil {
		t.Fatalf("gagal seed user: %v", err)
	}

	guru := models.Guru{
		UserID:       user.ID,
		NamaLengkap:  "Guru Bak Sampah",
		JamMasuk:     "07:00",
		JamPulang:    "15:00",
		AksesFitur:   "[]",
		AksesSekolah: `{"3":["paket_alquran"]}`,
		StatusAktif:  true,
	}
	if err := database.DB.Create(&guru).Error; err != nil {
		t.Fatalf("gagal seed guru: %v", err)
	}

	if err := database.DB.Delete(&guru).Error; err != nil {
		t.Fatalf("gagal soft delete guru: %v", err)
	}

	return user, guru
}

func TestGuruTrashLifecycle(t *testing.T) {
	user, guru := seedTrashGuru(t)

	// 1. GetDeletedGuruHandler menampilkan guru yang di-soft-delete
	reqList, _ := http.NewRequest("GET", "/api/trash/guru", nil)
	rrList := httptest.NewRecorder()
	http.HandlerFunc(GetDeletedGuruHandler).ServeHTTP(rrList, reqList)
	if rrList.Code != http.StatusOK {
		t.Fatalf("expected 200 from GetDeletedGuruHandler, got %d: %s", rrList.Code, rrList.Body.String())
	}

	var listResp struct {
		Data []models.Guru `json:"data"`
	}
	if err := json.Unmarshal(rrList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if len(listResp.Data) != 1 || listResp.Data[0].ID != guru.ID || listResp.Data[0].User.Email != user.Email {
		t.Fatalf("unexpected trash guru list: %+v", listResp.Data)
	}

	// 2. RestoreGuruHandler mengembalikan guru ke aktif
	restoreBody, _ := json.Marshal(BulkActionRequest{IDs: []int{guru.ID}})
	reqRestore, _ := http.NewRequest("POST", "/api/trash/guru/restore", bytes.NewBuffer(restoreBody))
	rrRestore := httptest.NewRecorder()
	http.HandlerFunc(RestoreGuruHandler).ServeHTTP(rrRestore, reqRestore)
	if rrRestore.Code != http.StatusOK {
		t.Fatalf("expected 200 from RestoreGuruHandler, got %d: %s", rrRestore.Code, rrRestore.Body.String())
	}

	var restored models.Guru
	if err := database.DB.First(&restored, guru.ID).Error; err != nil {
		t.Fatalf("expected restored guru to be queryable cleanly: %v", err)
	}

	// 3. Soft-delete ulang lalu HardDeleteGuruHandler menghapus permanen guru + user terkait
	if err := database.DB.Delete(&restored).Error; err != nil {
		t.Fatalf("gagal soft-delete ulang: %v", err)
	}
	hardBody, _ := json.Marshal(BulkActionRequest{IDs: []int{guru.ID}})
	reqHard, _ := http.NewRequest("POST", "/api/trash/guru/hard-delete", bytes.NewBuffer(hardBody))
	rrHard := httptest.NewRecorder()
	http.HandlerFunc(HardDeleteGuruHandler).ServeHTTP(rrHard, reqHard)
	if rrHard.Code != http.StatusOK {
		t.Fatalf("expected 200 from HardDeleteGuruHandler, got %d: %s", rrHard.Code, rrHard.Body.String())
	}

	var checkGuru models.Guru
	if err := database.DB.Unscoped().First(&checkGuru, guru.ID).Error; err == nil {
		t.Fatalf("expected hard-deleted guru to be removed from db")
	}
	var checkUser models.User
	if err := database.DB.First(&checkUser, user.ID).Error; err == nil {
		t.Fatalf("expected associated user to be removed on hard delete")
	}
}
