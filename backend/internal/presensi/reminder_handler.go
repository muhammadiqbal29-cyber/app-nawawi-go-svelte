package presensi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/response"

	"github.com/SherClockHolmes/webpush-go"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// WebPushPayload adalah muatan JSON yang dikirim ke Service Worker browser.
type WebPushPayload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tag   string `json:"tag"`
	URL   string `json:"url"`
	Tipe  string `json:"tipe"`
}

// PushSubscribeRequest menerima payload PushSubscription dari browser Web Push API.
type PushSubscribeRequest struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	UserAgent string `json:"user_agent"`
}

// PushUnsubscribeRequest menerima endpoint untuk menonaktifkan langganan perangkat tertentu.
type PushUnsubscribeRequest struct {
	Endpoint string `json:"endpoint"`
}

// UpdatePengingatRequest menerima pembaruan pengaturan pengingat presensi dari admin.
type UpdatePengingatRequest struct {
	Aktif             bool   `json:"aktif"`
	IngatkanMasuk     bool   `json:"ingatkan_masuk"`
	OffsetMasukMenit  int    `json:"offset_masuk_menit"`
	IngatkanPulang    bool   `json:"ingatkan_pulang"`
	OffsetPulangMenit int    `json:"offset_pulang_menit"`
	VapidSubject      string `json:"vapid_subject"`
}

// KirimPengingatRequest menerima permintaan pengiriman pengingat manual oleh admin.
type KirimPengingatRequest struct {
	Tipe   string `json:"tipe"` // "masuk" | "pulang" | "test"
	GuruID *int   `json:"guru_id,omitempty"`
}

// GuruPushSummary merangkum status langganan notifikasi untuk setiap guru aktif.
type GuruPushSummary struct {
	GuruID          int        `json:"guru_id"`
	NamaLengkap     string     `json:"nama_lengkap"`
	JumlahPerangkat int        `json:"jumlah_perangkat"`
	TerakhirAktif   *time.Time `json:"terakhir_aktif"`
}

type guruDaySnapshot struct {
	Gurus       []models.Guru
	PresensiMap map[int]models.PresensiGuru
	IzinMap     map[int]bool
	SubsByGuru  map[int][]models.PushSubscription
}

var (
	sendWebPushFunc = defaultSendWebPush
	schedulerOnce   sync.Once
)

func wibLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*3600)
	}
	return loc
}

func hashEndpoint(endpoint string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(endpoint)))
	return hex.EncodeToString(sum[:])
}

func defaultSendWebPush(sub models.PushSubscription, cfg models.KonfigurasiPengingatPresensi, payload []byte) (int, error) {
	wpSub := &webpush.Subscription{
		Endpoint: sub.Endpoint,
		Keys: webpush.Keys{
			Auth:   sub.Auth,
			P256dh: sub.P256dh,
		},
	}
	opts := &webpush.Options{
		Subscriber:      cfg.VapidSubject,
		VAPIDPublicKey:  cfg.VapidPublicKey,
		VAPIDPrivateKey: cfg.VapidPrivateKey,
		TTL:             3600,
	}
	resp, err := webpush.SendNotification(payload, wpSub, opts)
	status := 0
	if resp != nil {
		status = resp.StatusCode
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}
	return status, err
}

func resolveVapidEnvOrGenerate() (pub, priv string, err error) {
	envPub := strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	envPriv := strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	if envPub != "" && envPriv != "" {
		return envPub, envPriv, nil
	}
	genPriv, genPub, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return "", "", err
	}
	return genPub, genPriv, nil
}

func applyEnvVapidOverride(cfg models.KonfigurasiPengingatPresensi) models.KonfigurasiPengingatPresensi {
	envPub := strings.TrimSpace(os.Getenv("VAPID_PUBLIC_KEY"))
	envPriv := strings.TrimSpace(os.Getenv("VAPID_PRIVATE_KEY"))
	if envPub != "" && envPriv != "" {
		cfg.VapidPublicKey = envPub
		cfg.VapidPrivateKey = envPriv
	}
	if envSub := strings.TrimSpace(os.Getenv("VAPID_SUBJECT")); envSub != "" {
		cfg.VapidSubject = envSub
	}
	return cfg
}

