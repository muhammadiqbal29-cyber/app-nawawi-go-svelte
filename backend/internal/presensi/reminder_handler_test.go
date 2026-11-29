package presensi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
)

func seedPresensiReminderFixtures(t *testing.T) (models.Guru, models.Guru, models.KonfigurasiPresensi) {
	t.Helper()
	db := database.SetupTestDB()

	u1 := models.User{Email: "guru1@test.local", Password: "x", Role: "guru"}
	u2 := models.User{Email: "guru2@test.local", Password: "x", Role: "guru"}
	if err := db.Create(&u1).Error; err != nil {
		t.Fatalf("seed user1: %v", err)
	}
	if err := db.Create(&u2).Error; err != nil {
		t.Fatalf("seed user2: %v", err)
	}

	g1 := models.Guru{
		UserID:      u1.ID,
		NamaLengkap: "Ustadz Ahmad",
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		StatusAktif: true,
	}
	g2 := models.Guru{
		UserID:      u2.ID,
		NamaLengkap: "Ustadzah Fatimah",
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		StatusAktif: true,
	}
	if err := db.Create(&g1).Error; err != nil {
		t.Fatalf("seed guru1: %v", err)
	}
	if err := db.Create(&g2).Error; err != nil {
		t.Fatalf("seed guru2: %v", err)
	}

	cfg := models.KonfigurasiPresensi{
		JamMasuk:    "07:00",
		JamPulang:   "15:00",
		BatasTelat:  15,
		Latitude:    -6.2,
		Longitude:   106.8,
		RadiusMeter: 50,
	}
	if err := db.Create(&cfg).Error; err != nil {
		t.Fatalf("seed config: %v", err)
	}

	return g1, g2, cfg
}

func withUserContext(r *http.Request, userID int) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), "user_id", userID))
}

func TestVapidConfigAutoGenerateAndSubscribeLifecycle(t *testing.T) {
	g1, _, _ := seedPresensiReminderFixtures(t)

	// 1. GET vapid public key -> auto generates VAPID keys and never leaks private key
	req := withUserContext(httptest.NewRequest(http.MethodGet, "/api/guru/me/presensi/push/vapid-public-key", nil), g1.UserID)
	w := httptest.NewRecorder()
	GetVapidPublicKeyHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var keyResp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &keyResp); err != nil {
		t.Fatalf("unmarshal keyResp: %v", err)
	}
	pub, _ := keyResp["public_key"].(string)
	if len(pub) < 20 {
		t.Fatalf("expected generated vapid public_key, got %q", pub)
	}
	if strings.Contains(w.Body.String(), "vapid_private_key") {
		t.Fatalf("response must never contain private key field")
	}

	// 2. POST subscribe
	subPayload := `{
		"endpoint": "https://fcm.googleapis.com/fcm/send/abc12345",
		"keys": { "p256dh": "test-p256dh-key", "auth": "test-auth-key" },
		"user_agent": "Mozilla/5.0 Android"
	}`
	subReq := withUserContext(httptest.NewRequest(http.MethodPost, "/api/guru/me/presensi/push/subscribe", strings.NewReader(subPayload)), g1.UserID)
	subW := httptest.NewRecorder()
	SubscribePushHandler(subW, subReq)
	if subW.Code != http.StatusOK {
		t.Fatalf("subscribe expected 200, got %d: %s", subW.Code, subW.Body.String())
	}

	// 3. Upsert duplicate endpoint updates instead of creating duplicate row
	subReq2 := withUserContext(httptest.NewRequest(http.MethodPost, "/api/guru/me/presensi/push/subscribe", strings.NewReader(subPayload)), g1.UserID)
	subW2 := httptest.NewRecorder()
	SubscribePushHandler(subW2, subReq2)
	if subW2.Code != http.StatusOK {
		t.Fatalf("subscribe upsert expected 200, got %d", subW2.Code)
	}

	var count int64
	database.DB.Model(&models.PushSubscription{}).Where("guru_id = ?", g1.ID).Count(&count)
	if count != 1 {
		t.Fatalf("expected 1 deduplicated push subscription, got %d", count)
	}

	// 4. GET push status reflects 1 subscribed device + teacher schedule
	stReq := withUserContext(httptest.NewRequest(http.MethodGet, "/api/guru/me/presensi/push/status", nil), g1.UserID)
	stW := httptest.NewRecorder()
	GetGuruPushStatusHandler(stW, stReq)
	if stW.Code != http.StatusOK {
		t.Fatalf("status expected 200, got %d: %s", stW.Code, stW.Body.String())
	}
	var stResp map[string]interface{}
	if err := json.Unmarshal(stW.Body.Bytes(), &stResp); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if int(stResp["subscription_count"].(float64)) != 1 {
		t.Fatalf("expected subscription_count 1, got %v", stResp["subscription_count"])
	}
	if stResp["jam_masuk"] != "07:00" || stResp["jam_pulang"] != "15:00" {
		t.Fatalf("unexpected schedule: %v", stResp)
	}

	// 5. POST unsubscribe removes device
	unsubReq := withUserContext(httptest.NewRequest(http.MethodPost, "/api/guru/me/presensi/push/unsubscribe", strings.NewReader(`{"endpoint":"https://fcm.googleapis.com/fcm/send/abc12345"}`)), g1.UserID)
	unsubW := httptest.NewRecorder()
	UnsubscribePushHandler(unsubW, unsubReq)
	if unsubW.Code != http.StatusOK {
		t.Fatalf("unsubscribe expected 200, got %d", unsubW.Code)
	}

	database.DB.Model(&models.PushSubscription{}).Where("guru_id = ?", g1.ID).Count(&count)
	if count != 0 {
		t.Fatalf("expected 0 subscriptions after unsubscribe, got %d", count)
	}
}

