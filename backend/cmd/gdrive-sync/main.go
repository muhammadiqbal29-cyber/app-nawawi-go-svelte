package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"siakad-nawawi-be/internal/backup"

	"github.com/joho/godotenv"
)

func loadEnvFile() {
	for _, p := range []string{".env", "../.env"} {
		if _, err := os.Stat(p); err == nil {
			_ = godotenv.Load(p)
			return
		}
	}
}

func formatWIB(iso string) string {
	t, err := time.Parse(time.RFC3339, iso)
	if err != nil {
		return iso
	}
	wib := time.FixedZone("WIB", 7*3600)
	return t.In(wib).Format("2006-01-02 15:04:05 WIB")
}

func main() {
	loadEnvFile()
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: gdrive-sync <list|pull-latest> [--out <dir>]")
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	sub := os.Args[1]
	switch sub {
	case "list":
		files, err := backup.ListGDriveBackups(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
		if len(files) == 0 {
			fmt.Println("Tidak ada file backup di folder Google Drive.")
			return
		}
		for i, f := range files {
			sizeKB := float64(f.Size) / 1024.0
			fmt.Printf("%2d. %-45s | %-24s | %8.1f KB | %s\n", i+1, f.Name, formatWIB(f.CreatedTime), sizeKB, f.ID)
		}

	case "pull-latest":
		fs := flag.NewFlagSet("pull-latest", flag.ExitOnError)
		outDir := fs.String("out", filepath.Join(os.Getenv("HOME"), "siakad-backups", "gdrive"), "Output directory")
		_ = fs.Parse(os.Args[2:])

		files, err := backup.ListGDriveBackups(ctx)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
		if len(files) == 0 {
			fmt.Fprintln(os.Stderr, "ERROR: Tidak ada file backup di folder Google Drive.")
			os.Exit(1)
		}

		if err := os.MkdirAll(*outDir, 0750); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: gagal membuat direktori output: %v\n", err)
			os.Exit(1)
		}

		latest := files[0]
		encPath := filepath.Join(*outDir, filepath.Base(latest.Name))
		if err := backup.DownloadGDriveFile(ctx, latest.ID, encPath); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}

		gzPath := filepath.Join(*outDir, "gdrive_latest.sql.gz")
		if err := backup.DecryptToGzip(encPath, gzPath); err != nil {
			fmt.Fprintf(os.Stderr, "ERROR dekripsi: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("FILE=%s\nCREATED_WIB=%s\nENC_PATH=%s\nGZ_PATH=%s\n",
			latest.Name, formatWIB(latest.CreatedTime), encPath, gzPath)

	default:
		fmt.Fprintf(os.Stderr, "Subcommand tidak dikenal: %s\n", sub)
		os.Exit(2)
	}
}
