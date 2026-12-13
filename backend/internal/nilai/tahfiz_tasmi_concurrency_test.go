package nilai

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func setupTahfizTasmiConcurrencyDB(t *testing.T) (models.Sekolah, models.TahunAjaran, models.Semester, models.Kelas, []models.Siswa) {
	t.Helper()
	database.SetupTestDB()

	sekolah := models.Sekolah{NamaSekolah: "SMP Islam Imam Nawawi"}
	if err := database.DB.Create(&sekolah).Error; err != nil {
		t.Fatalf("create sekolah: %v", err)
	}

	ta := models.TahunAjaran{NamaTahun: "2026/2027", TahunAwal: 2026, TahunAkhir: 2027, Status: "Active"}
	if err := database.DB.Create(&ta).Error; err != nil {
		t.Fatalf("create ta: %v", err)
	}

	sem := models.Semester{TahunAjaranID: ta.ID, TipeSemester: "Ganjil", StatusAktif: true}
	if err := database.DB.Create(&sem).Error; err != nil {
		t.Fatalf("create sem: %v", err)
	}

	kelas := models.Kelas{SekolahID: sekolah.ID, NamaKelas: "VII A", Tingkat: "VII", TingkatLevel: 1}
	if err := database.DB.Create(&kelas).Error; err != nil {
		t.Fatalf("create kelas: %v", err)
	}

	indikators := []models.IndikatorTahfiz{
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "hafalan", Nama: "Hafalan", SkorMin: 0, SkorMaks: 5, Urutan: 1, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "kelancaran", Nama: "Kelancaran", SkorMin: 0, SkorMaks: 5, Urutan: 2, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, Kode: "tajwid", Nama: "Tajwid", SkorMin: 0, SkorMaks: 5, Urutan: 3, Aktif: true},
	}
	for i := range indikators {
		if err := database.DB.Create(&indikators[i]).Error; err != nil {
			t.Fatalf("create indikator: %v", err)
		}
	}

	surahs := []models.MateriTahfiz{
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, NamaMateri: "An-Naba", Juz: 30, Urutan: 1, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, NamaMateri: "An-Nazi'at", Juz: 30, Urutan: 2, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, NamaMateri: "Abasa", Juz: 30, Urutan: 3, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, NamaMateri: "At-Takwir", Juz: 30, Urutan: 4, Aktif: true},
		{SekolahID: sekolah.ID, TahunAjaranID: ta.ID, NamaMateri: "Al-Infitar", Juz: 30, Urutan: 5, Aktif: true},
	}
	for i := range surahs {
		if err := database.DB.Create(&surahs[i]).Error; err != nil {
			t.Fatalf("create surah: %v", err)
		}
	}

	siswas := make([]models.Siswa, 0, 8)
	for i := 0; i < 8; i++ {
		s := models.Siswa{
			SekolahID:   sekolah.ID,
			NamaLengkap: "Siswa Uji " + strconv.Itoa(i+1),
			NIS:         "202699" + strconv.Itoa(i+1),
			NISN:        "900000000" + strconv.Itoa(i+1),
		}
		if err := database.DB.Create(&s).Error; err != nil {
			t.Fatalf("create siswa %d: %v", i, err)
		}
		if err := database.DB.Create(&models.RiwayatKelas{
			SiswaID:       s.ID,
			KelasID:       &kelas.ID,
			SekolahID:     sekolah.ID,
			TahunAjaranID: ta.ID,
			Rombel:        "A",
		}).Error; err != nil {
			t.Fatalf("create riwayat %d: %v", i, err)
		}
		siswas = append(siswas, s)
	}

	return sekolah, ta, sem, kelas, siswas
}

