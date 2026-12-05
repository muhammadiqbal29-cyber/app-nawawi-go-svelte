package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"siakad-nawawi-be/internal/database"
	"siakad-nawawi-be/internal/models"
	"siakad-nawawi-be/internal/utils"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type LoginResponse struct {
	Role  string `json:"role"`
	Token string `json:"token"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Handle CORS preflight
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: "Request tidak valid"})
		return
	}

	req.Email = strings.TrimSpace(req.Email)
	if err := utils.ValidateStruct(req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: err.Error()})
		return
	}

	var user models.User
	err := database.DB.WithContext(r.Context()).Where("email = ?", req.Email).First(&user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(ErrorResponse{Message: "Email atau password salah"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: "Terjadi kesalahan server"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: "Email atau password salah"})
		return
	}

	if status, _, msg := checkGuruAccountStatus(r.Context(), user); status != http.StatusOK {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: msg})
		return
	}

	// Buat JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 24 * 180).Unix(), // 180 hari (1 semester)
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(ErrorResponse{Message: "Gagal membuat token"})
		return
	}

	isProd := os.Getenv("APP_ENV") == "production"
	// #nosec G124 -- Secure diatur secara dinamis (false untuk dev lokal, true untuk prod)
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    tokenString,
		Path:     "/",
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   15552000, // 180 hari
	})

	_ = json.NewEncoder(w).Encode(LoginResponse{
		Role:  user.Role,
		Token: tokenString,
	})
}

func checkGuruAccountStatus(ctx context.Context, user models.User) (int, string, string) {
	if user.Role != "guru" {
		return http.StatusOK, "", ""
	}
	var guru models.Guru
	err := database.DB.WithContext(ctx).Unscoped().Where("user_id = ?", user.ID).First(&guru).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return http.StatusForbidden, "guru_missing", "Profil guru untuk akun ini tidak ditemukan atau sudah dihapus. Hubungi admin sekolah."
		}
		return http.StatusInternalServerError, "server_error", "Terjadi kesalahan server saat memeriksa profil guru"
	}
	if guru.DeletedAt.Valid {
		return http.StatusForbidden, "guru_deleted", "Akun guru Anda berada di Bak Sampah / telah dinonaktifkan. Hubungi admin untuk memulihkan."
	}
	if !guru.StatusAktif {
		return http.StatusForbidden, "guru_inactive", "Akun guru Anda sedang nonaktif. Hubungi admin sekolah."
	}
	return http.StatusOK, "", ""
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	isProd := os.Getenv("APP_ENV") == "production"
	// #nosec G124 -- Secure diatur secara dinamis (false untuk dev lokal, true untuk prod)
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   isProd,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})

	_ = json.NewEncoder(w).Encode(map[string]string{"message": "Berhasil logout"})
}
