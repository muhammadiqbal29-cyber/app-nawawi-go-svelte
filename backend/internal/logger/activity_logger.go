package logger

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"sync"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"time"

	"gorm.io/gorm"
)

func hasSekolahAccess(aksesSekolah string, sekolahID int) bool {
	if aksesSekolah == "" || aksesSekolah == "[]" || aksesSekolah == "{}" {
		return false
	}

	var aksesMap map[string][]string
	if err := json.Unmarshal([]byte(aksesSekolah), &aksesMap); err != nil {
		return false
	}

	_, ok := aksesMap[strconv.Itoa(sekolahID)]
	return ok
}

// isLogAktivitasEnabled mengecek apakah guru memiliki akses ke sekolah tersebut.
// Log aktivitas mengikuti akses sekolah, bukan fitur terpisah, supaya guru yang diberi
// wewenang mengelola sekolah bisa melihat log guru lain di sekolah yang sama.
func isLogAktivitasEnabled(guru *models.Guru, sekolahID int) bool {
	if guru == nil {
		return false
	}
	return hasSekolahAccess(guru.AksesSekolah, sekolahID)
}

// LogActivity merekam aktivitas satu kali klik (bukan autosave)
func LogActivity(ctx context.Context, guru *models.Guru, sekolahID int, modul, aksi, deskripsi, ip, userAgent string) {
	if !isLogAktivitasEnabled(guru, sekolahID) {
		return
	}

	logEntry := models.LogAktivitasGuru{
		GuruID:    guru.ID,
		SekolahID: sekolahID,
		Modul:     modul,
		Aksi:      aksi,
		Deskripsi: deskripsi,
		IPAddress: ip,
		UserAgent: userAgent,
	}

	if err := database.DB.WithContext(ctx).Create(&logEntry).Error; err != nil {
		slog.Error("Gagal menyimpan LogActivity", "error", err, "guru_id", guru.ID, "modul", modul)
	}
}

// LogGuruAction adalah helper praktis untuk memanggil LogActivity langsung dari HTTP Handler
// (mengekstrak guru dari context secara otomatis).
func LogGuruAction(ctx context.Context, sekolahID int, modul, aksi, deskripsi, ip, userAgent string) {
	role, okRole := ctx.Value("role").(string)
	if !okRole || role != "guru" {
		return
	}
	userID, okUser := ctx.Value("user_id").(int)
	if !okUser {
		return
	}
	var guru models.Guru
	if err := database.DB.WithContext(ctx).Where("user_id = ?", userID).First(&guru).Error; err != nil {
		return
	}
	LogActivity(ctx, &guru, sekolahID, modul, aksi, deskripsi, ip, userAgent)
}

type autosaveLogTask struct {
	guru      models.Guru
	sekolahID int
	modul     string
	aksi      string
	deskripsi string
	ip        string
	userAgent string
	flushDone chan struct{}
}

const autosaveQueueCapacity = 512

var (
	autosaveQueueOnce sync.Once
	autosaveQueue     chan autosaveLogTask
)

func getAutosaveQueue() chan autosaveLogTask {
	autosaveQueueOnce.Do(func() {
		autosaveQueue = make(chan autosaveLogTask, autosaveQueueCapacity)
		go runAutosaveWorker(autosaveQueue)
	})
	return autosaveQueue
}

func runAutosaveWorker(ch <-chan autosaveLogTask) {
	for task := range ch {
		if task.flushDone != nil {
			close(task.flushDone)
			continue
		}
		persistAutosaveActivity(task)
	}
}

func persistAutosaveActivity(task autosaveLogTask) {
	if database.DB == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var existingLog models.LogAktivitasGuru
	thirtyMinutesAgo := time.Now().Add(-30 * time.Minute)

	err := database.DB.WithContext(ctx).
		Where("guru_id = ? AND sekolah_id = ? AND modul = ? AND aksi = ? AND updated_at >= ?",
			task.guru.ID, task.sekolahID, task.modul, task.aksi, thirtyMinutesAgo).
		Order("updated_at DESC").
		First(&existingLog).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			guruCopy := task.guru
			LogActivity(ctx, &guruCopy, task.sekolahID, task.modul, task.aksi, task.deskripsi, task.ip, task.userAgent)
		} else {
			slog.Error("Gagal mencari LogAktivitasGuru untuk autosave", "error", err)
		}
		return
	}

	err = database.DB.WithContext(ctx).Model(&existingLog).
		Updates(map[string]interface{}{
			"deskripsi":  task.deskripsi,
			"ip_address": task.ip,
			"user_agent": task.userAgent,
		}).Error

	if err != nil {
		slog.Error("Gagal update LogAutosaveActivity", "error", err, "id", existingLog.ID)
	}
}

// FlushAutosaveLogs menunggu seluruh antrean log autosave saat ini selesai diproses worker.
func FlushAutosaveLogs(timeout time.Duration) bool {
	done := make(chan struct{})
	ch := getAutosaveQueue()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case ch <- autosaveLogTask{flushDone: done}:
	case <-timer.C:
		return false
	}

	select {
	case <-done:
		return true
	case <-timer.C:
		return false
	}
}

// LogAutosaveActivity merekam aktivitas autosave secara non-blocking agar endpoint input nilai selalu responsif.
func LogAutosaveActivity(_ context.Context, guru *models.Guru, sekolahID int, modul, aksi, deskripsi, ip, userAgent string) {
	if !isLogAktivitasEnabled(guru, sekolahID) {
		return
	}

	task := autosaveLogTask{
		guru:      *guru,
		sekolahID: sekolahID,
		modul:     modul,
		aksi:      aksi,
		deskripsi: deskripsi,
		ip:        ip,
		userAgent: userAgent,
	}

	select {
	case getAutosaveQueue() <- task:
	default:
		slog.Warn("Antrean LogAutosaveActivity penuh, log dilewati agar autosave tetap cepat", "guru_id", guru.ID, "modul", modul)
	}
}
