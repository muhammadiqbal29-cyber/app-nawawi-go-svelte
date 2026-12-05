package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	// Reset state jika perlu, tapi kita bisa pakai IP unik untuk tes ini
	testIP := "192.168.1.100:12345"

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := RateLimiter(mockHandler)

	for i := 1; i <= 101; i++ {
		req, err := http.NewRequest("POST", "/api/login", nil)
		if err != nil {
			t.Fatal(err)
		}

		// Simulasi alamat IP pengguna
		req.RemoteAddr = testIP

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if i <= 100 {
			if status := rr.Code; status != http.StatusOK {
				t.Errorf("Request ke-%d: status code salah: mendapat %v diharapkan %v", i, status, http.StatusOK)
			}
		} else {
			// Percobaan ke-101 harus ditolak
			if status := rr.Code; status != http.StatusTooManyRequests {
				t.Errorf("Request ke-%d: status code salah: mendapat %v diharapkan %v", i, status, http.StatusTooManyRequests)
			}
		}
	}
}

func TestGlobalRateLimiterMiddleware(t *testing.T) {
	testIP := "192.168.1.200:12345"

	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := GlobalRateLimiterMiddleware(100, time.Minute)(mockHandler)

	for i := 1; i <= 101; i++ {
		req, err := http.NewRequest("GET", "/api/dummy", nil)
		if err != nil {
			t.Fatal(err)
		}

		req.RemoteAddr = testIP

		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)

		if i <= 100 {
			if status := rr.Code; status != http.StatusOK {
				t.Errorf("Request ke-%d: status code salah: mendapat %v diharapkan %v", i, status, http.StatusOK)
			}
		} else {
			if status := rr.Code; status != http.StatusTooManyRequests {
				t.Errorf("Request ke-%d: status code salah: mendapat %v diharapkan %v", i, status, http.StatusTooManyRequests)
			}
		}
	}
}

func TestGlobalRateLimiterMiddlewareUsesTokenCookie(t *testing.T) {
	sharedWiFiIP := "114.10.142.99:44321"
	mockHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := GlobalRateLimiterMiddleware(2, time.Minute)(mockHandler)

	// Guru A memakai 2 request dari IP WiFi sekolah dengan cookie token A
	for i := 1; i <= 2; i++ {
		req, _ := http.NewRequest("GET", "/api/nilai-tahfiz", nil)
		req.RemoteAddr = sharedWiFiIP
		req.AddCookie(&http.Cookie{Name: "token", Value: "jwt-guru-a"})
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("Guru A request ke-%d seharusnya 200 OK, dapat %d", i, rr.Code)
		}
	}

	// Request ke-3 Guru A melebihi limit bucket Guru A
	reqA3, _ := http.NewRequest("GET", "/api/nilai-tahfiz", nil)
	reqA3.RemoteAddr = sharedWiFiIP
	reqA3.AddCookie(&http.Cookie{Name: "token", Value: "jwt-guru-a"})
	rrA3 := httptest.NewRecorder()
	handler.ServeHTTP(rrA3, reqA3)
	if rrA3.Code != http.StatusTooManyRequests {
		t.Fatalf("Guru A request ke-3 seharusnya 429, dapat %d", rrA3.Code)
	}

	// Guru B di IP WiFi yang sama dengan cookie token B tetap lolos karena bucket terpisah
	reqB1, _ := http.NewRequest("GET", "/api/nilai-tahfiz", nil)
	reqB1.RemoteAddr = sharedWiFiIP
	reqB1.AddCookie(&http.Cookie{Name: "token", Value: "jwt-guru-b"})
	rrB1 := httptest.NewRecorder()
	handler.ServeHTTP(rrB1, reqB1)
	if rrB1.Code != http.StatusOK {
		t.Fatalf("Guru B request ke-1 pada IP sama seharusnya tetap 200 OK, dapat %d", rrB1.Code)
	}
}
