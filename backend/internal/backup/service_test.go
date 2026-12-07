package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDecryptToGzip(t *testing.T) {
	t.Setenv("BACKUP_ENCRYPTION_KEY", "12345678901234567890123456789012")

	tmpDir := t.TempDir()
	srcPlain := filepath.Join(tmpDir, "sample.txt")
	encFile := filepath.Join(tmpDir, "sample.sql.gz.enc")
	outGz := filepath.Join(tmpDir, "restored.sql.gz")

	payload := []byte("fake-gzip-bytes-for-test")
	if err := os.WriteFile(srcPlain, payload, 0600); err != nil {
		t.Fatalf("gagal tulis source: %v", err)
	}
	if err := encryptFile(srcPlain, encFile); err != nil {
		t.Fatalf("encryptFile gagal: %v", err)
	}

	if err := DecryptToGzip(encFile, outGz); err != nil {
		t.Fatalf("DecryptToGzip gagal: %v", err)
	}

	// File .enc sumber tidak boleh terhapus oleh DecryptToGzip
	if _, err := os.Stat(encFile); err != nil {
		t.Fatalf("file sumber .enc seharusnya tetap ada: %v", err)
	}

	got, err := os.ReadFile(outGz)
	if err != nil {
		t.Fatalf("gagal baca output: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("isi hasil dekripsi berbeda: got=%q want=%q", string(got), string(payload))
	}

	if err := DecryptToGzip(filepath.Join(tmpDir, "bukan.gz"), outGz); err == nil {
		t.Fatal("seharusnya menolak file non-.enc")
	}
}
