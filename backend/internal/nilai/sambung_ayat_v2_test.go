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

func intPtr(v int) *int {
	return &v
}

func TestSaveSambungAyatTahfizV2Handler_NumericScale(t *testing.T) {
	setupTestDB()
	sekolahID, siswaID, userID := seedNilaiData()
	seedTasmiMateriForJuzTests(t, sekolahID)

	siswaStr := strconv.Itoa(siswaID)
	url := "/api/guru/siswa/" + siswaStr + "/nilai-tahfiz-v2/sambung-ayat"

	t.Run("rejects out of range numeric values (<1 or >100)", func(t *testing.T) {
		for _, invalid := range []int{0, -5, 101} {
			body, _ := json.Marshal(SaveSambungAyatPayload{
				SiswaID:        siswaID,
				MataPelajaran:  "Tahfiz",
				JenisPenilaian: "semester",
				Items: []SambungAyatItemPayload{
					{Juz: 29, Nilai: intPtr(invalid)},
				},
			})
			req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaStr})
			req = setGuruContext(req, userID)
			rr := httptest.NewRecorder()
			http.HandlerFunc(SaveSambungAyatTahfizV2Handler).ServeHTTP(rr, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("score=%d expected 400 Bad Request, got %d (%s)", invalid, rr.Code, rr.Body.String())
			}
		}
	})

	t.Run("saves numeric 1-100, deduplicates per juz, skips empty rows, and keeps NilaiAkhir untouched", func(t *testing.T) {
		// Isi nilai 1 surah dulu untuk memastikan nilai_akhir surah tidak terpengaruh sambung ayat
		skor80 := 80
		surahBody, _ := json.Marshal(tahfizDetailV2Payload{
			JenisPenilaian:      "semester",
			NamaMateri:          "An-Naba",
			Juz:                 30,
			Urutan:              1,
			SkorKelancaran:      &skor80,
			SkorTajwid:          &skor80,
			SkorMakharijulHuruf: &skor80,
		})
		surahReq, _ := http.NewRequest("POST", "/api/guru/siswa/"+siswaStr+"/nilai-tahfiz-v2/detail", bytes.NewBuffer(surahBody))
		surahReq = mux.SetURLVars(surahReq, map[string]string{"siswa_id": siswaStr})
		surahReq = setGuruContext(surahReq, userID)
		surahRR := httptest.NewRecorder()
		http.HandlerFunc(AutosaveNilaiTahfizDetailV2Handler).ServeHTTP(surahRR, surahReq)
		if surahRR.Code != http.StatusOK {
			t.Fatalf("expected 200 saving detail V2, got %d: %s", surahRR.Code, surahRR.Body.String())
		}

		body, _ := json.Marshal(SaveSambungAyatPayload{
			SiswaID:        siswaID,
			MataPelajaran:  "Tahfiz",
			JenisPenilaian: "semester",
			Items: []SambungAyatItemPayload{
				{Juz: 28, Nilai: intPtr(95)},
				{Juz: 29, Nilai: intPtr(70)},
				{Juz: 29, Nilai: intPtr(88)}, // duplicate juz -> terakhir dipakai
				{Juz: 27, Nilai: nil, Predikat: ""}, // kosong -> di-skip
				{Juz: 26, Nilai: nil, Predikat: "B"}, // legacy item masih dipertahankan
			},
		})
		req, _ := http.NewRequest("POST", url, bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": siswaStr})
		req = setGuruContext(req, userID)
		rr := httptest.NewRecorder()
		http.HandlerFunc(SaveSambungAyatTahfizV2Handler).ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 saving sambung ayat, got %d: %s", rr.Code, rr.Body.String())
		}

		var resp struct {
			SambungAyat []models.NilaiTahfizSambungAyatV2 `json:"sambung_ayat"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
			t.Fatalf("failed decoding response: %v", err)
		}
		if len(resp.SambungAyat) != 3 {
			t.Fatalf("expected 3 saved items (28, 29, 26), got %d: %+v", len(resp.SambungAyat), resp.SambungAyat)
		}

		byJuz := make(map[int]models.NilaiTahfizSambungAyatV2)
		for _, item := range resp.SambungAyat {
			byJuz[item.Juz] = item
		}
		if byJuz[28].Nilai == nil || *byJuz[28].Nilai != 95 || byJuz[28].Predikat != "" {
			t.Fatalf("unexpected Juz 28 item: %+v", byJuz[28])
		}
		if byJuz[29].Nilai == nil || *byJuz[29].Nilai != 88 || byJuz[29].Predikat != "" {
			t.Fatalf("unexpected Juz 29 item after dedup: %+v", byJuz[29])
		}
		if byJuz[26].Nilai != nil || byJuz[26].Predikat != "B" {
			t.Fatalf("expected legacy Juz 26 predikat B preserved, got %+v", byJuz[26])
		}

		var header models.NilaiTahfizV2
		if err := database.DB.Where("siswa_id = ? AND jenis_penilaian = ?", siswaID, "semester").First(&header).Error; err != nil {
			t.Fatalf("header query failed: %v", err)
		}
		if header.NilaiAkhir != 80 {
			t.Fatalf("expected Surah NilaiAkhir to remain 80 regardless of Sambung Ayat, got %v", header.NilaiAkhir)
		}
	})

	t.Run("GetKelasBySekolahForGuruHandler counts numeric-only Sambung Ayat in Tahfiz V2", func(t *testing.T) {
		setupTestDB()
		sID, stuID, _ := seedNilaiData()
		header := models.NilaiTahfizV2{
			SiswaID: stuID, SekolahID: sID, TahunAjaranID: 1, SemesterID: 1,
			JenisPenilaian: "semester", MataPelajaran: "Tahfiz",
		}
		database.DB.Create(&header)
		database.DB.Create(&models.NilaiTahfizSambungAyatV2{
			NilaiTahfizV2ID: header.ID, Juz: 30, Nilai: intPtr(92), Predikat: "",
		})

		req, _ := http.NewRequest("GET", "/api/guru/sekolah/1/kelas?mata_pelajaran=Tahfiz&versi=v2&jenis_penilaian=semester", nil)
		req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
		rr := httptest.NewRecorder()
		http.HandlerFunc(GetKelasBySekolahForGuruHandler).ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
		}
		var rows []struct {
			JumlahDinilai int `json:"jumlah_dinilai"`
		}
		if err := json.Unmarshal(rr.Body.Bytes(), &rows); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if len(rows) == 0 || rows[0].JumlahDinilai != 1 {
			t.Fatalf("expected jumlah_dinilai=1 for numeric Sambung Ayat, got %+v", rows)
		}
	})
}