func ensureReminderConfig(ctx context.Context) (models.KonfigurasiPengingatPresensi, error) {
	var cfg models.KonfigurasiPengingatPresensi
	err := database.DB.WithContext(ctx).First(&cfg).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return cfg, err
		}
		pub, priv, keyErr := resolveVapidEnvOrGenerate()
		if keyErr != nil {
			return cfg, keyErr
		}
		subject := strings.TrimSpace(os.Getenv("VAPID_SUBJECT"))
		if subject == "" {
			subject = "mailto:admin@siakad-nawawi.local"
		}
		cfg = models.KonfigurasiPengingatPresensi{
			Aktif:             true,
			IngatkanMasuk:     true,
			OffsetMasukMenit:  0,
			IngatkanPulang:    true,
			OffsetPulangMenit: 5,
			VapidPublicKey:    pub,
			VapidPrivateKey:   priv,
			VapidSubject:      subject,
		}
		if createErr := database.DB.WithContext(ctx).Create(&cfg).Error; createErr != nil {
			return cfg, createErr
		}
		return applyEnvVapidOverride(cfg), nil
	}

	if strings.TrimSpace(cfg.VapidPublicKey) == "" || strings.TrimSpace(cfg.VapidPrivateKey) == "" {
		pub, priv, keyErr := resolveVapidEnvOrGenerate()
		if keyErr != nil {
			return cfg, keyErr
		}
		cfg.VapidPublicKey = pub
		cfg.VapidPrivateKey = priv
		if saveErr := database.DB.WithContext(ctx).Save(&cfg).Error; saveErr != nil {
			return cfg, saveErr
		}
	}

	return applyEnvVapidOverride(cfg), nil
}

func ensureGlobalPresensiConfig(ctx context.Context) (models.KonfigurasiPresensi, error) {
	var cfg models.KonfigurasiPresensi
	err := database.DB.WithContext(ctx).First(&cfg).Error
	if err == nil {
		return cfg, nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return models.KonfigurasiPresensi{
			JamMasuk:    "07:00",
			JamPulang:   "16:00",
			BatasTelat:  15,
			RadiusMeter: 50,
		}, nil
	}
	return cfg, err
}

func resolveGuruSchedule(g models.Guru, globalCfg models.KonfigurasiPresensi) (string, string) {
	jm := strings.TrimSpace(g.JamMasuk)
	if !isValidTimeFormat(jm) {
		jm = strings.TrimSpace(globalCfg.JamMasuk)
	}
	if !isValidTimeFormat(jm) {
		jm = "07:00"
	}

	jp := strings.TrimSpace(g.JamPulang)
	if !isValidTimeFormat(jp) {
		jp = strings.TrimSpace(globalCfg.JamPulang)
	}
	if !isValidTimeFormat(jp) {
		jp = "16:00"
	}
	return jm, jp
}

func getGuruByContextUser(ctx context.Context) (models.Guru, error) {
	rawUID := ctx.Value("user_id")
	var userID int
	switch v := rawUID.(type) {
	case int:
		userID = v
	case int64:
		userID = int(v)
	case float64:
		userID = int(v)
	}
	if userID <= 0 {
		return models.Guru{}, errors.New("user_id tidak ditemukan di konteks")
	}

	var guru models.Guru
	if err := database.DB.WithContext(ctx).Where("user_id = ?", userID).First(&guru).Error; err != nil {
		return models.Guru{}, err
	}
	return guru, nil
}

func checkHolidayOnDate(ctx context.Context, dateStr string) (bool, string, error) {
	var libur models.HariLibur
	err := database.DB.WithContext(ctx).Where("tanggal = ?", dateStr).First(&libur).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, "", nil
		}
		return false, "", err
	}
	return true, libur.Keterangan, nil
}

