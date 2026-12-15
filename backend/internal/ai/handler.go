package ai

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/tahunajaran"
)

func friendlyAIUserMessage(err error) (int, string) {
	if err == nil {
		return http.StatusOK, ""
	}
	var aiErr *AIError
	if errors.As(err, &aiErr) {
		switch aiErr.Kind {
		case "quota":
			return http.StatusTooManyRequests, "Kuota asisten AI sedang penuh sementara. Silakan tunggu 1–2 menit lalu tekan tombol Evaluasi lagi."
		case "busy":
			return http.StatusServiceUnavailable, "Layanan asisten AI sedang sibuk saat ini. Silakan coba tekan tombol Evaluasi beberapa saat lagi."
		case "timeout", "network":
			return http.StatusGatewayTimeout, "Koneksi ke layanan asisten AI membutuhkan waktu terlalu lama. Silakan coba beberapa saat lagi atau lihat grafik yang sudah tersedia."
		case "config":
			return http.StatusServiceUnavailable, "Layanan asisten AI belum aktif atau pengaturannya perlu diperiksa Admin. Grafik dan rekap nilai tetap bisa digunakan normal."
		case "empty":
			return http.StatusBadGateway, "Asisten AI belum menghasilkan ringkasan untuk data ini. Silakan coba lagi sekali lagi."
		default:
			return http.StatusServiceUnavailable, "Ringkasan AI belum bisa dimuat saat ini. Data grafik dan rekap nilai tetap dapat dilihat seperti biasa."
		}
	}

	msg := err.Error()
	switch {
	case msg == "Sekolah tidak melanggan paket Diniyah":
		return http.StatusForbidden, "Fitur analisis AI Diniyah belum diaktifkan untuk jenjang sekolah ini."
	case msg == "Belum ada data nilai diniyah di semester ini":
		return http.StatusUnprocessableEntity, "Siswa ini belum memiliki nilai Diniyah pada semester aktif untuk dianalisis AI."
	case msg == "Riwayat kelas (saat ini) tidak ditemukan", msg == "Siswa tidak terdaftar di sekolah Anda":
		return http.StatusNotFound, "Data siswa pada jenjang dan tahun ajaran aktif tidak ditemukan."
	case strings.Contains(msg, "Gagal memuat nilai diniyah siswa"):
		return http.StatusInternalServerError, "Data nilai Diniyah siswa sedang gagal dibaca. Silakan muat ulang halaman."
	case strings.Contains(msg, "(503)"):
		return http.StatusServiceUnavailable, "Layanan asisten AI sedang sibuk saat ini. Silakan coba lagi beberapa saat."
	case strings.Contains(msg, "(429)"):
		return http.StatusTooManyRequests, "Kuota asisten AI sedang penuh sementara. Silakan tunggu sebentar lalu coba lagi."
	default:
		return http.StatusServiceUnavailable, "Analisis AI belum dapat dibuat saat ini. Data nilai dan grafik tetap tampil normal."
	}
}

func respondAIError(w http.ResponseWriter, err error) {
	status, friendlyMsg := friendlyAIUserMessage(err)
	slog.Warn("AI analytics request failed", "status", status, "detail", err)
	response.Error(w, status, friendlyMsg, nil)
}

// AnalitikSiswaDiniyahHandler memproses request HTTP untuk mendapatkan AI Analitik Diniyah Siswa
func AnalitikSiswaDiniyahHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	siswaID, err := strconv.Atoi(vars["siswa_id"])
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Siswa tidak valid", err)
		return
	}

	forceRefresh := r.URL.Query().Get("force") == "true"

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	sekolahIDStr, _ := vars["sekolah_id"]
	sekolahID, _ := strconv.Atoi(sekolahIDStr)

	// Panggil Service Diniyah AI
	aiHTML, err := GenerateAnalitikSiswaDiniyah(siswaID, sekolahID, taID, semID, forceRefresh)
	if err != nil {
		respondAIError(w, err)
		return
	}

	// Return data html murni dalam json format yang siap disisipkan ke DOM
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"siswa_id": siswaID,
		"ai_html":  aiHTML,
	})
}

type MesoRequest struct {
	FilterJudul string `json:"filter_judul"`
	TotalSiswa  int    `json:"total_siswa"`
	SangatBaik  int    `json:"sangat_baik"`
	Baik        int    `json:"baik"`
	Cukup       int    `json:"cukup"`
	Risiko      int    `json:"risiko"`
	Remedial    int    `json:"remedial"`
}

// AnalitikKelasDiniyahHandler memproses request HTTP untuk mendapatkan AI Analitik Diniyah tingkat Kelas (Meso)
func AnalitikKelasDiniyahHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sekolahID, err := strconv.Atoi(vars["sekolah_id"])
	if err != nil || sekolahID <= 0 {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	var payload MesoRequest
	importJson := json.NewDecoder(r.Body)
	if err := importJson.Decode(&payload); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
		return
	}

	forceRefresh := r.URL.Query().Get("force") == "true"

	// Panggil Service Diniyah AI tingkat kelas
	aiHTML, err := GenerateAnalitikKelasDiniyah(sekolahID, taID, semID, payload, forceRefresh)
	if err != nil {
		respondAIError(w, err)
		return
	}

	// Return data json
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"sekolah_id": sekolahID,
		"ai_html":    aiHTML,
	})
}

