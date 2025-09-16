package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/db"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/models"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/response"
	"github.com/bhavishya-sahdev/e2e-chat/backend/internals/services"
	"golang.org/x/crypto/bcrypt"
)

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		response.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	hashed, _ := bcrypt.GenerateFromPassword([]byte(creds.Password), bcrypt.DefaultCost)
	user := models.User{Username: creds.Username, Password: string(hashed)}

	if err := db.DB.Create(&user).Error; err != nil {
		response.Error(w, "User already exists", http.StatusConflict)
		return
	}

	accessToken, err := services.GenerateJWT(user.ID)
	if err != nil {
		response.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	refreshTokenStr, err := services.GenerateRefreshToken()
	if err != nil {
		response.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	// Store refresh token in database
	refreshToken := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
	}
	if err := db.DB.Create(&refreshToken).Error; err != nil {
		response.Error(w, "Failed to store refresh token", http.StatusInternalServerError)
		return
	}

	db.RDB.Set(context.Background(), accessToken, "active", 1*time.Hour)

	response.Created(w, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshTokenStr,
	})
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		response.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := db.DB.Where("username = ?", creds.Username).First(&user).Error; err != nil {
		response.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password)) != nil {
		response.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := services.GenerateJWT(user.ID)
	if err != nil {
		response.Error(w, "Failed to generate access token", http.StatusInternalServerError)
		return
	}

	refreshTokenStr, err := services.GenerateRefreshToken()
	if err != nil {
		response.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	// Store refresh token in database
	refreshToken := models.RefreshToken{
		UserID:    user.ID,
		Token:     refreshTokenStr,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour), // 7 days
	}
	if err := db.DB.Create(&refreshToken).Error; err != nil {
		response.Error(w, "Failed to store refresh token", http.StatusInternalServerError)
		return
	}

	// Store access token in Redis with expiration
	db.RDB.Set(context.Background(), accessToken, "active", 1*time.Hour)

	response.Success(w, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshTokenStr,
	})
}

func RefreshHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var refreshToken models.RefreshToken
	if err := db.DB.Where("token = ? AND expires_at > ?", req.RefreshToken, time.Now()).First(&refreshToken).Error; err != nil {
		response.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	// Generate new access token
	accessToken, err := services.GenerateJWT(refreshToken.UserID)
	if err != nil {
		response.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	// Store new access token in Redis
	db.RDB.Set(context.Background(), accessToken, "active", 1*time.Hour)

	response.Success(w, map[string]string{"access_token": accessToken})
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
	db.RDB.Del(context.Background(), tokenStr)
	
	// Also invalidate refresh token if provided
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.RefreshToken != "" {
		db.DB.Where("token = ?", req.RefreshToken).Delete(&models.RefreshToken{})
	}
	
	response.Success(w, map[string]string{"message": "Logged out"})
}