func TestConcurrentAutosaveTahfizSameAndMultiStudent(t *testing.T) {
	_, ta, sem, _, siswas := setupTahfizTasmiConcurrencyDB(t)
	primary := siswas[0]
	surahNames := []string{"An-Naba", "An-Nazi'at", "Abasa", "At-Takwir", "Al-Infitar"}

	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan string, 32)

	// 1. SetJuz konkuren pada siswa utama
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		body, _ := json.Marshal(setJuzTahfizPayload{
			TahunAjaranID:   ta.ID,
			SemesterID:      sem.ID,
			JenisPenilaian:  "semester",
			MataPelajaran:   "Tahfiz",
			JuzYangDiujikan: "30",
		})
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tahfiz/juz", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		SetJuzTahfizHandler(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "set juz status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	// 2. Autosave 5 surah + 1 tulis ganda surah pertama secara konkuren pada siswa utama
	for idx, nama := range surahNames {
		wg.Add(1)
		go func(i int, surah string) {
			defer wg.Done()
			<-start
			score := 4
			payload := tahfizDetailPayload{
				TahunAjaranID:  ta.ID,
				SemesterID:     sem.ID,
				JenisPenilaian: "semester",
				MataPelajaran:  "Tahfiz",
				NamaMateri:     surah,
				Juz:            30,
				Urutan:         i + 1,
				Skors: []SkorPayloadItem{
					{KodeIndikator: "hafalan", Skor: &score},
					{KodeIndikator: "kelancaran", Skor: &score},
					{KodeIndikator: "tajwid", Skor: &score},
				},
			}
			body, _ := json.Marshal(payload)
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tahfiz/detail", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
			req = withAdminContextTahsin(req)
			rr := httptest.NewRecorder()
			AutosaveNilaiTahfizDetailHandler(rr, req)
			if rr.Code != http.StatusOK {
				errCh <- "tahfiz detail " + surah + " status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
			}
		}(idx, nama)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		score := 5
		payload := tahfizDetailPayload{
			TahunAjaranID:  ta.ID,
			SemesterID:     sem.ID,
			JenisPenilaian: "semester",
			MataPelajaran:  "Tahfiz",
			NamaMateri:     surahNames[0],
			Juz:            30,
			Urutan:         1,
			Skors: []SkorPayloadItem{
				{KodeIndikator: "hafalan", Skor: &score},
				{KodeIndikator: "kelancaran", Skor: &score},
				{KodeIndikator: "tajwid", Skor: &score},
			},
		}
		body, _ := json.Marshal(payload)
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tahfiz/detail", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		AutosaveNilaiTahfizDetailHandler(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "tahfiz duplicate detail status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	// 3. Simpan Sambung Ayat konkuren pada siswa utama
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		score := 90
		body, _ := json.Marshal(SaveSambungAyatPayload{
			SiswaID:        primary.ID,
			TahunAjaranID:  ta.ID,
			SemesterID:     sem.ID,
			JenisPenilaian: "semester",
			MataPelajaran:  "Tahfiz",
			Items:          []SambungAyatItemPayload{{Juz: 30, Nilai: &score, Keterangan: "Lancar"}},
		})
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tahfiz/sambung-ayat", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		SaveSambungAyatTahfizHandler(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "sambung ayat status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	// 4. Tulis paralel lintas 7 siswa berbeda secara bersamaan (simulasi 10+ guru bersamaan)
	for _, s := range siswas[1:] {
		wg.Add(1)
		go func(siswa models.Siswa) {
			defer wg.Done()
			<-start
			score := 5
			body, _ := json.Marshal(tahfizDetailPayload{
				TahunAjaranID:  ta.ID,
				SemesterID:     sem.ID,
				JenisPenilaian: "semester",
				MataPelajaran:  "Tahfiz",
				NamaMateri:     "An-Naba",
				Juz:            30,
				Urutan:         1,
				Skors: []SkorPayloadItem{
					{KodeIndikator: "hafalan", Skor: &score},
					{KodeIndikator: "kelancaran", Skor: &score},
					{KodeIndikator: "tajwid", Skor: &score},
				},
			})
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tahfiz/detail", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
			req = withAdminContextTahsin(req)
			rr := httptest.NewRecorder()
			AutosaveNilaiTahfizDetailHandler(rr, req)
			if rr.Code != http.StatusOK {
				errCh <- "multi-siswa tahfiz " + strconv.Itoa(siswa.ID) + " status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
			}
		}(s)
	}

	close(start)
	wg.Wait()
	close(errCh)

	for errMsg := range errCh {
		t.Errorf("request konkuren tahfiz gagal: %s", errMsg)
	}

	var headers []models.NilaiTahfiz
	database.DB.Where("siswa_id = ?", primary.ID).Find(&headers)
	if len(headers) != 1 {
		t.Fatalf("diharapkan tepat 1 header nilai_tahfiz untuk siswa utama, didapat %d", len(headers))
	}
	if headers[0].JumlahMateri != len(surahNames) {
		t.Errorf("diharapkan jumlah_materi = %d, didapat %d", len(surahNames), headers[0].JumlahMateri)
	}

	var sambungCount int64
	database.DB.Model(&models.NilaiTahfizSambungAyat{}).Where("nilai_tahfiz_id = ?", headers[0].ID).Count(&sambungCount)
	if sambungCount != 1 {
		t.Errorf("diharapkan 1 baris sambung_ayat, didapat %d", sambungCount)
	}

	for _, s := range siswas[1:] {
		var cnt int64
		database.DB.Model(&models.NilaiTahfiz{}).Where("siswa_id = ?", s.ID).Count(&cnt)
		if cnt != 1 {
			t.Errorf("siswa %d diharapkan punya 1 header nilai_tahfiz, didapat %d", s.ID, cnt)
		}
	}
}