func TestAdminPengingatConfigUpdateAndManualTrigger(t *testing.T) {
	g1, g2, _ := seedPresensiReminderFixtures(t)
	loc := wibLocation()
	today := time.Now().In(loc).Format("2006-01-02")

	// g1 has subscription; g2 does NOT; g1 has NOT clocked in yet
	database.DB.Create(&models.PushSubscription{
		GuruID:       g1.ID,
		EndpointHash: hashEndpoint("https://push.example/g1"),
		Endpoint:     "https://push.example/g1",
		P256dh:       "p1",
		Auth:         "a1",
		UserAgent:    "Chrome",
	})
	// g2 already clocked in
	jamMasuk := "06:55"
	database.DB.Create(&models.PresensiGuru{
		GuruID:     g2.ID,
		Tanggal:    today,
		WaktuMasuk: &jamMasuk,
		Status:     "Hadir",
	})

	// Update config
	updateBody := map[string]interface{}{
		"aktif":               true,
		"ingatkan_masuk":      true,
		"offset_masuk_menit":  10,
		"ingatkan_pulang":     true,
		"offset_pulang_menit": 15,
	}
	raw, _ := json.Marshal(updateBody)
	putReq := httptest.NewRequest(http.MethodPut, "/api/presensi/pengingat/konfigurasi", bytes.NewReader(raw))
	putW := httptest.NewRecorder()
	UpdatePengingatKonfigurasiAdminHandler(putW, putReq)
	if putW.Code != http.StatusOK {
		t.Fatalf("PUT konfigurasi expected 200, got %d: %s", putW.Code, putW.Body.String())
	}

	// Mock Web Push sender
	origSender := sendWebPushFunc
	defer func() { sendWebPushFunc = origSender }()

	var sentPayloads []WebPushPayload
	sendWebPushFunc = func(sub models.PushSubscription, cfg models.KonfigurasiPengingatPresensi, payload []byte) (int, error) {
		var p WebPushPayload
		_ = json.Unmarshal(payload, &p)
		sentPayloads = append(sentPayloads, p)
		return http.StatusCreated, nil
	}

	// Manual trigger masuk -> should target only g1 (missing masuk)
	trigReq := httptest.NewRequest(http.MethodPost, "/api/presensi/pengingat/kirim-sekarang", strings.NewReader(`{"tipe":"masuk"}`))
	trigW := httptest.NewRecorder()
	KirimPengingatSekarangAdminHandler(trigW, trigReq)
	if trigW.Code != http.StatusOK {
		t.Fatalf("POST kirim-sekarang expected 200, got %d: %s", trigW.Code, trigW.Body.String())
	}

	var trigResp map[string]interface{}
	_ = json.Unmarshal(trigW.Body.Bytes(), &trigResp)
	if int(trigResp["terkirim"].(float64)) != 1 || int(trigResp["target_guru"].(float64)) != 1 {
		t.Fatalf("expected 1 target and 1 sent, got %v", trigResp)
	}
	if len(sentPayloads) != 1 || sentPayloads[0].Tipe != "masuk" {
		t.Fatalf("unexpected payloads: %+v", sentPayloads)
	}

	// GET admin summary reflects registered counts + today's sent masuk log
	getReq := httptest.NewRequest(http.MethodGet, "/api/presensi/pengingat/konfigurasi", nil)
	getW := httptest.NewRecorder()
	GetPengingatKonfigurasiAdminHandler(getW, getReq)
	if getW.Code != http.StatusOK {
		t.Fatalf("GET konfigurasi expected 200, got %d: %s", getW.Code, getW.Body.String())
	}
	if strings.Contains(getW.Body.String(), "vapid_private_key") {
		t.Fatalf("admin response must not expose vapid_private_key")
	}
	var adminResp struct {
		Konfigurasi models.KonfigurasiPengingatPresensi `json:"konfigurasi"`
		Ringkasan   map[string]int                      `json:"ringkasan"`
		DaftarGuru  []GuruPushSummary                   `json:"daftar_guru"`
	}
	if err := json.Unmarshal(getW.Body.Bytes(), &adminResp); err != nil {
		t.Fatalf("unmarshal adminResp: %v", err)
	}
	if adminResp.Konfigurasi.OffsetMasukMenit != 10 || adminResp.Konfigurasi.OffsetPulangMenit != 15 {
		t.Fatalf("unexpected offsets: %+v", adminResp.Konfigurasi)
	}
	if adminResp.Ringkasan["guru_terdaftar_notif"] != 1 || adminResp.Ringkasan["terkirim_masuk_hari_ini"] != 1 {
		t.Fatalf("unexpected ringkasan: %+v", adminResp.Ringkasan)
	}
}