func loadGuruDaySnapshot(ctx context.Context, dateStr string) (guruDaySnapshot, error) {
	snap := guruDaySnapshot{
		PresensiMap: make(map[int]models.PresensiGuru),
		IzinMap:     make(map[int]bool),
		SubsByGuru:  make(map[int][]models.PushSubscription),
	}

	if err := database.DB.WithContext(ctx).
		Where("status_aktif = ?", true).
		Order("nama_lengkap asc").
		Find(&snap.Gurus).Error; err != nil {
		return snap, err
	}

	var presensiList []models.PresensiGuru
	if err := database.DB.WithContext(ctx).
		Where("tanggal = ?", dateStr).
		Find(&presensiList).Error; err != nil {
		return snap, err
	}
	for _, p := range presensiList {
		snap.PresensiMap[p.GuruID] = p
	}

	var izinList []models.PengajuanIzin
	if err := database.DB.WithContext(ctx).
		Where("status = ? AND tanggal_mulai <= ? AND tanggal_selesai >= ?", "Disetujui", dateStr, dateStr).
		Find(&izinList).Error; err != nil {
		return snap, err
	}
	for _, iz := range izinList {
		snap.IzinMap[iz.GuruID] = true
	}

	var subs []models.PushSubscription
	if err := database.DB.WithContext(ctx).
		Order("updated_at desc").
		Find(&subs).Error; err != nil {
		return snap, err
	}
	for _, s := range subs {
		snap.SubsByGuru[s.GuruID] = append(snap.SubsByGuru[s.GuruID], s)
	}

	return snap, nil
}

func isExemptStatus(status string) bool {
	s := strings.TrimSpace(status)
	return s == "Izin" || s == "Sakit" || s == "Cuti" || s == "Libur"
}

func shouldRemindMasuk(snap guruDaySnapshot, guruID int) bool {
	if snap.IzinMap[guruID] {
		return false
	}
	p, ok := snap.PresensiMap[guruID]
	if !ok {
		return true
	}
	if isExemptStatus(p.Status) {
		return false
	}
	return p.WaktuMasuk == nil || strings.TrimSpace(*p.WaktuMasuk) == ""
}

func shouldRemindPulang(snap guruDaySnapshot, guruID int) bool {
	if snap.IzinMap[guruID] {
		return false
	}
	p, ok := snap.PresensiMap[guruID]
	if !ok || isExemptStatus(p.Status) {
		return false
	}
	hasMasuk := p.WaktuMasuk != nil && strings.TrimSpace(*p.WaktuMasuk) != ""
	hasPulang := p.WaktuPulang != nil && strings.TrimSpace(*p.WaktuPulang) != ""
	return hasMasuk && !hasPulang
}

func buildReminderPayload(tipe, jamMasuk, jamPulang string) WebPushPayload {
	switch tipe {
	case "masuk":
		return WebPushPayload{
			Title: "Pengingat Absen Masuk",
			Body:  fmt.Sprintf("Waktunya presensi masuk (jadwal %s WIB). Ketuk notifikasi untuk langsung absen.", jamMasuk),
			Tag:   "presensi-masuk",
			URL:   "/guru",
			Tipe:  "masuk",
		}
	case "pulang":
		return WebPushPayload{
			Title: "Pengingat Absen Pulang",
			Body:  fmt.Sprintf("Jam pulang (%s WIB) telah tiba. Jangan lupa absen pulang sebelum pulang.", jamPulang),
			Tag:   "presensi-pulang",
			URL:   "/guru",
			Tipe:  "pulang",
		}
	default:
		return WebPushPayload{
			Title: "Uji Coba Pengingat Presensi",
			Body:  "Notifikasi pengingat presensi berhasil terhubung ke perangkat Anda.",
			Tag:   "presensi-test",
			URL:   "/guru",
			Tipe:  "test",
		}
	}
}

func sendPushToSubscriptions(
	ctx context.Context,
	cfg models.KonfigurasiPengingatPresensi,
	subs []models.PushSubscription,
	payload WebPushPayload,
) (sent, failed, deleted int) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return 0, len(subs), 0
	}

	for _, sub := range subs {
		status, sendErr := sendWebPushFunc(sub, cfg, raw)
		if status == http.StatusNotFound || status == http.StatusGone {
			if delErr := database.DB.WithContext(ctx).Delete(&models.PushSubscription{}, sub.ID).Error; delErr == nil {
				deleted++
			}
			continue
		}
		if sendErr == nil && status >= 200 && status < 300 {
			sent++
		} else {
			failed++
			slog.Warn("Gagal mengirim Web Push pengingat presensi",
				"guru_id", sub.GuruID,
				"sub_id", sub.ID,
				"status", status,
				"error", sendErr,
			)
		}
	}
	return sent, failed, deleted
}

