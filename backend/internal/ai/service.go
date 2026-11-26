package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const defaultGeminiModel = "gemini-3.8-flash"

var (
	geminiAPIBaseURL    = "https://generativelanguage.googleapis.com/v1beta/models"
	geminiFallbackList  = []string{"gemini-3.8-flash", "gemini-3.5-flash-lite", "gemini-flash-lite-latest"}
	geminiRetryBackoffs = []time.Duration{400 * time.Millisecond}
)

type GeminiRequest struct {
	Contents []Content `json:"contents"`
}

type Content struct {
	Parts []Part `json:"parts"`
}

type Part struct {
	Text string `json:"text"`
}

type GeminiResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
}

// Fallback API Keys (Disuntikkan dari Mockup)
var fallbackAPIKeys = []string{
	// Kunci API ditarik murni dari .env, tidak boleh hardcode di sini demi keamanan
}

// resolveGeminiModels menentukan urutan model Gemini yang dicoba (memperbarui gemini-2.0-flash dan menyiapkan fallback ringan saat overload).
func resolveGeminiModels(envModel string) []string {
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(envModel), "models/"))
	seen := make(map[string]bool)
	var list []string
	add := func(m string) {
		if m != "" && !seen[m] {
			seen[m] = true
			list = append(list, m)
		}
	}

	if cleaned != "" && !strings.EqualFold(cleaned, "gemini-2.0-flash") {
		add(cleaned)
	}
	for _, m := range geminiFallbackList {
		add(m)
	}
	return list
}

func callGeminiModel(client *http.Client, model, apiKey string, jsonData []byte) (string, int, error) {
	url := fmt.Sprintf("%s/%s:generateContent?key=%s", strings.TrimRight(geminiAPIBaseURL, "/"), model, apiKey)
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", 0, fmt.Errorf("Gagal menghubungi server AI: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", resp.StatusCode, fmt.Errorf("Gemini API Error (%d): %s", resp.StatusCode, string(body))
	}

	var result GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", resp.StatusCode, fmt.Errorf("Gagal decode respons AI: %v", err)
	}

	if len(result.Candidates) > 0 && len(result.Candidates[0].Content.Parts) > 0 {
		return result.Candidates[0].Content.Parts[0].Text, resp.StatusCode, nil
	}
	return "", resp.StatusCode, fmt.Errorf("Respons AI kosong")
}