func TestRunReminderTickScheduleDeduplicationAndCleanup(t *testing.T) {
	g1, g2, _ := seedPresensiReminderFixtures(t)
	loc := wibLocation()

	// Create config directly: offset masuk 0m (07:00), offset pulang 5m (15:05)
	if _, err := ensureReminderConfig(context.Background()); err != nil {
		t.Fatalf("ensureReminderConfig: %v", err)
	}

	// Subscribe g1 with 2 endpoints (1 healthy, 1 gone 410), g2 with 1 healthy endpoint
	database.DB.Create(&models.PushSubscription{
		GuruID:       g1.ID,
		EndpointHash: hashEndpoint("https://push.example/g1-live"),
		Endpoint:     "https://push.example/g1-live",
		P256dh:       "p1",
		Auth:         "a1",
	})
	database.DB.Create(&models.PushSubscription{
		GuruID:       g1.ID,
		EndpointHash: hashEndpoint("https://push.example/g1-gone"),
		Endpoint:     "https://push.example/g1-gone",
		P256dh:       "p1b",
		Auth:         "a1b",
	})
	database.DB.Create(&models.PushSubscription{
		GuruID:       g2.ID,
		EndpointHash: hashEndpoint("https://push.example/g2-live"),
		Endpoint:     "https://push.example/g2-live",
		P256dh:       "p2",
		Auth:         "a2",
	})

	// Monday 2026-11-30
	monday := time.Date(2026, 11, 30, 0, 0, 0, 0, loc)
	todayStr := monday.Format("2006-01-02")

	// g2 has approved Izin today -> must be skipped!
	database.DB.Create(&models.PengajuanIzin{
		GuruID:         g2.ID,
		TanggalMulai:   todayStr,
		TanggalSelesai: todayStr,
		Jenis:          "Izin",
		Alasan:         "Urusan keluarga",
		Status:         "Disetujui",
	})

	origSender := sendWebPushFunc
	defer func() { sendWebPushFunc = origSender }()

	var delivered []string
	sendWebPushFunc = func(sub models.PushSubscription, cfg models.KonfigurasiPengingatPresensi, payload []byte) (int, error) {
		if strings.Contains(sub.Endpoint, "gone") {
			return http.StatusGone, nil
		}
		var p WebPushPayload
		_ = json.Unmarshal(payload, &p)
		delivered = append(delivered, p.Tipe+":"+sub.Endpoint)
		return http.StatusCreated, nil
	}

	// Before jam_masuk (06:50 WIB) -> 0 sent
	if sent, err := RunReminderTick(monday.Add(6*time.Hour + 50*time.Minute)); err != nil || sent != 0 {
		t.Fatalf("06:50 expected 0 sent, got %d, err=%v", sent, err)
	}

	// At 07:05 WIB -> sends 1 masuk notification to g1-live, skips g2 (izin), deletes g1-gone (410)
	if sent, err := RunReminderTick(monday.Add(7*time.Hour + 5*time.Minute)); err != nil || sent != 1 {
		t.Fatalf("07:05 expected 1 sent, got %d, err=%v", sent, err)
	}
	var goneCount int64
	database.DB.Model(&models.PushSubscription{}).Where("endpoint_hash = ?", hashEndpoint("https://push.example/g1-gone")).Count(&goneCount)
	if goneCount != 0 {
		t.Fatalf("expected 410 subscription deleted, still found %d", goneCount)
	}

	// At 07:10 WIB -> deduplicated, 0 sent
	if sent, err := RunReminderTick(monday.Add(7*time.Hour + 10*time.Minute)); err != nil || sent != 0 {
		t.Fatalf("07:10 expected 0 deduplicated, got %d, err=%v", sent, err)
	}

	// g1 clocks in at 07:15
	wm := "07:15"
	database.DB.Create(&models.PresensiGuru{
		GuruID:     g1.ID,
		Tanggal:    todayStr,
		WaktuMasuk: &wm,
		Status:     "Hadir",
	})

	// At 15:02 WIB (before targetPulang 15:05) -> 0 sent
	if sent, err := RunReminderTick(monday.Add(15*time.Hour + 2*time.Minute)); err != nil || sent != 0 {
		t.Fatalf("15:02 expected 0 sent, got %d, err=%v", sent, err)
	}

	// At 15:06 WIB -> sends pulang reminder to g1
	if sent, err := RunReminderTick(monday.Add(15*time.Hour + 6*time.Minute)); err != nil || sent != 1 {
		t.Fatalf("15:06 expected 1 pulang sent, got %d, err=%v", sent, err)
	}

	// Sunday check (2026-11-29 is Sunday) -> never sends even if eligible
	sunday := time.Date(2026, 11, 29, 7, 5, 0, 0, loc)
	if sent, err := RunReminderTick(sunday); err != nil || sent != 0 {
		t.Fatalf("Sunday expected 0 sent, got %d, err=%v", sent, err)
	}

	// HariLibur check (Tuesday 2026-12-01 marked holiday) -> never sends
	tuesday := time.Date(2026, 12, 1, 7, 5, 0, 0, loc)
	database.DB.Create(&models.HariLibur{Tanggal: "2026-12-01", Keterangan: "Libur Nasional"})
	if sent, err := RunReminderTick(tuesday); err != nil || sent != 0 {
		t.Fatalf("HariLibur expected 0 sent, got %d, err=%v", sent, err)
	}

	if len(delivered) != 2 || delivered[0] != "masuk:https://push.example/g1-live" || delivered[1] != "pulang:https://push.example/g1-live" {
		t.Fatalf("unexpected delivery log: %v", delivered)
	}
}