func recordReminderLogIfAbsent(ctx context.Context, guruID int, dateStr, tipe string) {
	var existing models.PresensiReminderLog
	err := database.DB.WithContext(ctx).
		Where("guru_id = ? AND tanggal = ? AND tipe = ?", guruID, dateStr, tipe).
		First(&existing).Error
	if err == nil {
		return
	}
	entry := models.PresensiReminderLog{
		GuruID:  guruID,
		Tanggal: dateStr,
		Tipe:    tipe,
		SentAt:  time.Now(),
	}
	_ = database.DB.WithContext(ctx).Create(&entry).Error
}

func hasReminderLog(ctx context.Context, guruID int, dateStr, tipe string) bool {
	var count int64
	if err := database.DB.WithContext(ctx).
		Model(&models.PresensiReminderLog{}).
		Where("guru_id = ? AND tanggal = ? AND tipe = ?", guruID, dateStr, tipe).
		Count(&count).Error; err != nil {
		return false
	}
	return count > 0
}

// GetVapidPublicKeyHandler mengembalikan kunci publik VAPID aktif untuk langganan push browser guru.
func GetVapidPublicKeyHandler(w http.ResponseWriter, r *http.Request) {
	cfg, err := ensureReminderConfig(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyiapkan kunci VAPID", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"public_key": cfg.VapidPublicKey,
		"aktif":      cfg.Aktif,
	})
}

// GetGuruPushStatusHandler mengembalikan status pengingat, jadwal kerja guru, dan jumlah perangkat terdaftar.
func GetGuruPushStatusHandler(w http.ResponseWriter, r *http.Request) {
	guru, err := getGuruByContextUser(r.Context())
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Data guru tidak ditemukan", err)
		return
	}

	remCfg, err := ensureReminderConfig(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi pengingat", err)
		return
	}

	globalCfg, err := ensureGlobalPresensiConfig(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi presensi", err)
		return
	}

	var subCount int64
	if err := database.DB.WithContext(r.Context()).
		Model(&models.PushSubscription{}).
		Where("guru_id = ?", guru.ID).
		Count(&subCount).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa langganan perangkat", err)
		return
	}

	todayWIB := time.Now().In(wibLocation()).Format("2006-01-02")
	isLibur, liburKet, err := checkHolidayOnDate(r.Context(), todayWIB)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa kalender libur", err)
		return
	}

	jm, jp := resolveGuruSchedule(guru, globalCfg)

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"aktif":              remCfg.Aktif,
		"public_key":         remCfg.VapidPublicKey,
		"subscription_count": subCount,
		"jam_masuk":          jm,
		"jam_pulang":         jp,
		"is_libur_today":     isLibur,
		"keterangan_libur":   liburKet,
	})
}

// SubscribePushHandler mendaftarkan atau memperbarui PushSubscription perangkat guru yang sedang login.
func SubscribePushHandler(w http.ResponseWriter, r *http.Request) {
	guru, err := getGuruByContextUser(r.Context())
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Data guru tidak ditemukan", err)
		return
	}

	var req PushSubscribeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
		return
	}

	req.Endpoint = strings.TrimSpace(req.Endpoint)
	req.Keys.P256dh = strings.TrimSpace(req.Keys.P256dh)
	req.Keys.Auth = strings.TrimSpace(req.Keys.Auth)
	if req.Endpoint == "" || req.Keys.P256dh == "" || req.Keys.Auth == "" {
		response.Error(w, http.StatusBadRequest, "Endpoint dan keys (p256dh, auth) wajib diisi", nil)
		return
	}

	parsedURL, parseErr := url.ParseRequestURI(req.Endpoint)
	if parseErr != nil || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") {
		response.Error(w, http.StatusBadRequest, "URL endpoint push tidak valid", nil)
		return
	}

	ua := strings.TrimSpace(req.UserAgent)
	if ua == "" {
		ua = strings.TrimSpace(r.UserAgent())
	}
	if len(ua) > 250 {
		ua = ua[:250]
	}

	epHash := hashEndpoint(req.Endpoint)
	var sub models.PushSubscription
	err = database.DB.WithContext(r.Context()).
		Where("endpoint_hash = ?", epHash).
		First(&sub).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		sub = models.PushSubscription{
			GuruID:       guru.ID,
			EndpointHash: epHash,
			Endpoint:     req.Endpoint,
			P256dh:       req.Keys.P256dh,
			Auth:         req.Keys.Auth,
			UserAgent:    ua,
		}
		if createErr := database.DB.WithContext(r.Context()).Create(&sub).Error; createErr != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal menyimpan langganan notifikasi", createErr)
			return
		}
	} else if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memeriksa langganan notifikasi", err)
		return
	} else {
		sub.GuruID = guru.ID
		sub.Endpoint = req.Endpoint
		sub.P256dh = req.Keys.P256dh
		sub.Auth = req.Keys.Auth
		sub.UserAgent = ua
		if saveErr := database.DB.WithContext(r.Context()).Save(&sub).Error; saveErr != nil {
			response.Error(w, http.StatusInternalServerError, "Gagal memperbarui langganan notifikasi", saveErr)
			return
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":      "Pengingat notifikasi berhasil diaktifkan di perangkat ini.",
		"subscription": sub,
	})
}

