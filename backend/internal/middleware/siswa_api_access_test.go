package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func TestRequireSiswaAPIAccessAndMuxRouting(t *testing.T) {
	database.SetupTestDB()

	uGranted := models.User{Email: "granted@test.com", Password: "x", Role: "guru"}
	uDenied := models.User{Email: "denied@test.com", Password: "x", Role: "guru"}
	uInactive := models.User{Email: "inactive@test.com", Password: "x", Role: "guru"}
	database.DB.Create(&uGranted)
	database.DB.Create(&uDenied)
	database.DB.Create(&uInactive)

	// Guru granted tidak memiliki sekolah 2 di akses_sekolah, tetapi diberi akses_api_siswa=true
	gGranted := models.Guru{UserID: uGranted.ID, NamaLengkap: "Granted", AksesSekolah: "{}", StatusAktif: true, AksesAPISiswa: true}
	// Guru denied mengajar di sekolah 2, tetapi TIDAK diberi akses_api_siswa
	gDenied := models.Guru{UserID: uDenied.ID, NamaLengkap: "Denied", AksesSekolah: `{"2":["paket_alquran"]}`, StatusAktif: true, AksesAPISiswa: false}
	// Guru inactive diberi akses_api_siswa=true tetapi status_aktif=false
	gInactive := models.Guru{UserID: uInactive.ID, NamaLengkap: "Inactive", AksesSekolah: "{}", StatusAktif: true, AksesAPISiswa: true}
	database.DB.Create(&gGranted)
	database.DB.Create(&gDenied)
	database.DB.Create(&gInactive)
	database.DB.Model(&models.Guru{}).Where("id = ?", gInactive.ID).Update("status_aktif", false)

	// Susun router persis seperti main.go untuk memastikan urutan route gorilla/mux tepat
	r := mux.NewRouter()
	apiRouter := r.PathPrefix("/api").Subrouter()
	apiRouter.Handle("/guru/sekolah/{sekolah_id}/siswa",
		http.HandlerFunc(RequireSiswaAPIAccess(func(w http.ResponseWriter, req *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("siswa-ok"))
		})),
	).Methods("GET")

	guruRouter := apiRouter.PathPrefix("/guru").Subrouter()
	guruRouter.Use(CheckSekolahAccessMiddleware())
	guruRouter.HandleFunc("/sekolah/{sekolah_id}/kelas", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("kelas-ok"))
	}).Methods("GET")

	runReq := func(path, role string, uid int) *httptest.ResponseRecorder {
		req, _ := http.NewRequest("GET", path, nil)
		ctx := context.WithValue(req.Context(), "role", role)
		ctx = context.WithValue(ctx, "user_id", uid)
		req = req.WithContext(ctx)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		return rr
	}

	// 1. Admin selalu boleh akses endpoint siswa
	if rr := runReq("/api/guru/sekolah/2/siswa", "admin", 999); rr.Code != http.StatusOK {
		t.Fatalf("admin expected 200, got %d: %s", rr.Code, rr.Body.String())
	}

	// 2. Guru granted boleh akses /api/guru/sekolah/2/siswa walau akses_sekolah="{}"
	if rr := runReq("/api/guru/sekolah/2/siswa", "guru", uGranted.ID); rr.Code != http.StatusOK {
		t.Fatalf("granted guru expected 200 on /siswa, got %d: %s", rr.Code, rr.Body.String())
	}

	// 3. Guru granted tetap DITOLAK di rute kelas sekolah 2 karena akses_sekolah="{}" (route guruRouter normal tidak terganggu)
	if rr := runReq("/api/guru/sekolah/2/kelas", "guru", uGranted.ID); rr.Code != http.StatusForbidden {
		t.Fatalf("granted guru expected 403 on /kelas outside akses_sekolah, got %d", rr.Code)
	}

	// 4. Guru denied DITOLAK di /api/guru/sekolah/2/siswa walau akses_sekolah punya sekolah 2
	if rr := runReq("/api/guru/sekolah/2/siswa", "guru", uDenied.ID); rr.Code != http.StatusForbidden {
		t.Fatalf("denied guru expected 403 on /siswa, got %d", rr.Code)
	}

	// 5. Guru nonaktif DITOLAK di /api/guru/sekolah/2/siswa
	if rr := runReq("/api/guru/sekolah/2/siswa", "guru", uInactive.ID); rr.Code != http.StatusForbidden {
		t.Fatalf("inactive guru expected 403 on /siswa, got %d", rr.Code)
	}

	// 6. Role lain ditolak
	if rr := runReq("/api/guru/sekolah/2/siswa", "siswa", 1); rr.Code != http.StatusForbidden {
		t.Fatalf("non-guru expected 403, got %d", rr.Code)
	}
}
