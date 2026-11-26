package ai

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/tahunajaran"
)

func respondAIError(w http.ResponseWriter, err error) {
	msg := err.Error()
	switch {
	case msg == "Sekolah tidak melanggan paket Diniyah":
		response.Error(w, http.StatusForbidden, msg, err)
	case strings.Contains(msg, "Gemini API Error (503)"):
		response.Error(w, http.StatusServiceUnavailable, "Layanan Google Gemini sedang padat (503). Silakan klik ulang tombol evaluasi beberapa detik lagi.", err)
	case strings.Contains(msg, "Gemini API Error (429)"):
		response.Error(w, http.StatusTooManyRequests, "Batas permintaan Google Gemini sementara tercapai (429). Silakan tunggu sebentar lalu coba lagi.", err)
	default:
		response.Error(w, http.StatusInternalServerError, msg, err)
	}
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