// UnsubscribePushHandler menghapus langganan Web Push perangkat guru saat ini.
func UnsubscribePushHandler(w http.ResponseWriter, r *http.Request) {
	guru, err := getGuruByContextUser(r.Context())
	if err != nil {
		response.Error(w, http.StatusUnauthorized, "Data guru tidak ditemukan", err)
		return
	}

	var req PushUnsubscribeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
		return
	}

	req.Endpoint = strings.TrimSpace(req.Endpoint)
	if req.Endpoint == "" {
		response.Error(w, http.StatusBadRequest, "Endpoint wajib diisi", nil)
		return
	}

	if err := database.DB.WithContext(r.Context()).
		Where("guru_id = ? AND endpoint_hash = ?", guru.ID, hashEndpoint(req.Endpoint)).
		Delete(&models.PushSubscription{}).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menonaktifkan langganan notifikasi", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Pengingat notifikasi dinonaktifkan di perangkat ini.",
	})
}

// GetPengingatKonfigurasiAdminHandler menampilkan konfigurasi pengingat VAPID, statistik perangkat, dan status tiap guru.
func GetPengingatKonfigurasiAdminHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cfg, err := ensureReminderConfig(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi pengingat", err)
		return
	}

	globalCfg, err := ensureGlobalPresensiConfig(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi jam kerja", err)
		return
	}

	todayWIB := time.Now().In(wibLocation()).Format("2006-01-02")
	snap, err := loadGuruDaySnapshot(ctx, todayWIB)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data perangkat guru", err)
		return
	}

	var sentMasukToday int64
	_ = database.DB.WithContext(ctx).
		Model(&models.PresensiReminderLog{}).
		Where("tanggal = ? AND tipe = ?", todayWIB, "masuk").
		Count(&sentMasukToday).Error

	var sentPulangToday int64
	_ = database.DB.WithContext(ctx).
		Model(&models.PresensiReminderLog{}).
		Where("tanggal = ? AND tipe = ?", todayWIB, "pulang").
		Count(&sentPulangToday).Error

	daftarGuru := make([]GuruPushSummary, 0, len(snap.Gurus))
	guruTerdaftar := 0
	totalPerangkat := 0
	for _, g := range snap.Gurus {
		subs := snap.SubsByGuru[g.ID]
		count := len(subs)
		var lastActive *time.Time
		if count > 0 {
			guruTerdaftar++
			totalPerangkat += count
			t := subs[0].UpdatedAt
			lastActive = &t
		}
		daftarGuru = append(daftarGuru, GuruPushSummary{
			GuruID:          g.ID,
			NamaLengkap:     g.NamaLengkap,
			JumlahPerangkat: count,
			TerakhirAktif:   lastActive,
		})
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"konfigurasi": cfg,
		"jam_kerja": map[string]string{
			"jam_masuk":  globalCfg.JamMasuk,
			"jam_pulang": globalCfg.JamPulang,
		},
		"ringkasan": map[string]interface{}{
			"total_guru_aktif":         len(snap.Gurus),
			"guru_terdaftar_notif":     guruTerdaftar,
			"total_perangkat":          totalPerangkat,
			"terkirim_masuk_hari_ini":  sentMasukToday,
			"terkirim_pulang_hari_ini": sentPulangToday,
		},
		"daftar_guru": daftarGuru,
	})
}

