package backup

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func resolveFilePath(filename string) string {
	// Prioritas 1: Cek di current working directory (untuk dev / go run)
	if _, err := os.Stat(filename); err == nil {
		return filename
	}

	// Prioritas 2: Fallback ke direktori tempat binary/executable berjalan (production / systemd)
	exePath, err := os.Executable()
	if err == nil {
		exeDir := filepath.Dir(exePath)
		absPath := filepath.Join(exeDir, filename)
		if _, err := os.Stat(absPath); err == nil {
			return absPath
		}
	}

	// Default fallback
	return filename
}

// GDriveBackupFile merepresentasikan metadata file backup di Google Drive.
type GDriveBackupFile struct {
	ID          string
	Name        string
	CreatedTime string
	Size        int64
}

func initGDriveService(ctx context.Context) (*drive.Service, string, func(), error) {
	folderID := os.Getenv("GDRIVE_FOLDER_ID")
	if folderID == "" {
		return nil, "", func() {}, fmt.Errorf("GDRIVE_FOLDER_ID kosong")
	}

	credPath := resolveFilePath("oauth_credentials.json")
	/* #nosec G304 */
	b, err := os.ReadFile(credPath)
	if err != nil {
		return nil, "", func() {}, fmt.Errorf("gagal membaca %s: %v", credPath, err)
	}
	config, err := google.ConfigFromJSON(b, drive.DriveScope)
	if err != nil {
		return nil, "", func() {}, fmt.Errorf("gagal parsing oauth_credentials: %v", err)
	}

	tokenPath := resolveFilePath("token.json")
	/* #nosec G304 */
	tokFile, err := os.Open(tokenPath)
	if err != nil {
		return nil, "", func() {}, fmt.Errorf("gagal membuka %s (Jalankan scripts/generate_token.go dulu): %v", tokenPath, err)
	}
	tok := &oauth2.Token{}
	if err = json.NewDecoder(tokFile).Decode(tok); err != nil {
		_ = tokFile.Close()
		return nil, "", func() {}, fmt.Errorf("gagal parse token.json: %v", err)
	}
	_ = tokFile.Close()

	tokenSource := config.TokenSource(ctx, tok)
	client := oauth2.NewClient(ctx, tokenSource)

	srv, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, "", func() {}, fmt.Errorf("gagal inisialisasi google drive service: %v", err)
	}

	persistToken := func() {
		newToken, tokErr := tokenSource.Token()
		if tokErr == nil && newToken.AccessToken != tok.AccessToken {
			if saveErr := saveTokenToFile(tokenPath, newToken); saveErr != nil {
				slog.Warn("Gagal menyimpan token yang sudah di-refresh", "error", saveErr)
			} else {
				slog.Info("Token OAuth2 berhasil di-refresh dan disimpan otomatis")
			}
		}
	}

	return srv, folderID, persistToken, nil
}

// UploadToGDrive mengunggah file terenkripsi ke Google Drive menggunakan OAuth2.
// Token akan di-refresh secara otomatis dan disimpan kembali ke token.json.
func UploadToGDrive(filePath string) error {
	if os.Getenv("GDRIVE_FOLDER_ID") == "" {
		slog.Warn("GDRIVE_FOLDER_ID kosong, melewati upload Google Drive")
		return nil
	}

	ctx := context.Background()
	srv, folderID, persistToken, err := initGDriveService(ctx)
	if err != nil {
		return err
	}

	/* #nosec G304 */
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("gagal membaca file backup: %v", err)
	}
	defer func() { _ = f.Close() }()

	baseName := filepath.Base(filePath)

	fileMetadata := &drive.File{
		Name:    baseName,
		Parents: []string{folderID},
	}

	_, err = srv.Files.Create(fileMetadata).Media(f).SupportsAllDrives(true).Do()
	if err != nil {
		return fmt.Errorf("gagal upload ke google drive: %v", err)
	}

	slog.Info("Backup berhasil diunggah ke Google Drive", "filename", baseName)
	persistToken()

	// 5. Proses Auto-Cleanup (Batasi maksimal file)
	cleanupGDriveBackups(srv, folderID)

	return nil
}

// ListGDriveBackups mengambil daftar file backup di folder Google Drive urut terbaru ke terlama.
func ListGDriveBackups(ctx context.Context) ([]GDriveBackupFile, error) {
	srv, folderID, persistToken, err := initGDriveService(ctx)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf("'%s' in parents and trashed = false", folderID)
	fileList, err := srv.Files.List().
		Q(query).
		OrderBy("createdTime desc").
		SupportsAllDrives(true).
		IncludeItemsFromAllDrives(true).
		Fields("files(id, name, createdTime, size)").
		Do()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar file di Google Drive: %v", err)
	}
	persistToken()

	results := make([]GDriveBackupFile, 0, len(fileList.Files))
	for _, f := range fileList.Files {
		results = append(results, GDriveBackupFile{
			ID:          f.Id,
			Name:        f.Name,
			CreatedTime: f.CreatedTime,
			Size:        f.Size,
		})
	}
	return results, nil
}

// DownloadGDriveFile mengunduh satu file dari Google Drive ke path lokal secara atomik.
func DownloadGDriveFile(ctx context.Context, fileID, destPath string) error {
	srv, _, persistToken, err := initGDriveService(ctx)
	if err != nil {
		return err
	}

	resp, err := srv.Files.Get(fileID).SupportsAllDrives(true).Download()
	if err != nil {
		return fmt.Errorf("gagal mengunduh file dari Google Drive: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	tmpPath := destPath + ".tmp"
	/* #nosec G304 */
	out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("gagal membuat file output: %v", err)
	}

	if _, err := io.Copy(out, resp.Body); err != nil {
		_ = out.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal menyalin stream Google Drive: %v", err)
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal menutup file backup: %v", err)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("gagal menyimpan file backup: %v", err)
	}
	persistToken()
	return nil
}

// saveTokenToFile menyimpan token OAuth2 ke file JSON.
func saveTokenToFile(path string, token *oauth2.Token) error {
	/* #nosec G304 */
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("gagal membuat file token: %v", err)
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(token)
}

func cleanupGDriveBackups(srv *drive.Service, folderID string) {
	// Ambil limit dari .env, default 10 file
	maxFilesStr := os.Getenv("MAX_BACKUP_FILES")
	maxFiles := 10 // default
	if maxFilesStr != "" {
		_, _ = fmt.Sscanf(maxFilesStr, "%d", &maxFiles)
	}

	if maxFiles <= 0 {
		return // Tidak ada batasan jika di-set 0
	}

	query := fmt.Sprintf("'%s' in parents and trashed = false", folderID)
	// OrderBy createdTime (yang terlama di urutan pertama)
	fileList, err := srv.Files.List().Q(query).OrderBy("createdTime").Fields("files(id, name, createdTime)").Do()
	if err != nil {
		slog.Error("Gagal mengambil daftar file untuk cleanup GDrive", "error", err)
		return
	}

	filesCount := len(fileList.Files)
	if filesCount > maxFiles {
		deleteCount := filesCount - maxFiles
		slog.Info("Mendeteksi file backup. Menghapus file terlama...", "total", filesCount, "deleteCount", deleteCount)

		for i := 0; i < deleteCount; i++ {
			oldestFile := fileList.Files[i]
			err := srv.Files.Delete(oldestFile.Id).Do()
			if err != nil {
				slog.Error("Gagal menghapus file backup lama di GDrive", "file", oldestFile.Name, "error", err)
			} else {
				slog.Info("Berhasil menghapus backup lama di GDrive", "file", oldestFile.Name)
			}
		}
	}
}
