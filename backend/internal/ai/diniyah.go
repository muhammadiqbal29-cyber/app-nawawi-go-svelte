package ai

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/redis"
)

var (
	dangerousBlockRegexes = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`),
		regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`),
		regexp.MustCompile(`(?is)<iframe[^>]*>.*?</iframe>`),
		regexp.MustCompile(`(?is)<object[^>]*>.*?</object>`),
		regexp.MustCompile(`(?is)<embed[^>]*>.*?</embed>`),
	}
	eventAttrRegex = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>]+)`)
	htmlTagRegex   = regexp.MustCompile(`(?is)</?([a-z0-9]+)([^>]*)>`)
)

// sanitizeAIHTML membersihkan tag berbahaya dan hanya mempertahankan tag daftar yang diizinkan (<li>, <strong>, <b>, <em>, <i>, <br>).
func sanitizeAIHTML(raw string) string {
	cleaned := strings.ReplaceAll(raw, "```html", "")
	cleaned = strings.ReplaceAll(cleaned, "```", "")
	cleaned = strings.TrimSpace(cleaned)
	for _, re := range dangerousBlockRegexes {
		cleaned = re.ReplaceAllString(cleaned, "")
	}
	cleaned = eventAttrRegex.ReplaceAllString(cleaned, "")

	allowed := map[string]bool{
		"li": true, "strong": true, "b": true, "em": true, "i": true, "br": true,
	}
	cleaned = htmlTagRegex.ReplaceAllStringFunc(cleaned, func(match string) string {
		sub := htmlTagRegex.FindStringSubmatch(match)
		if len(sub) < 2 {
			return ""
		}
		tag := strings.ToLower(sub[1])
		if !allowed[tag] {
			if tag == "ul" || tag == "ol" {
				return ""
			}
			return html.EscapeString(match)
		}
		if strings.HasPrefix(match, "</") {
			return "</" + tag + ">"
		}
		if tag == "br" {
			return "<br>"
		}
		if tag == "li" {
			return `<li style="margin-bottom:0.5rem;">`
		}
		return "<" + tag + ">"
	})
	return strings.TrimSpace(cleaned)
}

func schoolSupportsDiniyah(fitur string) bool {
	lower := strings.ToLower(fitur)
	return strings.Contains(lower, "input_diniyah") || strings.Contains(lower, "diniyah")
}

func effectiveNilaiRapor(n models.NilaiDiniyah) float64 {
	if n.NilaiRapor > 0 {
		return n.NilaiRapor
	}
	return (n.RataUh * 0.40) + (float64(n.NaPts) * 0.30) + (float64(n.Pas) * 0.30)
}

func fetchSiswaDiniyahByPeriod(siswaID, sekolahID, taID, semID int) ([]models.NilaiDiniyah, error) {
	var rows []models.NilaiDiniyah
	err := database.DB.Model(&models.NilaiDiniyah{}).
		Select("nilai_diniyahs.*").
		Joins("INNER JOIN mapel_diniyahs m ON m.id = nilai_diniyahs.mapel_diniyah_id").
		Where("nilai_diniyahs.siswa_id = ? AND m.sekolah_id = ? AND nilai_diniyahs.tahun_ajaran_id = ? AND nilai_diniyahs.semester_id = ?",
			siswaID, sekolahID, taID, semID).
		Where("(nilai_diniyahs.rata_uh > 0 OR nilai_diniyahs.murni_pts > 0 OR nilai_diniyahs.na_pts > 0 OR nilai_diniyahs.pas > 0 OR nilai_diniyahs.nilai_rapor > 0)").
		Order("m.urutan ASC, m.nama_mapel ASC").
		Find(&rows).Error
	return rows, err
}