// AskGemini mengirim prompt ke Gemini dan mengembalikan respons teksnya.
func AskGemini(prompt string) (string, error) {
	// Kumpulkan semua keys yang tersedia (Env + Fallbacks)
	var availableKeys []string

	// Cek environment variables yang disiapkan user (GEMINI_API_KEY, 1, 2, 3)
	if envKey := os.Getenv("GEMINI_API_KEY"); envKey != "" {
		availableKeys = append(availableKeys, envKey)
	}
	if envKey1 := os.Getenv("GEMINI_API_KEY_1"); envKey1 != "" {
		availableKeys = append(availableKeys, envKey1)
	}
	if envKey2 := os.Getenv("GEMINI_API_KEY_2"); envKey2 != "" {
		availableKeys = append(availableKeys, envKey2)
	}
	if envKey3 := os.Getenv("GEMINI_API_KEY_3"); envKey3 != "" {
		availableKeys = append(availableKeys, envKey3)
	}

	availableKeys = append(availableKeys, fallbackAPIKeys...)

	// Deduplicate keys
	uniqueKeys := make(map[string]bool)
	var finalKeys []string
	for _, k := range availableKeys {
		if !uniqueKeys[k] {
			uniqueKeys[k] = true
			finalKeys = append(finalKeys, k)
		}
	}

	if len(finalKeys) == 0 {
		return "", fmt.Errorf("GEMINI_API_KEY tidak ditemukan di .env maupun fallback")
	}

	reqData := map[string]interface{}{
		"contents": []interface{}{
			map[string]interface{}{
				"parts": []interface{}{
					map[string]string{"text": prompt},
				},
			},
		},
	}

	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return "", fmt.Errorf("Gagal menyusun payload AI: %v", err)
	}

	var lastErr error
	// Per-attempt timeout 12 detik agar masih cukup ruang untuk retry & fallback model di bawah batas HTTP WriteTimeout.
	client := &http.Client{Timeout: 12 * time.Second}
	models := resolveGeminiModels(os.Getenv("GEMINI_MODEL"))
	deadline := time.Now().Add(30 * time.Second)

	for _, model := range models {
		tryNextModel := false
		for _, apiKey := range finalKeys {
			for attempt := 0; attempt <= len(geminiRetryBackoffs); attempt++ {
				if time.Now().After(deadline) {
					break
				}
				text, status, callErr := callGeminiModel(client, model, apiKey, jsonData)
				if callErr == nil {
					return text, nil
				}
				lastErr = callErr

				if status == http.StatusOK && strings.Contains(callErr.Error(), "Gagal decode") {
					return "", callErr
				}
				if status == http.StatusNotFound {
					// Model tidak tersedia pada key ini, langsung pindah ke model cadangan.
					tryNextModel = true
					break
				}
				isTransient := status == 0 || status == http.StatusTooManyRequests || status >= http.StatusInternalServerError
				if !isTransient {
					break
				}
				if status == http.StatusServiceUnavailable || status == http.StatusTooManyRequests {
					tryNextModel = true
				}
				if attempt < len(geminiRetryBackoffs) && time.Now().Add(geminiRetryBackoffs[attempt]).Before(deadline) {
					time.Sleep(geminiRetryBackoffs[attempt])
				}
			}
			if tryNextModel && lastErr != nil && strings.Contains(lastErr.Error(), "(404)") {
				break
			}
		}
		if !tryNextModel || time.Now().After(deadline) {
			break
		}
	}

	// SEMENTARA DIMATIKAN AGAR ERROR ASLI GOOGLE (429 QUOTA EXCEEDED / 503) TAMPIL DI LAYAR
	// JIKA SEMUA KEY MENGALAMI 503 HIGH DEMAND ATAU TIMEOUT, KEMBALIKAN MOCK DATA
	// if lastErr != nil && (strings.Contains(lastErr.Error(), "503") || strings.Contains(lastErr.Error(), "Timeout") || strings.Contains(lastErr.Error(), "deadline exceeded")) {
	// 	slog.Warn("Menggunakan Data Mock karena Gemini Overload/Timeout")
	// 	isMeso := strings.Contains(prompt, "distribusi nilai Rapor Diniyah dari")
	// 	if isMeso {
	// 		return `
	// <li style="margin-bottom:0.5rem;"><strong>1. Peta Kekuatan:</strong> Sebagian besar siswa menunjukkan penguasaan materi yang stabil pada mapel inti. <span style="color:red; font-size:0.7rem;">[MOCK API 503]</span></li>
	// <li style="margin-bottom:0.5rem;"><strong>2. Titik Lemah (Risiko):</strong> Terdapat kelompok kecil yang masih memerlukan pendampingan intensif.</li>
	// <li style="margin-bottom:0.5rem;"><strong>3. Akar Masalah (Hipotesis):</strong> Kurangnya variasi metode belajar yang mengakibatkan kejenuhan pada beberapa santri.</li>
	// <li style="margin-bottom:0.5rem;"><strong>4. Saran Strategi 1:</strong> Terapkan pembelajaran berbasis proyek untuk meningkatkan partisipasi aktif.</li>
	// <li style="margin-bottom:0.5rem;"><strong>5. Saran Strategi 2:</strong> Lakukan pengelompokan berdasarkan minat untuk efisiensi.</li>
	// <li style="margin-bottom:0.5rem;"><strong>6. Strategi Pendekatan Kelas:</strong> Berikan tanggung jawab kepada siswa unggul untuk menjadi tutor sebaya.</li>
	// `, nil
	// 	}
		
	// 	return `
	// <li style="margin-bottom:0.5rem;"><strong>1. Rata-Rata Nilai Tahun Sekarang:</strong> 88.50 <span style="color:red; font-size:0.7rem;">[MOCK API 503]</span></li>
	// <li style="margin-bottom:0.5rem;"><strong>2. Persentase Kenaikan/Penurunan:</strong> Naik 5% dari semester lalu.</li>
	// <li style="margin-bottom:0.5rem;"><strong>3. Mapel dengan Nilai Tertinggi:</strong> Fiqih Ibadah</li>
	// <li style="margin-bottom:0.5rem;"><strong>4. Mapel dengan Nilai Terendah:</strong> Bahasa Arab</li>
	// <li style="margin-bottom:0.5rem;"><strong>5. Temuan Anomali (Jika Ada):</strong> Tidak ditemukan anomali nilai yang signifikan.</li>
	// <li style="margin-bottom:0.5rem;"><strong>6. Kesimpulan:</strong> Siswa menunjukkan perkembangan stabil yang konsisten.</li>
	// <li style="margin-bottom:0.5rem;"><strong>7. Rekomendasi Guru:</strong> Terus dorong siswa mempertahankan pola belajar mandirinya.</li>
	// `, nil
	// }

	return "", fmt.Errorf("Gagal menghubungi Google Gemini: %v", lastErr)
}