// UpdatePengingatKonfigurasiAdminHandler memperbarui pengaturan jadwal dan sakelar pengingat presensi oleh admin.
func UpdatePengingatKonfigurasiAdminHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req UpdatePengingatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Input tidak valid", err)
		return
	}

	if req.OffsetMasukMenit < -60 || req.OffsetMasukMenit > 120 {
		response.Error(w, http.StatusBadRequest, "Offset pengingat masuk harus antara -60 sampai 120 menit", nil)
		return
	}
	if req.OffsetPulangMenit < -60 || req.OffsetPulangMenit > 180 {
		response.Error(w, http.StatusBadRequest, "Offset pengingat pulang harus antara -60 sampai 180 menit", nil)
		return
	}

	cfg, err := ensureReminderConfig(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi pengingat", err)
		return
	}

	cfg.Aktif = req.Aktif
	cfg.IngatkanMasuk = req.IngatkanMasuk
	cfg.OffsetMasukMenit = req.OffsetMasukMenit
	cfg.IngatkanPulang = req.IngatkanPulang
	cfg.OffsetPulangMenit = req.OffsetPulangMenit
	if sub := strings.TrimSpace(req.VapidSubject); sub != "" {
		cfg.VapidSubject = sub
	}

	if err := database.DB.WithContext(ctx).Save(&cfg).Error; err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal menyimpan konfigurasi pengingat", err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":     "Konfigurasi pengingat presensi berhasil disimpan.",
		"konfigurasi": cfg,
	})
}

// KirimPengingatSekarangAdminHandler mengirim notifikasi pengingat Web Push secara manual oleh admin.
func KirimPengingatSekarangAdminHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req KirimPengingatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload tidak valid", err)
		return
	}

	tipe := strings.ToLower(strings.TrimSpace(req.Tipe))
	if tipe != "masuk" && tipe != "pulang" && tipe != "test" {
		response.Error(w, http.StatusBadRequest, "Tipe pengingat harus 'masuk', 'pulang', atau 'test'", nil)
		return
	}

	cfg, err := ensureReminderConfig(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi pengingat", err)
		return
	}

	globalCfg, err := ensureGlobalPresensiConfig(ctx)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat konfigurasi jam kerja", err)
		return
	}

	todayWIB := time.Now().In(wibLocation()).Format("2006-01-02")
	snap, err := loadGuruDaySnapshot(ctx, todayWIB)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Gagal memuat data guru dan perangkat", err)
		return
	}

	targetGuru := 0
	perangkatTerjangkau := 0
	totalTerkirim := 0
	totalGagal := 0
	totalDihapus := 0

	for _, g := range snap.Gurus {
		if req.GuruID != nil && *req.GuruID != g.ID {
			continue
		}

		matched := false
		switch tipe {
		case "test":
			matched = true
		case "masuk":
			matched = shouldRemindMasuk(snap, g.ID)
		case "pulang":
			matched = shouldRemindPulang(snap, g.ID)
		}
		if !matched {
			continue
		}

		targetGuru++
		subs := snap.SubsByGuru[g.ID]
		if len(subs) == 0 {
			continue
		}

		perangkatTerjangkau += len(subs)
		jm, jp := resolveGuruSchedule(g, globalCfg)
		payload := buildReminderPayload(tipe, jm, jp)
		sent, failed, deleted := sendPushToSubscriptions(ctx, cfg, subs, payload)
		totalTerkirim += sent
		totalGagal += failed
		totalDihapus += deleted

		if sent > 0 && (tipe == "masuk" || tipe == "pulang") {
			recordReminderLogIfAbsent(ctx, g.ID, todayWIB, tipe)
		}
	}

	msg := fmt.Sprintf("Pengingat %s diproses: %d notifikasi terkirim ke %d perangkat.", tipe, totalTerkirim, perangkatTerjangkau)
	if perangkatTerjangkau == 0 {
		if targetGuru == 0 {
			msg = "Semua guru target sudah menyelesaikan presensi hari ini."
		} else {
			msg = "Belum ada perangkat guru target yang mengaktifkan notifikasi pengingat."
		}
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"message":              msg,
		"tipe":                 tipe,
		"target_guru":          targetGuru,
		"perangkat_terjangkau": perangkatTerjangkau,
		"terkirim":             totalTerkirim,
		"gagal":                totalGagal,
		"dihapus_kedaluwarsa":  totalDihapus,
	})
}

