package guru

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/tahunajaran"
)

type DashboardTahfizResponse struct {
	ID          int     `json:"id"`
	Nama        string  `json:"nama"`
	Tingkat     string  `json:"tingkat"`
	Rombel      string  `json:"rombel"`
	JumlahSurah int     `json:"jumlahSurah"`
	Hafalan     float64 `json:"hafalan"`
	Lancar      float64 `json:"lancar"`
	Mad         float64 `json:"mad"`
	Tajwid      float64 `json:"tajwid"`
	Makhraj     float64 `json:"makhraj"`
}

type DashboardDiniyahStudentScore struct {
	SiswaID      int     `gorm:"column:siswa_id" json:"id"`
	Nama         string  `gorm:"column:nama" json:"nama"`
	Tingkat      string  `gorm:"column:tingkat" json:"tingkat"`
	TingkatLevel int     `gorm:"column:tingkat_level" json:"tingkat_level"`
	Rombel       string  `gorm:"column:rombel" json:"rombel"`
	Mapel        string  `gorm:"column:mapel" json:"mapel"`
	RataUh       float64 `gorm:"column:rata_uh" json:"rata_uh"`
	MurniPts     int     `gorm:"column:murni_pts" json:"murni_pts"`
	NaPts        int     `gorm:"column:na_pts" json:"na_pts"`
	Pas          int     `gorm:"column:pas" json:"pas"`
	Nilai        float64 `gorm:"column:nilai" json:"nilai"`
	KelasID      int     `gorm:"column:kelas_id" json:"kelas_id"`
}

// GetDashboardTahfizHandler mengambil rata-rata nilai Tahfiz per siswa
func GetDashboardTahfizHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sekolahIDStr, ok := vars["sekolah_id"]
	if !ok {
		response.Error(w, http.StatusBadRequest, "Parameter sekolah_id tidak ditemukan", nil)
		return
	}

	sekolahID, err := strconv.Atoi(sekolahIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal mendapatkan tahun ajaran aktif", err)
		return
	}

	var results []DashboardTahfizResponse
	query := `
		WITH TahfizDetails AS (
			SELECT 
				nt.siswa_id,
				n.id as detail_id,
				n.skor_hafalan as hafalan,
				n.skor_kelancaran as lancar,
				n.skor_mad as mad,
				n.skor_tajwid as tajwid,
				n.skor_makharijul_huruf as makhraj
			FROM nilai_tahfizs nt
			JOIN nilai_tahfiz_details n ON n.nilai_tahfiz_id = nt.id
			WHERE nt.sekolah_id = ? AND nt.tahun_ajaran_id = ? AND nt.semester_id = ?
			
			UNION ALL
			
			SELECT 
				nt2.siswa_id,
				n2.id as detail_id,
				0 as hafalan,
				n2.skor_kelancaran as lancar,
				0 as mad,
				n2.skor_tajwid as tajwid,
				n2.skor_makharijul_huruf as makhraj
			FROM nilai_tahfiz_v2 nt2
			JOIN nilai_tahfiz_detail_v2 n2 ON n2.nilai_tahfiz_v2_id = nt2.id
			WHERE nt2.sekolah_id = ? AND nt2.tahun_ajaran_id = ? AND nt2.semester_id = ?
		)
		SELECT 
			s.id, 
			s.nama_lengkap as nama,
			COALESCE(k.tingkat, '-') as tingkat,
			COALESCE(rk.rombel, '-') as rombel,
			COUNT(td.detail_id) as jumlah_surah,
			COALESCE(AVG(td.hafalan), 0) as hafalan,
			COALESCE(AVG(td.lancar), 0) as lancar,
			COALESCE(AVG(td.mad), 0) as mad,
			COALESCE(AVG(td.tajwid), 0) as tajwid,
			COALESCE(AVG(td.makhraj), 0) as makhraj
		FROM siswas s
		INNER JOIN riwayat_kelas rk ON rk.siswa_id = s.id AND rk.sekolah_id = ? AND rk.tahun_ajaran_id = ?
		LEFT JOIN kelas k ON k.id = rk.kelas_id
		LEFT JOIN TahfizDetails td ON td.siswa_id = s.id
		WHERE s.status = 'Aktif' AND s.sekolah_id = ? AND (s.deleted_at IS NULL OR s.deleted_at < '1970-01-02')
		GROUP BY s.id, s.nama_lengkap, k.tingkat, rk.rombel
	`
	if err := database.DB.Raw(query, sekolahID, taID, semID, sekolahID, taID, semID, sekolahID, taID, sekolahID).Scan(&results).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data dashboard tahfiz", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