func verifySiswaInSekolahPeriod(siswaID, sekolahID, taID int, hasCurrentScores bool) error {
	var riwayat models.RiwayatKelas
	err := database.DB.Where("siswa_id = ? AND tahun_ajaran_id = ?", siswaID, taID).First(&riwayat).Error
	if err != nil {
		if hasCurrentScores {
			return nil
		}
		return fmt.Errorf("Riwayat kelas (saat ini) tidak ditemukan")
	}

	if riwayat.SekolahID == sekolahID || hasCurrentScores {
		return nil
	}
	if riwayat.KelasID != nil {
		var kelas models.Kelas
		if errKelas := database.DB.First(&kelas, *riwayat.KelasID).Error; errKelas == nil && kelas.SekolahID == sekolahID {
			return nil
		}
	}
	return fmt.Errorf("Siswa tidak terdaftar di sekolah Anda")
}

// GenerateAnalitikSiswaDiniyah menghasilkan evaluasi longitudinal (Periode Sebelumnya vs Periode Aktif) untuk Siswa
func GenerateAnalitikSiswaDiniyah(siswaID, sekolahID, taID, semID int, forceRefresh bool) (string, error) {
	// Cek apakah Sekolah menggunakan paket Diniyah
	var sekolah models.Sekolah
	if err := database.DB.First(&sekolah, sekolahID).Error; err != nil || !schoolSupportsDiniyah(sekolah.Fitur) {
		return "", fmt.Errorf("Sekolah tidak melanggan paket Diniyah")
	}

	// 1. Ambil nilai Diniyah periode aktif (konsisten dengan Dashboard & Input Nilai lewat mapel sekolah)
	nilaiSekarang, err := fetchSiswaDiniyahByPeriod(siswaID, sekolahID, taID, semID)
	if err != nil {
		return "", fmt.Errorf("Gagal memuat nilai diniyah siswa")
	}

	// 2. Verifikasi kepesertaan siswa di sekolah ini pada TA tersebut
	if err := verifySiswaInSekolahPeriod(siswaID, sekolahID, taID, len(nilaiSekarang) > 0); err != nil {
		return "", err
	}

	if len(nilaiSekarang) == 0 {
		return "", fmt.Errorf("Belum ada data nilai diniyah di semester ini")
	}

	// 3. Ambil data mapel untuk referensi nama mapel
	var mapels []models.MapelDiniyah
	database.DB.Where("sekolah_id = ?", sekolahID).Find(&mapels)
	mapelMap := make(map[int]string)
	for _, m := range mapels {
		mapelMap[m.ID] = m.NamaMapel
	}

	// 4. Cari periode historis terakhir sebelum periode saat ini agar evaluasi longitudinal faktual
	var prevNilai []models.NilaiDiniyah
	var prevPeriod struct {
		TahunAjaranID int
		SemesterID    int
	}
	errPrev := database.DB.Model(&models.NilaiDiniyah{}).
		Select("nilai_diniyahs.tahun_ajaran_id, nilai_diniyahs.semester_id").
		Joins("INNER JOIN mapel_diniyahs m ON m.id = nilai_diniyahs.mapel_diniyah_id").
		Where("nilai_diniyahs.siswa_id = ? AND m.sekolah_id = ? AND (nilai_diniyahs.tahun_ajaran_id < ? OR (nilai_diniyahs.tahun_ajaran_id = ? AND nilai_diniyahs.semester_id < ?))",
			siswaID, sekolahID, taID, taID, semID).
		Order("nilai_diniyahs.tahun_ajaran_id DESC, nilai_diniyahs.semester_id DESC").
		Limit(1).
		Scan(&prevPeriod).Error
	if errPrev == nil && prevPeriod.TahunAjaranID > 0 {
		prevNilai, _ = fetchSiswaDiniyahByPeriod(siswaID, sekolahID, prevPeriod.TahunAjaranID, prevPeriod.SemesterID)
	}

	// 5. Susun string data untuk Prompt (dan digest data untuk mencegah cache Redis kedaluwarsa saat nilai berubah)
	var dataString strings.Builder
	dataString.WriteString(fmt.Sprintf("Sekolah: %s (%s)\n", sekolah.NamaSekolah, sekolah.Jenjang))
	dataString.WriteString("Data nilai Diniyah (Periode Aktif):\n")
	for _, n := range nilaiSekarang {
		nama, exists := mapelMap[n.MapelDiniyahID]
		if !exists {
			nama = fmt.Sprintf("Mapel ID %d (Dihapus)", n.MapelDiniyahID)
		}
		dataString.WriteString(fmt.Sprintf("- Mapel %s: RataUH=%.2f, NAPTS=%d, PAS=%d, Rapor=%.2f\n", nama, n.RataUh, n.NaPts, n.Pas, effectiveNilaiRapor(n)))
	}

	if len(prevNilai) > 0 {
		dataString.WriteString("\nData nilai Diniyah (Periode Sebelumnya sebagai pembanding):\n")
		for _, n := range prevNilai {
			nama, exists := mapelMap[n.MapelDiniyahID]
			if !exists {
				nama = fmt.Sprintf("Mapel ID %d (Dihapus)", n.MapelDiniyahID)
			}
			dataString.WriteString(fmt.Sprintf("- Mapel %s: RataUH=%.2f, NAPTS=%d, PAS=%d, Rapor=%.2f\n", nama, n.RataUh, n.NaPts, n.Pas, effectiveNilaiRapor(n)))
		}
	}

	digestBytes := sha256.Sum256([]byte(dataString.String()))
	cacheKey := fmt.Sprintf("ai:diniyah:siswa:s%d:id%d:ta%d:sem%d:%s",
		sekolahID, siswaID, taID, semID, hex.EncodeToString(digestBytes[:8]),
	)

	if !forceRefresh && redis.Client != nil {
		cachedResult, err := redis.Client.Get(redis.Ctx, cacheKey).Result()
		if err == nil && cachedResult != "" {
			return cachedResult, nil
		}
	}

	// Susun Prompt sesuai instruksi ketat
	prompt := fmt.Sprintf(`Bertindaklah sebagai Pakar Evaluasi Pendidikan.
Analisis data akademik siswa berikut ini:
%s

Aturan Mutlak (Penting!):
1. ANOMALI: "Anomali" bukanlah perbedaan nilai antar mapel yang berbeda. Anomali adalah lonjakan atau penurunan nilai yang ekstrem pada SATU MAPEL YANG SAMA melintasi waktu atau kesenjangan ekstrem antara harian (UH) dan ujian (PTS/PAS).
2. JANGAN MEMAKSAKAN ANOMALI: Jika nilai stabil dan wajar, katakan "Tidak ditemukan anomali nilai yang signifikan" dan jangan mengarang.
3. JANGAN MENGARANG DATA: Jika tidak ada data pembanding periode sebelumnya, tulis apa adanya bahwa belum ada data perbandingan periode sebelumnya.
4. OUTPUT FORMAT: Hasilkan 7 poin evaluasi berformat HTML murni berupa tag <li> (tanpa tag <ul> di luarnya). Dilarang membungkus dengan tag markdown.
Format Poin:
<li style="margin-bottom:0.5rem;"><strong>1. Rata-Rata Nilai Periode Aktif:</strong> [isi]</li>
<li style="margin-bottom:0.5rem;"><strong>2. Perbandingan Periode Sebelumnya:</strong> [isi perbandingan rata-rata dan arah perubahan jika ada data pembanding, atau jelaskan belum ada data pembanding]</li>
<li style="margin-bottom:0.5rem;"><strong>3. Mapel dengan Nilai Tertinggi:</strong> [isi]</li>
<li style="margin-bottom:0.5rem;"><strong>4. Mapel dengan Nilai Terendah:</strong> [isi]</li>
<li style="margin-bottom:0.5rem;"><strong>5. Temuan Anomali (Jika Ada):</strong> [isi dengan jujur sesuai Aturan Mutlak 1 & 2]</li>
<li style="margin-bottom:0.5rem;"><strong>6. Kesimpulan:</strong> [isi]</li>
<li style="margin-bottom:0.5rem;"><strong>7. Rekomendasi Guru:</strong> [isi]</li>
`, dataString.String())

	// 6. Panggil Gemini
	aiResult, err := AskGemini(prompt)
	if err != nil {
		return "", err
	}

	aiResult = sanitizeAIHTML(aiResult)

	// Simpan ke cache 24 jam
	if redis.Client != nil {
		redis.Client.Set(context.Background(), cacheKey, aiResult, 24*time.Hour)
	}

	return aiResult, nil
}