func TestConcurrentAutosaveTasmiSameAndMultiStudent(t *testing.T) {
	_, ta, sem, _, siswas := setupTahfizTasmiConcurrencyDB(t)
	primary := siswas[0]
	surahNames := []string{"An-Naba", "An-Nazi'at", "Abasa", "At-Takwir", "Al-Infitar"}

	start := make(chan struct{})
	var wg sync.WaitGroup
	errCh := make(chan string, 32)

	// SetJuz konkuren pada Tahap 1
	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		body, _ := json.Marshal(setJuzTasmiPayload{
			TahunAjaranID:   ta.ID,
			SemesterID:      sem.ID,
			JenisPenilaian:  "semester",
			MataPelajaran:   "Ujian Tasmi",
			Tahap:           1,
			JuzYangDiujikan: "30",
		})
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tasmi/juz", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		SetJuzTasmiHandler(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "tasmi set juz status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	// 5 surah + 1 duplicate surah konkuren pada Tahap 1 siswa utama
	for idx, nama := range surahNames {
		wg.Add(1)
		go func(i int, surah string) {
			defer wg.Done()
			<-start
			score := 4
			body, _ := json.Marshal(tasmiDetailPayload{
				TahunAjaranID:  ta.ID,
				SemesterID:     sem.ID,
				JenisPenilaian: "semester",
				MataPelajaran:  "Ujian Tasmi",
				Tahap:          1,
				NamaMateri:     surah,
				Juz:            30,
				Urutan:         i + 1,
				Skors: []SkorPayloadItem{
					{KodeIndikator: "hafalan", Skor: &score},
					{KodeIndikator: "kelancaran", Skor: &score},
					{KodeIndikator: "tajwid", Skor: &score},
				},
			})
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tasmi/detail", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
			req = withAdminContextTahsin(req)
			rr := httptest.NewRecorder()
			AutosaveNilaiTasmiDetailHandler(rr, req)
			if rr.Code != http.StatusOK {
				errCh <- "tasmi detail " + surah + " status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
			}
		}(idx, nama)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		score := 5
		body, _ := json.Marshal(tasmiDetailPayload{
			TahunAjaranID:  ta.ID,
			SemesterID:     sem.ID,
			JenisPenilaian: "semester",
			MataPelajaran:  "Ujian Tasmi",
			Tahap:          1,
			NamaMateri:     surahNames[0],
			Juz:            30,
			Urutan:         1,
			Skors: []SkorPayloadItem{
				{KodeIndikator: "hafalan", Skor: &score},
				{KodeIndikator: "kelancaran", Skor: &score},
				{KodeIndikator: "tajwid", Skor: &score},
			},
		})
		req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(primary.ID)+"/nilai-tasmi/detail", bytes.NewBuffer(body))
		req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(primary.ID)})
		req = withAdminContextTahsin(req)
		rr := httptest.NewRecorder()
		AutosaveNilaiTasmiDetailHandler(rr, req)
		if rr.Code != http.StatusOK {
			errCh <- "tasmi duplicate detail status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
		}
	}()

	// Tulis paralel across siswa lain + tahap berbeda
	for idx, s := range siswas[1:] {
		wg.Add(1)
		go func(i int, siswa models.Siswa) {
			defer wg.Done()
			<-start
			score := 5
			body, _ := json.Marshal(tasmiDetailPayload{
				TahunAjaranID:  ta.ID,
				SemesterID:     sem.ID,
				JenisPenilaian: "semester",
				MataPelajaran:  "Ujian Tasmi",
				Tahap:          (i % 2) + 1,
				NamaMateri:     "An-Naba",
				Juz:            30,
				Urutan:         1,
				Skors: []SkorPayloadItem{
					{KodeIndikator: "hafalan", Skor: &score},
					{KodeIndikator: "kelancaran", Skor: &score},
					{KodeIndikator: "tajwid", Skor: &score},
				},
			})
			req, _ := http.NewRequest("POST", "/api/guru/siswa/"+strconv.Itoa(siswa.ID)+"/nilai-tasmi/detail", bytes.NewBuffer(body))
			req = mux.SetURLVars(req, map[string]string{"siswa_id": strconv.Itoa(siswa.ID)})
			req = withAdminContextTahsin(req)
			rr := httptest.NewRecorder()
			AutosaveNilaiTasmiDetailHandler(rr, req)
			if rr.Code != http.StatusOK {
				errCh <- "multi-siswa tasmi " + strconv.Itoa(siswa.ID) + " status " + strconv.Itoa(rr.Code) + ": " + rr.Body.String()
			}
		}(idx, s)
	}

	close(start)
	wg.Wait()
	close(errCh)

	for errMsg := range errCh {
		t.Errorf("request konkuren tasmi gagal: %s", errMsg)
	}

	var headers []models.NilaiTasmi
	database.DB.Where("siswa_id = ? AND tahap = 1", primary.ID).Find(&headers)
	if len(headers) != 1 {
		t.Fatalf("diharapkan tepat 1 header nilai_tasmi untuk siswa utama tahap 1, didapat %d", len(headers))
	}
	if headers[0].JumlahMateri != len(surahNames) {
		t.Errorf("diharapkan jumlah_materi = %d, didapat %d", len(surahNames), headers[0].JumlahMateri)
	}
}