// RunReminderTick mengevaluasi jadwal masuk/pulang seluruh guru aktif pada waktu now dan mengirim pengingat otomatis.
func RunReminderTick(now time.Time) (int, error) {
	ctx := context.Background()
	nowWIB := now.In(wibLocation())
	if nowWIB.Weekday() == time.Sunday {
		return 0, nil
	}

	todayStr := nowWIB.Format("2006-01-02")
	isLibur, _, err := checkHolidayOnDate(ctx, todayStr)
	if err != nil || isLibur {
		return 0, err
	}

	cfg, err := ensureReminderConfig(ctx)
	if err != nil {
		return 0, err
	}
	if !cfg.Aktif || (!cfg.IngatkanMasuk && !cfg.IngatkanPulang) {
		return 0, nil
	}

	globalCfg, err := ensureGlobalPresensiConfig(ctx)
	if err != nil {
		return 0, err
	}

	snap, err := loadGuruDaySnapshot(ctx, todayStr)
	if err != nil {
		return 0, err
	}

	loc := wibLocation()
	cutoffMalam := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 22, 0, 0, 0, loc)
	totalSent := 0

	for _, g := range snap.Gurus {
		subs := snap.SubsByGuru[g.ID]
		if len(subs) == 0 {
			continue
		}

		jmStr, jpStr := resolveGuruSchedule(g, globalCfg)
		jamMasukTime, errMasuk := time.ParseInLocation("2006-01-02 15:04", todayStr+" "+jmStr, loc)
		jamPulangTime, errPulang := time.ParseInLocation("2006-01-02 15:04", todayStr+" "+jpStr, loc)
		if errMasuk != nil || errPulang != nil {
			continue
		}

		if cfg.IngatkanMasuk && shouldRemindMasuk(snap, g.ID) {
			targetMasuk := jamMasukTime.Add(time.Duration(cfg.OffsetMasukMenit) * time.Minute)
			if !nowWIB.Before(targetMasuk) && nowWIB.Before(jamPulangTime) && nowWIB.Sub(targetMasuk) < 30*time.Minute {
				if !hasReminderLog(ctx, g.ID, todayStr, "masuk") {
					sent, _, _ := sendPushToSubscriptions(ctx, cfg, subs, buildReminderPayload("masuk", jmStr, jpStr))
					if sent > 0 {
						recordReminderLogIfAbsent(ctx, g.ID, todayStr, "masuk")
						totalSent += sent
					}
				}
			}
		}

		if cfg.IngatkanPulang && shouldRemindPulang(snap, g.ID) {
			targetPulang := jamPulangTime.Add(time.Duration(cfg.OffsetPulangMenit) * time.Minute)
			if !nowWIB.Before(targetPulang) && nowWIB.Before(cutoffMalam) && nowWIB.Sub(targetPulang) < 180*time.Minute {
				if !hasReminderLog(ctx, g.ID, todayStr, "pulang") {
					sent, _, _ := sendPushToSubscriptions(ctx, cfg, subs, buildReminderPayload("pulang", jmStr, jpStr))
					if sent > 0 {
						recordReminderLogIfAbsent(ctx, g.ID, todayStr, "pulang")
						totalSent += sent
					}
				}
			}
		}
	}

	return totalSent, nil
}

// InitReminderScheduler menjalankan cron pengingat presensi Web Push setiap menit.
func InitReminderScheduler() {
	schedulerOnce.Do(func() {
		if _, err := ensureReminderConfig(context.Background()); err != nil {
			slog.Warn("Gagal inisialisasi awal VAPID pengingat presensi", "error", err)
		}

		c := cron.New(cron.WithLocation(wibLocation()))
		_, err := c.AddFunc("* * * * *", func() {
			if _, tickErr := RunReminderTick(time.Now()); tickErr != nil {
				slog.Error("Cron pengingat presensi gagal", "error", tickErr)
			}
		})
		if err != nil {
			slog.Error("Gagal menjadwalkan cron pengingat presensi", "error", err)
			return
		}
		c.Start()
		slog.Info("Scheduler pengingat presensi Web Push berhasil dimulai (setiap menit WIB).")
	})
}