// GenerateAnalitikKelasDiniyah menghasilkan evaluasi distribusi nilai tingkat kelas (Meso) terisolasi per sekolah & periode
func GenerateAnalitikKelasDiniyah(sekolahID, taID, semID int, payload MesoRequest, forceRefresh bool) (string, error) {
	var sekolah models.Sekolah
	if err := database.DB.First(&sekolah, sekolahID).Error; err != nil || !schoolSupportsDiniyah(sekolah.Fitur) {
		return "", fmt.Errorf("Sekolah tidak melanggan paket Diniyah")
	}

	rawSignature := fmt.Sprintf("s%d:ta%d:sem%d:%s:%d:%d:%d:%d:%d:%d",
		sekolahID, taID, semID, payload.FilterJudul,
		payload.TotalSiswa, payload.SangatBaik, payload.Baik, payload.Cukup, payload.Risiko, payload.Remedial,
	)
	hashBytes := sha256.Sum256([]byte(rawSignature))
	cacheKey := "ai:diniyah:meso:" + hex.EncodeToString(hashBytes[:16])

	if !forceRefresh && redis.Client != nil {
		cachedResult, err := redis.Client.Get(redis.Ctx, cacheKey).Result()
		if err == nil && cachedResult != "" {
			return cachedResult, nil
		}
	}

	// Susun Prompt Meso (Kelas/Angkatan)
	prompt := fmt.Sprintf(`Bertindaklah sebagai Pakar Evaluasi Pendidikan.
Berikut adalah distribusi nilai Rapor Diniyah untuk %s (Jenjang %s) dari %d entri nilai pada kelompok %s:
- Sangat Baik (90-100) : %d
- Baik (80-89)         : %d
- Cukup (70-79)        : %d
- Risiko (60-69)       : %d
- Remedial (<60)       : %d

Berikan analisis objektif mengenai pemerataan pemahaman di kelompok ini sesuai konteks jenjang %s.
OUTPUT FORMAT: Hasilkan tepat 6 poin evaluasi berformat HTML murni berupa tag <li> (tanpa tag <ul> di luarnya). Dilarang keras membungkus dengan tag markdown.
Format Poin:
<li style="margin-bottom:0.5rem;"><strong>1. Peta Kekuatan:</strong> [Analisis 1 kalimat singkat]</li>
<li style="margin-bottom:0.5rem;"><strong>2. Titik Lemah (Risiko):</strong> [Analisis 1 kalimat singkat]</li>
<li style="margin-bottom:0.5rem;"><strong>3. Akar Masalah (Hipotesis):</strong> [Analisis 1 kalimat singkat]</li>
<li style="margin-bottom:0.5rem;"><strong>4. Saran Strategi 1:</strong> [Tindakan praktis 1 kalimat]</li>
<li style="margin-bottom:0.5rem;"><strong>5. Saran Strategi 2:</strong> [Tindakan praktis 1 kalimat]</li>
<li style="margin-bottom:0.5rem;"><strong>6. Strategi Pendekatan Kelompok:</strong> [Tindakan spesifik berbasis data di atas, 1 kalimat]</li>
`, sekolah.NamaSekolah, sekolah.Jenjang, payload.TotalSiswa, payload.FilterJudul,
		payload.SangatBaik, payload.Baik, payload.Cukup, payload.Risiko, payload.Remedial, sekolah.Jenjang)

	aiResult, err := AskGemini(prompt)
	if err != nil {
		return "", err
	}

	aiResult = sanitizeAIHTML(aiResult)

	if redis.Client != nil {
		redis.Client.Set(context.Background(), cacheKey, aiResult, 24*time.Hour)
	}

	return aiResult, nil
}
