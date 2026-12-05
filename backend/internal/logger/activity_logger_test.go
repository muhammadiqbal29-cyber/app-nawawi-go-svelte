package logger

import (
	"context"
	"testing"
	"time"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestIsLogAktivitasEnabled(t *testing.T) {
	t.Run("guru dengan akses sekolah bisa melihat log", func(t *testing.T) {
		guru := &models.Guru{AksesSekolah: `{"1":["mengajar"]}`}
		if !isLogAktivitasEnabled(guru, 1) {
			t.Fatalf("guru dengan akses sekolah harus dapat melihat log")
		}
	})

	t.Run("guru tanpa akses sekolah tidak bisa melihat log", func(t *testing.T) {
		guru := &models.Guru{AksesSekolah: `{"2":["mengajar"]}`}
		if isLogAktivitasEnabled(guru, 1) {
			t.Fatalf("guru tanpa akses sekolah tidak boleh melihat log")
		}
	})
}

func TestLogAutosaveActivityAsyncAndFlush(t *testing.T) {
	oldDB := database.DB
	database.DB = database.SetupTestDB()
	defer func() {
		database.DB = oldDB
	}()

	guru := models.Guru{
		ID:           77,
		NamaLengkap:  "Guru Uji",
		AksesSekolah: `{"1":["mengajar"]}`,
	}

	// Kirim dua log autosave dalam sesi yang sama secara non-blocking
	LogAutosaveActivity(context.Background(), &guru, 1, "Penilaian Tahfiz", "Edit Nilai", "Input surah 1", "10.0.0.1", "TestAgent")
	LogAutosaveActivity(context.Background(), &guru, 1, "Penilaian Tahfiz", "Edit Nilai", "Input surah 2", "10.0.0.1", "TestAgent")

	if !FlushAutosaveLogs(2 * time.Second) {
		t.Fatalf("FlushAutosaveLogs timeout")
	}

	var logs []models.LogAktivitasGuru
	if err := database.DB.Where("guru_id = ? AND sekolah_id = ?", 77, 1).Find(&logs).Error; err != nil {
		t.Fatalf("gagal query log aktivitas: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("diharapkan tepat 1 log ter-merge dalam 30 menit, dapat %d", len(logs))
	}
	if logs[0].Deskripsi != "Input surah 2" {
		t.Fatalf("deskripsi tidak terupdate ke log terbaru, dapat %q", logs[0].Deskripsi)
	}
}
