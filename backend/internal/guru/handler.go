package guru

import (
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"
	"siakad-nawawi-be/internal/utils"
)

// DTO
type GuruRequest struct {
	Email         string `json:"email" validate:"required,email"`
	Password      string `json:"password,omitempty" validate:"omitempty,min=6"`
	NamaLengkap   string `json:"nama_lengkap" validate:"required"`
	NIK           string `json:"nik"`
	NoHP          string `json:"no_hp"`
	JamMasuk      string `json:"jam_masuk"`
	JamPulang     string `json:"jam_pulang"`
	AksesFitur    string `json:"akses_fitur"`
	AksesSekolah  string `json:"akses_sekolah"`
	StatusAktif   bool   `json:"status_aktif"`
	AksesAPISiswa *bool  `json:"akses_api_siswa"`
}

func GetAllGuruHandler(w http.ResponseWriter, r *http.Request) {
	var gurus []models.Guru
	if err := database.DB.Preload("User").Limit(2000).Find(&gurus).Error; err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(gurus); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func GetGuruHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var guru models.Guru
	if err := database.DB.Preload("User").First(&guru, id).Error; err != nil {
		http.Error(w, "Guru not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(guru); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

var (
	errGuruEmailExistsActive = errors.New("email sudah terdaftar pada guru aktif")
	errGuruEmailInTrash      = errors.New("email ini masih ada di Bak Sampah Guru. Pulihkan (Restore) atau hapus permanen di menu Bak Sampah")
	errGuruEmailOtherRole    = errors.New("email sudah terdaftar pada akun lain")
	errGuruPasswordRequired  = errors.New("password wajib diisi minimal 6 karakter untuk akun baru")
)

func CreateGuruHandler(w http.ResponseWriter, r *http.Request) {
	var req GuruRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if err := utils.ValidateStruct(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	err := database.DB.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
		var targetUserID int
		var existingUser models.User
		findUserErr := tx.Where("LOWER(email) = LOWER(?)", req.Email).First(&existingUser).Error

		if findUserErr == nil {
			var existingGuru models.Guru
			findGuruErr := tx.Unscoped().Where("user_id = ?", existingUser.ID).First(&existingGuru).Error
			if findGuruErr == nil {
				if existingGuru.DeletedAt.Valid {
					return errGuruEmailInTrash
				}
				return errGuruEmailExistsActive
			}
			if !errors.Is(findGuruErr, gorm.ErrRecordNotFound) {
				return findGuruErr
			}
			if existingUser.Role != "guru" {
				return errGuruEmailOtherRole
			}

			// Recovery otomatis akun user guru yatim yang kehilangan profil di tabel gurus
			existingUser.Email = req.Email
			if req.Password != "" {
				hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
				if hashErr != nil {
					return hashErr
				}
				existingUser.Password = string(hashedPassword)
			}
			if saveErr := tx.Save(&existingUser).Error; saveErr != nil {
				return saveErr
			}
			targetUserID = existingUser.ID
		} else if errors.Is(findUserErr, gorm.ErrRecordNotFound) {
			if len(req.Password) < 6 {
				return errGuruPasswordRequired
			}
			hashedPassword, hashErr := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if hashErr != nil {
				return hashErr
			}
			user := models.User{
				Email:    req.Email,
				Password: string(hashedPassword),
				Role:     "guru",
			}
			if createErr := tx.Create(&user).Error; createErr != nil {
				return createErr
			}
			targetUserID = user.ID
		} else {
			return findUserErr
		}

		var nikPtr, noHpPtr *string
		if req.NIK != "" {
			nikPtr = &req.NIK
		}
		if req.NoHP != "" {
			noHpPtr = &req.NoHP
		}

		guru := models.Guru{
			UserID:        targetUserID,
			NamaLengkap:   req.NamaLengkap,
			NIK:           nikPtr,
			NoHP:          noHpPtr,
			JamMasuk:      req.JamMasuk,
			JamPulang:     req.JamPulang,
			AksesFitur:    req.AksesFitur,
			AksesSekolah:  req.AksesSekolah,
			StatusAktif:   req.StatusAktif,
			AksesAPISiswa: req.AksesAPISiswa != nil && *req.AksesAPISiswa,
		}

		if err := tx.Create(&guru).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		switch {
		case errors.Is(err, errGuruPasswordRequired):
			response.Error(w, http.StatusBadRequest, err.Error(), nil)
		case errors.Is(err, errGuruEmailExistsActive), errors.Is(err, errGuruEmailInTrash), errors.Is(err, errGuruEmailOtherRole):
			response.Error(w, http.StatusConflict, err.Error(), nil)
		default:
			response.Error(w, http.StatusInternalServerError, "Gagal membuat data guru: "+err.Error(), err)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Guru created successfully"}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func UpdateGuruHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var req GuruRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := utils.ValidateStruct(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var guru models.Guru
	if err := database.DB.Preload("User").First(&guru, id).Error; err != nil {
		http.Error(w, "Guru not found", http.StatusNotFound)
		return
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		// Update User Email / Password
		if req.Email != "" {
			guru.User.Email = req.Email
		}
		if req.Password != "" {
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if err != nil {
				return err
			}
			guru.User.Password = string(hashedPassword)
		}
		if err := tx.Save(&guru.User).Error; err != nil {
			return err
		}

		var nikPtr, noHpPtr *string
		if req.NIK != "" {
			nikPtr = &req.NIK
		}
		if req.NoHP != "" {
			noHpPtr = &req.NoHP
		}

		// Update Guru
		guru.NamaLengkap = req.NamaLengkap
		guru.NIK = nikPtr
		guru.NoHP = noHpPtr
		guru.JamMasuk = req.JamMasuk
		guru.JamPulang = req.JamPulang
		guru.AksesFitur = req.AksesFitur
		guru.AksesSekolah = req.AksesSekolah
		guru.StatusAktif = req.StatusAktif
		if req.AksesAPISiswa != nil {
			guru.AksesAPISiswa = *req.AksesAPISiswa
		}

		if err := tx.Save(&guru).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		http.Error(w, "Failed to update guru", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Guru updated successfully"}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func DeleteGuruHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var guru models.Guru
	if err := database.DB.First(&guru, id).Error; err != nil {
		http.Error(w, "Guru not found", http.StatusNotFound)
		return
	}

	// Soft delete for guru
	if err := database.DB.Delete(&guru).Error; err != nil {
		http.Error(w, "Failed to delete guru", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Guru berhasil dipindahkan ke bak sampah"}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

type BulkAksesAPISiswaRequest struct {
	GuruIDs       []int `json:"guru_ids"`
	AksesAPISiswa bool  `json:"akses_api_siswa"`
}

// BulkUpdateAksesAPISiswaHandler memperbarui hak akses API siswa untuk daftar guru yang dipilih admin.
func BulkUpdateAksesAPISiswaHandler(w http.ResponseWriter, r *http.Request) {
	var req BulkAksesAPISiswaRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Request tidak valid", err)
		return
	}

	seen := make(map[int]struct{}, len(req.GuruIDs))
	cleanIDs := make([]int, 0, len(req.GuruIDs))
	for _, id := range req.GuruIDs {
		if id > 0 {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				cleanIDs = append(cleanIDs, id)
			}
		}
	}
	if len(cleanIDs) == 0 {
		response.Error(w, http.StatusBadRequest, "Pilih minimal satu guru yang valid", nil)
		return
	}

	tx := database.DB.WithContext(r.Context()).Model(&models.Guru{}).
		Where("id IN ?", cleanIDs).
		Update("akses_api_siswa", req.AksesAPISiswa)
	if tx.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memperbarui akses API siswa", tx.Error)
		return
	}

	msg := "Akses API Siswa berhasil dicabut"
	if req.AksesAPISiswa {
		msg = "Akses API Siswa berhasil diberikan"
	}
	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":         msg,
		"updated":         tx.RowsAffected,
		"akses_api_siswa": req.AksesAPISiswa,
	})
}

// ---------------------------------------------------------
// Guru User Scope Endpoints
// ---------------------------------------------------------

func GetGuruFromContext(r *http.Request) (*models.Guru, error) {
	email, ok := r.Context().Value("email").(string)
	if !ok || email == "" {
		return nil, errors.New("email tidak ditemukan dalam context")
	}
	var user models.User
	if err := database.DB.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	var guru models.Guru
	if err := database.DB.Where("user_id = ?", user.ID).First(&guru).Error; err != nil {
		return nil, err
	}
	return &guru, nil
}

func GetMeProfileHandler(w http.ResponseWriter, r *http.Request) {
	guruObj, err := GetGuruFromContext(r)
	if err != nil {
		http.Error(w, "Guru not found", http.StatusUnauthorized)
		return
	}

	// Reconstruct AksesFitur based on AksesSekolah for sidebar
	if guruObj.AksesSekolah != "" {
		var aksesMap map[string][]string
		if err := json.Unmarshal([]byte(guruObj.AksesSekolah), &aksesMap); err == nil {
			fiturSet := make(map[string]bool)
			for _, fiturs := range aksesMap {
				for _, f := range fiturs {
					fiturSet[f] = true
				}
			}

			var combinedFitur []string
			for f := range fiturSet {
				combinedFitur = append(combinedFitur, f)
			}

			if b, err := json.Marshal(combinedFitur); err == nil {
				guruObj.AksesFitur = string(b)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(guruObj); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func writeGuruSekolahListResponse(w http.ResponseWriter, list []models.Sekolah, includeLogo bool) {
	if list == nil {
		list = []models.Sekolah{}
	}
	if !includeLogo {
		list = models.SekolahListWithoutLogoBase64(list)
	}
	totalPages := 0
	if len(list) > 0 {
		totalPages = 1
	}
	res := map[string]interface{}{
		"data": list,
		"meta": map[string]interface{}{
			"total":       len(list),
			"page":        1,
			"limit":       100,
			"total_pages": totalPages,
		},
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func shouldIncludeSekolahLogo(r *http.Request) bool {
	value := r.URL.Query().Get("include_logo")
	return value == "1" || value == "true"
}

func GetSekolahForGuruHandler(w http.ResponseWriter, r *http.Request) {
	guruObj, err := GetGuruFromContext(r)
	if err != nil {
		http.Error(w, "Guru not found", http.StatusUnauthorized)
		return
	}

	includeLogo := shouldIncludeSekolahLogo(r)

	filterFitur := r.URL.Query().Get("fitur")
	if filterFitur == "" {
		filterFitur = r.Header.Get("X-Filter-Fitur")
	}

	if filterFitur == "api_siswa" {
		if !guruObj.StatusAktif || !guruObj.AksesAPISiswa {
			response.Error(w, http.StatusForbidden, "Akun guru ini belum memiliki izin Akses API Siswa dari Admin SIAKAD", nil)
			return
		}
		var list []models.Sekolah
		if err := database.DB.WithContext(r.Context()).Order("id ASC").Find(&list).Error; err != nil {
			http.Error(w, "Gagal mengambil data sekolah", http.StatusInternalServerError)
			return
		}
		writeGuruSekolahListResponse(w, list, includeLogo)
		return
	}

	var allowedIDs []int

	if guruObj.AksesSekolah != "" {
		var aksesMap map[string][]string
		if err := json.Unmarshal([]byte(guruObj.AksesSekolah), &aksesMap); err == nil {
			for sekID, fiturs := range aksesMap {
				hasAccess := true
				if filterFitur != "" {
					hasAccess = false
					for _, f := range fiturs {
						if f == filterFitur || (filterFitur == "presensi_manager" && f == "presensi_manager") {
							hasAccess = true
							break
						}
					}
				}

				if hasAccess {
					if id, err := strconv.Atoi(sekID); err == nil {
						allowedIDs = append(allowedIDs, id)
					}
				}
			}
		}
	}

	if len(allowedIDs) == 0 {
		if filterFitur == "" && guruObj.StatusAktif && guruObj.AksesAPISiswa {
			var list []models.Sekolah
			if err := database.DB.WithContext(r.Context()).Order("id ASC").Find(&list).Error; err != nil {
				http.Error(w, "Gagal mengambil data sekolah", http.StatusInternalServerError)
				return
			}
			writeGuruSekolahListResponse(w, list, includeLogo)
			return
		}
		writeGuruSekolahListResponse(w, []models.Sekolah{}, includeLogo)
		return
	}

	var list []models.Sekolah
	if err := database.DB.Where("id IN ?", allowedIDs).Find(&list).Error; err != nil {
		http.Error(w, "Gagal mengambil data sekolah", http.StatusInternalServerError)
		return
	}

	writeGuruSekolahListResponse(w, list, includeLogo)
}

// Haversine formula
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000 // Earth radius in meters
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

type PresensiRequest struct {
	Latitude  float64  `json:"latitude" validate:"required"`
	Longitude float64  `json:"longitude" validate:"required"`
	Accuracy  *float64 `json:"accuracy"`
	Speed     *float64 `json:"speed"`
	Heading   *float64 `json:"heading"`
	IsMocked  *bool    `json:"is_mocked"`
	Source    string   `json:"source"`
}

var presensiNowWIB = func() time.Time {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return time.Now().In(loc)
}

func normalizePresensiSource(raw string, fallback string) string {
	switch raw {
	case "auto_apk", "manual":
		return raw
	default:
		return fallback
	}
}

func parsePresensiSubmission(w http.ResponseWriter, r *http.Request) (*models.Guru, PresensiRequest, models.KonfigurasiPresensi, float64, bool) {
	guru, err := GetGuruFromContext(r)
	if err != nil {
		http.Error(w, "Guru not found", http.StatusUnauthorized)
		return nil, PresensiRequest{}, models.KonfigurasiPresensi{}, 0, false
	}

	var req PresensiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return nil, PresensiRequest{}, models.KonfigurasiPresensi{}, 0, false
	}

	if err := utils.ValidateStruct(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return nil, PresensiRequest{}, models.KonfigurasiPresensi{}, 0, false
	}

	var config models.KonfigurasiPresensi
	if err := database.DB.First(&config).Error; err != nil {
		http.Error(w, "Konfigurasi presensi belum diatur admin", http.StatusInternalServerError)
		return nil, PresensiRequest{}, models.KonfigurasiPresensi{}, 0, false
	}

	if req.Latitude == 0 && req.Longitude == 0 {
		http.Error(w, "Koordinat lokasi tidak valid (0,0)", http.StatusBadRequest)
		return nil, PresensiRequest{}, models.KonfigurasiPresensi{}, 0, false
	}

	distance := haversine(req.Latitude, req.Longitude, config.Latitude, config.Longitude)
	return guru, req, config, distance, true
}

func collectSuspiciousReasons(req PresensiRequest, config models.KonfigurasiPresensi, suffix string) []string {
	var reasons []string
	if req.Accuracy != nil && *req.Accuracy > 150.0 {
		reasons = append(reasons, "poor_gps_accuracy_"+suffix)
	}
	if req.Speed != nil && *req.Speed > 20.0 {
		reasons = append(reasons, "impossible_speed_"+suffix)
	}
	if req.IsMocked != nil && *req.IsMocked {
		reasons = append(reasons, "mock_location_detected_"+suffix)
	}
	if req.Latitude == config.Latitude && req.Longitude == config.Longitude {
		reasons = append(reasons, "possible_mock_location_exact_match_"+suffix)
	}
	if req.Accuracy == nil || req.Speed == nil || req.IsMocked == nil {
		reasons = append(reasons, "missing_fraud_metrics_"+suffix)
	}
	return reasons
}

func mergeSuspiciousReasons(existing *string, added []string) (*string, bool) {
	if len(added) == 0 {
		return existing, existing != nil
	}
	var merged []string
	if existing != nil {
		if err := json.Unmarshal([]byte(*existing), &merged); err != nil {
			merged = []string{}
		}
	}
	merged = append(merged, added...)
	b, _ := json.Marshal(merged)
	str := string(b)
	return &str, true
}

func formatCoordString(lat, lon float64) string {
	return strconv.FormatFloat(lat, 'f', -1, 64) + "," + strconv.FormatFloat(lon, 'f', -1, 64)
}

func resolveRadiusLimit(config models.KonfigurasiPresensi) int {
	if config.RadiusMeter == 0 {
		return 100
	}
	return config.RadiusMeter
}

func PresensiMasukHandler(w http.ResponseWriter, r *http.Request) {
	guru, req, config, distance, ok := parsePresensiSubmission(w, r)
	if !ok {
		return
	}

	if distance > float64(resolveRadiusLimit(config)) {
		http.Error(w, "Anda berada di luar radius presensi", http.StatusForbidden)
		return
	}

	suspiciousReasons := collectSuspiciousReasons(req, config, "checkin")

	now := presensiNowWIB()
	loc := now.Location()
	today := now.Format("2006-01-02")
	currentTime := now.Format("15:04:05")
	lokasi := formatCoordString(req.Latitude, req.Longitude)

	var presensi models.PresensiGuru
	err := database.DB.Where("guru_id = ? AND tanggal = ?", guru.ID, today).First(&presensi).Error

	// 2. Izin/Sakit Terblokir Fix
	if err == nil {
		if presensi.Status != "Izin" && presensi.Status != "Sakit" {
			http.Error(w, "Anda sudah melakukan presensi masuk hari ini", http.StatusConflict)
			return
		}
		// Jika Izin/Sakit, kita boleh overwrite karena dia memutuskan hadir
	}

	status := "Hadir"

	jamMasukStr := guru.JamMasuk
	if jamMasukStr == "" {
		jamMasukStr = config.JamMasuk
	}

	if jamMasukStr != "" {
		// 5. Silent Parsing Error & 6. Midnight Boundary Fix
		jamMasukConfig, errParse := time.ParseInLocation("2006-01-02 15:04", today+" "+jamMasukStr, loc)
		if errParse == nil {
			batasToleransi := jamMasukConfig.Add(time.Duration(config.BatasTelat) * time.Minute)
			if now.After(batasToleransi) {
				status = "Terlambat"
			}
		}
	}

	deviceInfo := r.UserAgent()
	if len(deviceInfo) > 255 {
		deviceInfo = deviceInfo[:255]
	}
	ipAddress := utils.GetClientIP(r)

	suspiciousReasonsJSON, isSuspicious := mergeSuspiciousReasons(nil, suspiciousReasons)
	sumberMasuk := normalizePresensiSource(req.Source, "manual")

	presensi = models.PresensiGuru{
		GuruID:               guru.ID,
		Tanggal:              today,
		WaktuMasuk:           &currentTime,
		Status:               status,
		LokasiMasuk:          lokasi,
		CheckInLatitude:      &req.Latitude,
		CheckInLongitude:     &req.Longitude,
		CheckInAccuracy:      req.Accuracy,
		CheckInSpeed:         req.Speed,
		IsSuspicious:         isSuspicious,
		SuspiciousReasons:    suspiciousReasonsJSON,
		DeviceInfo:           &deviceInfo,
		IPAddress:            &ipAddress,
		DistanceFromLocation: &distance,
		SumberMasuk:          sumberMasuk,
	}

	if err := database.DB.Create(&presensi).Error; err != nil {
		http.Error(w, "Gagal mencatat presensi", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       "Presensi masuk berhasil dicatat",
		"status":        status,
		"waktu_masuk":   currentTime,
		"sumber_masuk":  sumberMasuk,
		"is_suspicious": isSuspicious,
	}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func saveCheckoutRecord(w http.ResponseWriter, presensi *models.PresensiGuru, req PresensiRequest, today, currentTime, sumberPulang string, suspiciousReasons []string, message string) {
	lokasi := formatCoordString(req.Latitude, req.Longitude)
	presensi.WaktuPulang = &currentTime
	presensi.LokasiPulang = lokasi
	presensi.CheckOutLatitude = &req.Latitude
	presensi.CheckOutLongitude = &req.Longitude
	presensi.CheckOutAccuracy = req.Accuracy
	presensi.CheckOutSpeed = req.Speed
	presensi.SumberPulang = sumberPulang

	mergedReasons, hasSuspicious := mergeSuspiciousReasons(presensi.SuspiciousReasons, suspiciousReasons)
	if len(suspiciousReasons) > 0 {
		presensi.SuspiciousReasons = mergedReasons
		presensi.IsSuspicious = hasSuspicious
	}

	presensi.Tanggal = today
	if err := database.DB.Save(presensi).Error; err != nil {
		http.Error(w, "Gagal mencatat presensi pulang", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"message":       message,
		"waktu_pulang":  currentTime,
		"sumber_pulang": sumberPulang,
		"is_suspicious": len(suspiciousReasons) > 0,
	}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

func PresensiPulangHandler(w http.ResponseWriter, r *http.Request) {
	guru, req, config, distance, ok := parsePresensiSubmission(w, r)
	if !ok {
		return
	}

	if distance > float64(resolveRadiusLimit(config)) {
		http.Error(w, "Anda berada di luar radius presensi", http.StatusForbidden)
		return
	}

	suspiciousReasons := collectSuspiciousReasons(req, config, "checkout")

	now := presensiNowWIB()
	loc := now.Location()
	today := now.Format("2006-01-02")
	currentTime := now.Format("15:04:05")

	var presensi models.PresensiGuru
	err := database.DB.Where("guru_id = ? AND tanggal = ?", guru.ID, today).First(&presensi).Error
	if err != nil {
		presensi = models.PresensiGuru{
			GuruID:  guru.ID,
			Tanggal: today,
			Status:  "Hadir",
		}
	} else {
		if presensi.WaktuPulang != nil {
			http.Error(w, "Anda sudah melakukan presensi pulang hari ini", http.StatusConflict)
			return
		}

		// Minimal 1 jam dari absen masuk
		if presensi.WaktuMasuk != nil {
			waktuMasukTime, errParse := time.ParseInLocation("2006-01-02 15:04:05", today+" "+*presensi.WaktuMasuk, loc)
			if errParse == nil && now.Sub(waktuMasukTime) < 1*time.Hour {
				http.Error(w, "Anda baru saja absen masuk. Silakan tunggu minimal 1 jam untuk absen pulang.", http.StatusForbidden)
				return
			}
		}
	}

	sumberPulang := normalizePresensiSource(req.Source, "manual")
	saveCheckoutRecord(w, &presensi, req, today, currentTime, sumberPulang, suspiciousReasons, "Presensi pulang berhasil dicatat")
}

// PresensiAutoPulangHandler mencatat absen pulang otomatis dari APK pendamping saat guru keluar area sekolah setelah jam pulang.
func PresensiAutoPulangHandler(w http.ResponseWriter, r *http.Request) {
	guru, req, config, _, ok := parsePresensiSubmission(w, r)
	if !ok {
		return
	}

	now := presensiNowWIB()
	loc := now.Location()
	today := now.Format("2006-01-02")
	currentTime := now.Format("15:04:05")

	var presensi models.PresensiGuru
	if err := database.DB.Where("guru_id = ? AND tanggal = ?", guru.ID, today).First(&presensi).Error; err != nil || presensi.WaktuMasuk == nil {
		http.Error(w, "Belum ada catatan absen masuk hari ini untuk pulang otomatis", http.StatusConflict)
		return
	}

	if presensi.Status == "Izin" || presensi.Status == "Sakit" || presensi.Status == "Cuti" || presensi.Status == "Libur" {
		http.Error(w, "Status hari ini tidak memerlukan absen pulang otomatis", http.StatusConflict)
		return
	}

	if presensi.WaktuPulang != nil {
		http.Error(w, "Anda sudah melakukan presensi pulang hari ini", http.StatusConflict)
		return
	}

	jamPulangStr := guru.JamPulang
	if jamPulangStr == "" {
		jamPulangStr = config.JamPulang
	}
	if jamPulangStr == "" {
		jamPulangStr = "16:00"
	}

	jamPulangTime, errParse := time.ParseInLocation("2006-01-02 15:04", today+" "+jamPulangStr, loc)
	if errParse == nil && now.Before(jamPulangTime) {
		http.Error(w, "Belum waktunya jam pulang ("+jamPulangStr+" WIB). Silakan ajukan izin jika keluar area sebelum jam pulang.", http.StatusForbidden)
		return
	}

	suspiciousReasons := collectSuspiciousReasons(req, config, "checkout")
	sumberPulang := normalizePresensiSource(req.Source, "auto_apk")
	saveCheckoutRecord(w, &presensi, req, today, currentTime, sumberPulang, suspiciousReasons, "Presensi pulang otomatis berhasil dicatat")
}

func GetPresensiHistoryHandler(w http.ResponseWriter, r *http.Request) {
	guru, err := GetGuruFromContext(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Guru not found", err)
		return
	}

	var presensis []models.PresensiGuru
	if err := database.DB.Where("guru_id = ?", guru.ID).Order("tanggal desc").Limit(500).Find(&presensis).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal mengambil data", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(presensis); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

// UpdatePasswordRequest payload
type UpdatePasswordRequest struct {
	PasswordLama string `json:"password_lama" validate:"required"`
	PasswordBaru string `json:"password_baru" validate:"required,min=6"`
}

// UpdateMePasswordHandler changes the currently logged-in Guru's password
func UpdateMePasswordHandler(w http.ResponseWriter, r *http.Request) {
	guruObj, err := GetGuruFromContext(r)
	if err != nil {
		http.Error(w, "Guru not found", http.StatusUnauthorized)
		return
	}

	var req UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := utils.ValidateStruct(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var user models.User
	if err := database.DB.First(&user, guruObj.UserID).Error; err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.PasswordLama)); err != nil {
		http.Error(w, "Password lama salah", http.StatusUnauthorized)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.PasswordBaru), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Gagal mengenkripsi password baru", http.StatusInternalServerError)
		return
	}

	user.Password = string(hashedPassword)
	if err := database.DB.Save(&user).Error; err != nil {
		http.Error(w, "Gagal menyimpan password baru", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"message": "Password berhasil diubah"}); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}

// GetPresensiTodayHandler mendapatkan presensi khusus hari ini (WIB)
func GetPresensiTodayHandler(w http.ResponseWriter, r *http.Request) {
	guru, err := GetGuruFromContext(r)
	if err != nil {
		http.Error(w, "Guru not found", http.StatusUnauthorized)
		return
	}

	loc, _ := time.LoadLocation("Asia/Jakarta")
	today := time.Now().In(loc).Format("2006-01-02")

	var presensi models.PresensiGuru
	if err := database.DB.Where("guru_id = ? AND tanggal = ?", guru.ID, today).First(&presensi).Error; err != nil {
		// Jika tidak ada data, kembalikan objek kosong tanpa error 404
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(presensi); err != nil {
		slog.Error("Gagal encode response", "error", err)
	}
}
