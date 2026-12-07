package nilai

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func seedTasmiMateriForJuzTests(t *testing.T, sekolahID int) {
	t.Helper()
	surahs := []models.MateriTahfiz{
		{SekolahID: sekolahID, TahunAjaranID: 1, NamaMateri: "An-Naba", Juz: 30, Urutan: 1, Aktif: true},
		{SekolahID: sekolahID, TahunAjaranID: 1, NamaMateri: "An-Naziat", Juz: 30, Urutan: 2, Aktif: true},
		{SekolahID: sekolahID, TahunAjaranID: 1, NamaMateri: "Surah Nonaktif J30", Juz: 30, Urutan: 3, Aktif: true},
		{SekolahID: sekolahID, TahunAjaranID: 1, NamaMateri: "Al-Mulk", Juz: 29, Urutan: 4, Aktif: true},
		{SekolahID: sekolahID, TahunAjaranID: 1, NamaMateri: "Al-Fatihah", Juz: 1, Urutan: 5, Aktif: true},
	}
	for _, s := range surahs {
		if err := database.DB.Create(&s).Error; err != nil {
			t.Fatalf("failed to seed surah %s: %v", s.NamaMateri, err)
		}
	}
	if err := database.DB.Model(&models.MateriTahfiz{}).
		Where("sekolah_id = ? AND nama_materi = ?", sekolahID, "Surah Nonaktif J30").
		Update("aktif", false).Error; err != nil {
		t.Fatalf("failed to deactivate surah: %v", err)
	}
}

func TestGetKriteriaPenilaian_FallbackToKelulusanForSemester(t *testing.T) {
	setupTestDB()
	sekolahID, _, _ := seedNilaiData()

	customKriteria := []models.KriteriaPenilaianItem{
		{Min: 95, Max: 100, Arab: "مُمْتَاز", Indo: "Istimewa Khusus"},
		{Min: 0, Max: 94, Arab: "جَيِّد", Indo: "Baik Khusus"},
	}
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID:         sekolahID,
		TahunAjaranID:     1,
		JenisPenilaian:    "kelulusan",
		JuzKelulusan:      "30",
		Pembagi:           2,
		KriteriaPenilaian: models.EncodeKriteria(customKriteria),
		Aktif:             true,
	})

	got := GetKriteriaPenilaian(sekolahID, "semester")
	if len(got) != 2 || got[0].Indo != "Istimewa Khusus" {
		t.Fatalf("expected semester criteria to fall back to school kelulusan criteria, got %+v", got)
	}

	// Baris semester lama dengan kriteria kosong juga tetap fallback ke konfigurasi kelulusan.
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID:         sekolahID,
		TahunAjaranID:     1,
		JenisPenilaian:    "semester",
		KriteriaPenilaian: "",
		Aktif:             true,
	})
	gotWithEmptySemester := GetKriteriaPenilaian(sekolahID, "semester")
	if len(gotWithEmptySemester) != 2 || gotWithEmptySemester[0].Indo != "Istimewa Khusus" {
		t.Fatalf("expected empty semester row to fall back to school kelulusan criteria, got %+v", gotWithEmptySemester)
	}
}

