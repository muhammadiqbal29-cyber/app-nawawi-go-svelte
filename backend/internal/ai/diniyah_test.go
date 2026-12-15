package ai

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestSanitizeAIHTML(t *testing.T) {
	raw := "```html\n<ul><li onclick=\"alert(1)\"><strong>1. Peta:</strong> Bagus<script>alert('xss')</script> <img src=x onerror=alert(1)></li></ul>\n```"
	sanitized := sanitizeAIHTML(raw)

	if strings.Contains(strings.ToLower(sanitized), "<script") {
		t.Errorf("sanitized output still contains <script>: %s", sanitized)
	}
	if strings.Contains(strings.ToLower(sanitized), "onclick") || strings.Contains(strings.ToLower(sanitized), "onerror") {
		t.Errorf("sanitized output still contains inline event handler: %s", sanitized)
	}
	if !strings.Contains(sanitized, `<li style="margin-bottom:0.5rem;"><strong>1. Peta:</strong>`) {
		t.Errorf("expected sanitized <li><strong> preserved, got: %s", sanitized)
	}
}

func TestSchoolSupportsDiniyah(t *testing.T) {
	if !schoolSupportsDiniyah(`["input_diniyah","cetak_rapor"]`) {
		t.Errorf("expected true when input_diniyah is present")
	}
	if schoolSupportsDiniyah(`["paket_alquran","input_tahsin"]`) {
		t.Errorf("expected false when diniyah is absent")
	}
}

func TestAnalitikKelasDiniyahHandler_AccessAndPeriodChecks(t *testing.T) {
	database.SetupTestDB()

	database.DB.Create(&models.TahunAjaran{ID: 1, Status: "Active", NamaTahun: "2026/2027"})
	database.DB.Create(&models.Semester{ID: 1, TahunAjaranID: 1, TipeSemester: "Ganjil", StatusAktif: true})
	database.DB.Create(&models.Sekolah{
		ID:          1,
		NamaSekolah: "SD Non-Diniyah",
		NPSN:        "12345678",
		Jenjang:     "SD",
		Status:      "Swasta",
		Alamat:      "Jl. Test",
		Fitur:       `["paket_alquran"]`,
	})

	t.Run("Rejects school without Diniyah package", func(t *testing.T) {
		body := bytes.NewBufferString(`{"filter_judul":"Kelas 1","total_siswa":10,"sangat_baik":5,"baik":3,"cukup":2,"risiko":0,"remedial":0}`)
		req, _ := http.NewRequest("POST", "/api/guru/sekolah/1/analitik-meso-diniyah", body)
		req = mux.SetURLVars(req, map[string]string{"sekolah_id": "1"})
		rr := httptest.NewRecorder()

		AnalitikKelasDiniyahHandler(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for school without Diniyah, got %d (%s)", rr.Code, rr.Body.String())
		}
	})

	t.Run("Rejects invalid sekolah_id", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/api/guru/sekolah/abc/analitik-meso-diniyah", bytes.NewBufferString(`{}`))
		req = mux.SetURLVars(req, map[string]string{"sekolah_id": "abc"})
		rr := httptest.NewRecorder()

		AnalitikKelasDiniyahHandler(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400 BadRequest for invalid sekolah_id, got %d", rr.Code)
		}
	})
}

func TestFetchSiswaDiniyahByPeriod_ReadsAcrossMapelSchoolScope(t *testing.T) {
	database.SetupTestDB()

	database.DB.Create(&models.MapelDiniyah{ID: 10, SekolahID: 1, NamaMapel: "Akhlaq", Urutan: 1, Aktif: true})
	database.DB.Create(&models.MapelDiniyah{ID: 20, SekolahID: 2, NamaMapel: "Mapel Sekolah 2", Urutan: 1, Aktif: true})

	// Simulasi record lama di mana nilai_diniyahs.sekolah_id tidak sinkron (0) tetapi mapel milik Sekolah 1
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 55, SekolahID: 0, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 10,
		UhScores: "[85]", RataUh: 85, MurniPts: 80, NaPts: 80, Pas: 90, NilaiRapor: 85,
	})
	database.DB.Create(&models.NilaiDiniyah{
		SiswaID: 55, SekolahID: 2, TahunAjaranID: 1, SemesterID: 1, MapelDiniyahID: 20,
		UhScores: "[70]", RataUh: 70, MurniPts: 70, NaPts: 70, Pas: 70, NilaiRapor: 70,
	})

	rows, err := fetchSiswaDiniyahByPeriod(55, 1, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 1 || rows[0].MapelDiniyahID != 10 {
		t.Fatalf("expected only mapel 10 for sekolah 1, got %+v", rows)
	}
	if effectiveNilaiRapor(models.NilaiDiniyah{RataUh: 80, NaPts: 70, Pas: 90, NilaiRapor: 0}) != 80 {
		t.Errorf("expected fallback effectiveNilaiRapor = 80")
	}
}