// GetDashboardDiniyahHandler mengambil agregasi nilai Diniyah per mapel per siswa
func GetDashboardDiniyahHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sekolahIDStr, ok := vars["sekolah_id"]
	if !ok {
		response.Error(w, http.StatusBadRequest, "Parameter sekolah_id tidak ditemukan", nil)
		return
	}

	sekolahID, err := strconv.Atoi(sekolahIDStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID Sekolah tidak valid", err)
		return
	}

	taID, semID, err := tahunajaran.ResolveActivePeriod(r)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Gagal mendapatkan tahun ajaran aktif", err)
		return
	}

	results := []DashboardDiniyahStudentScore{}
	query := `
		SELECT
			s.id AS siswa_id,
			s.nama_lengkap AS nama,
			COALESCE(NULLIF(TRIM(k.tingkat), ''), 'Belum ada Kelas') AS tingkat,
			COALESCE(k.tingkat_level, 0) AS tingkat_level,
			COALESCE(NULLIF(TRIM(rk.rombel), ''), '-') AS rombel,
			COALESCE(NULLIF(TRIM(m.nama_mapel), ''), 'Tanpa Mapel') AS mapel,
			COALESCE(nd.rata_uh, 0) AS rata_uh,
			COALESCE(nd.murni_pts, 0) AS murni_pts,
			COALESCE(nd.na_pts, 0) AS na_pts,
			COALESCE(nd.pas, 0) AS pas,
			CASE
				WHEN COALESCE(nd.nilai_rapor, 0) > 0 THEN nd.nilai_rapor
				ELSE ROUND((COALESCE(nd.rata_uh, 0) * 0.40) + (COALESCE(nd.na_pts, 0) * 0.30) + (COALESCE(nd.pas, 0) * 0.30), 2)
			END AS nilai,
			COALESCE(k.id, 0) AS kelas_id
		FROM nilai_diniyahs nd
		INNER JOIN siswas s ON s.id = nd.siswa_id AND (s.deleted_at IS NULL OR s.deleted_at < '1970-01-02')
		INNER JOIN mapel_diniyahs m ON m.id = nd.mapel_diniyah_id AND m.sekolah_id = ?
		LEFT JOIN riwayat_kelas rk ON rk.siswa_id = nd.siswa_id AND rk.tahun_ajaran_id = nd.tahun_ajaran_id
		LEFT JOIN kelas k ON k.id = rk.kelas_id
		WHERE nd.tahun_ajaran_id = ?
		  AND nd.semester_id = ?
		  AND (nd.rata_uh > 0 OR nd.murni_pts > 0 OR nd.na_pts > 0 OR nd.pas > 0 OR nd.nilai_rapor > 0)
		  AND (rk.id IS NULL OR rk.sekolah_id = ? OR k.sekolah_id = ? OR nd.sekolah_id = ?)
		ORDER BY COALESCE(k.tingkat_level, 0) ASC, s.nama_lengkap ASC, m.urutan ASC, m.nama_mapel ASC
	`
	if err := database.DB.Raw(query, sekolahID, taID, semID, sekolahID, sekolahID, sekolahID).Scan(&results).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data dashboard diniyah", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(results); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}