func TestTasmiHandlers_ConfigSyncAndValidation(t *testing.T) {
	setupTestDB()
	sekolahID, siswaID, userID := seedNilaiData()
	seedTasmiMateriForJuzTests(t, sekolahID)

	customKriteria := []models.KriteriaPenilaianItem{
		{Min: 85, Max: 100, Arab: "مُمْتَاز جِدًّا", Indo: "Mumtaz Sekolah"},
		{Min: 0, Max: 84, Arab: "جَيِّد", Indo: "Baik Sekolah"},
	}
	database.DB.Create(&models.KonfigurasiNilaiTahfiz{
		SekolahID:         sekolahID,
		TahunAjaranID:     1,
		JenisPenilaian:    "kelulusan",
		JuzKelulusan:      "29,30",
		Pembagi:           3,
		KriteriaPenilaian: models.EncodeKriteria(customKriteria),
		Aktif:             true,
	})

	siswaStr := strconv.Itoa(siswaID)

	t.Run("SetJuzTasmi rejects kelulusan override", func(t *testing.T) {
		for _, path := range []struct {
			name    string
			handler http.HandlerFunc
		}{
			{"V1", SetJuzTasmiHandler},
			{"V2", SetJuzTasmiV2Handler},
		} {
			body, _ := json.Marshal(setJuzTasmiPayload{
				JenisPenilaian:  "kelulusan",
				JuzYangDiujikan: "1",
			})
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/tasmi/set-juz", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaStr})
			req = setGuruContext(req, userID)
			rr := httptest.NewRecorder()
			path.handler.ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("%s expected 400 when overriding kelulusan juz, got %d (%s)", path.name, rr.Code, rr.Body.String())
			}
		}
	})

	t.Run("Tasmi V1 normalizes juz and excludes deactivated surahs from divisor", func(t *testing.T) {
		setBody, _ := json.Marshal(setJuzTasmiPayload{
			JenisPenilaian:  "semester",
			Tahap:           1,
			JuzYangDiujikan: "30, 30, 29",
		})
		setReq, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/tasmi/set-juz", bytes.NewBuffer(setBody))
		setReq = mux.SetURLVars(setReq, map[string]string{"siswa_id": siswaStr})
		setReq = setGuruContext(setReq, userID)
		setRR := httptest.NewRecorder()
		http.HandlerFunc(SetJuzTasmiHandler).ServeHTTP(setRR, setReq)
		if setRR.Code != http.StatusOK {
			t.Fatalf("expected 200 on SetJuzTasmiHandler, got %d: %s", setRR.Code, setRR.Body.String())
		}

		var setResp struct {
			Nilai models.NilaiTasmi `json:"nilai"`
		}
		if err := json.Unmarshal(setRR.Body.Bytes(), &setResp); err != nil {
			t.Fatalf("failed to decode SetJuzTasmi response: %v", err)
		}
		if setResp.Nilai.JuzYangDiujikan != "29,30" {
			t.Fatalf("expected normalized juz '29,30', got %q", setResp.Nilai.JuzYangDiujikan)
		}
		// Juz 29 (1 aktif) + Juz 30 (2 aktif, 1 nonaktif) = 3
		if setResp.Nilai.PembaginYangDigunakan != 3 {
			t.Fatalf("expected divisor 3 (active surahs only in Juz 29,30), got %d", setResp.Nilai.PembaginYangDigunakan)
		}
	})

	t.Run("Tasmi V2 Autosave kelulusan respects Konfigurasi JuzKelulusan and school criteria", func(t *testing.T) {
		skor := 90
		detailBody, _ := json.Marshal(tasmiDetailV2Payload{
			JenisPenilaian:      "kelulusan",
			Tahap:               1,
			NamaMateri:          "An-Naba",
			Juz:                 30,
			Urutan:              1,
			SkorKelancaran:      &skor,
			SkorTajwid:          &skor,
			SkorMakharijulHuruf: &skor,
		})
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tasmi-v2/detail", bytes.NewBuffer(detailBody))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaStr})
		req = setGuruContext(req, userID)
		rr := httptest.NewRecorder()
		http.HandlerFunc(AutosaveNilaiTasmiDetailV2Handler).ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 on AutosaveNilaiTasmiV2DetailHandler, got %d: %s", rr.Code, rr.Body.String())
		}

		// Cek semester Predikat pakai kriteria sekolah setelah diset nilainya
		semBody, _ := json.Marshal(tasmiDetailV2Payload{
			JenisPenilaian:      "semester",
			Tahap:               1,
			NamaMateri:          "An-Naba",
			Juz:                 30,
			Urutan:              1,
			SkorKelancaran:      &skor,
			SkorTajwid:          &skor,
			SkorMakharijulHuruf: &skor,
		})
		setSemBody, _ := json.Marshal(setJuzTasmiPayload{
			JenisPenilaian:  "semester",
			Tahap:           1,
			JuzYangDiujikan: "30",
		})
		reqSet, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/tasmi-v2/set-juz", bytes.NewBuffer(setSemBody))
		reqSet = mux.SetURLVars(reqSet, map[string]string{"siswa_id": siswaStr})
		reqSet = setGuruContext(reqSet, userID)
		rrSet := httptest.NewRecorder()
		http.HandlerFunc(SetJuzTasmiV2Handler).ServeHTTP(rrSet, reqSet)
		if rrSet.Code != http.StatusOK {
			t.Fatalf("expected 200 on SetJuzTasmiV2Handler, got %d: %s", rrSet.Code, rrSet.Body.String())
		}

		reqSem, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tasmi-v2/detail", bytes.NewBuffer(semBody))
		reqSem = mux.SetURLVars(reqSem, map[string]string{"siswa_id": siswaStr})
		reqSem = setGuruContext(reqSem, userID)
		rrSem := httptest.NewRecorder()
		http.HandlerFunc(AutosaveNilaiTasmiDetailV2Handler).ServeHTTP(rrSem, reqSem)
		if rrSem.Code != http.StatusOK {
			t.Fatalf("expected 200 on semester Tasmi V2 autosave, got %d: %s", rrSem.Code, rrSem.Body.String())
		}

		var semHeader models.NilaiTasmi
		if err := database.DB.Where("siswa_id = ? AND jenis_penilaian = ?", siswaID, "semester").First(&semHeader).Error; err != nil {
			t.Fatalf("expected semester NilaiTasmi header: %v", err)
		}
		if semHeader.PembaginYangDigunakan != 2 {
			t.Fatalf("expected semester Juz 30 divisor 2 (excluding inactive), got %d", semHeader.PembaginYangDigunakan)
		}

		var kelHeader models.NilaiTasmi
		if err := database.DB.Where("siswa_id = ? AND jenis_penilaian = ?", siswaID, "kelulusan").First(&kelHeader).Error; err != nil {
			t.Fatalf("expected kelulusan NilaiTasmi header: %v", err)
		}
		if kelHeader.JuzYangDiujikan != "29,30" {
			t.Fatalf("expected kelulusan juz '29,30' from KonfigurasiNilaiTahfiz, got %q", kelHeader.JuzYangDiujikan)
		}
		if kelHeader.PembaginYangDigunakan != 3 {
			t.Fatalf("expected kelulusan divisor 3 (active surahs in Juz 29,30; NOT Juz 1 Al-Fatihah), got %d", kelHeader.PembaginYangDigunakan)
		}
	})
}