func TestResolveGeminiModelsAndFallback(t *testing.T) {
	expectedDefault := []string{"gemini-3.5-flash-lite", "gemini-flash-lite-latest", "gemini-3.1-flash-lite"}
	if got := resolveGeminiModels(""); !reflect.DeepEqual(got, expectedDefault) {
		t.Errorf("expected default %v, got %v", expectedDefault, got)
	}
	if got := resolveGeminiModels("models/gemini-2.5-flash"); !reflect.DeepEqual(got, expectedDefault) {
		t.Errorf("expected deprecated gemini-2.5-flash mapped to %v, got %v", expectedDefault, got)
	}
	expectedCustom := []string{"gemini-custom", "gemini-3.5-flash-lite", "gemini-flash-lite-latest", "gemini-3.1-flash-lite"}
	if got := resolveGeminiModels("models/gemini-custom"); !reflect.DeepEqual(got, expectedCustom) {
		t.Errorf("expected custom model + fallback %v, got %v", expectedCustom, got)
	}

	origBackoffs := geminiRetryBackoffs
	geminiRetryBackoffs = []time.Duration{time.Millisecond}
	defer func() { geminiRetryBackoffs = origBackoffs }()

	origBaseURL := geminiAPIBaseURL
	defer func() { geminiAPIBaseURL = origBaseURL }()

	t.Run("Falls back cleanly on 404 model", func(t *testing.T) {
		var requestedPaths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPaths = append(requestedPaths, r.URL.Path)
			if strings.Contains(r.URL.Path, "gemini-old-custom") {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"error":{"code":404,"message":"not found"}}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"<li><strong>1. Peta:</strong> Bagus</li>"}]}}]}`))
		}))
		defer srv.Close()

		geminiAPIBaseURL = srv.URL
		t.Setenv("GEMINI_API_KEY", "test-key")
		t.Setenv("GEMINI_API_KEY_1", "")
		t.Setenv("GEMINI_API_KEY_2", "")
		t.Setenv("GEMINI_API_KEY_3", "")
		t.Setenv("GEMINI_MODEL", "gemini-old-custom")

		text, err := AskGemini("uji")
		if err != nil {
			t.Fatalf("expected 404 fallback to succeed, got error: %v", err)
		}
		if !strings.Contains(text, "Peta:") {
			t.Errorf("unexpected response text: %s", text)
		}
		if len(requestedPaths) != 2 ||
			requestedPaths[0] != "/gemini-old-custom:generateContent" ||
			requestedPaths[1] != "/gemini-3.5-flash-lite:generateContent" {
			t.Errorf("unexpected requested model paths: %v", requestedPaths)
		}
	})

	t.Run("Retries 503 then falls back to flash-lite-latest", func(t *testing.T) {
		var requestedPaths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPaths = append(requestedPaths, r.URL.Path)
			if strings.Contains(r.URL.Path, "gemini-3.5-flash-lite") {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":{"code":503,"status":"UNAVAILABLE"}}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"<li><strong>1. Peta:</strong> Stabil</li>"}]}}]}`))
		}))
		defer srv.Close()

		geminiAPIBaseURL = srv.URL
		t.Setenv("GEMINI_API_KEY", "test-key")
		t.Setenv("GEMINI_API_KEY_1", "")
		t.Setenv("GEMINI_API_KEY_2", "")
		t.Setenv("GEMINI_API_KEY_3", "")
		t.Setenv("GEMINI_MODEL", "")

		text, err := AskGemini("uji")
		if err != nil {
			t.Fatalf("expected 503 fallback to succeed, got error: %v", err)
		}
		if !strings.Contains(text, "Stabil") {
			t.Errorf("unexpected response text: %s", text)
		}
		if len(requestedPaths) != 3 ||
			requestedPaths[0] != "/gemini-3.5-flash-lite:generateContent" ||
			requestedPaths[1] != "/gemini-3.5-flash-lite:generateContent" ||
			requestedPaths[2] != "/gemini-flash-lite-latest:generateContent" {
			t.Errorf("expected 2 attempts on 3.5-flash-lite then fallback to flash-lite-latest, got %v", requestedPaths)
		}
	})

	t.Run("Falls back cleanly to backup model on timeout error and redacts API key", func(t *testing.T) {
		var requestedPaths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPaths = append(requestedPaths, r.URL.Path)
			if strings.Contains(r.URL.Path, "gemini-3.5-flash-lite") {
				w.WriteHeader(http.StatusGatewayTimeout)
				_, _ = w.Write([]byte(`timeout`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"<li><strong>1. Peta:</strong> Cepat</li>"}]}}]}`))
		}))
		defer srv.Close()

		geminiAPIBaseURL = srv.URL
		t.Setenv("GEMINI_API_KEY", "secret-key-123")
		t.Setenv("GEMINI_API_KEY_1", "secret-key-456")
		t.Setenv("GEMINI_API_KEY_2", "")
		t.Setenv("GEMINI_API_KEY_3", "")
		t.Setenv("GEMINI_MODEL", "")

		text, err := AskGemini("uji")
		if err != nil {
			t.Fatalf("expected timeout/504 fallback to succeed, got error: %v", err)
		}
		if !strings.Contains(text, "Cepat") {
			t.Errorf("unexpected text: %s", text)
		}
		if redacted := redactKeyInText("Post https://example.com?key=secret-key-123 failed", "secret-key-123"); strings.Contains(redacted, "secret-key-123") {
			t.Errorf("expected API key redacted, got %s", redacted)
		}
	})

	t.Run("Produces non-IT Indonesian error messages", func(t *testing.T) {
		cases := []struct {
			err        error
			wantStatus int
			forbid     string
		}{
			{&AIError{Kind: "quota", HTTPStatus: 429, Detail: "RESOURCE_EXHAUSTED"}, http.StatusTooManyRequests, "RESOURCE_EXHAUSTED"},
			{&AIError{Kind: "timeout", Detail: "context deadline exceeded"}, http.StatusGatewayTimeout, "deadline"},
			{&AIError{Kind: "config", HTTPStatus: 404, Detail: "models/x not found"}, http.StatusServiceUnavailable, "404"},
		}
		for _, tc := range cases {
			status, msg := friendlyAIUserMessage(tc.err)
			if status != tc.wantStatus {
				t.Errorf("status got %d, want %d", status, tc.wantStatus)
			}
			if strings.Contains(msg, tc.forbid) || msg == "" {
				t.Errorf("message %q should not contain technical term %q", msg, tc.forbid)
			}
		}
	})
}
